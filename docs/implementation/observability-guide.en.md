# Logs, metrics and diagnostics endpoints

[简体中文](observability-guide.md) · **English**

Call `slog.SetDefault` before startup to select the project's logger. The framework sends Pitaya logs to the same handler, with the project's log level, format and output, and marks them with `component=pitaya`. If you use Pitaya before framework startup, for example to initialize Jaeger, call `observability.UsePitayaLogger()` after setting the default logger.

## Follow a request

Framework request handlers and outbound RPC calls use `observability.Begin`. It reuses a valid Pitaya request ID or creates one if missing. Completion logs include `request_id`, `server`, `route`, `duration_ms` and `result`. Successful calls normally log at Debug. Successes taking at least 500 milliseconds and failed calls log at Warn. Use `observability.Logger(ctx)` for business logs belonging to the same request. Omit credentials and full payloads.

## Enable metrics or pprof

Register the module returned by `observability.NewDiagnosticsServer(address, token, profiles, collectors...)` with the host. The address must specify a loopback IP and port. The token must be 32 to 512 bytes long. The module starts listening in `Init` and shuts down the HTTP server in `Close`. Without this module the endpoint is absent.

Scrape `GET /metrics` with the header `Authorization: Bearer <token>`. The endpoint exposes Go, process and business operation metrics. The `result` label of `ht_operations_total` is either `ok` or `error`. `ht_operation_duration_seconds` is a duration histogram. Request handlers, remote RPCs and the template's database tasks can count separately. The total does not directly measure the number of distinct player requests.

With `profiles=true`, the same listener serves `/debug/pprof/`. CPU profile and trace collection accept a `seconds` parameter from 1 to 5, defaulting to 5. The diagnostics server rejects unauthenticated requests, handles at most two authenticated GETs concurrently, and returns HTTP 429 when busy.

## Read queue and host status

`App.Status()` returns the host phase, in-flight count and number of modules whose shutdown remains unconfirmed. `App.ExecutionStats()` reports current values by execution group. Groups in one sample may have been read at slightly different times.

| Execution group fields | Meaning |
| --- | --- |
| Accepted / Rejected | Admissions to the queue and rejections at admission. |
| Executed / Skipped / Finished | Requests that began execution, were skipped on dequeue, or finished processing. |
| Queued / QueueBytes / InFlight | Number and declared byte size of queued requests, and number of requests or periodic updates currently executing. |
| QueueWaitTotal / QueueWaitMax | Total and maximum time from submission to dequeue. May include waiting for initialization. |
| ExecutionTotal / ExecutionMax | Total and maximum time spent running request callbacks. |
| Failed / Panics | Total failures and caught panics. Failures also include initialization and periodic updates. |
| Updates / MaxUpdateDelay | Number of periodic callbacks started and their maximum scheduling delay. |

When constructing your own `host.Host` and executors, use `observability.New(handler, h, groups)` to create a Reporter. Call `Sample(ctx)` explicitly from your diagnostics loop. It emits `host_status` and per-group `execution_stats` with durations in nanoseconds. Register at most 64 groups with fixed names. A competing sample returns a busy error, and blocked output keeps the current sample call occupied. Queue statistics describe queueing. The Prometheus operation histogram measures operation duration.

The template's [monitoring directory](https://github.com/haihhhhh/ht_server_game_template/tree/master/ops/monitoring) contains Prometheus scrape configuration, Grafana dashboards and example alerts. [Monitoring setup](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/observability.en.md)
