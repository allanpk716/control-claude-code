# Phase 03: WebSocket Communication - Research

**Researched:** 2026-02-12
**Domain:** Go WebSocket 实时双向通信、心跳检测、断线重连、多客户端广播
**Confidence:** HIGH

## Summary

本阶段研究为 Phase 03 WebSocket Communication 提供技术基础。研究涵盖 Go WebSocket 库选型、Hub 广播模式、心跳机制、并发写入安全、断线消息缓存等核心领域。

Gorilla WebSocket 是 Go 生态中最成熟的 WebSocket 库，拥有 24K+ GitHub stars 和 42,000+ 项目使用。其 Hub 模式（来自官方 chat example）是处理多客户端广播的业界标准模式。关键约束：每个 WebSocket 连接只支持一个并发读取器和一个并发写入器，需要通过 readPump/writePump 模式分离读写操作。

**Primary recommendation:** 使用 Gorilla WebSocket + Hub 广播模式，通过 channels 管理 Client 生命周期，使用 sync.Mutex 或 channel 序列化写操作。服务端缓存断线消息，客户端重连后基于消息 ID 同步。

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/gorilla/websocket | v1.5.1 | WebSocket 协议实现 | 业界标准，24K+ stars，42,000+ 项目使用，通过 Autobahn 测试 |
| github.com/go-chi/chi/v5 | v5.2.5 (已有) | HTTP 路由 | 项目已使用，支持 WebSocket upgrade |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| github.com/google/uuid | v1.6.0 (已有) | 消息 ID 生成 | 项目已使用，用于消息唯一标识 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| gorilla/websocket | coder/websocket | coder/websocket 更现代，支持 context 和并发写入，但 gorilla 更成熟稳定、社区资源丰富 |
| gorilla/websocket | gobwas/ws | gobwas/ws 零拷贝升级更高效，但 API 更底层，需要更多手动管理 |

**Installation:**
```bash
cd gateway && go get github.com/gorilla/websocket@latest
```

## Architecture Patterns

### Recommended Project Structure
```
gateway/internal/
├── ws/                    # WebSocket 相关代码
│   ├── hub.go            # Hub 广播管理器
│   ├── client.go         # Client 连接封装
│   ├── handler.go        # WebSocket HTTP upgrade handler
│   ├── message.go        # WebSocket 消息协议定义
│   ├── heartbeat.go      # 心跳管理
│   └── message_queue.go  # 断线消息缓存队列
├── session/              # 现有（需要扩展）
│   └── session.go        # 添加 WebSocket 注册
└── api/
    └── handler.go        # 添加 WebSocket 路由
```

### Pattern 1: Hub 广播模式
**What:** 集中式 Hub 管理所有 WebSocket 连接，通过 channels 协调注册/注销/广播
**When to use:** 需要向多个客户端广播消息的场景（本项目核心需求）

```go
// Source: https://github.com/gorilla/websocket/blob/main/examples/chat/hub.go
type Hub struct {
    clients    map[*Client]bool  // 已注册的客户端
    broadcast  chan []byte       // 入站消息
    register   chan *Client      // 注册请求
    unregister chan *Client      // 注销请求
    mu         sync.RWMutex      // 保护 clients map
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }
            h.mu.Unlock()
        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
            h.mu.RUnlock()
        }
    }
}
```

### Pattern 2: Client readPump/writePump 模式
**What:** 分离读写操作到独立 goroutine，满足 Gorilla WebSocket 的并发约束
**When to use:** 每个 WebSocket 连接（本项目所有连接）

