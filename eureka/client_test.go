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

func TestFetchApplicationsSanitizesErrorPreview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "token=secret\nsecond line", http.StatusBadGateway)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	_, err := client.FetchApplications()
	if err == nil {
		t.Fatalf("expected error for bad gateway response")
	}
	if strings.Contains(err.Error(), "\n") {
		t.Fatalf("expected sanitized error without newline, got %q", err.Error())
	}
}
