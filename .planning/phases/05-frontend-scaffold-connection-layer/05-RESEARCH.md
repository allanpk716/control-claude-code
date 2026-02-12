# Phase 5: Frontend Scaffold & Connection Layer - Research

**Researched:** 2026-02-12
**Domain:** React + Vite + TypeScript monorepo with WebSocket connection management
**Confidence:** HIGH

## Summary

本阶段研究如何构建一个 React 组件库项目的基础架构，包括：
1. **Monorepo 结构**：使用 npm workspaces 分离 `@control-claude-code/core`（连接管理器、状态存储）和 `@control-claude-code/ui`（React 组件）
2. **WebSocket 连接管理**：实现指数退避重连策略、连接状态管理、心跳机制
3. **状态管理**：使用 Zustand 的 slices pattern 组织命名空间分区（connection、session、messages、permissions）
4. **构建工具链**：Vite library mode、TypeScript 严格模式、Tailwind CSS、Vitest

研究基于用户在 CONTEXT.md 中的已锁定决策，以及从 Context7 和官方文档验证的最佳实践。

**Primary recommendation:** 使用 npm workspaces + Vite library mode + Zustand slices pattern 构建可独立导出的 core 层和 UI 层，WebSocket 连接管理器实现指数退避重连（1s→2s→4s→8s...max 30s）并订阅 Zustand store 事件。

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| React | 18.x | UI framework | CONTEXT.md 锁定，生态最成熟 |
| Vite | 6.x/7.x | Build tool + dev server | CONTEXT.md 锁定，ESM 原生支持，library mode 完善 |
| TypeScript | 5.x | Type system | CONTEXT.md 锁定，最严格模式 |
| Zustand | 4.x/5.x | State management | CONTEXT.md 锁定，无需 Provider，slices pattern 支持 |
| Tailwind CSS | 3.x | Styling | CONTEXT.md 锁定，utility-first |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Vitest | 3.x/4.x | Testing | 单元测试，与 Vite 共享配置 |
| ESLint | 9.x | Linting | 代码质量，flat config 格式 |
| Prettier | 3.x | Formatting | 代码格式化 |
| @vitejs/plugin-react | 4.x | React support | Vite React 集成 |
| eslint-config-prettier | 10.x | ESLint/Prettier 集成 | 避免 formatter 冲突 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| reconnecting-websocket | 自实现 ConnectionManager | 库提供完整重连逻辑，但自实现更可控、与后端心跳机制对齐 |
| pnpm workspaces | npm workspaces | pnpm 更高效但 CONTEXT.md 锁定 npm |
| Redux/Zustand | Jotai/Valtio | Zustand 无需 Provider、devtools 集成好、slices pattern 成熟 |

**Installation:**
```bash
# Root workspace dependencies
npm install -D vite typescript @types/node tailwindcss postcss autoprefixer
npm install -D vitest @vitest/ui eslint prettier eslint-config-prettier

# Core package dependencies
cd packages/core
npm install zustand
npm install -D @vitejs/plugin-react react react-dom

# UI package dependencies
cd ../ui
npm install react react-dom
npm install -D @vitejs/plugin-react tailwindcss
```

## Architecture Patterns

### Recommended Project Structure
```
frontend/
├── packages/
│   ├── core/                          # @control-claude-code/core
│   │   ├── src/
│   │   │   ├── connection/            # WebSocket connection manager
│   │   │   │   ├── ConnectionManager.ts
│   │   │   │   ├── types.ts
│   │   │   │   └── index.ts
│   │   │   ├── store/                 # Zustand store slices
│   │   │   │   ├── index.ts           # Combined store
│   │   │   │   ├── connectionSlice.ts
│   │   │   │   ├── sessionSlice.ts
│   │   │   │   ├── messagesSlice.ts
│   │   │   │   └── permissionsSlice.ts
│   │   │   ├── types/                 # Shared TypeScript types
│   │   │   │   ├── messages.ts        # WSMessage types matching backend
│   │   │   │   └── index.ts
│   │   │   └── index.ts               # Core exports
│   │   ├── test/
│   │   ├── package.json
│   │   ├── tsconfig.json
│   │   └── vite.config.ts             # Library mode config
│   └── ui/                            # @control-claude-code/ui
│       ├── src/
│       │   ├── components/
│       │   ├── hooks/
│       │   └── index.ts
│       ├── package.json
│       ├── tsconfig.json
│       └── vite.config.ts
├── dist/                              # Unified build output
├── tsconfig.base.json                 # Shared TypeScript config
├── package.json                       # Workspace root
├── vite.config.ts                     # Dev server with proxy
├── tailwind.config.js
├── postcss.config.js
├── .env.development
├── .env.production
└── .prettierrc
```