```go
// Source: https://github.com/gorilla/websocket/blob/main/examples/chat/client.go
// 关键约束：Connections support one concurrent reader and one concurrent writer

type Client struct {
    hub  *Hub
    conn *websocket.Conn
    send chan []byte  // 缓冲的出站消息通道
}

// writePump: 所有写操作通过此 goroutine
func (c *Client) writePump() {
    ticker := time.NewTicker(pingPeriod)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()
    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
                return
            }
        case <-ticker.C:
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}

// readPump: 所有读操作通过此 goroutine
func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()
    c.conn.SetReadLimit(maxMessageSize)
    c.conn.SetReadDeadline(time.Now().Add(pongWait))
    c.conn.SetPongHandler(func(string) error {
        c.conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })
    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            break
        }
        c.hub.broadcast <- message
    }
}
```

### Pattern 3: 心跳 Ping/Pong 机制
**What:** 服务端发送 Ping，客户端自动回复 Pong，检测静默断连
**When to use:** 所有持久连接（WS-08 需求）

```go
// Source: Context7 - gorilla/websocket docs
const (
    // 写操作超时
    writeWait = 10 * time.Second
    // 等待 Pong 响应超时
    pongWait = 60 * time.Second
    // Ping 发送间隔（必须小于 pongWait）
    pingPeriod = (pongWait * 9) / 10
    // 最大消息大小
    maxMessageSize = 512 * 1024
)

// 在 readPump 中配置 Pong 处理器
c.conn.SetReadDeadline(time.Now().Add(pongWait))
c.conn.SetPongHandler(func(string) error {
    c.conn.SetReadDeadline(time.Now().Add(pongWait))
    return nil
})

// 在 writePump 中定期发送 Ping
ticker := time.NewTicker(pingPeriod)
case <-ticker.C:
    c.conn.SetWriteDeadline(time.Now().Add(writeWait))
    if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
        return
    }
```

### Pattern 4: Per-Session Connection Registry
**What:** 每个 Session 维护自己的 WebSocket 连接集合，而非全局单一 Hub
**When to use:** 需要按会话隔离广播的场景（本项目需求 WS-07）

```go
// 基于现有 Session 结构扩展
type Session struct {
    // ... 现有字段 ...
    wsClients    map[string]*WSClient  // clientID -> WSClient
    wsClientsMu  sync.RWMutex
}

type WSClient struct {
    id        string
    conn      *websocket.Conn
    send      chan []byte
    connected time.Time
}

// 广播给会话的所有客户端
func (s *Session) BroadcastToClients(message []byte) {
    s.wsClientsMu.RLock()
    defer s.wsClientsMu.RUnlock()

    for _, client := range s.wsClients {
        select {
        case client.send <- message:
        default:
            // 客户端缓冲区满，跳过或断开
        }
    }
}
```

### Anti-Patterns to Avoid
- **并发写同一连接:** 会导致数据竞争和协议错误。必须通过 channel 序列化所有写操作
- **全局 Hub 广播所有会话:** 本项目需要按会话隔离，每个 Session 应有自己的客户端集合
- **忽略 slow client 处理:** 发送通道满时不处理会导致整个 Hub 阻塞。应使用 non-blocking select 或断开慢客户端
- **使用指数退避重连:** CONTEXT.md 已明确使用固定间隔重连，不是指数退避

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| WebSocket 升级处理 | 手动 HTTP upgrade | gorilla/websocket.Upgrader | 处理 handshake、protocol negotiation、origin 检查 |
| 并发安全写 | 自己加 mutex | readPump/writePump 模式 | channel 方式更符合 Go 惯例，避免死锁 |
| 心跳检测 | 定时器 + 状态检查 | SetPongHandler + PingMessage | 框架内置，协议级别支持 |
| 消息序列化 | 手动 JSON 拼接 | json.Marshal/Unmarshal | 处理转义、Unicode、嵌套结构 |

**Key insight:** Gorilla WebSocket 的 chat example 已经提供了经过生产验证的 Hub/Client 模式，应直接采用其架构而非重新设计。

## Common Pitfalls

