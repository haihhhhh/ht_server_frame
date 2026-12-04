# Running tasks in order within a process

[简体中文](execution-guide.md) · **English**

Create an executor with `execution.New[T]`. In `Options[T]`, provide a name, an `Init` function, an initialization deadline, the maximum number of keys, and per-key limits for queued tasks and bytes. For periodic work, also provide `Update` and a positive `UpdateInterval`. See [framework modules](../architecture/01-modules.en.md) for an example of registering a network endpoint with App.

## Keys, initialization and queues

The first time the executor receives a key, it starts that key's loop and calls `Init(ctx, key)` to create state of type `T`. Requests for that key can queue during initialization. Their callbacks run only after initialization succeeds. The project can reject requests for a player who is not yet ready before they enter the queue. An initialization error or panic leaves that key in a failed state. Other keys keep running.

- `Call(ctx, key, payloadBytes, fn)` waits for the callback's result. Cancellation while queued skips the callback. Once it starts, cancellation only ends the caller's wait. The next task still waits for the callback to exit.
- `Submit` confirms acceptance. A later failure is counted in `Stats().Failed`. Use `Call` when you need that particular task's result. Supply a positive byte estimate. The executor subtracts it from the queued byte count on dequeue.
- Within one executor, tasks for the same key run in acceptance order. Different keys can run concurrently. A synchronous call using the executor context returns `ErrReentrant` if it would re-enter a key already on the call chain.
- Periodic updates run on the same loop as callbacks for that key. Ticks that arrive during a slow callback are coalesced. If a gameplay callback panics, the executor logs the stack and marks that key as failed. Changes already made in memory cannot be rolled back.
- `Stop(ctx)` closes admission, stops scheduling periodic work and drains the queue. A timeout requests cooperative cancellation. You can wait again. The executor does not automatically evict a key during its lifetime. Create and stop the executor according to the lifetime of the objects it manages.

For stateless work, `execution.NewPool` distributes tasks across a fixed set of workers in round-robin order. If the chosen worker's queue is full, it can reject the task even when another queue has space. A callback panic isolates the affected worker.

## Working with the save queue

Inside the callback, collect the changed component data and copy it to a snapshot that subsequent gameplay cannot modify. Submit the snapshot to `persistence.Queue`. The template's player code is in `servers/game/internal/player`. Its `storage/load.go` handles reads and `storage/save.go` handles writes. See [saving state and adding nodes](../architecture/10-state-saving.en.md) for the account, player and shared boss save policies.
