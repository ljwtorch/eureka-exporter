# eureka-exporter

[中文文档](./README.zh.md)

Prometheus exporter for Eureka service registry. Periodically scrapes the Eureka REST API and exposes instance status metrics for Prometheus collection.

## Quick Start

```bash
# Build
go build -o eureka-exporter .

# Run with default config (config/config.yaml)
./eureka-exporter

# Or specify a custom config
./eureka-exporter --config.file /path/to/config.yaml
```

## Configuration

Configuration is loaded via YAML file with optional overrides from environment variables and CLI flags (priority: CLI flags > environment variables > YAML file > defaults).

### Default `config/config.yaml`

```yaml
server:
  listen_addr: ":9080"

eureka_instances:
  - name: "default"
    url: "http://eureka.example.com:8761/eureka"
    poll_interval: 30s
    timeout: 10s
```

### Options

| YAML Path | Env Variable | CLI Flag | Default | Description |
|---|---|---|---|---|
| `server.listen_addr` | `LISTEN_ADDR` | `--listen.addr` | `:9080` | HTTP server listen address for `/metrics` and `/health` endpoints. Format: `host:port` — empty host (e.g. `:9080`) listens on all interfaces; use `127.0.0.1:9080` for localhost-only; use `192.168.1.1:9080` for a specific IP |
| `eureka_instances[0].url` | `EUREKA_URL` | n/a | `http://localhost:8761/eureka` | Eureka server base URL (e.g. `http://eureka.example.com:8761/eureka`) |
| `eureka_instances[0].poll_interval` | `EUREKA_POLL_INTERVAL` | n/a | `30s` | Interval between Eureka API polls (e.g. `15s`, `1m`, `60s`) |
| `eureka_instances[0].timeout` | `EUREKA_TIMEOUT` | n/a | `10s` | HTTP request timeout for Eureka API calls |

### Example: environment variables

```bash
EUREKA_URL=http://eureka.example.com:8761/eureka EUREKA_POLL_INTERVAL=15s ./eureka-exporter
```

## Exported Metrics

See [docs/metrics.md](./docs/metrics.md) for the complete metrics reference with node-exporter style documentation.

## Docker

```bash
# Build image
docker build -t eureka-exporter .

# Run
docker run -p 9080:9080 -v $(pwd)/config/config.example.yaml:/config.yaml eureka-exporter

# Or with docker-compose
docker compose up
```

The image defaults to `--config.file /config.yaml`. In `docker-compose.yml`, this is set explicitly with:

```yaml
command: ["--config.file=/config.yaml"]
```

## Prometheus Integration

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'eureka-exporter'
    static_configs:
      - targets: ['localhost:9080']
```

## API Endpoints

| Path | Description |
|---|---|
| `GET /metrics` | Prometheus metrics |
| `GET /health` | Health check based on the latest scrape status for all configured sources |
