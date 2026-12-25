# 旧仓库调查

调查对象：[y1514327057/MyGoIM](https://github.com/y1514327057/MyGoIM)。本次读取的提交为 `599e7e20febb22fb5d56bfefdef741211ac430bb`，提交日期为 2026-03-09，标题为“设置etcd,TODO完成grpc调用search服务”。

结论来自源码静态阅读。没有启动旧服务、连接原来的数据库或验证线上部署；下文的“已有代码”不代表已经通过功能验收。旧仓库副本位于临时目录，新项目目录只保存调查和计划。

## 1. 代码已经覆盖的范围

| 范围 | 源码中的内容 | 重写时的安排 |
| --- | --- | --- |
| 账号 | 注册、登录、JWT 中间件、个人资料、头像 | 保留注册、登录与鉴权需求 |
| 即时通信 | Gorilla WebSocket、Hub、连接注册和注销、单聊、广播、群聊 | 先实现文本单聊 |
| 消息 | MongoDB 保存、消息状态、发送 ACK、历史查询 | 用 MySQL 统一保存，并明确 ACK 与重试规则 |
| 社交 | 好友申请、好友列表、群申请、群管理、会话列表 | 会话选择保留；好友和群管理后置 |
| 外部依赖 | MySQL、MongoDB、Redis、etcd、阿里云 STS/OSS | 首版运行依赖收敛到 MySQL |
| RPC | 搜索服务的 proto 和 gRPC 客户端调用代码 | 在独立扩展阶段处理 |

路由范围见 [api/router.go](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/api/router.go)，启动依赖见 [cmd/main.go](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/cmd/main.go)。

当前提交包含 54 个 Go 源文件，未看到 `_test.go`、README、SQL 建表/迁移文件、Docker/Compose 文件或网页客户端。搜索服务存在 proto 和调用端，但未看到生成的 `.pb.go`；其 `go_package` 与主模块名也不一致。这部分尚不能记为已交付的 RPC 集成。参见 [search.proto](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/api/proto/search/search.proto) 与 [go.mod](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/go.mod)。

## 2. 当前单聊流程

```text
WebSocket 收到 JSON
  → ReadPump 解析消息并生成 MsgId
  → 投递到 Hub.PrivateMsg
  → Hub 保存消息到 MongoDB
  → 更新会话记录（期间还访问 Redis）
  → 给发送人发送 saved ACK
  → 接收人在线时投递到其 Send 队列
  → WritePump 写入 WebSocket
```

“先保存、再确认和推送”可以保留为新版本的基本顺序。发送请求 ID 与服务端消息 ID 分开的思路也可以继续使用。参见 [client.go](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/common/imhub/client.go) 和 [hub.go](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/common/imhub/hub.go)。

## 3. 与第一阶段验收直接相关的问题

### 重发还没有形成幂等处理

`ReadPump` 每次收到 chat 都生成新的 `MsgId`；`saveMessage` 直接执行 `InsertOne`。虽然消息带有 `ClientMsgId`，本次阅读未看到按该字段查询重复请求或创建唯一约束的代码。数据库是否曾人工设置索引，源码无法确认。新版本需要在数据库层保证同一发送请求只保存一条，并在重试时返回原消息的确认结果。

### 保存成功与返回 ACK 之间还夹着会话更新

单聊分支保存消息后继续执行 `updateSessionMsg`，失败就跳过后续 ACK 和推送。因此可能出现“消息已经保存，但发送人没有收到成功确认”。这正是需要使用相同请求 ID 重试的场景。新版本以消息事务提交成功作为 saved ACK 的依据，会话摘要与消息保持同一事务或由消息查询得出。

### 历史分页需要稳定的顺序

消息保存时间使用秒级时间戳；私聊分页只按 `createat` 倒序，并用 `< beforetime` 翻页。同一秒的消息超过一页时，后续页可能遗漏剩余消息。新版本为每个会话分配有序 `seq`，用它分页和补消息。参见 [private_dao.go](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/repository/private_dao.go)。

### 连接管理与业务 I/O 混在一起

Hub 的主循环同步访问 MongoDB 和 Redis，慢查询可能拖延其他消息及连接事件。`ReadPump`/`WritePump` 中也未看到心跳、读写截止时间和读包大小限制。`safeClose` 中的接收操作还可能取走队列里的一条消息，并不能可靠表达“只关闭一次”。新版本需要明确队列、连接及协程由谁关闭。

### 身份与持久化数据需要重新划清

连接建立时已经取得登录用户，但收到 chat 后，代码继续使用消息 JSON 中的 `From`，未在该路径上用连接身份覆盖。新版本发送人统一取自已鉴权连接，并校验会话成员。注册路径还直接保存了请求里的密码；新版本应使用成熟库完成带盐的密码哈希，响应模型不包含密码字段。参见 [注册保存代码](https://github.com/y1514327057/MyGoIM/blob/599e7e20febb22fb5d56bfefdef741211ac430bb/repository/login_register_dao.go) 与 [OWASP 密码存储建议](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)。

## 4. 可以带进新版本的经验

- 已经接触 Gin 路由、中间件、GORM、WebSocket 读写协程、channel 和 Hub，这些可以成为每一步重写的起点。
- 保留“请求 → 校验 → 业务 → 存储”的职责划分；按当前业务需要增加文件，避免先复制所有空层次。
- 以旧消息流程作为对照，逐步补出“保存了但 ACK 丢了”“接收人离线”“连接替换”“发送队列满”等可重复验证的场景。
- 简历只记录新版本实际实现和验证的能力；旧仓库可作为演进背景。

当前本机可用 Go 版本为 `go1.24.4 windows/amd64`。本次检查未在 PATH 中找到 Docker 或 MySQL 命令，这不等于机器上没有安装；到数据库步骤时再确定本地运行方式。
