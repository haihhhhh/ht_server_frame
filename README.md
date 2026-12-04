# ht_server_frame

**简体中文** · [English](README.en.md)

用 Go 搭建多进程游戏服务端。框架基于 Pitaya v2.11.24，客户端通过 WebSocket 连接网关，各服务通过 NATS RPC 通信，节点通过 etcd 发现彼此。游戏可以自行划分服务，例如把玩家放在 game、把多人共同攻击的 Boss 放在 world。

框架解决三个接入问题：

- **一条请求该发给谁？** 登录后将账号绑定到当前连接。需要访问在线状态时，项目可以登记负责它的节点，将后续请求发回该节点。
- **同一份数据怎样顺序修改？** 项目选择处理范围。框架提供有界的执行队列和保存队列，让不同玩家可以并行，也让同一份状态的工作按顺序执行。
- **服务怎样启动和收尾？** 服务列出所需模块及依赖，框架安排启动和关闭顺序，并为请求提供并发上限、超时、错误处理和日志。

## 从哪里开始

| 你想做什么 | 第一步 |
| --- | --- |
| 跑通一个最小集群 | 按[回环集群示例](docs/implementation/cluster-guide.md)准备 Go 1.27.2、NATS、etcd 和示例协议，启动 gateway 与 backend。客户端发送 `hello`，会收到 `backend: hello`。无需 MySQL。 |
| 新建游戏项目 | 从[游戏服务端模板](https://github.com/haihhhhh/ht_server_game_template)开始。它接好了账号登录、角色创建、进入游戏和定期保存，包含可继续开发的背包与公共 Boss 示例。 |
| 接入自己的协议和服务 | 看[协议定义与生成](examples/protocol/README.md)和[服务端身份检查](docs/implementation/service-identity-guide.md)。框架保留原生 Handler、Remote 和 Session，也可在启动后通过 `App.Native()` 使用 Pitaya 接口。 |
| 阅读框架源码 | 从[模块关系与 gateway 启动图](docs/architecture/01-modules.md)看 `App` 如何装配 `Host` 和 Pitaya，再跟着[登录、进入和普通请求](docs/architecture/03-session-rpc.md)读一条完整链路。 |

## 状态与扩容的边界

新增节点可以接收尚无归属的玩家，已在线的玩家继续由原节点处理。正常退出时，模板保存变化并释放归属。节点失联后，框架不会自动接管内存或阻止旧节点已经发给数据库的写入。跨服写调用一旦发出，超时也不能证明远端没有执行。详见[状态保存与扩容](docs/architecture/10-state-saving.md)。

[架构与指南索引](docs/architecture/overview.md) · [后续计划](TODO.md) · [MIT 许可证](LICENSE)
