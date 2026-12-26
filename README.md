# GolangIMV2

使用 Go 从小版本重新实现的即时通信服务端。当前已经完成账号与鉴权基础，后续逐步增加 WebSocket 单聊、消息持久化、发送确认与断线补消息。

项目采用 **分层单体、显式依赖注入、按业务模块注册路由**。Go 模块名为 `golangim`。

## 当前进度

| 状态 | 内容 |
| --- | --- |
| 已实现 | 健康检查、MySQL 连接池、用户表 SQL、注册、Argon2id 密码哈希与校验 |
| 已实现 | 登录、JWT 签发与校验、HttpOnly Cookie、当前用户查询、写请求 Origin 校验 |
| 已接入 | GitHub Actions 静态检查、测试、Linux amd64 构建及产物上传 |
| 已有自动测试 | JWT 正常凭证、缺少过期时间、凭证已过期三个场景 |
| 后续开发 | WebSocket、单聊、消息保存、分页、发送 ACK、重复请求去重、重连补消息 |
| 后续扩展 | 房间、C++ 服务集成、RTC 双人语音、小游戏客户端 |

“已实现”表示仓库中已有对应代码。HTTP 接口、数据库和容器部署仍需要按本文执行集成验收；目前自动化测试集中在 JWT 包。

第一阶段最终验收目标：**两个账号聊天，一人断线期间另一人继续发送，重连后补齐消息，重发不会重复保存。** 目前尚未完成这一阶段的消息功能。

## 技术选型

| 组件 | 选型 | 用途 |
| --- | --- | --- |
| 语言 | Go，版本见 [go.mod](go.mod) | 服务端开发 |
| HTTP | Gin | 路由、请求处理和中间件 |
| 数据访问 | GORM + MySQL Driver | 用户查询、保存和错误转换 |
| 数据库 | MySQL 8.4 | 保存用户；后续保存会话和消息 |
| 密码处理 | Argon2id / alexedwards/argon2id | 生成带随机盐的密码哈希、校验密码 |
| 登录凭证 | golang-jwt/jwt/v5 | HS256 JWT 签发和校验 |
| 日志 | Gin 日志、标准库 log / slog | 请求记录、启动信息及业务错误 |
| 交付 | GitHub Actions、Docker Compose | 自动构建与当前的手工容器部署 |

## 目录与模块职责

```text
.
├── cmd/server/
│   ├── main.go                      # 启动顺序、配置、资源生命周期
│   ├── wiring.go                    # 汇总业务 Handler 和中间件
│   └── wiring_user.go               # 用户 Repository → Service → Handler 的装配
├── internal/
│   ├── config/config.go             # 从环境变量读取并检查配置
│   ├── database/mysql.go            # 初始化连接池、设置参数、启动时 Ping
│   ├── model/user.go                # 用户结构与共享的账号重复错误
│   ├── password/password.go         # Argon2id 哈希与密码校验
│   ├── token/
│   │   ├── jwt.go                   # JWT 签发与校验
│   │   └── jwt_test.go              # JWT 边界测试
│   ├── repository/mysql/
│   │   └── user_repository.go       # 用户创建、按账号/ID 查询
│   ├── service/
│   │   ├── user_service.go          # Repository 接口、注册业务
│   │   └── user_auth.go             # 密码登录、当前用户查询
│   └── httpapi/
│       ├── router.go                # Gin 初始化、全局路由入口
│       ├── user_routes.go           # /api/users 路由与鉴权分组
│       ├── handler/
│       │   ├── health.go            # 健康检查响应
│       │   ├── user.go              # 注册请求、UserHandler 定义
│       │   └── user_auth.go         # 登录、Cookie、当前用户和错误响应
│       └── middleware/auth.go       # Origin 检查、Cookie 鉴权、可信用户 ID
├── migrations/001_create_users.sql  # 用户表结构，需手动执行
├── .github/workflows/ci.yml         # CI 检查、构建和产物保存
├── docs/                            # 旧仓库调查与初始规划
├── go.mod
└── go.sum
```

`web/` 留作后续网页客户端目录，目前没有前端实现。

