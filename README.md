# go-ws-chat

一个用 Go 写的 WebSocket 聊天室服务端，四层分层结构（handler / service / repository / model）。

**这是从零手写、用来练 Go 并发 + WebSocket + 分层设计的项目**，不是抄的教程代码。

---

## 30 秒跑起来

```bash
# 1. 起服务端（默认监听 127.0.0.1:19300）
JWT_SECRET=dev-secret go run .

# 2. 注册两个号，各拿一个 token
curl -X POST http://127.0.0.1:19300/register -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"pass123456"}'

TOKEN=$(curl -s -X POST http://127.0.0.1:19300/login -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"pass123456"}' | sed 's/.*"token":"\([^"]*\)".*/\1/')

# 3. 开两个终端，各跑一个客户端
go run ./cmd/testclient "$TOKEN" alice
go run ./cmd/testclient "$TOKEN" bob
```

预期输出：

```
[u1] 已连接
[u1] 收到: 【系统】alice 上线了（当前 1 人）
[u1] 收到: 【系统】alice 上线了（当前 2 人）
[u1] 发送: alice 来了
[u2] 收到: alice: alice 来了
[u1] 收到: 【系统】alice 下线了
```

---

## 目录结构

```
go-ws-chat/
├── main.go                 # 只负责组装：建对象 → 挂路由 → 起服务
├── handler/
│   ├── handler.go          # HTTP/WS 收与回：Accept、Read 循环、广播
│   ├── auth.go             # /register /login + AuthMiddleware
│   └── context.go          # 把用户身份塞进 ctx
├── service/
│   ├── service.go          # 广播规则：广播给谁、不广播给谁
│   └── auth.go             # 注册校验 / bcrypt / JWT 签发与校验
├── repository/
│   ├── repository.go       # 连接表增删查 + 并发保护
│   ├── store.go            # 用户存储（双索引 + RWMutex）
│   └── stats.go            # 在线人数 / 峰值（atomic）
├── model/
│   └── model.go            # User / Message 数据结构
└── cmd/
    └── testclient/         # 验收客户端：模拟多人连接
        └── main.go
```

**每层的职责一句话**：

| 层 | 一句话 | 不该做什么 |
|---|---|---|
| `main` | 把零件拼起来 | 不写业务逻辑 |
| `handler` | 把网络数据变成函数调用 | 不做业务判断 |
| `service` | 决定「该发给谁」 | 不碰 `http.ResponseWriter` |
| `repository` | 存和取，加锁 | 不决定业务规则 |

---

## 四个核心机制

| 机制 | 怎么做的 | 为什么 |
|---|---|---|
| **连接管理** | `map[*websocket.Conn]bool` + `sync.RWMutex` | map 并发写会 `fatal error: concurrent map writes`，必须加锁 |
| **广播不卡住** | 加锁 → **拷贝快照** → 解锁 → 再发送 | `conn.Write` 可能要几秒（网络慢），拿着锁发会把整个聊天室卡死 |
| **心跳保活** | 每次 Read 前设 15 秒 deadline | 拔网线后 TCP 不会主动通知，只能靠超时发现假死 |
| **优雅退出** | 四个 `defer` 按 `stats.Dec` → `表.Remove` → `c.Close` → 广播下线 的顺序**注册** | defer 后进先出，所以**实际执行顺序是反的**：先广播下线 → 关连接 → 摘表 → 最后减人数 |

---

## 面试会被问到的四个设计决策

### 1. 为什么连接表用 `map` 而不是切片？

删除是 O(1)（切片要遍历找下标 + 搬元素）。聊天室里连接频繁加入和离开。

### 2. 为什么广播前要「拷贝一份快照」？

**不能拿着锁做慢操作。** `conn.Write` 实际是网络 IO，可能阻塞几秒；如果这期间还持有写锁，任何要加人/减人的操作都会被卡住 —— 整个聊天室停摆。

拷贝一个 map 是微秒级，`conn.Write` 是毫秒到秒级，差 1000 倍以上。

### 3. 为什么心跳超时设 15 秒，而不是等于心跳间隔 5 秒？

超时时间必须留出「丢包余量」。如果客户端每 5 秒发一次心跳，网络抖动丢一两包是常事；超时设 5 秒会导致正常的网络抖动就被误判成掉线。

**规则：超时 ≥ 间隔 × 3**（允许连丢 2 次）。

### 4. 为什么不用 TCP 自带的 KeepAlive？

