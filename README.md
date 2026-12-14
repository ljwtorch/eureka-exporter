# eureka-exporter

**English** | [简体中文](./README.zh.md)

[![Go](https://img.shields.io/github/go-mod/go-version/ljwtorch/eureka-exporter?logo=go&logoColor=white)](./go.mod)
[![Docker build](https://github.com/ljwtorch/eureka-exporter/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/ljwtorch/eureka-exporter/actions/workflows/build.yml)
[![Prometheus](https://img.shields.io/badge/Prometheus-exporter-E6522C?logo=prometheus&logoColor=white)](https://prometheus.io/)
[![MIT License](https://img.shields.io/badge/license-MIT-green.svg)](./LICENSE)

Prometheus exporter for Eureka service registry. Periodically scrapes the Eureka REST API and exposes instance status metrics for Prometheus collection.

## Quick Start with Docker

[GitHub Actions](./.github/workflows/build.yml) publishes the image to GHCR after a successful build on `main`. You only need Docker. No checkout or Go installation is required.

Run the following commands in an empty directory. First, replace the example URL with a Eureka address reachable from the container. Inside the container, `localhost` refers to the container itself.

```bash
cat > eureka-exporter.yaml <<'YAML'
eureka_instances:
  - name: default
    url: "http://eureka.example.com:8761/eureka"
    poll_interval: 30s
    timeout: 10s
YAML

docker run -d --name eureka-exporter --pull=always \
  --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  -p 127.0.0.1:9080:9080 \
  -v "$PWD/eureka-exporter.yaml:/config.yaml:ro" \
  ghcr.io/ljwtorch/eureka-exporter:latest
```

After the first successful scrape, look for `"status":"UP"` in the health response and Prometheus metrics at `/metrics`.

```bash
curl -fsS http://127.0.0.1:9080/health
curl -fsS http://127.0.0.1:9080/metrics
```

Use `docker logs eureka-exporter` to view logs and `docker rm -f eureka-exporter` to stop and remove the container.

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

## Build from Source

```bash
# Build
go build -o eureka-exporter .

# Run with default config (config/config.yaml)
./eureka-exporter

# Or specify a custom config
./eureka-exporter --config.file /path/to/config.yaml
```

## Docker

```bash
# Build image
docker build -t eureka-exporter .

# Run
docker run --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  -p 127.0.0.1:9080:9080 -v "$(pwd)/config/config.example.yaml:/config.yaml:ro" eureka-exporter

# Or with docker-compose
docker compose up
```

The image defaults to `--config.file /config.yaml`. In `docker-compose.yml`, this is set explicitly with:

```yaml
command: ["--config.file=/config.yaml"]
```

### Deployment and access

Compose publishes port 9080 on the host at `127.0.0.1:9080`. Prometheus on the same Compose network can scrape `eureka-exporter:9080`. For remote scraping, set `EXPORTER_BIND_IP` to the host's private IPv4 address and restrict access to Prometheus. The endpoints have no built-in authentication. The standalone binary still listens on `:9080` by default. Use `LISTEN_ADDR=127.0.0.1:9080` for local access only.

The container runs as UID/GID `65532:65532` and needs read access to the mounted configuration. Compose limits memory to 256 MiB and processes and threads to 128 in total. Adjust these limits for your registry size. Compose uses the GHCR image. Use the build and run commands above to test local changes.

Each Eureka source requires a unique nonempty name, an HTTP(S) base URL without a query or fragment, and positive poll and timeout durations. Invalid values stop startup. Both endpoints accept GET and HEAD only.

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

## License

This project is licensed under the [MIT License](./LICENSE).
