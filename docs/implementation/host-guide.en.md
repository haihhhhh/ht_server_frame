# Using the lifecycle host

[简体中文](host-guide.md) · **English**

`host.Create(host.Options{MaxInFlight: 128, Modules: entries})` creates a host. Here, 128 is the maximum number of concurrent calls. Each `host.Entry` supplies a unique `Name`, its dependencies in `DependsOn`, and a `Module`. Duplicate names, missing dependencies, dependency cycles and invalid limits return errors.

## Starting modules

A module implements `Init(context.Context) error` and `Close() error`. `Start` initializes modules in dependency order. The host becomes ready once they all succeed. If initialization fails, the host closes previously initialized modules in reverse order. The failing module cleans up anything it partially initialized. The startup context is canceled when `Start` returns, so long-lived goroutines need their own lifecycle.

## Accepting requests

`Host.Do(ctx, fn)` runs the callback in the current goroutine. It returns `host.ErrOverloaded` at capacity and `host.ErrNotReady` before startup completes or while stopping. It has no additional wait queue. Use `host.Call(ctx, h, fn)` for a typed return value. On error, it returns the zero value and the error. The host catches a panic from the callback. The project handles any in-memory changes the callback made before it panicked.

For an outgoing RPC, `DoOutbound` tries to reuse the current request's slot in the same host. One request can lend its slot to one outgoing RPC at a time. Background disconnect notifications can use separate slots reserved through `MaxReservedOutbound`. The receiving service applies its own host limits. A slot is returned when the call actually finishes.

## Stopping modules in order

`Stop(ctx)` stops accepting new calls and waits for calls in flight to finish, then closes modules in reverse dependency order. If background queue workers still use a database, declare the database as a dependency of the queue module and wait for the workers in that module's `Close`. This closes the queue before the database. App automatically manages the lifecycle of execution groups assembled with `app.NewPool` or `app.NewGroup`.

If the wait times out, the host requests cooperative cancellation and returns the context error. Draining can continue in the background. Call `Stop` again to wait for the final result. If a module returns a close error or panics, the host enters `Faulted` and retains that module and its remaining dependencies. Later calls to `Stop` return the original error. `Status().PendingModules` reports how many modules have yet to confirm shutdown.

A callback that waits for its own host's `Stop` would wait for itself to exit. Initiate shutdown outside that callback when a stop signal arrives. See [App shutdown order](../architecture/05-lifecycle-failures.en.md).