- 默认 2 小时才探测，太慢
- 只能在 TCP 层做，塞不进业务数据
- 中间的 NAT / 代理可能不响应 TCP 保活包
- 改内核参数要管理员权限，且不跨平台

**游戏服务器 / IM 都自己做应用层心跳。**

---

## 实测结果

环境：Windows 11 / go 1.26.0 / `github.com/coder/websocket v1.8.15` / `golang-jwt/jwt/v5 v5.4.0`

### HTTP 接口

```
$ curl -X POST /register -d '{"username":"alice","password":"pass123456"}'
{"id":1,"username":"alice"}                      # 201 Created

$ curl -X POST /register -d '{"username":"alice",...}'   # 同名再注册
HTTP/1.1 409 Conflict

$ curl -X POST /login -d '{"username":"alice","password":"pass123456"}'
{"token":"eyJhbGciOiJIUzI1NiIs..."}              # 200，长度 159

$ curl -X POST /login -d '{"username":"alice","password":"wrong"}'
HTTP/1.1 401 Unauthorized

$ curl /ws          （无 token）
HTTP/1.1 401 Unauthorized
```

### 双客户端对话

```
[bob]   已连接
[bob]   收到: 【系统】bob 上线了（当前 1 人）
[bob]   收到: 【系统】alice 上线了（当前 2 人）
[alice] 收到: 【系统】alice 上线了（当前 2 人）
[alice] 收到: bob: bob 来了
[bob]   收到: alice: alice 来了
[alice] 收到: 【系统】bob 下线了
```

上线广播、消息转发、下线广播全部正确；自己发的消息不会回给自己。

### 并发（`-race` 版本）

8 个客户端同时连接 + 发消息：

```
✅ 无数据竞争            # 服务日志无 DATA RACE
$ curl /online
{"online":0,"peak":8}   # 峰值 8 人，全部正常断开后归零
```

`go build ./...` 通过，`go vet ./...` 无输出。

---

## 已知限制（及后续计划）

| 限制 | 现在 | 以后 |
|---|---|---|
| 消息是纯文本 | `[]byte` 直接广播 | 换 Protobuf + 信封（`Type` + `Payload`） |
| 用户存在内存里 | 重启即清空 | 接 MySQL / SQLite |
| 没有房间 | 全体广播 | 加房间表 + 按房间广播 |
| 没有消息持久化 | 全在内存 | 存 Redis / MySQL，拉历史消息 |
| 没有限流 | 谁都能连 | 连接数上限 + 每连接发送速率限制 |
| 没有心跳 | 断开靠 TCP 感知 | 加 ping/pong + 读超时 |
| 只能本机连 | 监听 `127.0.0.1:19300` | 改 `:19300` + 防火墙放行 + 部署 |

**v1（已完成）**：昵称 + 上下线系统消息 + 在线人数。
**v1.5（已完成）**：四层分层 + bcrypt 密码 + JWT 鉴权 + 中间件 + atomic 在线统计。
**v2（下一步）**：Protobuf 信封 + 房间 + 消息持久化。
**v3（再下一步）**：Docker + 公网部署 + 压测报告。

---

## 跨机器连（局域网）

1. 服务端 `main.go` 里 `net.Listen("tcp", "127.0.0.1:19300")` → `http.ListenAndServe(":19300", nil)`（监听所有网卡）
2. 查本机 IP：`ipconfig`，找 IPv4 地址
3. 另一台电脑把测试客户端里的 `ws://127.0.0.1:19300/ws` 改成 `ws://<你的IP>:19300/ws`
4. 防火墙放行：
   ```
   netsh advfirewall firewall add rule name="GoChat19300" dir=in action=allow protocol=TCP localport=19300
   ```

---

## 技术栈

