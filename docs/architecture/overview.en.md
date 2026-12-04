# Architecture overview

[简体中文](overview.md) · **English**

The framework configures Pitaya connections, sessions, service discovery and RPC. A game project uses these entry points to organize execution, in-memory state and database access.

```mermaid
flowchart LR
    Client["Client"] --> Gateway["Gateway — WebSocket and Pitaya Session"]
    Gateway -->|"NATS RPC"| Account["account — authentication, zones, existing characters and character creation"]
    Gateway -->|"Targeted NATS RPC"| Game["game — character entry and online player loops"]
    Game -->|"Targeted NATS RPC"| World["world — shared Boss"]
    Account -->|Process-local DB queue| DB[(MySQL)]
    Game -->|Process-local DB queue| DB
    World -->|Process-local DB queue| DB
```

The diagram shows the services in the [game template](https://github.com/haihhhhh/ht_server_game_template/blob/master/README.en.md). Each process that accesses the database has its own connection pool and queue. They can connect to the same database. Two pieces of code use etcd for different purposes. Pitaya lists nodes through discovery. The project uses the framework's `placement` package to record which instance currently handles a particular account, player or Boss. Discovering a new node does not move players who are already online.

| What you want to do | Read |
| --- | --- |
| Follow gateway startup and see how App, Host, Entry and Pitaya relate | [Framework startup assembly diagram](01-modules.en.md#how-app-host-and-pitaya-fit-together) |
| Decide where code belongs | [Module responsibilities](01-modules.en.md), [Choosing what runs together](02-execution-state.en.md) |
| Integrate login, reconnection and remote calls | [Login and RPC](03-session-rpc.en.md) |
| Add protocols and reload configuration | [Protocol and configuration tools](04-contracts-tooling.en.md) |
| Understand shutdown, disconnects and failure handling | [Service lifecycle](05-lifecycle-failures.en.md), [State saving and scaling](10-state-saving.en.md) |
| Build and run services | [Build and run](07-delivery-validation.en.md), [Observability and diagnostics](06-operations.en.md) |

## Find a diagram by question

The overview above shows the process boundaries. When reading the source, use the middle column for framework behavior and the last column for the concrete template components.

| Question | Framework diagram | Game template diagram |
| --- | --- | --- |
| How is a service assembled, started and stopped? | [Modules, App and Host assembly](01-modules.en.md) · [Startup and shutdown](05-lifecycle-failures.en.md) | [Struct relationships across the four services](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/core-struct-assembly.en.md) · [Which process to change for a gameplay feature](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/development.en.md) |
| What happens during login, connection replacement and character selection? | [Login and targeted calls](03-session-rpc.en.md) · [First entry and subsequent logins](10-state-saving.en.md) | [Select a character and find game](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/cluster.en.md) · [Online accounts and rebinding](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/online-accounts.en.md) |
| How does a request reply, push and save? | [Routing stateful requests](03-session-rpc.en.md) | [Experience item request and periodic save diagrams](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/business-request-flow.en.md) · [Find the current connection and push](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/player-messages.en.md) · [Shared Boss calls and saves](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/public-service.en.md) |
| When does a table change take effect for players? | [From table export to hot reload](04-contracts-tooling.en.md) | [Publish and read one configuration version](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/data-models.en.md) |
