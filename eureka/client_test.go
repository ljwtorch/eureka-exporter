package eureka

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchApplicationsRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(strings.Repeat("a", maxApplicationsResponseBytes+1)))
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	_, err := client.FetchApplications()
	if err == nil || !strings.Contains(err.Error(), "response exceeds") {
		t.Fatalf("expected oversize response error, got %v", err)
	}
}

func TestFetchApplicationsOmitsErrorDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "token=secret\nsecond line", http.StatusBadGateway)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	_, err := client.FetchApplications()
	if err == nil {
		t.Fatalf("expected error for bad gateway response")
	}
	if err.Error() != "unexpected Eureka status 502" {
		t.Fatalf("expected only the status code, got %q", err.Error())
	}
}
