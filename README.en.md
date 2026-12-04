# ht_server_frame

[简体中文](README.md) · **English**

A Go framework for building games that run across multiple server processes. Clients connect to a gateway over WebSocket. Services communicate through Pitaya v2.11.24 and NATS RPC, and discover one another through etcd. You decide where game state lives. For example, a game service can hold each player's character while a world service owns a boss shared by many players.

- **Where should a request go?** Bind the account to its current connection at login. When a node takes responsibility for some online state, register that assignment so later requests reach the same node.
- **Which updates must run in order?** Choose the unit of state that needs sequential processing. Bounded execution and persistence queues let different players run concurrently while keeping work for the same state in order.
- **How does a service start and stop?** Declare its modules and their dependencies. The framework orders startup and shutdown, limits concurrent work, and provides request deadlines, error handling and logging.

## Get started

| What you want to do | Where to start |
| --- | --- |
| Run a minimal cluster | Follow the [local cluster example](docs/implementation/cluster-guide.en.md) to prepare Go 1.27.2, NATS, etcd and the example protocol. Start the gateway and backend, send `hello`, and look for `backend: hello`. No MySQL instance is needed. |
| Start a game project | The [game server template](https://github.com/haihhhhh/ht_server_game_template/blob/master/README.en.md) connects account login, character creation, entering the game and periodic saves. Its inventory and shared boss are working examples you can extend. |
| Use your own protocols and services | Read [protocol definitions and generation](examples/protocol/README.en.md) and [service identity checks](docs/implementation/service-identity-guide.en.md). You can use Pitaya handlers, remotes and sessions directly. After startup, `App.Native()` exposes the native Pitaya API. |
| Read the implementation | Start with the [module relationships and gateway startup diagram](docs/architecture/01-modules.en.md) to see how `App` assembles `Host` and Pitaya. Follow [login, character entry and a player request](docs/architecture/03-session-rpc.en.md) across services. |

## State and scaling

New nodes can take players who have no current owner. Online players stay on their existing node. On normal logout, the template saves changes and releases ownership. If a node becomes unreachable, the framework cannot automatically recover its memory or prevent an outstanding write from reaching the database. A timeout after sending a cross-service write leaves the outcome unknown. See [saving state and adding nodes](docs/architecture/10-state-saving.en.md).

[Architecture and guide index](docs/architecture/overview.en.md) · [Roadmap](TODO.en.md) · [MIT license](LICENSE)
