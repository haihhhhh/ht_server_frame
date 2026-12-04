# Local cluster example

[简体中文](cluster-guide.md) · **English**

`examples/cluster` uses Pitaya, NATS and etcd. The client sends `echo.handle` to the gateway, which calls `backend.echo.handle` on the backend.

Both local and private-network deployments use `app.NewCluster(cfg, clusterConfig, modules...)`. The gateway listens on `127.0.0.1:3250` by default. To accept LAN connections, set `cfg.Address` to the gateway's LAN IP and port. Configure NATS and etcd addresses separately. Use loopback or private IP literals. Service DNS names are currently unsupported.

## Run the script

On Windows, follow the [local service setup](local-services.en.md) to prepare the NATS and etcd executables and leave all three service ports free. Install the generation tools from the [protocol example](../../examples/protocol/README.en.md). From the framework repository root, run the following commands in PowerShell 7 with Go 1.27.2.

```powershell
go mod download
.\scripts\Generate-Protocol.bat
.\scripts\Test-Cluster.ps1
```

[Test-Cluster.ps1](../../scripts/Test-Cluster.ps1) builds the example from the local Go cache. It uses Go on `PATH` unless you pass the executable with `-Go`. The script starts NATS, etcd, the backend and the gateway, chooses a temporary gateway port, and stops these processes after the client receives `backend: cluster-smoke`. The example binaries are written to `.runtime/cluster-check` under the framework's parent directory.

## Run it manually

Start NATS and etcd as described in the [local service setup](local-services.en.md). Open three terminals at the framework root. Run one line in each terminal, in order.

```powershell
go run ./examples/cluster -role backend
go run ./examples/cluster -role gateway -addr 127.0.0.1:3250
go run ./examples/client -url ws://127.0.0.1:3250 -route echo.handle -value hello
```

Wait for both services to print `READY` before running the client. The expected reply is `backend: hello`. Enter `stop` in the gateway and backend terminals to shut them down. To try an authenticated request, add `-test-auth` to both services and run the command below. The example verifies the ticket and checks that the request value matches the logged-in user ID. See the [login guide](authentication-guide.en.md).

```powershell
go run ./examples/client -ticket test-ticket-alice -route echo.handle -value alice
```

## Targeting an RPC and assigning state

`App.RPCTo(ctx, serverID, route, reply, request)` uses Pitaya to make one call to a specific instance. It checks the NATS connection and service discovery, and propagates the business identity and remaining deadline. If the target is absent from the local list for that service type, it returns `errorcode.ErrRPCNotSent`. A timeout after sending leaves the outcome unknown. The framework does not retry on another node.

Once the gateway has received a successful character-entry response, it can use `App.RPCToBoundServer` with the same signature to send ordinary requests to the game node bound to that connection. This path still checks NATS and the local node list and skips the active etcd health probe. The caller verifies the binding and original target. The backend verifies the identity and assignment ID. Login, rebinding, entry and exit use the regular RPC path.

`App.ServerID()` returns the current instance ID. `App.ServerIDs(serverType)` returns the sorted IDs of discovered instances of that type. The receiving node must still confirm local capacity and register ownership.

`placement.Registry` uses an etcd key prefix separate from Pitaya's service discovery. Initial assignment for an account, player or boss has two steps.

```go
// When there is no existing owner, the caller selects a target
// and sends the candidate assignment ID to it in the RPC.
candidate := placement.NewCandidate(scope, target)

// The receiver reserves a local slot, then registers through the shared etcd client.
// It checks the target against its actual instance ID and keeps the caller's assignment ID.
owner, err := registry.Claim(ctx, candidate)
if err != nil {
    // The claim may have taken effect. Clean up using the original candidate
    // without repeating the gameplay request.
    return err
}
// Load or bind locally only if both the node and assignment ID match the candidate.
```

A receiver that has no capacity returns busy. When two candidates compete for the same state, etcd accepts the first claim. The other receiver returns its local slot and reports the actual owner. When ownership already exists, requests target that node. After an explicit ownership conflict, the template gateway redirects an association request at most once. For a boss, the caller prepares ownership with a separate `Claim` before sending a single attack to the owner.

`Claim` requires the full etcd client with lease support (`*clientv3.Client`). A temporary, short-lived key protects just the registration attempt, so a delayed registration cannot take effect after cancellation. The ownership record has no lease. Losing contact with the node does not release ownership. Create a fresh candidate ID for each assignment and attempt registration once per ID.

After gameplay and save cleanup finish, call `Release(ctx, owner)` with the full `Assignment` you obtained. It deletes only a record that still matches exactly, so an old disconnect notification cannot delete a later assignment. A false result means the record differs or is already absent. It says nothing about whether saving finished. A timed-out etcd write may already have taken effect.

`Assign(ctx, scope, target)` can register a specified node directly. Use `NewCandidate` and `Claim` when the receiver must check capacity first.
