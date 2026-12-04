# Logs, metrics and diagnostics

[简体中文](06-operations.md) · **English**

| What to observe | Where to look |
| --- | --- |
| Which services handled a request | Inbound `app.HandleRequest` and outbound RPC use `observability.Begin`. A request reuses the `request_id` propagated by Pitaya. Its completion log includes service, operation, duration and result. |
| Which resources are shutting down | `App.Status()` shows the phase, calls in flight and number of modules whose shutdown has not been confirmed. |
| Whether requests are queuing | `App.ExecutionStats()` or the executor's `Stats()` reports counts, bytes, rejections and timing. The save queue has its own `persistence.Queue.Stats()`. |
| Process metrics and request latency | Explicitly add `observability.NewDiagnosticsServer` and scrape its protected `/metrics` endpoint for process and Go metrics, operation counts and latency histograms. |
| CPU, memory and other Go profiles | Enable profiles when constructing the same diagnostics server. The loopback listener and Bearer token requirement apply to pprof as well. |

Logs use a request ID to correlate a call. Metrics use fixed labels to avoid creating a time series for each account or request. The diagnostics server admits at most two authenticated requests concurrently and returns HTTP 429 at capacity. [Observability guide](../implementation/observability-guide.en.md)

The companion template includes console commands, monitoring scrape configuration, alert rules and dashboard files. Deployment configuration supplies credentials and the log format. The runtime sends Pitaya and project logs to the same `slog` handler. Before exposing a service, isolate environments in NATS and restrict access to etcd, database and diagnostics ports. [Build and run](07-delivery-validation.en.md)
