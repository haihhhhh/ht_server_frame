# Login, reconnection and service calls

[简体中文](03-session-rpc.md) · **English**

```mermaid
sequenceDiagram
    participant C as Client
    participant G as gateway
    participant A as account
    participant B as game
    C->>G: Account.Login
    G->>A: Credentials.Authenticate verifies credentials
    A-->>G: Return the verified account ID
    G->>G: BeforeBind reserves disconnect capacity, then Pitaya Bind binds the account
    G->>A: Accounts.Attach associates this connection
    opt An existing game owner at login
        G->>B: Associate the new connection with the original game
    end
    G->>A: Check the current account binding
    G-->>C: Return LoginRep after handling the old connection
    C->>G: Account.ListZones
    G->>A: Look up zones and this account's characters
    A-->>G: Zones and character summaries
    G-->>C: ListZonesRep
    opt Player explicitly creates a character
        C->>G: Roles.Create
        G->>A: Create the basic character record
        A-->>G: Return character details
        G-->>C: CreateRoleRep
    end
    C->>G: Player.Enter
    G->>A: Check eligibility and select or create a character record if needed
    G->>B: Associate the responsible game and enter the character
    B-->>G: Current character state
    G-->>C: Enter response
    C->>G: Ordinary gameplay request
    G->>B: Send RPC to the bound node
    B-->>G: Response or error for this operation
    G-->>C: Return the result
```

The diagram follows a typical path from first login to character entry. `App.Login` calls the project's verification function. In the template, the gateway uses that function to verify credentials with account before binding the current Session. The login handler obtains the current connection's identity with `App.SessionContext` and calls [`ConfirmBackendBindings` on the connection manager](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/internal/connection/login.go) so account can confirm this connection. The method belongs to `*connection.Manager`. If the player already has a game owner, that game confirms the connection too. Endpoints for logged-in clients use `app.HandleRequest` to check the current connection. Protected backend Remotes check the business identity, and the project checks the account, character and current assignment. [Service identity](../implementation/service-identity-guide.en.md)

## Reconnection and disconnects

A new connection authenticates again. During replacement, the gateway coordinates with account and any associated game. Each backend confirms the new binding before responsibility for its disconnect notification changes hands. Work already running on the old connection may have taken effect. An ordinary request checks its binding again before execution in the player queue. Late disconnect notifications also identify the binding they concern. Only a valid disconnect starts the corresponding exit task.

Entering the game returns current character state. Messages missed while offline are not replayed. For server-initiated messages, choose between [pushing to the current connection and broadcasting by account](../push-and-groups.en.md).

## When a remote call fails

`App.RPC` lets native routing select a target. When the project knows the owner, `App.RPCTo` targets only the specified node. Ordinary requests for a player already in game can use `RPCToBoundServer`. If a failed target check is marked `errorcode.ErrRPCNotSent`, the request has not been handed to native RPC. A timeout or connection loss after dispatch leaves the outcome unknown. The remote may have changed state. The framework does not reroute or replay writes automatically. [Cluster guide](../implementation/cluster-guide.en.md)

`errorcode.Public` preserves public business errors declared by the project and hides details of undeclared internal errors. When constructing a business error, choose a message and metadata that are safe to return to clients.