### Pattern 1: Zustand Slices Pattern (命名空间分区)

**What:** 将单一 store 分割为独立的功能 slices，每个 slice 管理自己的状态和 actions
**When to use:** 当应用有多个独立的状态域（connection、session、messages）时

**Example:**
```typescript
// Source: Context7 - /pmndrs/zustand
import { create, StateCreator } from 'zustand'
import { devtools } from 'zustand/middleware'

// Slice types
interface ConnectionSlice {
  connection: {
    status: 'connected' | 'disconnected' | 'reconnecting'
    sessionId: string | null
    reconnectAttempts: number
  }
  setConnectionStatus: (status: ConnectionSlice['connection']['status']) => void
  setSessionId: (id: string | null) => void
}

interface MessagesSlice {
  messages: {
    items: WSMessage[]
    lastMessageId: string | null
  }
  addMessage: (message: WSMessage) => void
  clearMessages: () => void
}

type BoundStore = ConnectionSlice & MessagesSlice

// Individual slices
const createConnectionSlice: StateCreator<BoundStore, [], [], ConnectionSlice> = (set) => ({
  connection: {
    status: 'disconnected',
    sessionId: null,
    reconnectAttempts: 0,
  },
  setConnectionStatus: (status) => set((state) => ({
    connection: { ...state.connection, status }
  })),
  setSessionId: (id) => set((state) => ({
    connection: { ...state.connection, sessionId: id }
  })),
})

const createMessagesSlice: StateCreator<BoundStore, [], [], MessagesSlice> = (set) => ({
  messages: {
    items: [],
    lastMessageId: null,
  },
  addMessage: (message) => set((state) => ({
    messages: {
      items: [...state.messages.items, message],
      lastMessageId: message.id,
    }
  })),
  clearMessages: () => set({
    messages: { items: [], lastMessageId: null }
  }),
})

// Combined store with devtools
export const useStore = create<BoundStore>()(
  devtools((...a) => ({
    ...createConnectionSlice(...a),
    ...createMessagesSlice(...a),
  }), { name: 'ControlClaudeCode' })
)
```

### Pattern 2: Connection Manager 订阅 Store 事件 (解耦依赖)

**What:** Store 订阅 ConnectionManager 的事件，而非 Manager 直接调用 store
**When to use:** 需要解耦连接层和状态层时

**Example:**
```typescript
// Source: Context7 - /pmndrs/zustand subscribe pattern
import { useEffect } from 'react'
import { useStore } from './store'
import { ConnectionManager } from './connection/ConnectionManager'

// ConnectionManager emits events
type ConnectionEvent =
  | { type: 'connected'; sessionId: string }
  | { type: 'disconnected'; reason?: string }
  | { type: 'message'; data: WSMessage }
  | { type: 'reconnecting'; attempt: number }

class ConnectionManager {
  private listeners: Set<(event: ConnectionEvent) => void> = new Set()

  subscribe(listener: (event: ConnectionEvent) => void) {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  private emit(event: ConnectionEvent) {
    this.listeners.forEach(l => l(event))
  }
}

// Store subscribes to manager events
export function useConnectionManager(manager: ConnectionManager) {
  const setConnectionStatus = useStore(s => s.setConnectionStatus)
  const addMessage = useStore(s => s.addMessage)

  useEffect(() => {
    return manager.subscribe((event) => {
      switch (event.type) {
        case 'connected':
          setConnectionStatus('connected')
          break
        case 'disconnected':
          setConnectionStatus('disconnected')
          break
        case 'message':
          addMessage(event.data)
          break
        case 'reconnecting':
          // Update reconnect attempts in store
          break
      }
    })
  }, [manager, setConnectionStatus, addMessage])
}
```

### Pattern 3: Exponential Backoff Reconnection

**What:** 指数退避重连策略，防止服务器过载和 thundering herd 问题
**When to use:** WebSocket 断连重连场景

