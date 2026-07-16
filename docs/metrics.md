# Metrics Reference

## Custom Eureka Metrics

| Metric | Meaning |
|---|---|
| `eureka_instance_up` | 1 if the instance is UP, 0 otherwise |
| `eureka_instance_status_code` | Numeric status code: 0=UP, 1=DOWN, 2=STARTING, 3=OUT_OF_SERVICE, 4=UNKNOWN |
| `eureka_instance_info` | Static instance metadata (always 1, without IP / URL labels) |
| `eureka_scrape_duration_seconds` | Duration of the last Eureka API scrape (in seconds) |
| `eureka_scrape_errors_total` | Total number of failed Eureka scrapes |
| `rate(eureka_scrape_errors_total[5m])` | Average number of scrape errors per second over the last 5 minutes |

## Go Runtime Metrics

| Metric | Meaning |
|---|---|
| `go_goroutines` | Number of goroutines that currently exist |
| `go_threads` | Number of OS threads created |
| `go_info` | Information about the Go environment (version label) |
| `go_sched_gomaxprocs_threads` | The current runtime.GOMAXPROCS setting |
| `go_gc_duration_seconds` | A summary of GC pause duration (in seconds) |
| `go_gc_gogc_percent` | Heap size target percentage configured by GOGC |
| `go_gc_gomemlimit_bytes` | Go runtime memory limit (in bytes) |
| `go_memstats_alloc_bytes` | Number of heap bytes currently in use (in bytes) |
| `go_memstats_alloc_bytes_total` | Total number of heap bytes allocated since start (in bytes) |
| `rate(go_memstats_alloc_bytes_total[1m])` | Average heap allocation rate per second over the last minute (in bytes) |
| `go_memstats_heap_objects` | Number of currently allocated heap objects |
| `go_memstats_heap_idle_bytes` | Number of heap bytes waiting to be used (in bytes) |
| `go_memstats_heap_inuse_bytes` | Number of heap bytes in use (in bytes) |
| `go_memstats_heap_released_bytes` | Number of heap bytes released to OS (in bytes) |
| `go_memstats_heap_sys_bytes` | Number of heap bytes obtained from system (in bytes) |
| `go_memstats_stack_inuse_bytes` | Number of stack bytes in use (in bytes) |
| `go_memstats_stack_sys_bytes` | Number of stack bytes obtained from system (in bytes) |
| `go_memstats_mallocs_total` | Total number of heap objects allocated |
| `go_memstats_frees_total` | Total number of heap objects freed |
| `go_memstats_next_gc_bytes` | Heap size threshold for next GC (in bytes) |
| `go_memstats_last_gc_time_seconds` | Time of last garbage collection since unix epoch |
| `go_memstats_gc_sys_bytes` | Number of bytes used for GC metadata (in bytes) |
| `go_memstats_sys_bytes` | Number of bytes obtained from system (in bytes) |
| `go_memstats_buck_hash_sys_bytes` | Number of bytes used by profiling bucket hash table (in bytes) |
| `go_memstats_mcache_inuse_bytes` | Number of bytes in use by mcache structures (in bytes) |
| `go_memstats_mcache_sys_bytes` | Number of bytes used for mcache structures from system (in bytes) |
| `go_memstats_mspan_inuse_bytes` | Number of bytes in use by mspan structures (in bytes) |
| `go_memstats_mspan_sys_bytes` | Number of bytes used for mspan structures from system (in bytes) |
| `go_memstats_other_sys_bytes` | Number of bytes used for other system allocations (in bytes) |

## Process Metrics

| Metric | Meaning |
|---|---|
| `process_cpu_seconds_total` | Total user and system CPU time (in seconds) |
| `rate(process_cpu_seconds_total[1m])` | CPU usage rate per second over the last minute |
| `process_resident_memory_bytes` | Resident memory size (in bytes) |
| `process_virtual_memory_bytes` | Virtual memory size (in bytes) |
| `process_virtual_memory_max_bytes` | Maximum amount of virtual memory available (in bytes) |
| `process_open_fds` | Number of open file descriptors |
| `process_max_fds` | Maximum number of open file descriptors |
| `process_start_time_seconds` | Start time of the process since unix epoch |

## PromHTTP Metrics

| Metric | Meaning |
|---|---|
| `promhttp_metric_handler_requests_in_flight` | Current number of `/metrics` scrapes being served |
| `promhttp_metric_handler_requests_total` | Total number of `/metrics` scrapes by HTTP status code |
| `rate(promhttp_metric_handler_requests_total[1m])` | Scrape request rate per second over the last minute |