### Pitfall 1: 并发写入导致连接崩溃
**What goes wrong:** 多个 goroutine 同时调用 conn.WriteMessage()
**Why it happens:** Gorilla WebSocket 连接不支持并发写入
**How to avoid:** 使用 send channel + 单一 writePump goroutine 模式
**Warning signs:** 随机出现的 "concurrent write" 错误、连接突然断开、消息乱序

### Pitfall 2: 心跳间隔配置错误
**What goes wrong:** pingPeriod >= pongWait，导致心跳无效
**Why it happens:** 如果 Ping 发送间隔大于 Pong 超时，连接会在收到 Pong 前就超时
**How to avoid:** 确保 pingPeriod < pongWait（推荐 pingPeriod = pongWait * 0.9）
**Warning signs:** 连接频繁断开重连、误判为网络问题

### Pitfall 3: 消息队列无界增长
**What goes wrong:** 客户端断线时消息队列持续增长，内存溢出
**Why it happens:** 没有限制队列大小或消息存活时间
**How to avoid:** 设置 maxQueueSize 和 maxMessageAge，定期清理过期消息
**Warning signs:** 服务端内存持续增长、GC 压力增大

### Pitfall 4: 广播阻塞整个 Hub
**What goes wrong:** 一个慢客户端阻塞所有客户端的消息发送
**Why it happens:** 使用 blocking channel send 而非 non-blocking select
**How to avoid:**
```go
select {
case client.send <- message:
    // 发送成功
default:
    // 缓冲区满，跳过或断开此客户端
    close(client.send)
    delete(h.clients, client)
}
```
**Warning signs:** 所有客户端消息延迟、服务端响应变慢

### Pitfall 5: Context 取消未传播
**What goes wrong:** 连接断开后 goroutine 仍在运行
**Why it happens:** 没有使用 context 或 done channel 通知所有 goroutine 退出
**How to avoid:** 使用 context.Context 或 done channel 统一管理生命周期
**Warning signs:** goroutine 泄漏、内存增长

## Code Examples

### WebSocket Upgrade Handler
```go
// Source: Context7 - gorilla/websocket docs
var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        // 生产环境应验证 origin
        return true
    },
    HandshakeTimeout: 10 * time.Second,
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    sessionID := chi.URLParam(r, "id")

    // 验证会话存在
    session, err := h.manager.GetSession(sessionID)
    if err != nil {
        http.Error(w, "Session not found", http.StatusNotFound)
        return
    }

    // 升级 HTTP 连接到 WebSocket
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket upgrade failed: %v", err)
        return
    }

    // 创建 Client 并注册到 Session
    client := NewWSClient(conn, sessionID)
    session.RegisterClient(client)

    // 启动 read/write pumps
    go client.writePump()
    go client.readPump()
}
```

### 消息协议设计
```go
// WebSocket 消息类型
type WSMessageType string

const (
    // 客户端 -> 服务端
    WSMsgUserMessage    WSMessageType = "user_message"
    WSMsgSlashCommand   WSMessageType = "slash_command"
    WSMsgApproveRequest WSMessageType = "approve_request"
    WSMsgPong           WSMessageType = "pong"

    // 服务端 -> 客户端
    WSMsgAIResponse     WSMessageType = "ai_response"
    WSMsgPermissionReq  WSMessageType = "permission_request"
    WSMsgStateChange    WSMessageType = "state_change"
    WSMsgCommandOutput  WSMessageType = "command_output"
    WSMsgPing           WSMessageType = "ping"
    WSSyncMessages      WSMessageType = "sync_messages"
    WSMsgError          WSMessageType = "error"
)

// WebSocket 消息包装
type WSMessage struct {
    ID        string          `json:"id"`         // 消息唯一标识（UUID v4）
    Type      WSMessageType   `json:"type"`
    Timestamp int64           `json:"timestamp"`  // Unix 毫秒时间戳
    Payload   json.RawMessage `json:"payload"`
}

// 消息 ID 格式建议：UUID v4
// 示例：550e8400-e29b-41d4-a716-446655440000
// 优点：全局唯一、无需协调、可排序（ULID）
```