**Example:**
```typescript
// Source: Exa search - WebSocket reconnection best practices
class ConnectionManager {
  private reconnectAttempts = 0
  private readonly INITIAL_DELAY = 1000  // 1s
  private readonly MAX_DELAY = 30000     // 30s
  private readonly CONNECTION_TIMEOUT = 10000  // 10s

  private getBackoffDelay(): number {
    // Exponential: 1s, 2s, 4s, 8s, 16s, 30s (capped)
    const delay = this.INITIAL_DELAY * Math.pow(2, this.reconnectAttempts)
    // Add jitter (±10%) to prevent thundering herd
    const jitter = delay * 0.1 * (Math.random() * 2 - 1)
    return Math.min(delay + jitter, this.MAX_DELAY)
  }

  private scheduleReconnect() {
    this.reconnectAttempts++
    const delay = this.getBackoffDelay()
    console.log(`Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`)

    this.reconnectTimer = setTimeout(() => {
      this.connect()
    }, delay)
  }

  private onOpen = () => {
    // Reset on successful connection
    this.reconnectAttempts = 0
    this.emit({ type: 'connected', sessionId: this.sessionId })
  }

  private onClose = () => {
    this.emit({ type: 'disconnected' })
    this.scheduleReconnect()
  }
}
```

### Pattern 4: Vite Library Mode with Multiple Entry Points

**What:** 配置 Vite library mode 支持多入口点导出（core 和 ui 分离）
**When to use:** 构建可独立导出的组件库

**Example:**
```typescript
// Source: Context7 - /vitejs/vite
// packages/core/vite.config.ts
import { defineConfig } from 'vite'
import { resolve } from 'node:path'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: {
    lib: {
      entry: {
        'index': resolve(__dirname, 'src/index.ts'),
        'connection': resolve(__dirname, 'src/connection/index.ts'),
        'store': resolve(__dirname, 'src/store/index.ts'),
      },
      name: 'ControlClaudeCodeCore',
      formats: ['es', 'cjs'],
      fileName: (format, entryName) => `${entryName}.${format}.js`,
    },
    rollupOptions: {
      external: ['react', 'react-dom', 'zustand'],
      output: {
        globals: {
          react: 'React',
          'react-dom': 'ReactDOM',
          zustand: 'zustand',
        },
      },
    },
  },
})

// packages/core/package.json exports
{
  "name": "@control-claude-code/core",
  "type": "module",
  "main": "./dist/index.cjs",
  "module": "./dist/index.js",
  "types": "./dist/index.d.ts",
  "exports": {
    ".": {
      "import": "./dist/index.js",
      "require": "./dist/index.cjs",
      "types": "./dist/index.d.ts"
    },
    "./connection": {
      "import": "./dist/connection.js",
      "require": "./dist/connection.cjs"
    },
    "./store": {
      "import": "./dist/store.js",
      "require": "./dist/store.cjs"
    }
  }
}
```

### Pattern 5: Vite Dev Server Proxy for WebSocket

**What:** 配置 Vite 开发服务器代理 WebSocket 连接到后端网关
**When to use:** 开发环境避免 CORS 问题

**Example:**
```typescript
// Source: Context7 - /vitejs/vite
// vite.config.ts (root)
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://127.0.0.1:8080',
        ws: true,
      },
    },
  },
})
```

### Anti-Patterns to Avoid

- **Direct WebSocket in useEffect without cleanup:** 导致内存泄漏和僵尸连接
- **Store 直接调用 ConnectionManager 方法:** 造成循环依赖，应使用事件订阅
- **没有 jitter 的指数退避:** 导致 thundering herd 问题
- **使用 Provider 包装 store:** Zustand 不需要 Provider，增加不必要的复杂度
- **忽略 React Strict Mode 的双重调用:** 开发模式下 useEffect 会执行两次，需要正确处理

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| WebSocket 重连 | 自实现 reconnection logic | reconnecting-websocket 或参考实现 | 边界情况多（jitter、max attempts、connection timeout） |
| 状态持久化 | 手动 localStorage | Zustand persist middleware | 已处理序列化、版本迁移、hydration |
| WebSocket 消息解析 | 手动 JSON.parse + 类型检查 | TypeScript 类型定义 + JSON RawMessage | 后端已有完整类型定义，直接映射 |
| 连接状态枚举 | 自定义字符串 | 联合类型 `'connected' \| 'disconnected' \| 'reconnecting'` | 类型安全，IDE 自动补全 |

**Key insight:** 后端已有完整的 WebSocket 消息类型定义（gateway/internal/ws/message.go），前端应直接映射这些类型而非重新设计。

## Common Pitfalls

### Pitfall 1: React Strict Mode Double Invocation
**What goes wrong:** useEffect 执行两次，导致 WebSocket 连接被创建两次
**Why it happens:** React 18 Strict Mode 在开发模式下故意双重调用 effects 以检测副作用问题
**How to avoid:** 使用 cleanup 函数正确关闭连接，使用 ref 跟踪连接状态
**Warning signs:** 控制台出现两个 "WebSocket connected" 日志

