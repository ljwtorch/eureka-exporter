package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lijuwei/eureka-exporter/collector"
)

func TestEndpoints(t *testing.T) {
	srv := newServer(":9080", collector.New())
	for _, path := range []string{"/health", "/metrics"} {
		for _, method := range []string{"GET", "HEAD", "POST"} {
			w := httptest.NewRecorder()
			srv.Handler.ServeHTTP(w, httptest.NewRequest(method, path, nil))
			if method == http.MethodPost {
				if w.Code != http.StatusMethodNotAllowed {
					t.Errorf("POST %s: %d", path, w.Code)
				}
				continue
			}
			if w.Code != http.StatusOK && !(path == "/health" && w.Code == http.StatusServiceUnavailable) {
				t.Errorf("%s %s: %d", method, path, w.Code)
			}
			if path == "/health" && w.Header().Get("Content-Type") != "application/json" {
				t.Error("expected JSON health response")
			}
		}
	}
}
