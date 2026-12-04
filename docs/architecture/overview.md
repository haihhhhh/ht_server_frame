# 架构总览

**简体中文** · [English](overview.en.md)

框架装配 Pitaya 的连接、会话、服务发现和 RPC。游戏项目在这些入口上组织自己的处理顺序、内存状态和数据库操作。

```mermaid
flowchart LR
    Client["客户端"] --> Gateway["网关：WebSocket、Pitaya Session"]
    Gateway -->|"NATS RPC"| Account["account：认证、区服与已有角色、建角"]
    Gateway -->|"定向 NATS RPC"| Game["game：进入角色、在线玩家循环"]
    Game -->|"定向 NATS RPC"| World["world：公共 Boss"]
    Account -->|本进程的 DB 队列| DB[(MySQL)]
    Game -->|本进程的 DB 队列| DB
    World -->|本进程的 DB 队列| DB
```

图中是[游戏模板](https://github.com/haihhhhh/ht_server_game_template)的服务。每个使用数据库的进程持有自己的连接池和队列，可以连接同一个库。etcd 中的两个用途由不同代码维护：Pitaya 用服务发现列出节点；项目通过框架的 `placement` 指明一个账号、玩家或 Boss 当前由哪个实例处理。发现一个新节点不会移动已经在线的玩家。

| 读者要做什么 | 对应指南 |
| --- | --- |
| 跟着 gateway 启动看 App、Host、Entry 和 Pitaya 的关系 | [框架启动装配图](01-modules.md#apphost-和-pitaya-怎样组装) |
| 决定代码放在哪里 | [模块分工](01-modules.md)、[业务处理范围](02-execution-state.md) |
| 接入登录、重连和远端调用 | [登录与 RPC](03-session-rpc.md) |
| 增加协议，重载配置 | [协议与配置工具](04-contracts-tooling.md) |
| 理解停服、下线与故障边界 | [服务生命周期](05-lifecycle-failures.md)、[状态保存与扩容](10-state-saving.md) |
| 构建并运行服务 | [运行步骤](07-delivery-validation.md)、[观测与诊断](06-operations.md) |

## 按问题找图

上面的总览图给出了进程边界。继续读源码时，可以按手里的问题选图。左列看框架提供的机制，右列看模板中实际运行的组件。

| 问题 | 框架中的图 | 游戏模板中的图 |
| --- | --- | --- |
| 一个服务怎样组装、启动和关闭？ | [模块分工、App 与 Host 装配](01-modules.md) · [启动与停服](05-lifecycle-failures.md) | [四个服务的结构体关系](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/core-struct-assembly.md) · [新增玩法该改哪个进程](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/development.md) |
| 玩家登录、顶号和选角时发生什么？ | [登录与定向调用](03-session-rpc.md) · [首次进入与重登](10-state-saving.md) | [选角和寻找 game](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/cluster.md) · [在线账号与换绑](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/online-accounts.md) |
| 一次请求怎样回包、推送和保存？ | [有状态请求怎样路由](03-session-rpc.md) | [经验道具的请求图和定期保存图](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/business-request-flow.md) · [找到当前连接并推送](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/player-messages.md) · [公共 Boss 的调用和保存](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/public-service.md) |
| 改了一张表，什么时候对玩家生效？ | [从导表到热重载](04-contracts-tooling.md) | [项目怎样发布并读取一版配置](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/data-models.md) |
