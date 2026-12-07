package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/laugh0608/RadishForge/internal/database"
	"github.com/laugh0608/RadishForge/internal/events"
	"github.com/laugh0608/RadishForge/internal/identity"
	"github.com/laugh0608/RadishForge/internal/projects"
	"github.com/laugh0608/RadishForge/migrations"
)

const (
	httpAddressEnv     = "RADISHFORGE_HTTP_ADDR"
	defaultHTTPAddress = "127.0.0.1:8080"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		slog.Error("radishforge stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "serve":
		return serve(ctx)
	case len(args) == 2 && args[0] == "migrate" && (args[1] == "apply" || args[1] == "verify"):
		return migrate(ctx, args[1])
	case len(args) == 2 && args[0] == "events" && (args[1] == "status" || args[1] == "reconcile"):
		return eventCommand(ctx, args[1])
	default:
		return fmt.Errorf("usage: radishforge serve | migrate apply | migrate verify | events status | events reconcile")
	}
}

func eventCommand(ctx context.Context, operation string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := database.Open(ctx)
	if err != nil {
		return err
	}
	if pool != nil {
		defer pool.Close()
	}
	service, err := events.Open(pool)
	if err != nil {
		return err
	}
	if service == nil {
		return fmt.Errorf("%s is required for event commands", events.ConfigEnv)
	}
	if operation == "reconcile" {
		if err := service.RequestReconciliation(ctx); err != nil {
			return fmt.Errorf("queue Gitea reconciliation: %w", err)
		}
		_, err := fmt.Fprintln(os.Stdout, `{"status":"queued"}`)
		return err
	}
	status, err := service.Status(ctx)
	if err != nil {
		return fmt.Errorf("read Gitea event status: %w", err)
	}
	return json.NewEncoder(os.Stdout).Encode(status)
}

func migrate(ctx context.Context, operation string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	pool, err := database.Open(ctx)
	if err != nil {
		return err
	}
	if pool == nil {
		return fmt.Errorf("%s is required for migrations", database.URLFileEnv)
	}
	defer pool.Close()
	set, err := migrations.Load()
	if err != nil {
		return err
	}
	if operation == "apply" {
		return set.Apply(ctx, pool)
	}
	return set.Verify(ctx, pool)
}

func serve(ctx context.Context) error {
	addr, err := listenAddress()
	if err != nil {
		return err
	}
	pool, err := database.Open(ctx)
	if err != nil {
		return err
	}
	var verifySchema func(context.Context) error
	if pool != nil {
		defer pool.Close()
		set, err := migrations.Load()
		if err != nil {
			return err
		}
		verifySchema = func(ctx context.Context) error {
			return set.Verify(ctx, pool)
		}
	}
	auth, err := identity.Open(ctx, pool)
	if err != nil {
		return err
	}
	eventService, err := events.Open(pool)
	if err != nil {
		return err
	}
	if eventService != nil {
		startup, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := verifySchema(startup); err != nil {
			return fmt.Errorf("Gitea events require an applied database migration: %w", err)
		}
		if err := eventService.Initialize(startup); err != nil {
			return fmt.Errorf("initialize Gitea event source: %w", err)
		}
	}
	listener, err := net.Listen("tcp", addr.String())
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer listener.Close()

	mux := routes(verifySchema, auth)
	projects.Register(mux, pool, auth)
	eventService.Register(mux)
	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("HTTP server listening", "address", listener.Addr().String())
	if eventService != nil {
		workerCtx, stopWorker := context.WithCancel(ctx)
		workerDone := make(chan struct{})
		go func() {
			defer close(workerDone)
			eventService.Run(workerCtx)
		}()
		defer func() {
			stopWorker()
			<-workerDone
		}()
	}
	serveResult := make(chan error, 1)
	go func() {
		serveResult <- server.Serve(listener)
	}()

	select {
	case err := <-serveResult:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		return nil
	}
}

func listenAddress() (netip.AddrPort, error) {
	value, configured := os.LookupEnv(httpAddressEnv)
	if !configured {
		value = defaultHTTPAddress
	}
	addr, err := netip.ParseAddrPort(value)
	if err != nil || addr.Port() == 0 {
		return netip.AddrPort{}, fmt.Errorf("%s must be an IP address and a TCP port from 1 to 65535", httpAddressEnv)
	}
	return addr, nil
}

func routes(verifySchema func(context.Context) error, auth *identity.Service) *http.ServeMux {
	mux := http.NewServeMux()
	identity.Register(mux, auth)
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = fmt.Fprintln(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("GET /api/v1/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if verifySchema == nil || verifySchema(ctx) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintln(w, `{"status":"unavailable"}`)
			return
		}
		_, _ = fmt.Fprintln(w, `{"status":"ok"}`)
	})
	return mux
}