```typescript
// Correct pattern
useEffect(() => {
  let connection: WebSocket | null = null

  connection = new WebSocket(url)
  connection.onopen = () => console.log('Connected')

  return () => {
    if (connection) {
      connection.close()
    }
  }
}, [url])
```

### Pitfall 2: Zustand Slice Type Inference Loss
**What goes wrong:** 使用 slices pattern 时丢失类型推断
**Why it happens:** 没有正确使用 StateCreator 泛型
**How to avoid:** 使用 `StateCreator<FullState, [], [], SliceState>` 模式
**Warning signs:** TypeScript 报告 `any` 类型或缺少自动补全

### Pitfall 3: WebSocket 心跳与重连冲突
**What goes wrong:** 应用层心跳和 WebSocket 层 ping 混淆
**Why it happens:** 后端有 WebSocket-level PingMessage 和 application-level heartbeat 两种机制
**How to avoid:** 明确区分：
- WebSocket `onmessage` 处理 `ping` 类型消息，回复 `pong`
- 应用层心跳在 `ConnectionManager` 中处理，与后端 `PingInterval = 30s` 对齐
**Warning signs:** 连接频繁断开重连

### Pitfall 4: Monorepo TypeScript 路径解析
**What goes wrong:** Vite 和 TypeScript 解析路径不一致
**Why it happens:** `tsconfig.json` 的 `paths` 和 Vite 的 `resolve.alias` 需要分别配置
**How to avoid:** 使用 `vite-tsconfig-paths` 插件或统一配置
**Warning signs:** `Cannot find module '@control-claude-code/core'` 错误

## Code Examples

### WebSocket Message Types (Matching Backend)

```typescript
// Source: gateway/internal/ws/message.go - TypeScript mapping
export type WSMessageType =
  // Client -> Server
  | 'user_message'
  | 'slash_command'
  | 'approve_request'
  | 'pong'
  | 'sync_request'
  // Server -> Client
  | 'ai_response'
  | 'permission_request'
  | 'state_change'
  | 'command_output'
  | 'ping'
  | 'sync_messages'
  | 'error'
  | 'user_message_broadcast'

export interface WSMessage {
  id: string                    // UUID v4
  type: WSMessageType
  timestamp: number             // Unix milliseconds
  payload: unknown              // RawMessage - parse based on type
}

export interface UserMessagePayload {
  message: string
  images?: string[]             // Base64 encoded
}

export interface AIResponsePayload {
  content: string
  isStreaming: boolean
  messageId: string
}

export interface PermissionRequestPayload {
  toolUseId: string
  tool: string
  input: unknown
}

export interface StateChangePayload {
  state: string
  error?: string
}
```

### Connection Manager Core Implementation

```typescript
// Source: Research synthesis + Context7 patterns
import { WSMessage, WSMessageType } from './types'

export type ConnectionStatus = 'connected' | 'disconnected' | 'reconnecting'

export interface ConnectionConfig {
  url: string
  token?: string
  sessionId: string
  onMessage: (message: WSMessage) => void
  onStatusChange: (status: ConnectionStatus) => void
}

export class ConnectionManager {
  private ws: WebSocket | null = null
  private reconnectAttempts = 0
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null

  // Constants matching backend
  private readonly INITIAL_RECONNECT_DELAY = 1000
  private readonly MAX_RECONNECT_DELAY = 30000
  private readonly CONNECTION_TIMEOUT = 10000
  private readonly HEARTBEAT_INTERVAL = 30000

  constructor(private config: ConnectionConfig) {}

  connect(): void {
    const url = this.config.token
      ? `${this.config.url}?token=${this.config.token}`
      : this.config.url

    this.ws = new WebSocket(url)
    this.config.onStatusChange('reconnecting')

    this.ws.onopen = () => {
      this.reconnectAttempts = 0
      this.config.onStatusChange('connected')
      this.startHeartbeat()
    }

    this.ws.onclose = () => {
      this.stopHeartbeat()
      this.config.onStatusChange('disconnected')
      this.scheduleReconnect()
    }

    this.ws.onmessage = (event) => {
      const message: WSMessage = JSON.parse(event.data)
      if (message.type === 'ping') {
        this.send({ type: 'pong', payload: {} })
      } else {
        this.config.onMessage(message)
      }
    }
  }

  send(message: { type: WSMessageType; payload: unknown }): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({
        ...message,
        id: crypto.randomUUID(),
        timestamp: Date.now(),
      }))
    }
  }

  disconnect(): void {
    this.stopHeartbeat()
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
    }
    this.ws?.close()
    this.ws = null
  }

  private getBackoffDelay(): number {
    const delay = this.INITIAL_RECONNECT_DELAY * Math.pow(2, this.reconnectAttempts)
    const jitter = delay * 0.1 * (Math.random() * 2 - 1)
    return Math.min(delay + jitter, this.MAX_RECONNECT_DELAY)
  }

  private scheduleReconnect(): void {
    const delay = this.getBackoffDelay()
    this.reconnectAttempts++
    this.reconnectTimer = setTimeout(() => this.connect(), delay)
  }

  private startHeartbeat(): void {
    this.heartbeatTimer = setInterval(() => {
      // Client sends ping, server responds with pong
      // This is application-level heartbeat, separate from WebSocket ping
    }, this.HEARTBEAT_INTERVAL)
  }

  private stopHeartbeat(): void {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
      this.heartbeatTimer = null
    }
  }
}
```

