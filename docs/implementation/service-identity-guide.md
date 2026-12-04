# NATS 服务认证与业务身份

**简体中文** · [English](service-identity-guide.en.md)

在 NATS 上为每个环境配置独立的 account，为各服务配置专用凭据。同一环境中的服务互相信任。框架回环示例允许匿名 NATS；运行配套游戏模板时，按模板的 `docs/nats.md` 设置各服务凭据。

Handler 和 Remote 在各自的处理方法里调用 `app.HandleRequest(ctx, application, route, policy, req, handler)`。第四个参数使用 `app.SessionPolicy`，按这个入口需要的身份选择。

| 接收场景 | 第四个参数 | 接收方如何使用身份 |
| --- | --- | --- |
| gateway 收到登录请求，或 account 收到验证凭据的 RPC | `app.NoSessionRequired` | 允许请求在登录前进入。account 验证凭据，gateway 取得可信 UID 后由 `App.Login` 绑定连接。 |
| gateway 收到客户端查询区服的请求 | `app.ClientSession` | 从当前客户端连接取已绑定的身份。后续通过 `App.RPC` 或 `RPCTo` 调其他服务时，框架会传递身份和调用期限。 |
| account 收到 gateway 的账号关联请求 | `app.OnlineRPCSession` | 读取 RPC 携带的在线身份。业务还要核对请求目标、归属与当前连接。 |
| account 或 game 收到 gateway 的下线通知 | `app.DisconnectRPCSession` | 只接受标记为下线通知的身份，再核对通知中的绑定。网关在登录换绑时用 `RPCSessionClosed`，在后台断线队列用 `RPCQueuedSessionClosed`。 |

出站代码复制 Pitaya 传播字段，从经过检查的上下文重建 `ht.business_identity`，携带账号、连接 ID、绑定代次和断线用途。接收方还会读取 `ht.deadline` 表示的绝对截止时间，跨机器部署要保持系统时钟同步。

`access.RequireUser` 可以核对当前身份是否对应目标账号；资源访问权限由项目判定。能够以本环境受信服务身份发送 NATS 请求的进程也能构造业务身份，因此要保护服务凭据，并限制 NATS 网络访问。不要将客户端提供的身份直接交给 `access.WithRemoteIdentity`。
