# 模块分工

| 读代码时从哪里开始 | 谁负责什么 |
| --- | --- |
| [App 装配](../../app/pitaya_transport.go) | 框架创建 Pitaya 实例，配置 WebSocket、消息大小、协议收发、NATS 和 etcd。连接进入后，Pitaya 管理 Agent、Session、路由与内部 RPC。 |
| [业务入口](../../app/endpoint.go) | Pitaya 调用项目注册的 Handler 或 Remote。两者都用 `app.HandleRequest` 处理请求，由 `app.SessionPolicy` 指定所需身份。框架检查并发上限、限制处理时间，并统一返回错误。[会话规则选择](../implementation/service-identity-guide.md) |
| [执行队列](../../execution/executor.go)和[保存队列](../../persistence/queue.go) | 前者能让同一 key 的任务在一个进程内顺序执行；后者执行项目提交的写入函数并回报结果。项目决定什么数据需要一起处理。 |
| 配套游戏模板 | gateway 管连接，account 管账号与逻辑区目录，game 管角色和在线玩家，world 演示独立公共玩法。项目维护 `common` 下的协议、配置和数据库模型。 |

```mermaid
flowchart LR
    Project["项目的 Handler / Remote"] --> Framework["框架入口与队列"]
    Framework --> Pitaya["Pitaya 连接 / 会话 / RPC"]
    Project --> Common["项目 common"]
    Tool["构建期协议和表格生成"] --> Common
```

模板通过 Go module 引用框架。按配套项目的目录布局部署源码，把框架、模板、协议源和配置表源放在同一个父目录。生成步骤见模板的开发指南；框架自带的独立示例见[集群指南](../implementation/cluster-guide.md)。

## App、Host 和 Pitaya 怎样组装

以 gateway 进程为例。实线标明字段指向谁，虚线从具体类型指向它实现的接口。图里的 `host.Entry` 表示一种记录，启动清单里每个模块各有一条。

```mermaid
flowchart TB
    subgraph Frame["游戏服务端框架"]
        App["app.App"]
        Host["host.Host"]
        Entry["host.Entry<br/>Name / DependsOn / Module"]
        Module(["host.Module 接口<br/>Init(ctx) / Close()"])
        Transport["*app.pitayaTransport<br/>条目名 ht.transport"]
        App -->|lifecycleHost| Host
        App -->|modules 保存传入的条目| Entry
        Host -->|order 保存启动顺序，initialized 记录已启动条目| Entry
        Entry -->|Module 字段| Module
        Transport -.->|实现| Module
        Transport -->|application| App
    end
    Manager["模板的 *connection.Manager<br/>条目名 connections"] -.->|实现| Module
    subgraph Upstream["Pitaya"]
        Native(["pitaya.Pitaya 接口"])
        Concrete["*pitaya.App"] -.->|实现| Native
    end
    App -->|native| Native
```

1. **gateway 创建连接管理器。** 它把同一个 `connectionManager` 放进 `host.Entry{Name: "connections", Module: connectionManager}`，交给 `runtime.NewApp`。管理器提供了 `Init(context.Context) error` 和 `Close() error`，所以可以赋给 `Entry.Module`。框架保存条目时会复制这条记录，里面的指针仍指向 gateway 创建的管理器。[gateway 装配入口](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/server.go) · [Entry 和 Module 定义](../../host/host.go)
2. **App 确定启动顺序。** 构造 App 时先校验传入的条目。`App.Start` 再加入框架自己的 `ht.transport` 条目，把传入的模块名列为它的启动依赖。Host 从完整清单计算顺序，因此 `connections` 一定先于 `ht.transport` 启动。[App 的构造与启动](../../app/app.go)
3. **Host 依次调用 `entry.Module.Init(ctx)`。** 对 `connections`，这一行进入连接管理器，准备在线连接索引和四条断线队列。对 `ht.transport`，同一行进入 `pitayaTransport.Init`。每个模块成功启动后才记入 `initialized`，正常停服时按相反顺序关闭。[Host 的启停循环](../../host/host.go) · [连接管理器](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/internal/connection/connection_manager.go)
4. **传输模块装配并启动 Pitaya。** 它把 NATS RPC、etcd 服务发现、协议编解码和 WebSocket 接入交给 Pitaya 的 builder。随后用 `Build()` 得到原生实例，保存到 `App.native`，安装先前登记的 Handler 和 Remote，再启动原生实例。gateway 的服务发现完成 `AfterInit` 时发出就绪信号，传输模块的 `Init` 才返回。Host 等所有条目初始化完毕后进入 `Ready`。[传输模块](../../app/pitaya_transport.go) · [就绪信号](../../internal/discovery/ready.go)

读启动代码时，可以看调用方区分两种登记。把连接管理器放入 `host.Entry`，由 **Host** 在启动和停服时调用它。把 `handler.Account` 交给 `gatewayApp.Register`，由 **Pitaya** 在收到 `Account.Login` 请求时调用它。[组件登记](../../app/component.go) · [安装到 Pitaya](../../app/internal/registration/registry.go)
