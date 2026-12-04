# Service startup, shutdown and failure

[简体中文](05-lifecycle-failures.md) · **English**

`App.Start` checks the protocol against locally registered methods before creating the host. Project modules initialize in dependency order, then Pitaya starts. Once the configured execution groups are ready, the host admits business requests. A process can start the framework's network instance only once.

```mermaid
flowchart LR
    Init["Initialize project resources"] --> Transport["Start Pitaya"]
    Transport --> Ready["Host admits requests"]
    Ready --> Drain["Template gateway stops logins and notifies backends through four queues"]
    Drain --> Stop["App.Stop closes admission to the host and execution groups"]
    Stop --> Wait["Wait for admitted calls and drain execution groups"]
    Wait --> Exit["Stop Pitaya and close project modules in reverse dependency order"]
```

| Situation | What the caller observes |
| --- | --- |
| A framework-managed module fails to initialize | Startup returns an error. Successfully initialized modules close in reverse order. The failed module cleans up its own partially initialized resources. |
| Pitaya terminates the process on a startup error | Cleanup callbacks may not run. Fix the configuration or dependency and start a new process. |
| `App.Stop(ctx)` times out | The call returns the context error and requests cooperative cancellation. The background shutdown waits for the actual work to finish before closing subsequent modules. |
| A module's `Close` returns an error or panics | The host enters `Faulted` and retains the failed module and any dependencies not yet closed. Inspect `Status().PendingModules` and the returned error. |
| A backend becomes unreachable | Targeted calls may fail. Discovery changes do not release business ownership or prevent late writes from the unreachable node. |

Framework shutdown begins at `App.Stop`. During normal template shutdown, the gateway first calls `ConnectionManager.Drain` to stop new logins and wait for its four disconnect queues while NATS is available. All four share one deadline. Errors or timeouts are logged and shutdown continues, so delivery of every disconnect notification is not guaranteed. [Template shutdown entry point](https://github.com/haihhhhh/ht_server_game_template/blob/master/infrastructure/runtime/console.go)

Each backend saves and releases its accounts, players or Bosses locally. Normal player exit and Boss shutdown handle save failures differently. See [State saving](10-state-saving.en.md). `App.Done()` signals that Pitaya's startup/run function has returned. Check the result of `Stop` for completion of the entire host shutdown. [Host integration](../implementation/host-guide.en.md)
