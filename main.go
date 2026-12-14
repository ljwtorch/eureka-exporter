package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/lijuwei/eureka-exporter/collector"
	"github.com/lijuwei/eureka-exporter/config"
	"github.com/lijuwei/eureka-exporter/eureka"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config.file", "config/config.yaml", "Path to config file")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if err := config.ApplyEnv(cfg); err != nil {
		log.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	log.Printf("Starting eureka-exporter with %d eureka instance(s)", len(cfg.EurekaInstances))

	ec := collector.New()
	prometheus.MustRegister(ec)

	for i := range cfg.EurekaInstances {
		inst := &cfg.EurekaInstances[i]
		log.Printf("Eureka instance [%s]: interval=%s timeout=%s",
			inst.Name, inst.PollInterval, inst.Timeout)

		client := eureka.NewClient(inst.URL, inst.Timeout)

		go func(name string, c *eureka.Client, interval time.Duration) {
			fetch := func() {
				tStart := time.Now()
				apps, err := c.FetchApplications()
				dur := time.Since(tStart).Seconds()
				ec.Update(name, apps, dur, err)
				if err != nil {
					log.Printf("[%s] ERROR: fetch eureka: %v", name, err)
				} else {
					instanceCount := 0
					for _, app := range apps.Apps {
						instanceCount += len(app.Instances)
					}
					log.Printf("[%s] Scraped %d applications, %d instances in %.3fs",
						name, len(apps.Apps), instanceCount, dur)
				}
			}

			fetch()

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for range ticker.C {
				fetch()
			}
		}(inst.Name, client, inst.PollInterval)
	}

	server := newServer(cfg.Server.ListenAddr, ec)
	log.Printf("Listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func newServer(addr string, ec *collector.EurekaCollector) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		type sourceStatus struct {
			Healthy     bool   `json:"healthy"`
			LastScrape  string `json:"last_scrape,omitempty"`
			LastSuccess string `json:"last_success,omitempty"`
			ErrorCount  int64  `json:"error_count"`
		}
		type healthResponse struct {
			Status  string                  `json:"status"`
			Sources map[string]sourceStatus `json:"sources"`
		}

		w.Header().Set("Content-Type", "application/json")
		report := ec.HealthReport()
		resp := healthResponse{
			Status:  "UP",
			Sources: make(map[string]sourceStatus, len(report.Sources)),
		}
		if !report.Healthy {
			resp.Status = "DOWN"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		for name, source := range report.Sources {
			status := sourceStatus{
				Healthy:    source.Healthy,
				ErrorCount: source.ErrorCount,
			}
			if !source.LastScrape.IsZero() {
				status.LastScrape = source.LastScrape.UTC().Format(time.RFC3339)
			}
			if !source.LastSuccess.IsZero() {
				status.LastSuccess = source.LastSuccess.UTC().Format(time.RFC3339)
			}
			resp.Sources[name] = status
		}

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("encode health response: %v", err)
		}
	})

	return &http.Server{
		MaxHeaderBytes:    32 << 10,
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