- Go 1.26.0
- [`github.com/coder/websocket`](https://github.com/coder/websocket) v1.8.15（**注意：不是已归档的 `gorilla/websocket`**）
- [`github.com/golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt) v5.4.0（HS256 签发与校验）
- [`golang.org/x/crypto`](https://pkg.go.dev/golang.org/x/crypto) v0.61.0（`bcrypt` 存密码）
- 标准库 `net/http` / `sync` / `sync/atomic` / `context` / `errors`

---

## 架构（v1.5 四层 + 中间件）

### 依赖方向（单向，不许回指）

```
main → handler → service → repository → model
```

- `model` 谁都能 import，它不 import 任何人
- `repository` 只 import `model`
- `service` import `repository` 和 `model`
- `handler` import `service`（**不直接碰 repository**）
- 上下层之间靠**接口 + 错误变量**解耦，不靠具体类型

### 一次请求的完整链路

```
POST /login {"username":"alice","password":"pass123456"}
  ↓ http.ServeMux 匹配 "/login"
handler.AuthHandler.Login
  ↓ 解 JSON
service.AuthService.Login(username, password)
  ↓ users.FindByName(username)
repository.UserStore.FindByName
  ↓ RLock + 读 byName map
  返回 *model.User
  ↓ bcrypt.CompareHashAndPassword
  ↓ 签 JWT（HS256，24h）
  返回 token 字符串
  ↓ writeJSON(200, {"token": "..."})
```

### WebSocket 连接的生命周期

```
GET /ws?token=<jwt>
  ↓ AuthMiddleware 解析 token，把 userInfo 塞进 ctx
handler.HandleConn
  ↓ CurrentUser(ctx) 取出身份（取不到就 401）
  ↓ websocket.Accept（HTTP → WS 协议升级）
  ↓ 注册进 ConnTable（RWMutex 保护）
  ↓ BroadcastAll("【系统】xxx 上线了（当前 N 人）")
  ↓ stats.Inc()（atomic CAS 更新峰值）
HandleClient（每连接一个 goroutine）
  ↓ 循环退出时四个 defer 按 LIFO 执行（注册顺序和运行顺序相反）
  │   注册顺序                     运行顺序
  │   defer stats.Dec()       →    ① BroadcastAll(下线)   广播时连接还活着，能发出去
  │   defer 表.Remove(c)      →    ② c.Close(...)         关 socket
  │   defer c.Close(...)      →    ③ 表.Remove(c)         摘表
  │   defer BroadcastAll(下线) →   ④ stats.Dec()          最后减人数
  ↓ for 循环 Read → BroadcastAll("名字: 内容")
```

### 为什么这么分层（面试会问）

| 决策 | 理由 |
|---|---|
| service 不 import net/http | 换个协议（gRPC/CLI）业务代码一行不用改 |
| handler 不直接调 repository | 否则业务规则散在接口层，改规则要改十几个 handler |
| JWT 校验必须检查 `*jwt.SigningMethodHMAC` | 不检查的话攻击者可以把 alg 改成 `none` 伪造任意用户 |
| `?token=` 也支持 | 浏览器 WebSocket API 不能自定义请求头，只能靠 query |
| Stats 用 atomic 不用 Mutex | 单条 CPU 指令 vs 锁竞争，高并发下差一个量级 |
| 四个 defer 顺序固定 | LIFO：广播必须最后注册（最先执行），否则连接已经关了，下线通知发不出去 |

### 代码规模

| 文件 | 行数 | 职责 |
|---|---|---|
| `main.go` | 44 | 装配、路由 |
| `model/model.go` | 21 | 数据结构 |
| `repository/store.go` | 71 | 用户存储 |
| `repository/stats.go` | 39 | 在线统计 |
| `service/auth.go` | 88 | 认证业务 |
| `handler/auth.go` | 98 | 注册登录接口 |
| `handler/context.go` | 22 | 上下文传递 |
| `handler/handler.go` | 77 | WS 主循环 |
| **合计** | **460** | （不含空行 396 行） |

### 验收命令

```bash
# 编译 + 静态检查
go build ./... && go vet ./...

# 起服务
JWT_SECRET=test-secret-123 ./app.exe

# 注册 + 登录
curl -X POST http://127.0.0.1:19300/register -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"pass123456"}'
TOKEN=$(curl -s -X POST http://127.0.0.1:19300/login -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"pass123456"}' | sed 's/.*"token":"\([^"]*\)".*/\1/')

# 双人聊天（两个终端）
./testclient.exe "$TOKEN" alice
./testclient.exe "$TOKEN" bob

# 在线人数
curl http://127.0.0.1:19300/online     # {"online":2,"peak":2}

# 并发竞争检测（需要 gcc，见下方说明）
CGO_ENABLED=1 go build -race -o app_race.exe .
./app_race.exe   # 8 个客户端同时连，日志无 DATA RACE 即通过
```

> **`-race` 在 Windows 上的前置条件**：需要 cgo + C 编译器。本机用 `D:\Past2\tools\mingw64\bin\gcc.exe`（MinGW-W64 16.2.0），并且必须把临时目录指走：
> ```bash
> export PATH="/d/Past2/tools/mingw64/bin:$PATH"
> export TMP="D:\Past2\tmp\gotmp" TEMP="D:\Past2\tmp\gotmp" TMPDIR="/d/Past2/tmp/gotmp"
> CGO_ENABLED=1 go build -race -o app_race.exe .
> ```
