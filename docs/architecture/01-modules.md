# 模块分工

**简体中文** · [English](01-modules.en.md)

| 读代码时从哪里开始 | 谁负责什么 |
| --- | --- |
| [App 装配](../../app/pitaya_transport.go) | 框架创建 Pitaya 实例，配置 WebSocket、消息大小、协议收发、NATS 和 etcd。连接进入后，Pitaya 管理 Agent、Session、路由与内部 RPC。 |
| [业务入口](../../app/endpoint.go) | Pitaya 按路由调用项目登记的方法。模板在需要框架管理的入口显式调用 `app.HandleRequest`，由 `app.SessionPolicy` 指定所需身份。框架检查并发上限、设置截止时间并转换错误；正在执行的业务函数需配合取消。仅登记 Handler 或 Remote 不会自动加上这些检查。[会话规则选择](../implementation/service-identity-guide.md) |
| [执行队列](../../execution/executor.go)和[保存队列](../../persistence/queue.go) | 前者能让同一 key 的任务在一个进程内顺序执行；后者执行项目提交的写入函数并回报结果。项目决定什么数据需要一起处理。 |
| [业务时钟](../../gameclock/clock.go)与[发号器](../../idgen/generator.go) | 业务时钟可调整游戏时间。雪花 ID 使用实际时间和独占节点号，业务拨钟不会改变发号顺序。 |
| [协议](../../protocol/catalog.go)与[配置表](../../tables/tables.go) | 客户端和服务端按同一份协议目录收发数字消息。服务加载并校验整套配置表，业务在一次请求内使用同一版。 |
| 配套游戏模板 | gateway 管连接，account 校验身份、列出区服和已有角色、创建角色基础档案。game 负责进入角色、初始化玩法数据和运行玩家循环。world 持有公共 Boss。项目维护自己的协议、表格和数据库模型。 |

```mermaid
flowchart LR
    Input["客户端消息或服务间 RPC"] --> Pitaya["Pitaya 按路由找到组件"]
    Pitaya --> Handler["项目注册的 Handler 或 Remote"]
    Handler -->|模板受框架管理的入口| Guard["app.HandleRequest 按策略检查"]
    Guard --> Business["项目业务方法"]
    Handler -->|直接使用原生组件| Business
    Business -->|按需要| Queue["本进程的执行或保存队列"]
```

模板通过 Go module 引用框架。按配套项目的目录布局部署源码，把框架、模板、协议源和配置表源放在同一个父目录。生成步骤见[模板开发指南](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/development.md)；框架自带的独立示例见[集群指南](../implementation/cluster-guide.md)。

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
2. **App 确定启动顺序。** `newApp` 用 `host.ValidateModules` 校验项目条目。调用 `App.Start` 时，`prepareHostForStart` 将 `ht.transport` 和执行组加入清单，再调用 `host.Create` 创建唯一的宿主，返回给 `App.Start` 执行 `Host.Start(ctx)`。`ht.transport` 依赖全部项目模块，所以 `connections` 先启动。[App 的构造与启动](../../app/app.go)
3. **Host 依次调用 `entry.Module.Init(ctx)`。** 对 `connections`，这一行进入连接管理器，准备在线连接索引和四条断线队列。对 `ht.transport`，同一行进入 `pitayaTransport.Init`。每个模块成功启动后才记入 `initialized`，正常停服时按相反顺序关闭。[Host 的启停循环](../../host/host.go) · [连接管理器](https://github.com/haihhhhh/ht_server_game_template/blob/master/servers/gateway/internal/connection/connection_manager.go)
4. **传输模块装配并启动 Pitaya。** 它把 NATS RPC、etcd 服务发现、协议编解码和 WebSocket 接入交给 Pitaya 的 builder。随后用 `Build()` 得到原生实例，保存到 `App.native`。`application.registry.Install` 将 `App.Register` 收到的组件交给 Pitaya 的 `Register`，将 `App.RegisterRemote` 收到的组件交给 Pitaya 的 `RegisterRemote`。安装完成后才调用原生 `Start()`。gateway 的服务发现完成 `AfterInit` 时发出就绪信号，传输模块的 `Init` 才返回。Host 等所有条目初始化完毕后进入 `Ready`。[传输模块](../../app/pitaya_transport.go) · [就绪信号](../../internal/discovery/ready.go)

例如，`host.Entry` 里的连接管理器由 Host 调用 `Init` 和 `Close`。`gatewayApp.Register` 登记的 `handler.Account` 接收客户端的 `Account.Login`；`gatewayApp.RegisterRemote` 登记的 `connection.ConnectionRPC` 接收其他服务的 `Connections.Push` 等 RPC。这些请求到达时均由 Pitaya 找到对应的方法。[组件登记](../../app/component.go) · [安装到 Pitaya](../../app/internal/registration/registry.go)
