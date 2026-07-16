package collector

import (
	"testing"

	"github.com/lijuwei/eureka-exporter/eureka"
)

func TestHealthReportTracksSuccessAndFailure(t *testing.T) {
	c := New()

	report := c.HealthReport()
	if report.Healthy {
		t.Fatalf("expected empty collector to be unhealthy")
	}

	c.Update("dc1", &eureka.Applications{}, 0.1, nil)

	report = c.HealthReport()
	if !report.Healthy {
		t.Fatalf("expected collector to be healthy after successful scrape")
	}
	if !report.Sources["dc1"].Healthy {
		t.Fatalf("expected source to be healthy after successful scrape")
	}

	c.Update("dc1", nil, 0.2, assertErr{})

	report = c.HealthReport()
	if report.Healthy {
		t.Fatalf("expected collector to be unhealthy after scrape failure")
	}
	if report.Sources["dc1"].Healthy {
		t.Fatalf("expected source to be unhealthy after scrape failure")
	}
	if report.Sources["dc1"].ErrorCount != 1 {
		t.Fatalf("expected error count to increment, got %d", report.Sources["dc1"].ErrorCount)
	}
}

type assertErr struct{}

func (assertErr) Error() string { return "boom" }
