# eureka-exporter

[English](./README.md) | **简体中文**

[![Go](https://img.shields.io/github/go-mod/go-version/ljwtorch/eureka-exporter?logo=go&logoColor=white)](./go.mod)
[![Docker build](https://github.com/ljwtorch/eureka-exporter/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/ljwtorch/eureka-exporter/actions/workflows/build.yml)
[![Prometheus](https://img.shields.io/badge/Prometheus-exporter-E6522C?logo=prometheus&logoColor=white)](https://prometheus.io/)
[![MIT License](https://img.shields.io/badge/license-MIT-green.svg)](./LICENSE)

Prometheus exporter，用于监控 Eureka 注册中心。定时拉取 Eureka REST API，将服务实例状态暴露为 Prometheus 指标。

## 使用 Docker 快速启动

[GitHub Actions](./.github/workflows/build.yml) 在 `main` 分支构建成功后将镜像发布到 GHCR。只需安装 Docker，无需克隆仓库或安装 Go。

在空目录中运行以下命令，先将示例 URL 替换为容器能访问的 Eureka 地址。容器内的 `localhost` 指向容器自身。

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

首次采集成功后，`/health` 应返回 `"status":"UP"`，`/metrics` 应输出 Prometheus 指标。

```bash
curl -fsS http://127.0.0.1:9080/health
curl -fsS http://127.0.0.1:9080/metrics
```

查看日志可运行 `docker logs eureka-exporter`。如需停止并移除容器，运行 `docker rm -f eureka-exporter`。

## 配置说明

配置加载优先级：**CLI 参数 > 环境变量 > YAML 文件 > 内置默认值**

### 默认 `config/config.yaml`

```yaml
server:
  listen_addr: ":9080"

eureka_instances:
  - name: "default"
    url: "http://eureka.example.com:8761/eureka"
    poll_interval: 30s
    timeout: 10s
```

### 配置项详解

| YAML 路径 | 环境变量 | CLI 参数 | 默认值 | 说明 |
|---|---|---|---|---|
| `server.listen_addr` | `LISTEN_ADDR` | `--listen.addr` | `:9080` | HTTP 服务监听地址，用于暴露 `/metrics` 和 `/health` 端点。格式：`host:port` — 空 host（如 `:9080`）监听所有网卡；`127.0.0.1:9080` 仅监听本机；`192.168.1.1:9080` 监听指定 IP |
| `eureka_instances[0].url` | `EUREKA_URL` | 无 | `http://localhost:8761/eureka` | Eureka 服务端地址（如 `http://eureka.example.com:8761/eureka`） |
| `eureka_instances[0].poll_interval` | `EUREKA_POLL_INTERVAL` | 无 | `30s` | 轮询 Eureka API 的时间间隔（如 `15s`、`1m`、`60s`） |
| `eureka_instances[0].timeout` | `EUREKA_TIMEOUT` | 无 | `10s` | Eureka API 请求超时时间 |

### 示例：通过环境变量配置

```bash
EUREKA_URL=http://eureka.example.com:8761/eureka EUREKA_POLL_INTERVAL=15s ./eureka-exporter
```

## 导出的指标

完整指标参考（node-exporter 风格）请查看 [docs/metrics.zh.md](./docs/metrics.zh.md)。

## 从源码构建

```bash
# 编译
go build -o eureka-exporter .

# 使用默认配置文件运行 (config/config.yaml)
./eureka-exporter

# 指定自定义配置文件
./eureka-exporter --config.file /path/to/config.yaml
```

## Docker 部署

```bash
# 构建镜像
docker build -t eureka-exporter .

# 运行
docker run --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  -p 127.0.0.1:9080:9080 -v "$(pwd)/config/config.example.yaml:/config.yaml:ro" eureka-exporter

# 或使用 docker-compose
docker compose up
```

镜像默认使用 `--config.file /config.yaml`。在 `docker-compose.yml` 中也显式写成了：

```yaml
command: ["--config.file=/config.yaml"]
```

### 部署与访问控制

Compose 默认将端口发布到宿主机的 `127.0.0.1:9080`。同一 Compose 网络中的 Prometheus 可抓取 `eureka-exporter:9080`。跨主机抓取时，将 `EXPORTER_BIND_IP` 设为宿主机的内网 IPv4 地址，并只允许 Prometheus 访问该端口。接口未启用内置认证。直接运行二进制时仍默认监听 `:9080`，可用 `LISTEN_ADDR=127.0.0.1:9080` 限制为本机访问。

容器以 UID/GID `65532:65532` 运行，挂载的配置文件需允许该用户读取。Compose 默认限制为 256 MiB 内存和 128 个进程或线程，可按实际采集规模调整。Compose 使用 GHCR 镜像，本地验证改动请使用上面的构建和运行命令。

每个 Eureka 实例都需要唯一的非空名称、无查询参数和片段的 HTTP(S) 基础地址，以及大于零的轮询间隔和超时。配置无效时程序会停止启动。两个接口只接受 GET 和 HEAD。

## Prometheus 集成

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'eureka-exporter'
    static_configs:
      - targets: ['localhost:9080']
```

## API 端点

| 路径 | 说明 |
|---|---|
| `GET /metrics` | Prometheus 指标 |
| `GET /health` | 基于所有已配置 Eureka 源最近一次抓取结果的健康检查 |

## 许可证

本项目采用 [MIT 许可证](./LICENSE)。
