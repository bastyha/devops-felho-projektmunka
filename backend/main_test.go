package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	response := httptest.NewRecorder()
	healthz(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestValidateEnvironmentRequiresStrongSecret(t *testing.T) {
	for name, value := range map[string]string{
		"DB_HOST":     "localhost",
		"DB_PORT":     "5432",
		"DB_USER":     "gardener",
		"DB_NAME":     "gardener",
		"DB_PASSWORD": "test-only-password",
	} {
		t.Setenv(name, value)
	}

	t.Setenv("SECRET_KEY", "short")
	if err := validateEnvironment(); err == nil {
		t.Fatal("validateEnvironment() accepted a short secret")
	}

	t.Setenv("SECRET_KEY", strings.Repeat("x", 32))
	if err := validateEnvironment(); err != nil {
		t.Fatalf("validateEnvironment() rejected a valid test secret: %v", err)
	}
}

func TestMetricsHandlerInitializes(t *testing.T) {
	handler, err := metricsHandler(nil)
	if err != nil {
		t.Fatalf("metricsHandler() error = %v", err)
	}
	if handler == nil {
		t.Fatal("metricsHandler() returned a nil handler")
	}
}