### 断线消息缓存队列
```go
// 内存消息队列（服务端）
type MessageQueue struct {
    messages   []*QueuedMessage
    mu         sync.Mutex
    maxSize    int  // 建议值：1000
}

type QueuedMessage struct {
    ID        string          // 消息 ID
    Data      json.RawMessage // 原始消息
    Timestamp time.Time       // 入队时间
    Interval  time.Duration   // 原始发送间隔（用于模拟实时流）
}

func (q *MessageQueue) Add(msg *QueuedMessage) {
    q.mu.Lock()
    defer q.mu.Unlock()

    if len(q.messages) >= q.maxSize {
        // 超过限制，丢弃最旧的消息
        q.messages = q.messages[1:]
    }
    q.messages = append(q.messages, msg)
}

// 获取指定 ID 之后的所有消息
func (q *MessageQueue) GetAfter(lastID string) []*QueuedMessage {
    q.mu.Lock()
    defer q.mu.Unlock()

    for i, msg := range q.messages {
        if msg.ID == lastID {
            return q.messages[i+1:]
        }
    }
    return q.messages // 未找到，返回全部
}
```

### 同步消息模拟实时流
```go
// 重连后同步消息，保留原始时间间隔
func (c *WSClient) SyncMessages(messages []*QueuedMessage) {
    for i, msg := range messages {
        // 计算与下一条消息的间隔
        if i+1 < len(messages) {
            interval := messages[i+1].Timestamp.Sub(msg.Timestamp)
            time.Sleep(interval)
        }

        // 发送消息
        select {
        case c.send <- msg.Data:
        case <-c.done:
            return
        }
    }
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 轮询/长轮询 | WebSocket 持久连接 | 2011 (RFC 6455) | 实时性提升，延迟从秒级降到毫秒级 |
| 全局 Hub | Per-Session Hub | 实时应用复杂化 | 按需隔离，减少广播范围 |
| 简单 Ping | Ping/Pong + 超时检测 | 生产实践 | 检测静默断连更可靠 |
| 立即重连 | 固定间隔 + 最大重试 | 避免 thundering herd | 服务端压力可控 |

**Deprecated/outdated:**
- golang.org/x/net/websocket: 官方已不推荐使用，建议使用 gorilla/websocket

## Recommended Values (Claude's Discretion)

根据 CONTEXT.md 中 Claude's Discretion 部分，提供以下推荐值：

### 最大重试次数
**推荐值：10 次**
理由：
- 30 秒间隔 x 10 次 = 5 分钟总等待时间
- 足够应对短暂网络问题
- 不会无限等待消耗资源
- 用户可随时手动重连

### 固定重连间隔
**推荐值：5 秒**
理由：
- CONTEXT.md 指定客户端主动心跳间隔为 30 秒
- 5 秒间隔在失败后快速重试，但不至于过于频繁
- 用户体验：短暂断网后快速恢复
- 服务端压力：比 1-2 秒间隔更温和

### 消息 ID 格式
**推荐：UUID v4**
```go
import "github.com/google/uuid"

