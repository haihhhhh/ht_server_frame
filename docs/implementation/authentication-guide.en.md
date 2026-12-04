# Login and the current connection

[简体中文](authentication-guide.md) · **English**

Before starting the gateway, call `App.ConfigureAuthentication(access.Options)` to set `ScopeLocal`, the duplicate-login policy and the connection limit. Choose `RejectNew` to refuse the new login or `ReplaceOld` to replace the old connection. The game template uses `ReplaceOld`.

1. The gateway login handler checks the request fields and their lengths, then calls `App.Login(ctx, verify)`. The framework checks the current connection and calls the project's `verify(ctx)`. The template passes the already decoded `LoginReq` fields to account, including the nonzero numeric channel ID and login details. The framework does not need to know how the channel, username or platform ticket works. Once verification returns a trusted UID, the framework binds it to the current Pitaya frontend session.
2. For requests from a logged-in client, pass `app.ClientSession` to `app.HandleRequest`. An endpoint registered with an execution queue can use `RequireSession()`. Gameplay code can read the identity through `access.FromContext` or use `access.RequireUser` to check the target account.
3. Use `BeforeBind` to reserve resources for a successful login. Use `OnBound` and `OnDisconnected` to update entries or submit follow-up work. The manager may hold its lock while invoking these callbacks. Keep them to short in-memory operations or nonblocking submissions.
4. Local bindings use the connection ID and login generation to tell an old connection from its replacement. The game template coordinates replacement across gateways. Account and any associated game node each confirm the new binding before responsibility for their disconnect notification changes hands.

For an endpoint that accepts both anonymous and logged-in requests, call `access.RevalidateIdentityIfPresent(ctx)` after the queue wait. Anonymous requests pass. A local identity replaced while the request was waiting returns an error.

To see authentication and backend account checks in the [local cluster example](cluster-guide.en.md), start both gateway and backend with `-test-auth`. Run the client with `-ticket test-ticket-alice -value alice`. The ticket is hardcoded for this example only. See [identity in service-to-service calls](service-identity-guide.en.md).
