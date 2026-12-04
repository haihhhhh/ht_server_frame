# Push messages to clients

[简体中文](push-and-groups.md) · **English**

Configure the App's protocol catalog before use. It must contain the concrete type of every push message. Choose the method according to the intended recipient and timing.

| Target | Method | How it finds the connection |
| --- | --- | --- |
| Connection handling the current frontend request | `App.PushMessage(ctx, msg)` | Uses the Pitaya Session in the context and derives the message number from its type. |
| Message to send after a successful reply to the current request | `App.PostPush(ctx, pushes)` | Gateway attaches encoded messages to the current request. It submits the response, then submits each push to the same connection in order, checking the binding before each one. |
| One specific logged-in connection | `App.PushToConnection(ctx, identity, msg)` | Runs only on the target gateway. Checks the local connection ID, account, login generation and native Session. Returns an error for a stale connection. |
| A set of accounts | `App.PushToUsers(ctx, frontendType, users, msg)` | Submits the accounts to Pitaya for delivery. Each batch contains 1 to 128 distinct, nonempty account strings. |

When a template player uses an experience item, inventory consumes the item and profile adds experience. A level-up attaches a `LevelUpNotice` through the component's `PostPush`. Game returns the response and attached messages together to gateway. The same connection receives the item-use response before the level-up notification, if both are delivered. A disconnect in between can leave the client with the response alone. The flow does not wait for client acknowledgment or guarantee delivery of all messages as a unit. [Level-up logic](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/game/internal/player/modules/profile/experience.go) · [Gateway response handling](../protocol/pitayawire/post_push.go)

Use an ordinary push for a notification independent of the current request. The template's `Player.Push` reads the existing binding in the player loop, sends a targeted RPC to the designated gateway and lets that gateway call `PushToConnection`. If the original connection becomes invalid during replacement or disconnect, the push is not rerouted. The current request response is processed separately.

Trusted business code selects the recipients of `PushToUsers`. It submits accounts one by one to native delivery and returns a list of failures. If the context is canceled partway through, the list also includes accounts not yet submitted. Success means the messages were submitted for sending. It does not confirm client receipt. Use a targeted push for gameplay notifications that must follow one specific connection.

## Use Pitaya groups

After startup, call the native group API through `App.Native()`. In this example, `uid` is an account string already verified by the server.

```go
native := server.Native()
if native == nil {
    return host.ErrNotReady
}
if err := native.GroupCreate(ctx, "announcement"); err != nil {
    return err
}
if err := native.GroupAddMember(ctx, "announcement", uid); err != nil {
    return err
}
```

For a broadcast, obtain the list with `GroupMembers`, pass it to `PushToUsers` in batches and handle failures. Pitaya's default builder uses a process-local group service. Local groups on different gateways do not share a membership list. The project controls membership permissions, group size limits and removal rules.
