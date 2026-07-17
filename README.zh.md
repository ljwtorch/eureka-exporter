# eureka-exporter

Prometheus  exporter，用于监控 Eureka 注册中心。定时拉取 Eureka REST API，将服务实例状态暴露为 Prometheus 指标。

## 快速开始

```bash
# 编译
go build -o eureka-exporter .

# 使用默认配置文件运行 (config/config.yaml)
./eureka-exporter

# 指定自定义配置文件
./eureka-exporter --config.file /path/to/config.yaml
```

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

## Docker 部署

```bash
# 构建镜像
docker build -t eureka-exporter .

# 运行
docker run -p 9080:9080 -v $(pwd)/config/config.example.yaml:/config.yaml eureka-exporter

# 或使用 docker-compose
docker compose up
```

镜像默认使用 `--config.file /config.yaml`。在 `docker-compose.yml` 中也显式写成了：

```yaml
command: ["--config.file=/config.yaml"]
```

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