### Environment Variables

```bash
# .env.development
VITE_API_URL=http://127.0.0.1:8080
VITE_WS_URL=ws://127.0.0.1:8080

# .env.production
VITE_API_URL=
VITE_WS_URL=
```

```typescript
// src/config.ts
export const config = {
  apiUrl: import.meta.env.VITE_API_URL || '',
  wsUrl: import.meta.env.VITE_WS_URL || '',
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| ESLint `.eslintrc` | Flat config `eslint.config.js` | ESLint 9.x (2024) | 更灵活的配置组合，ESM 原生支持 |
| tsconfig 单文件继承 | `extends` 数组 | TypeScript 5.0 (2023) | 多重继承，更精细的配置复用 |
| Redux with Provider | Zustand without Provider | ~2021 | 减少模板代码，更简单的 API |
| WebSocket 无重连 | 指数退避 + jitter | 最佳实践演进 | 避免服务器过载 |

**Deprecated/outdated:**
- `create-react-app`: Vite 已成为 React 项目的事实标准
- Redux for simple state: Zustand 更轻量且无需 Provider
- WebSocket reconnection without jitter: 会导致 thundering herd

## Open Questions

1. **心跳机制的具体实现**
   - What we know: 后端有 WebSocket-level Ping (server 发送) 和 application-level heartbeat (client 发送 ping)
   - What's unclear: 前端是否需要同时实现两种心跳
   - Recommendation: 只实现 application-level pong 响应（响应 server ping），前端心跳用于 UI 状态展示

2. **Token 刷新策略**
   - What we know: JWT tokens 是永久有效的（STATE.md [04-01]）
   - What's unclear: 长连接场景下是否需要 token 刷新
   - Recommendation: 暂不实现刷新，后续根据需求添加

3. **Core 和 UI 包的发布策略**
   - What we know: 需要独立导出（LIB-04）
   - What's unclear: 是否需要发布到 npm 或仅内部使用
   - Recommendation: Phase 5 仅实现本地 workspace 引用，发布到 npm 延迟到 Phase 10

## Sources

### Primary (HIGH confidence)
- Context7 `/websites/18_react_dev` - React 18 useEffect patterns, custom hooks
- Context7 `/pmndrs/zustand` - Zustand store setup, devtools, slices pattern, subscribe
- Context7 `/vitejs/vite` - Library mode, proxy configuration, monorepo setup
- Context7 `/websites/v3_tailwindcss` - Vite + Tailwind setup
- Context7 `/websites/eslint` - Flat config format
- Context7 `/websites/typescriptlang` - Project references, extends array
- Context7 `/vitest-dev/vitest` - Vitest configuration with Vite

### Secondary (MEDIUM confidence)
- Exa search - WebSocket reconnection best practices (verified with official docs patterns)
- Exa search - npm workspaces monorepo patterns (verified with npm docs)
- GitHub `pladaria/reconnecting-websocket` - Reconnection options reference

### Tertiary (LOW confidence)
- None - all critical findings verified with primary sources

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - 所有库都有 Context7 验证，版本信息来自官方文档
- Architecture: HIGH - Zustand slices pattern 和 Vite library mode 都有官方示例
- Pitfalls: HIGH - React Strict Mode、TypeScript monorepo 等问题都有官方文档支持

**Research date:** 2026-02-12
**Valid until:** 2026-03-12 (1 month - stable libraries, but check for major version updates)
