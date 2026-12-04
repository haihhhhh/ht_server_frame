# Module responsibilities

[简体中文](01-modules.md) · **English**

| Where to start reading | What it does |
| --- | --- |
| [App assembly](../../app/pitaya_transport.go) | The framework creates a Pitaya instance and configures WebSocket, message size limits, the wire protocol, NATS and etcd. Once a connection arrives, Pitaya manages its Agent and Session, routes messages and handles internal RPC. |
| [Request entry points](../../app/endpoint.go) | Pitaya calls the project method registered for the route. Template handlers that need framework checks call `app.HandleRequest` explicitly and select the required identity through `app.SessionPolicy`. The framework enforces a concurrency limit, sets a deadline and converts errors. Business code already running must cooperate with cancellation. Registering a Handler or Remote alone does not add these checks. See [Choosing a session policy](../implementation/service-identity-guide.en.md). |
| [Execution queues](../../execution/executor.go) and [save queues](../../persistence/queue.go) | An execution queue can run tasks for the same key in order within one process. A save queue runs the write function supplied by the project and reports the outcome. The project decides which data belongs together. |
| [Game clock](../../gameclock/clock.go) and [ID generator](../../idgen/generator.go) | The game clock can shift game time. Snowflake IDs use real time and an exclusive node number. Adjusting game time does not change ID generation order. |
| [Protocol](../../protocol/catalog.go) and [configuration tables](../../tables/tables.go) | Client and server use the same protocol catalog to exchange numbered messages. Each service loads and validates a complete set of tables. A request uses one version throughout. |
| Companion game template | The gateway owns connections. The account service verifies identity, lists zones and existing characters, and creates basic character records. The game service handles character entry, initializes gameplay data and runs the player loop. The world service owns the shared Boss. Each project maintains its protocol, tables and database models. |

```mermaid
flowchart LR
    Input["Client message or service RPC"] --> Pitaya["Pitaya finds the component by route"]
    Pitaya --> Handler["Project Handler or Remote"]
    Handler -->|Framework-managed template entry| Guard["app.HandleRequest applies the policy"]
    Guard --> Business["Project business method"]
    Handler -->|Direct native component| Business
    Business -->|When needed| Queue["Execution or save queue in this process"]
```

The template imports the framework as a Go module. For the companion project's source layout, place the framework, template, protocol source and table source under the same parent directory. Follow the [template development guide](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/development.en.md) to generate files. For standalone framework examples, see the [cluster guide](../implementation/cluster-guide.en.md).

## How App, Host and Pitaya fit together

Consider a gateway process. Solid arrows show what a field holds. Dotted arrows point from a concrete type to the interface it implements. Each module in the startup list has its own `host.Entry` record.

```mermaid
flowchart TB
    subgraph Frame["Game server framework"]
        App["app.App"]
        Host["host.Host"]
        Entry["host.Entry<br/>Name / DependsOn / Module"]
        Module(["host.Module interface<br/>Init(ctx) / Close()"])
        Transport["*app.pitayaTransport<br/>entry name ht.transport"]
        App -->|lifecycleHost| Host
        App -->|modules holds the supplied entries| Entry
        Host -->|order holds startup order and initialized tracks started entries| Entry
        Entry -->|Module field| Module
        Transport -.->|implements| Module
        Transport -->|application| App
    end
    Manager["Template *connection.Manager<br/>entry name connections"] -.->|implements| Module
    subgraph Upstream["Pitaya"]
        Native(["pitaya.Pitaya interface"])
        Concrete["*pitaya.App"] -.->|implements| Native
    end
    App -->|native| Native
```

1. **The gateway creates its connection manager.** It passes the same `connectionManager` to `runtime.NewApp` in `host.Entry{Name: "connections", Module: connectionManager}`. The manager implements `Init(context.Context) error` and `Close() error`, so it satisfies `Entry.Module`. The framework copies the entry, whose pointer still refers to the manager the gateway created. [Gateway assembly](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/server.go) · [Entry and Module](../../host/host.go)
2. **App determines startup order.** `newApp` validates the project entries with `host.ValidateModules`. During `App.Start`, `prepareHostForStart` adds `ht.transport` and the execution groups, then calls `host.Create` to create a single host. `App.Start` calls `Host.Start(ctx)` on that host. Because `ht.transport` depends on all project modules, `connections` starts first. [App construction and startup](../../app/app.go)
3. **Host calls `entry.Module.Init(ctx)` for each entry.** For `connections`, the call prepares the online connection index and four disconnect queues. For `ht.transport`, the same call enters `pitayaTransport.Init`. Host records an entry in `initialized` only after successful startup and closes the entries in reverse order during normal shutdown. [Host startup and shutdown](../../host/host.go) · [Connection manager](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/internal/connection/connection_manager.go)
4. **The transport module builds and starts Pitaya.** It configures the Pitaya builder with NATS RPC, etcd discovery, protocol encoding and decoding, and WebSocket access. `Build()` produces the native instance, stored in `App.native`. `application.registry.Install` passes components from `App.Register` to Pitaya's `Register` and those from `App.RegisterRemote` to `RegisterRemote`. Only then does it call the native `Start()`. Gateway discovery signals readiness when its `AfterInit` completes, allowing the transport module's `Init` to return. Host enters `Ready` after every entry finishes initialization. [Transport module](../../app/pitaya_transport.go) · [Readiness signal](../../internal/discovery/ready.go)

For example, Host calls `Init` and `Close` on the connection manager in `host.Entry`. The `handler.Account` registered with `gatewayApp.Register` receives the client route `Account.Login`. The `connection.ConnectionRPC` registered with `gatewayApp.RegisterRemote` receives calls such as `Connections.Push` from other services. Pitaya resolves both kinds of incoming route to their registered method. [Registering components](../../app/component.go) · [Installing them into Pitaya](../../app/internal/registration/registry.go)
