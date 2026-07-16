package collector

import (
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/lijuwei/eureka-exporter/eureka"
)

type sourceData struct {
	apps        *eureka.Applications
	scrapeDur   float64
	errCount    int64
	lastScrape  time.Time
	lastSuccess time.Time
	lastErr     bool
}

type EurekaCollector struct {
	mu   sync.RWMutex
	data map[string]*sourceData

	upDesc     *prometheus.Desc
	statusDesc *prometheus.Desc
	infoDesc   *prometheus.Desc
}

func New() *EurekaCollector {
	return &EurekaCollector{
		data: make(map[string]*sourceData),
		upDesc: prometheus.NewDesc(
			"eureka_instance_up",
			"1 if the instance is UP, 0 otherwise",
			[]string{"source", "app", "instance_id", "host", "port", "ip"},
			nil,
		),
		statusDesc: prometheus.NewDesc(
			"eureka_instance_status_code",
			"Numeric status code: 0=UP, 1=DOWN, 2=STARTING, 3=OUT_OF_SERVICE, 4=UNKNOWN",
			[]string{"source", "app", "instance_id"},
			nil,
		),
		infoDesc: prometheus.NewDesc(
			"eureka_instance_info",
			"Static instance metadata",
			[]string{"source", "app", "host", "port", "status"},
			nil,
		),
	}
}

func (c *EurekaCollector) Update(source string, apps *eureka.Applications, dur float64, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sd, ok := c.data[source]
	if !ok {
		sd = &sourceData{}
		c.data[source] = sd
	}
	sd.apps = apps
	sd.scrapeDur = dur
	sd.lastScrape = time.Now()
	if err != nil {
		sd.errCount++
		sd.lastErr = true
		return
	}
	sd.lastSuccess = sd.lastScrape
	sd.lastErr = false
}

func (c *EurekaCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.upDesc
	ch <- c.statusDesc
	ch <- c.infoDesc
	ch <- prometheus.NewDesc("eureka_scrape_duration_seconds", "Duration of the last Eureka scrape", []string{"source"}, nil)
	ch <- prometheus.NewDesc("eureka_scrape_errors_total", "Total number of scrape errors", []string{"source"}, nil)
}

func (c *EurekaCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	snapshot := make(map[string]*sourceData, len(c.data))
	for k, v := range c.data {
		snapshot[k] = v
	}
	c.mu.RUnlock()

	scrapeDurDesc := prometheus.NewDesc("eureka_scrape_duration_seconds", "Duration of the last Eureka scrape", []string{"source"}, nil)
	scrapeErrDesc := prometheus.NewDesc("eureka_scrape_errors_total", "Total number of scrape errors", []string{"source"}, nil)

	for source, sd := range snapshot {
		ch <- prometheus.MustNewConstMetric(scrapeDurDesc, prometheus.GaugeValue, sd.scrapeDur, source)
		ch <- prometheus.MustNewConstMetric(scrapeErrDesc, prometheus.CounterValue, float64(sd.errCount), source)

		if sd.apps == nil {
			continue
		}

		for _, app := range sd.apps.Apps {
			for _, inst := range app.Instances {
				portStr := fmtPort(inst.Port)
				up := 0.0
				if inst.Status == "UP" {
					up = 1.0
				}

				ch <- prometheus.MustNewConstMetric(
					c.upDesc, prometheus.GaugeValue, up,
					source, app.Name, inst.InstanceID, inst.HostName, portStr, inst.IPAddr,
				)
				ch <- prometheus.MustNewConstMetric(
					c.statusDesc, prometheus.GaugeValue, statusCode(inst.Status),
					source, app.Name, inst.InstanceID,
				)
				ch <- prometheus.MustNewConstMetric(
					c.infoDesc, prometheus.GaugeValue, 1,
					source, app.Name, inst.HostName, portStr, inst.Status,
				)
			}
		}
	}
}

type SourceHealth struct {
	Healthy     bool
	LastScrape  time.Time
	LastSuccess time.Time
	ErrorCount  int64
}

type HealthReport struct {
	Healthy bool
	Sources map[string]SourceHealth
}

func (c *EurekaCollector) HealthReport() HealthReport {
	c.mu.RLock()
	defer c.mu.RUnlock()

	report := HealthReport{
		Healthy: len(c.data) > 0,
		Sources: make(map[string]SourceHealth, len(c.data)),
	}

	for source, sd := range c.data {
		healthy := !sd.lastErr && !sd.lastSuccess.IsZero()
		report.Sources[source] = SourceHealth{
			Healthy:     healthy,
			LastScrape:  sd.lastScrape,
			LastSuccess: sd.lastSuccess,
			ErrorCount:  sd.errCount,
		}
		if !healthy {
			report.Healthy = false
		}
	}

	return report
}

func statusCode(status string) float64 {
	switch status {
	case "UP":
		return 0
	case "DOWN":
		return 1
	case "STARTING":
		return 2
	case "OUT_OF_SERVICE":
		return 3
	default:
		return 4
	}
}

func fmtPort(p eureka.Port) string {
	if p.Port > 0 {
		return fmt.Sprintf("%d", p.Port)
	}
	return "0"
}
