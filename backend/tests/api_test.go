package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"certchain-doctor/internal/handlers"
)

func TestHealthEndpointReturnsOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	handlers.Health(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected ok status, got %q", body["status"])
	}
}

func TestDiagnoseEndpointReturnsPayload(t *testing.T) {
	payload := bytes.NewBufferString(`{"failureType":"expired_certificate"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/diagnose", payload)
	res := httptest.NewRecorder()

	handlers.Diagnose(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if body["failureType"] != "expired_certificate" {
		t.Fatalf("expected failureType expired_certificate, got %v", body["failureType"])
	}
}
