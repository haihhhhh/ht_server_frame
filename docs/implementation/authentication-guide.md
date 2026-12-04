# 登录与当前连接

**简体中文** · [English](authentication-guide.en.md)

网关启动前调用 `App.ConfigureAuthentication(access.Options)` 设置 `ScopeLocal`、重复登录策略和连接容量。重复登录可选择 `RejectNew` 或 `ReplaceOld`，游戏模板使用后者。

1. 网关登录处理器检查请求字段和长度，调用 `App.Login(ctx, verify)`。框架检查当前连接后调用 `verify(ctx)`。验证函数由项目实现。模板直接使用已解码的 `LoginReq`，将非零数字渠道 ID 和登录资料发送给 account。框架无需了解渠道、用户名或平台票据。验证成功并返回可信 UID 后，框架才把该 UID 绑定到当前 Pitaya 前端 Session。
2. 网关处理已登录客户端的请求时，给 `app.HandleRequest` 传 `app.ClientSession`。通过执行队列注册的 Endpoint 可调用 `RequireSession()`。业务可通过 `access.FromContext` 获取身份，或用 `access.RequireUser` 校验目标账号。
3. `BeforeBind` 用于预留登录后的资源，`OnBound` 和 `OnDisconnected` 用于更新条目或提交后续任务。这些回调可能在管理器持锁时调用，应当只做短小的内存操作或非阻塞提交。
4. 本地绑定按连接 ID 和登录代次区分新旧连接。跨网关替换由游戏模板协调，account 与已关联的 game 分别确认新绑定，再交接下线通知。

公共入口同时接收匿名和已登录请求时，可在排队结束后用 `access.RevalidateIdentityIfPresent(ctx)` 复核已有身份。匿名请求会通过，排队期间被顶号的本地身份会返回错误。

在[回环集群示例](cluster-guide.md)中，网关和后端都添加 `-test-auth` 后，客户端可用 `-ticket test-ticket-alice -value alice` 观察认证及后端账号检查。这是该示例硬编码的演示凭据。[服务间身份传递](service-identity-guide.md)