messageID := uuid.New().String()
// 示例：550e8400-e29b-41d4-a716-446655440000
```
理由：
- 项目已使用 github.com/google/uuid
- UUID v4 全局唯一，无需协调
- JSON 友好（字符串格式）
- 128 位，碰撞概率极低

### 模拟实时流发送速率
**推荐：保留原始时间间隔，最小间隔 50ms**
```go
func calculateDelay(originalInterval time.Duration, position int, total int) time.Duration {
    // 首条消息立即发送
    if position == 0 {
        return 0
    }

    // 保留原始间隔，但有最小限制
    minInterval := 50 * time.Millisecond
    if originalInterval < minInterval {
        return minInterval
    }

    // 间隔过长时加速（单条消息间隔不超过 500ms）
    maxInterval := 500 * time.Millisecond
    if originalInterval > maxInterval {
        return maxInterval
    }

    return originalInterval
}
```
理由：
- 保留原始用户体验（打字机效果）
- 防止同步时间过长（断线 10 分钟不应花 10 分钟同步）
- 50ms 最小间隔确保 UI 不闪烁

## Integration Points

### 与 Phase 1 & 2 的集成点

1. **Session 结构扩展**
   - 添加 `wsClients map[string]*WSClient` 字段
   - 添加 `RegisterClient(client *WSClient)` 方法
   - 添加 `UnregisterClient(clientID string)` 方法
   - 添加 `BroadcastToClients(message []byte)` 方法

2. **SessionManager 扩展**
   - 添加 `GetSessionForWS(sessionID string) *Session` 方法
   - 现有 `Subscribe(sessionID, fn)` 可复用于事件转发

3. **现有事件系统集成**
   - Session.Subscribe() 已实现，返回 json.RawMessage
   - 可直接将 Bridge 事件转发给 WebSocket 客户端
   - 事件类型映射：bridge event -> WS event

4. **协议消息类型映射**
```
Bridge Event -> WebSocket Event
session_ready -> state_change (state: running)
message -> ai_response
permission_request -> permission_request
ask_user -> (待定)
session_complete -> state_change (state: stopped)
session_error -> state_change (state: error)
heartbeat -> (不转发，用于内部检测)
```

### API 路由扩展
```go
// 在 handler.go RegisterRoutes 中添加
r.Get("/api/v1/sessions/{id}/ws", h.HandleWebSocket)
```

## Open Questions

1. **客户端标识策略**
   - What we know: 多客户端需要区分，消息需要标记来源
   - What's unclear: 是否需要持久化客户端标识？还是连接级别临时 ID？
   - Recommendation: 使用连接级别临时 ID（UUID v4），每次连接生成新的

2. **断线消息缓存清理策略**
   - What we know: CONTEXT.md 指定无限制缓存直到重连或会话结束
   - What's unclear: 会话结束后如何清理？内存泄漏风险？
   - Recommendation: 在 Session.Stop() 时清理该会话的所有缓存消息

3. **多客户端同时发送冲突处理**
   - What we know: CONTEXT.md 指定"最新覆盖"
   - What's unclear: 如何定义"最新"？时间戳？序列号？
   - Recommendation: 使用服务端接收时间戳，后提交的覆盖先提交的

## Sources

### Primary (HIGH confidence)
- `/gorilla/websocket` (Context7) - WebSocket 升级、心跳、并发模型
- https://github.com/gorilla/websocket/blob/main/examples/chat/ - Hub/Client 模式参考实现
- https://pkg.go.dev/github.com/gorilla/websocket - API 文档

### Secondary (MEDIUM confidence)
- https://oneuptime.com/blog/post/2026-01-07-go-websocket-gorilla/ - Go WebSocket 生产实践
- https://ably.com/topic/websocket-architecture-best-practices - WebSocket 架构最佳实践
- https://dev.to/aaravjoshi/optimizing-websocket-broadcasting-in-go - WebSocket 广播优化

### Tertiary (LOW confidence)
- https://medium.com/swlh/handle-concurrency-in-gorilla-web-sockets - 并发处理（已用官方文档验证）
- https://oneuptime.com/blog/post/2026-01-27-websocket-reconnection-logic/ - 重连逻辑（与 CONTEXT.md 冲突部分已排除）

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Gorilla WebSocket 是业界标准，文档完善
- Architecture: HIGH - Hub 模式来自官方示例，生产验证
- Pitfalls: HIGH - 基于 Context7 官方文档和社区最佳实践
- Recommended values: MEDIUM - 基于推理和上下文，需要实际验证

**Research date:** 2026-02-12
**Valid until:** 30 天（WebSocket 库相对稳定）
