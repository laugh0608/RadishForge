package database

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const URLFileEnv = "RADISHFORGE_DATABASE_URL_FILE"

// Open creates a connection pool. A nil pool means no URL file was configured.
func Open(ctx context.Context) (*pgxpool.Pool, error) {
	path, configured := os.LookupEnv(URLFileEnv)
	if !configured {
		return nil, nil
	}
	config, err := readConfig(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", URLFileEnv, err)
	}
	return pgxpool.NewWithConfig(ctx, config)
}

func readConfig(path string) (*pgxpool.Config, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat PostgreSQL URL file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("PostgreSQL URL file must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL URL file: %w", err)
	}
	defer file.Close()
	const maxURLBytes = 8192
	data, err := io.ReadAll(io.LimitReader(file, maxURLBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read PostgreSQL URL file: %w", err)
	}
	if len(data) > maxURLBytes {
		return nil, fmt.Errorf("PostgreSQL URL file exceeds %d bytes", maxURLBytes)
	}
	return parseConfig(strings.TrimSpace(string(data)))
}

func parseConfig(value string) (*pgxpool.Config, error) {
	target, err := url.Parse(value)
	if err != nil || (target.Scheme != "postgresql" && target.Scheme != "postgres") ||
		target.User == nil || target.User.Username() == "" || target.Hostname() == "" ||
		strings.Contains(target.Host, ",") || strings.TrimLeft(target.Path, "/") == "" || target.Fragment != "" {
		return nil, errors.New("expected a PostgreSQL URL with one host, a user and a database")
	}
	params, err := url.ParseQuery(target.RawQuery)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL URL query")
	}
	for _, name := range []string{"host", "hostaddr", "port", "dbname", "database", "user", "password", "service", "servicefile"} {
		if params.Has(name) {
			return nil, fmt.Errorf("PostgreSQL URL query cannot override %s", name)
		}
	}
	if len(params["sslmode"]) != 1 || (params.Get("sslmode") != "verify-full" && params.Get("sslmode") != "disable") {
		return nil, errors.New("sslmode must be explicitly set to verify-full or disable")
	}
	if target.Port() == "" {
		// Keep environment defaults from changing the configured TCP endpoint.
		target.Host = net.JoinHostPort(target.Hostname(), "5432")
	}
	if !params.Has("connect_timeout") {
		params.Set("connect_timeout", "3")
	}
	if !params.Has("pool_max_conns") {
		params.Set("pool_max_conns", "4")
	}
	target.RawQuery = params.Encode()
	config, err := pgxpool.ParseConfig(target.String())
	if err != nil {
		// The driver's parse error can contain the full URL, including its password.
		return nil, errors.New("invalid PostgreSQL connection parameters or TLS configuration")
	}
	config.ConnConfig.Password, _ = target.User.Password()
	return config, nil
}
