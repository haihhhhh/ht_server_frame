# NATS service authentication and business identity

[简体中文](service-identity-guide.md) · **English**

Configure a separate NATS account for each environment and dedicated credentials for each service. Services within one environment trust one another. The framework's loopback example permits anonymous NATS. For the companion game template, follow its [NATS setup guide](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/nats.en.md) to configure service credentials.

Handlers and Remotes call `app.HandleRequest(ctx, application, route, policy, req, handler)` inside their registered methods. The fourth argument, `app.SessionPolicy`, selects the identity required for this entry point.

| Incoming request | Fourth argument | How the receiver uses identity |
| --- | --- | --- |
| A client logs in through gateway, or account receives a credential-verification RPC | `app.NoSessionRequired` | Admits a request before login. Account verifies credentials. Once gateway has a verified UID, `App.Login` binds the connection. |
| A client asks gateway for the zone list | `app.ClientSession` | Reads the bound identity from the current client connection. When the handler calls other services through `App.RPC` or `RPCTo`, the framework passes the identity and call deadline along. |
| Account receives a request from gateway to attach an account | `app.OnlineRPCSession` | Reads the online identity carried by the RPC. Business code also checks the target, ownership and current connection. |
| Account or game receives a disconnect notification from gateway | `app.DisconnectRPCSession` | Accepts only an identity marked for a disconnect notification, then checks the binding carried by that notification. Gateway uses `RPCSessionClosed` during login replacement and `RPCQueuedSessionClosed` in background disconnect queues. |

Outgoing calls copy Pitaya propagation fields and rebuild `ht.business_identity` from the checked context. It carries the account, connection ID, binding generation and disconnect purpose. Receivers also read the absolute deadline from `ht.deadline`. Synchronize system clocks across hosts.

`access.RequireUser` can check that the current identity matches the target account. The project determines access to the resource. Any process that can send NATS requests as a trusted service in this environment can also construct a business identity. Protect credentials and restrict network access to NATS. Never pass a client-supplied identity directly to `access.WithRemoteIdentity`.