| 层/模块 | 输入与输出 | 职责边界 |
| --- | --- | --- |
| `cmd/server` | 配置、数据库实例 → 运行中的服务 | 创建依赖并串联各层，启动时失败则返回错误 |
| `config` | 环境变量 → `Config` 或错误 | 校验必填项与布尔配置；不会自动加载 `.env` |
| `database` | DSN、启动上下文 → `*gorm.DB` | 管理连接初始化；业务 SQL 放在 Repository |
| `model` | 各层共享的数据结构 | 表达用户数据，密码哈希字段禁止默认 JSON 输出 |
| `password` | 密码/已存哈希 → 哈希或匹配结果 | 随机盐、编码和比较交给 Argon2id 库 |
| `token` | 用户 ID → JWT；JWT → 用户 ID | 校验签名、算法、签发者、受众、有效期和用户 ID |
| `repository/mysql` | 上下文、用户或查询条件 → 数据/错误 | 执行 GORM 操作，转换重复账号和查无记录的结果 |
| `service` | 普通业务参数、`context.Context` → 用户/业务错误 | 规范账号、校验输入、组织注册和登录；通过接口访问 Repository |
| `httpapi/handler` | HTTP 请求 → HTTP 响应 | 解析 JSON、设置 Cookie、选择状态码和公开响应字段 |
| `httpapi/middleware` | HTTP 请求 → 放行或拒绝 | 检查 Origin，验证 Cookie，设置可信用户 ID |
| `httpapi` 路由 | Handler 和中间件 → Gin Engine | 绑定路径、组织公开与需要登录的接口 |
| `migrations` | SQL 文件 → 数据库表结构 | 保存数据库结构变更；当前还未接自动迁移 |

Service 依赖的是自己定义的 `UserRepository` 接口，MySQL 包提供实现；具体实现由 `wiring_user.go` 注入。`gin.Context` 留在 HTTP 层。

## 模块调用关系

下图箭头表示运行时的调用关系。Repository 的调用经过 Service 定义的接口。

```mermaid
flowchart LR
    Client["Apifox / 后续网页客户端"] --> Router["httpapi：路由分组"]
    Router --> MW["middleware：按路由检查 Origin / Cookie"]
    MW --> Handler["handler：请求与响应"]
    Handler --> Service["service：业务规则"]
    Service -->|"UserRepository 接口"| Repository["repository/mysql：持久化"]
    Repository --> MySQL[(MySQL)]
    Service --> Password["password：哈希 / 密码比较"]
    Handler -->|"签发 JWT"| Token["token：JWT Manager"]
    MW -->|"校验 JWT"| Token
```

## 启动流程

```mermaid
flowchart TD
    Start["main 调用 run"] --> Config["config.Load：读取环境变量"]
    Config --> Token["token.NewManager：解析密钥，设置两小时有效期"]
    Token --> DB["database.OpenMySQL：创建连接池并 Ping"]
    DB --> Users["wiring_user：Repository → Service → Handler"]
    Users --> Routes["wiring：装配路由和中间件"]
    Routes --> Listen["监听 0.0.0.0:8080"]
    Config -.-> Error["初始化失败：返回错误并退出"]
    Token -.-> Error
    DB -.-> Error
```

启动 Ping 使用五秒超时。`run()` 返回时通过 `defer` 关闭连接池；进程信号处理和优雅退出尚未实现。`/healthz` 目前只表示 HTTP 服务存活，不会逐次检查数据库。

## 注册流程

```mermaid
flowchart TD
    Request["POST /api/users/register"] --> Origin{"Origin 与 APP_ORIGIN 一致？"}
    Origin -- "否" --> Forbidden["403"]
    Origin -- "是" --> Handler["Handler：读取 JSON"]
    Handler --> Validate["Service：规范账号、检查字段"]
    Validate -- "不合法" --> BadRequest["400"]
    Validate -- "合法" --> Hash["password.Hash：Argon2id + 随机盐"]
    Hash --> Save["Repository.Create：写入 users"]
    Save -- "账号唯一约束冲突" --> Conflict["409"]
    Save -- "成功" --> Created["201：用户 ID、账号、昵称"]
    Save -- "其他数据库错误" --> ServerError["500：记录内部日志"]
```

- 账号去除首尾空白、统一为小写，只接受 3～32 位字母、数字和下划线。
- 密码长度为 15～128 个字符；保留用户输入的密码内容。
- 昵称去除首尾空白，长度为 1～64 个字符。
- 哈希参数为 19 MiB、2 轮、1 路并行，盐长 16 字节，输出密钥长 32 字节。
- 数据库保存 `password_hash`；成功响应只选择公开字段。
- 账号唯一性由 `uk_users_account` 保证；Repository 将 MySQL 重复键错误转换为 `model.ErrAccountExists`。

## 登录与当前用户流程

