# go-ws-chat

一个用 Go 写的 WebSocket 聊天室服务端，四层分层结构（handler / service / repository / model）。

**这是从零手写、用来练 Go 并发 + WebSocket + 分层设计的项目**，不是抄的教程代码。

---

## 30 秒跑起来

```bash
# 1. 起服务端（默认监听 127.0.0.1:19300）
go run .

# 2. 另开一个终端，跑自带的验收测试（模拟两个用户）
go run ./cmd/testclient
```

预期输出：

```
[A] 已连接
[B] 已连接
✅ 测试1 B 收到: "我是A"
✅ 测试2 A 没收到自己发的（正确）
✅ 测试3 A 收到 pong
✅ 测试4 B 收到下线通知: "【系统】127.0.0.1:55159 下线了"
=== 测试结束 ===
```

---

## 目录结构

```
go-ws-chat/
├── main.go                 # 只负责组装：建连接表 → 建 handler → 挂路由 → 起服务
├── handler/
│   └── handler.go          # 只管 HTTP/WS 的收与回：Accept、Read 循环、写回
├── service/
│   └── service.go          # 只管业务规则：广播给谁、不广播给谁
├── repository/
│   └── repository.go       # 只管存/取：连接表的增删查 + 并发保护
├── model/
│   └── model.go            # 数据结构（当前为空，以后放 Message / User）
└── cmd/
    └── testclient/         # 验收测试：模拟两个用户跑完 4 关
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
| **优雅退出** | 三个 `defer`：广播下线 → 关连接 → 从表里删 | defer 后进先出，这个注册顺序保证「先广播、最后删」 |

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

环境：Windows 11 / go 1.23 / `github.com/coder/websocket v1.8.15`

```
$ go run ./cmd/testclient
[A] 已连接
[B] 已连接
✅ 测试1 B 收到: "我是A"
✅ 测试2 A 没收到自己发的（正确）
✅ 测试3 A 收到 pong
✅ 测试4 B 收到下线通知: "【系统】127.0.0.1:55159 下线了"
```

`go vet ./...` 无输出，`go build .` 通过。

---

## 已知限制（及后续计划）

| 限制 | 现在 | 以后 |
|---|---|---|
| 消息是纯文本 | `[]byte` 直接广播 | 换 Protobuf + 信封（`Type` + `Payload`） |
| 没有用户身份 | 用 `r.RemoteAddr` 当名字 | 加登录态 + 昵称 |
| 没有房间 | 全体广播 | 加房间表 + 按房间广播 |
| 没有消息持久化 | 全在内存 | 存 Redis / MySQL |
| 没有限流 | 谁都能连 | 连接数上限 + 每连接发送速率限制 |
| 只能本机连 | 监听 `127.0.0.1` | 改 `:19300` + 防火墙放行 + 部署 |

**v1（下一步）**：加 Protobuf 协议 + 昵称 + 上下线系统消息。
**v2（再下一步）**：Docker + 公网部署 + 压测报告。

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

- Go 1.23
- [`github.com/coder/websocket`](https://github.com/coder/websocket) v1.8.15（**注意：不是已归档的 `gorilla/websocket`**）
- 标准库 `net/http` / `sync` / `context` / `errors`
