# State saving and horizontal scaling

[简体中文](10-state-saving.md) · **English**

A designated process owns the live state of each player, account and shared Boss in the template. Pitaya lists the nodes discovered at the time of lookup. `placement.Registry` stores the business scope, node ID and assignment number in separate etcd keys for business ownership. MySQL holds project data. The account service creates basic character records. On first entry, game initializes gameplay data. On subsequent entries it restores the components.

## First entry and subsequent entries

```mermaid
flowchart TD
    Enter["Entry request"] --> Owner{"Existing owner?"}
    Owner -->|Yes| Directed["Call the original node directly"]
    Owner -->|No| Select["Caller selects a candidate of the required type"]
    Select --> Reserve["Receiving node reserves local capacity"]
    Reserve --> Claim["Conditionally register ownership with the proposed assignment number"]
    Claim -->|Acquired this assignment| Load["Associate connection and load from DB on character entry"]
    Claim -->|Another owner exists| Existing["Return capacity and report the actual owner"]
    Directed --> Load
    Load --> Ready["Accept player requests after restoring components"]
```

New nodes participate in assignments for objects without an owner. The template sorts the candidate list, hashes the scope ID and takes the result modulo the number of candidates. Online players stay on their original nodes. Once a normal disconnect releases ownership, the next login can select a new node. If a backend becomes unreachable, its recorded ownership remains. The framework does not migrate the memory or take over writes automatically.

## Saving and releasing ownership

- **While online.** Requests change memory in the process responsible for the object. The player loop periodically collects changed components, copies the data and submits it to the DB queue under the account ID. Recent changes can still be pending when a request returns.
- **Queue admission.** An error returned by `persistence.Queue.Submit` means the task was never queued. On success the returned channel reports execution results. Once the template queues a save, it clears the submitted change markers. Write errors are logged and the entire batch is not automatically replayed.
- **Player exit.** Stop accepting new business requests for this connection and submit only remaining changes. Even with no new changes, wait for the last submitted task for that account to finish or for its deadline. Exit can proceed after logging a save failure, so a player may see older data on the next login.
- **Boss shutdown.** The world service first stops the Boss execution loop, then finishes each Boss separately. A Boss keeps its ownership if its final save fails or waiting for its latest save produces an error or timeout. The service reports the error and can continue with other Bosses. An individual player going offline does not close a shared Boss.
- **Releasing ownership.** `Registry.Release` matches the complete current assignment. This protects the etcd record. It cannot stop a database write already sent by an unreachable old process. A write that timed out may also have taken effect.

See [Cluster and ownership](../implementation/cluster-guide.en.md) for the framework entry points and [persistence tasks](../../persistence/queue.go) for the queue implementation. The consuming project maintains the data models, snapshot scope, database operations and recovery procedures.