```mermaid
sequenceDiagram
    participant C as 客户端
    participant M as Origin / 鉴权中间件
    participant H as UserHandler
    participant S as UserService
    participant R as UserRepository / MySQL
    participant P as password
    participant T as JWT Manager

    C->>M: POST /api/users/login + Origin + JSON
    M->>H: 来源匹配，放行
    H->>S: Login(account, password)
    S->>R: FindByAccount
    R-->>S: 用户记录
    S->>P: Verify(输入密码, password_hash)
    P-->>S: 匹配结果
    alt 账号不存在或密码错误
        S-->>H: ErrInvalidCredentials
        H-->>C: 401，统一错误提示
    else 密码正确
        S-->>H: 用户
        H->>T: Issue(user.ID)
        T-->>H: JWT 与过期时间
        H-->>C: 200 + Set-Cookie: im_session
    end

    C->>M: GET /api/users/me + Cookie
    M->>T: Parse(Cookie 中的 JWT)
    T-->>M: 可信用户 ID 或错误
    alt 凭证有效
        M->>H: 将用户 ID 放入 Gin 上下文
        H->>S: CurrentUser(id)
        S->>R: FindByID
        R-->>S: 当前用户记录
        S-->>H: 用户或登录失效错误
        H-->>C: 200 公开资料，或用户不存在时 401
    else 凭证缺失、无效或过期
        M-->>C: 401
    end
```

JWT 使用 HS256 签名，包含 `sub`（用户 ID）、`iss`、`aud`、`iat` 和 `exp`。默认有效期为两小时，解析时要求有效期存在，并校验签名及预期声明。

登录凭证通过名为 `im_session` 的 Cookie 传递，属性为 `HttpOnly`、`SameSite=Strict`、`Path=/api`，`Secure` 由配置决定。当前鉴权读取 Cookie，不读取 `Authorization: Bearer`。

JWT 有效也仍需查询用户表，因此 `/me` 返回的是当前数据库资料。当前尚未提供刷新凭证、退出接口和即时吊销功能。

## HTTP 接口

| 方法 | 路径 | 要求 | 成功结果 |
| --- | --- | --- | --- |
| GET | `/healthz` | 无登录要求 | 200，`{"status":"ok"}` |
| POST | `/api/users/register` | 匹配的 Origin、注册 JSON | 201，用户公开字段 |
| POST | `/api/users/login` | 匹配的 Origin、账号和密码 JSON | 200，用户、过期时间及 Set-Cookie |
| GET | `/api/users/me` | 有效的 `im_session` Cookie | 200，当前用户公开字段 |

错误约定：非法请求为 400，未登录/无效凭证/错误密码为 401，Origin 不匹配为 403，重复账号为 409，处理超时为 504，其他内部错误为 500。用户 ID 在 HTTP 响应中使用字符串。

写请求的 Origin 必须与 `APP_ORIGIN` 完全一致，缺失也会被拒绝。GET、HEAD、OPTIONS 跳过该项检查。Origin 校验与 CORS 是不同的配置；当前未实现跨域 CORS 响应和专门的 OPTIONS 预检路由。

## 本地启动

### 1. 准备数据库

准备 MySQL 8.4 及可访问开发库的账号，执行 [migrations/001_create_users.sql](migrations/001_create_users.sql)。该文件会选择 `golangim` 库并创建 `users` 表；数据库本身需预先存在。

程序启动只检查连接，不会自动执行 SQL 文件。若注册日志提示 `Table 'golangim.users' doesn't exist`，先检查表结构。

### 2. 配置环境变量

| 变量 | 含义 | 要求 |
| --- | --- | --- |
| `MYSQL_DSN` | MySQL 连接字符串 | 必填，使用实际可达地址和开发账号 |
| `JWT_SECRET` | JWT 签名密钥 | 必填，64 位十六进制，解码后为 32 字节 |
| `APP_ORIGIN` | 允许写请求的来源 | 必填，例如 `http://127.0.0.1:8080`，末尾不加 `/` |
| `COOKIE_SECURE` | 是否只经 HTTPS 发送 Cookie | 默认 `false`；HTTPS 部署设置为 `true` |

Windows PowerShell 示例。下面的账号密码为待替换的开发配置；示例假设数据库在本机，虚拟机部署时替换为其可达 IP：

```powershell
$env:MYSQL_DSN = 'golangim:YOUR_DB_PASSWORD@tcp(127.0.0.1:3306)/golangim?charset=utf8mb4&parseTime=true&loc=UTC&timeout=5s&readTimeout=5s&writeTimeout=5s'
$env:APP_ORIGIN = 'http://127.0.0.1:8080'
$env:COOKIE_SECURE = 'false'

# 本地调试时生成随机签名密钥；重新生成会使旧凭证失效。
$jwtSecretBytes = New-Object byte[] 32
$jwtRandom = [System.Security.Cryptography.RandomNumberGenerator]::Create()
try {
    $jwtRandom.GetBytes($jwtSecretBytes)
}
finally {
    $jwtRandom.Dispose()
}
$env:JWT_SECRET = ([BitConverter]::ToString($jwtSecretBytes)).Replace('-', '').ToLowerInvariant()

go run ./cmd/server
```

环境变量在当前终端会话中生效。代码通过 `os.Getenv` 读取，不会自动加载 `.env`。固定部署时在部署环境保存密钥，以免每次启动都改变密钥。

