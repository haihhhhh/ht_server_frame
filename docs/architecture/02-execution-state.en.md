# Choosing which operations share a queue

[简体中文](02-execution-state.md) · **English**

Group work by the in-memory data it needs to read and change together. Players who mostly update their own data can each use a loop. When a battle must settle results for several participants together, one loop can own that battle. Calls to a different process still use RPC.

| Scenario | How it runs |
| --- | --- |
| One player uses an experience item | In one task, the template's player loop consumes the item, adds experience and returns the changes to item count and experience. A level-up also triggers a notification after the successful reply. |
| Several players attack a shared Boss | The template's world service queues health changes by Boss ID. Players make independent calls to that service. |
| A request has no shared state | Use `app.HandleRequest` directly or distribute requests across a fixed number of workers with `app.RegisterPool`. |

To use the framework's serial queues, create an execution group with `app.NewGroup` before startup. Supply a function that derives the key from the request with `app.RegisterKeyed`. Callbacks run in order when they enter the same instance and group with the same key. Configure limits for queue length, bytes and number of active domains. When a limit is reached, the caller receives a rejection. [Execution guide](../implementation/execution-guide.en.md)

A running callback may continue after the request times out. Before returning a response or submitting a background save, copy the required values inside the queue. Encoding and database writes outside the queue can then use those copies without reading mutable state again.

Handle the results of cross-process operations separately. For example, game saves the player's remaining challenges and world saves the Boss's health. Each save has its own result. If an attack RPC to world times out, the caller cannot tell whether health was deducted and does not automatically retry. [State saving and ownership](10-state-saving.en.md)
