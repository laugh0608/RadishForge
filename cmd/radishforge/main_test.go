package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestListenAddress(t *testing.T) {
	t.Setenv(httpAddressEnv, "")
	if err := os.Unsetenv(httpAddressEnv); err != nil {
		t.Fatal(err)
	}

	addr, err := listenAddress()
	if err != nil || addr.String() != "127.0.0.1:8080" {
		t.Fatalf("default address = %s, error = %v", addr, err)
	}

	for _, input := range []string{"0.0.0.0:8443", "[::1]:8081"} {
		t.Run(input, func(t *testing.T) {
			t.Setenv(httpAddressEnv, input)
			addr, err := listenAddress()
			if err != nil || addr.String() != input {
				t.Fatalf("address = %s, error = %v, want %s", addr, err, input)
			}
		})
	}

	for _, input := range []string{"", ":8080", "localhost:8080", "127.0.0.1:0", "127.0.0.1:65536", "example-invalid-input"} {
		t.Run(input, func(t *testing.T) {
			t.Setenv(httpAddressEnv, input)
			if _, err := listenAddress(); err == nil || !strings.Contains(err.Error(), httpAddressEnv) {
				t.Fatalf("error = %v, want invalid address configuration", err)
			} else if input != "" && strings.Contains(err.Error(), input) {
				t.Fatalf("error exposes the raw setting: %v", err)
			}
		})
	}
}

func TestRunRejectsUnsupportedCommand(t *testing.T) {
	err := run(context.Background(), []string{"migrate"})
	if err == nil || !strings.Contains(err.Error(), "radishforge serve") {
		t.Fatalf("error = %v, want usage error", err)
	}
}

func TestHealth(t *testing.T) {
	handler := routes()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("content type = %q", contentType)
	}
	if cacheControl := response.Header().Get("Cache-Control"); cacheControl != "no-store" {
		t.Errorf("cache control = %q", cacheControl)
	}
	var payload map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil || len(payload) != 1 || payload["status"] != "ok" {
		t.Errorf("health response = %q, error = %v", response.Body.String(), err)
	}
}

func TestRoutesRejectUnknownPathAndMethod(t *testing.T) {
	handler := routes()
	for _, tc := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodPost, "/api/v1/health", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/health/", http.StatusNotFound},
		{http.MethodGet, "/api/v1/missing", http.StatusNotFound},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(tc.method, tc.path, nil))
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d", response.Code, tc.status)
			}
		})
	}
}