Linux 可用 `openssl rand -hex 32` 生成密钥。真实密码、密钥和 `.env` 不提交到仓库。

### 3. 使用 Apifox 验收

假设本地前置地址是 `http://127.0.0.1:8080`：

1. GET `/healthz`，应返回 200。
2. POST `/api/users/register`，请求头添加 `Origin: http://127.0.0.1:8080` 和 `Content-Type: application/json`。
3. POST `/api/users/login`，使用同样的 Origin，确认响应头设置 `im_session`。
4. GET `/api/users/me`，携带保存的 Cookie，应返回用户；清空 Cookie 后应返回 401。

注册 JSON 示例，重复发送同一账号应返回 409：

```json
{
  "account": "demo_user",
  "password": "DevelopmentOnly_2026!",
  "nickname": "演示用户"
}
```

登录 JSON：

```json
{
  "account": "demo_user",
  "password": "DevelopmentOnly_2026!"
}
```

如果客户端未自动携带 Cookie，可手动设置 `Cookie: im_session=<登录响应中的JWT值>`。响应中不会返回密码或密码哈希。

## CI 与当前部署方式

[Go CI 工作流](.github/workflows/ci.yml) 在推送 main、向 main 提交 PR 或手动触发时运行：

```mermaid
flowchart LR
    Push["推送代码 / PR"] --> Checks["GitHub Actions：vet + test"]
    Checks --> Build["构建 Linux amd64 程序"]
    Build --> Artifact["上传 golangim-linux-amd64，保留7天"]
    Artifact --> Download["手动下载、解压、SCP上传"]
    Download --> Image["Ubuntu：Docker构建 api 镜像"]
    Image --> Compose["Compose更新 api 容器"]
    Compose --> Verify["健康检查和接口验收"]
```

CI 采用 `go.mod` 中的 Go 版本，执行 `go vet ./...`、`go test ./...`，并通过 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` 编译。构建不会启动服务，也不需要真实数据库密码或 JWT 密钥。

当前是 **自动检查/构建 + 手工部署**，尚未实现自动 CD。仓库目前没有 Dockerfile 和 Compose 实体文件；它们在 Ubuntu 部署目录中维护。

当前部署目录示例：

```text
~/golangim-deploy/mysql/
├── .env                  # 部署参数，保留在 Ubuntu
├── compose.yaml          # mysql、api 服务与数据卷配置
└── api/
    ├── Dockerfile
    └── golangim          # 解压后的 CI 产物
```

API 运行镜像的 Dockerfile：

```dockerfile
FROM debian:bookworm-slim
WORKDIR /app
COPY --chmod=755 golangim /app/golangim
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/golangim"]
```

Compose 的 `api` 服务需要注入前述四个配置变量。在同一 Compose 网络中连接数据库使用 `mysql:3306`；Windows 直接连接虚拟机数据库时使用虚拟机的 IP。

部署示例中 `.env` 需保存 `JWT_SECRET`、`APP_ORIGIN`、`COOKIE_SECURE` 和数据库配置。若外部访问地址为 `http://<VM_IP>:8080`，`APP_ORIGIN` 和 Apifox 的 Origin 都使用该值。

上传新产物后，在 Ubuntu 的 Compose 目录执行：

```bash
sudo docker compose config --quiet
sudo docker compose up -d --build api
sudo docker compose ps
sudo docker compose logs --tail=50 api
```

看到 `MySQL connected` 后，再从客户端访问 `/healthz` 和业务接口。数据库表结构仍需单独执行迁移文件；镜像更新不会自动建表。

## 验证与当前限制

本地和 CI 的基本检查：

```bash
go vet ./...
go test ./...
go build ./...
```

当前自动化测试覆盖 `internal/token` 中的有效凭证、缺少 exp 和 exp 已过期的场景。注册、登录、Origin 中间件与真实数据库操作尚未建立完整自动化集成测试；构建通过不代表这些接口均已运行验收。

当前还未实现消息通信、登录限流、凭证刷新/即时吊销、优雅退出和完整可观测性。请求日志与业务错误已经存在，生产使用前还需完善 HTTPS 配置和敏感 SQL 日志处理。当前原型不作高可用或性能容量承诺。

## 后续计划

1. 补齐账号接口与数据库集成测试，完善自动发布和版本回退流程。
2. 实现最小网页和 WebSocket 连接生命周期。
3. 实现单聊、MySQL 消息保存、历史分页。
4. 实现发送确认、唯一请求去重、断线增量同步与异常网络验收。
5. IM 稳定后再接房间服务、C++ 项目、双人 RTC 语音及简单多人游戏。

相关记录：[旧仓库调查](docs/legacy-review.md)、[初始重写计划](docs/rewrite-plan.md)、[旧项目 MyGoIM](https://github.com/y1514327057/MyGoIM)。
