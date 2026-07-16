# 指标参考

## 自定义 Eureka 指标

| Metric | 含义 |
|---|---|
| `eureka_instance_up` | 实例状态为 UP 时值为 1，否则为 0 |
| `eureka_instance_status_code` | 状态码：0=UP, 1=DOWN, 2=STARTING, 3=OUT_OF_SERVICE, 4=UNKNOWN |
| `eureka_instance_info` | 实例元数据信息（固定值 1，不再包含 IP / URL labels） |
| `eureka_scrape_duration_seconds` | 最近一次 Eureka API 拉取耗时（秒） |
| `eureka_scrape_errors_total` | 累计拉取失败次数 |
| `rate(eureka_scrape_errors_total[5m])` | 过去 5 分钟内平均每秒拉取失败次数 |

## Go 运行时指标

| Metric | 含义 |
|---|---|
| `go_goroutines` | 当前 goroutine 数量 |
| `go_threads` | 已创建的 OS 线程数量 |
| `go_info` | Go 环境信息（version label） |
| `go_sched_gomaxprocs_threads` | 当前 GOMAXPROCS 设置 |
| `go_gc_duration_seconds` | GC 暂停耗时分布（秒） |
| `go_gc_gogc_percent` | GOGC 配置的堆目标百分比 |
| `go_gc_gomemlimit_bytes` | Go 运行时内存限制（字节） |
| `go_memstats_alloc_bytes` | 当前堆上已使用字节数 |
| `go_memstats_alloc_bytes_total` | 启动以来累计分配字节数 |
| `rate(go_memstats_alloc_bytes_total[1m])` | 过去 1 分钟平均每秒堆分配速率（字节） |
| `go_memstats_heap_objects` | 当前存活堆对象数 |
| `go_memstats_heap_idle_bytes` | 空闲堆内存（字节） |
| `go_memstats_heap_inuse_bytes` | 使用中的堆内存（字节） |
| `go_memstats_heap_released_bytes` | 已归还操作系统的堆内存（字节） |
| `go_memstats_heap_sys_bytes` | 从系统申请的堆内存总量（字节） |
| `go_memstats_stack_inuse_bytes` | 使用中的栈内存（字节） |
| `go_memstats_stack_sys_bytes` | 从系统申请的栈内存（字节） |
| `go_memstats_mallocs_total` | 累计堆对象分配次数 |
| `go_memstats_frees_total` | 累计堆对象释放次数 |
| `go_memstats_next_gc_bytes` | 下次 GC 触发阈值（字节） |
| `go_memstats_last_gc_time_seconds` | 上次 GC 发生的时间戳 |
| `go_memstats_gc_sys_bytes` | GC 元数据占用内存（字节） |
| `go_memstats_sys_bytes` | 从系统申请的总内存（字节） |
| `go_memstats_buck_hash_sys_bytes` | profiling bucket 哈希表占用（字节） |
| `go_memstats_mcache_inuse_bytes` | mcache 结构使用量（字节） |
| `go_memstats_mcache_sys_bytes` | mcache 系统申请量（字节） |
| `go_memstats_mspan_inuse_bytes` | mspan 结构使用量（字节） |
| `go_memstats_mspan_sys_bytes` | mspan 系统申请量（字节） |
| `go_memstats_other_sys_bytes` | 其他系统分配（字节） |

## 进程指标

| Metric | 含义 |
|---|---|
| `process_cpu_seconds_total` | 用户态 + 内核态累计 CPU 时间（秒） |
| `rate(process_cpu_seconds_total[1m])` | 过去 1 分钟平均 CPU 使用率（每秒） |
| `process_resident_memory_bytes` | 常驻内存（字节） |
| `process_virtual_memory_bytes` | 虚拟内存（字节） |
| `process_virtual_memory_max_bytes` | 最大可用虚拟内存（字节） |
| `process_open_fds` | 当前打开的文件描述符数 |
| `process_max_fds` | 最大可打开文件描述符数 |
| `process_start_time_seconds` | 进程启动时间戳 |

## PromHTTP 指标

| Metric | 含义 |
|---|---|
| `promhttp_metric_handler_requests_in_flight` | 当前正在处理的 `/metrics` 请求数 |
| `promhttp_metric_handler_requests_total` | `/metrics` 请求总数（按 HTTP 状态码） |
| `rate(promhttp_metric_handler_requests_total[1m])` | 过去 1 分钟平均每秒请求数 |
