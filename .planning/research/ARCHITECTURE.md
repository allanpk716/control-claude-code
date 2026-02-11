# Architecture Research

**Domain:** AI Coding Assistant Web Gateway + Embeddable Component Library
**Researched:** 2026-02-11
**Confidence:** MEDIUM-HIGH

## Critical Discovery: Claude Agent SDK

**Confidence: HIGH (verified via official docs at platform.claude.com)**

Anthropic now provides an official **Claude Agent SDK** (`@anthropic-ai/claude-agent-sdk` for TypeScript, `claude-agent-sdk` for Python) that provides a programmatic interface to Claude Code. This fundamentally changes the architecture.

The SDK provides:
- **Streaming async iteration** over messages (`for await (const message of response)`)
- **Session management** with session IDs, resume, and fork
- **Permission control** with modes (`default`, `acceptEdits`, `bypassPermissions`, `plan`) and a `canUseTool` callback for custom approval flows
- **Tool control** via `allowedTools` to restrict which tools Claude can use
- **Hooks** for intercepting tool execution at key lifecycle points
- **Dynamic permission mode switching** mid-session via `setPermissionMode()`

**Architectural implication:** The Go gateway should NOT spawn raw `claude` CLI processes and parse stdout. Instead, it should spawn a thin **Node.js sidecar** that uses the TypeScript Agent SDK, communicating with the Go gateway over a local IPC channel (stdin/stdout JSON lines). This gives us a typed, stable API to Claude Code rather than fragile CLI output parsing.

**Alternative considered:** Spawning `claude --print --output-format json` directly from Go via `os/exec`. This works but loses session resume/fork, permission callbacks, hooks, and dynamic permission switching. The SDK is strictly superior for this use case.

## System Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Client Layer                                  │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │              claude-web-components (UMD/ESM)                  │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐   │   │
│  │  │  Chat    │ │  File    │ │ Permission│ │  Session     │   │   │
│  │  │  Panel   │ │  Browser │ │  Dialog   │ │  Manager     │   │   │
│  │  └────┬─────┘ └────┬─────┘ └────┬─────┘ └──────┬───────┘   │   │
│  │       └─────────────┴────────────┴──────────────┘           │   │
│  │                         │                                    │   │
│  │  ┌──────────────────────┴───────────────────────────────┐   │   │
│  │  │              Connection Manager (Zustand)             │   │   │
│  │  │   REST Client  │  WebSocket Client  │  Event Bus     │   │   │
│  │  └──────────────────────┬───────────────────────────────┘   │   │
│  └─────────────────────────┼────────────────────────────────────┘   │
│                            │ HTTP/WS                                 │
├────────────────────────────┼────────────────────────────────────────┤
│                        Gateway Layer                                 │
│  ┌─────────────────────────┴───────────────────────────────────┐   │
│  │                    Go Gateway (Gin)                          │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐   │   │
│  │  │  REST    │ │ WebSocket│ │   Auth   │ │  File/Git    │   │   │
│  │  │  Router  │ │  Hub     │ │  Middle  │ │  Service     │   │   │
│  │  └────┬─────┘ └────┬─────┘ └──────────┘ └──────────────┘   │   │
│  │       └─────────────┴──────────────┐                        │   │
│  │  ┌─────────────────────────────────┴────────────────────┐   │   │
│  │  │              Session Manager                          │   │   │
│  │  │   Session Registry  │  Lifecycle  │  Event Router    │   │   │
│  │  └─────────────────────┬────────────────────────────────┘   │   │
│  └────────────────────────┼────────────────────────────────────┘   │
│                            │ IPC (stdin/stdout JSON lines)          │
├────────────────────────────┼────────────────────────────────────────┤
│                        SDK Sidecar Layer                             │
│  ┌─────────────────────────┴───────────────────────────────────┐   │
│  │              Node.js SDK Bridge (per session)                │   │
│  │  ┌──────────────────────────────────────────────────────┐   │   │
│  │  │         Claude Agent SDK TypeScript                   │   │   │
│  │  │   query()  │  session  │  permissions  │  hooks      │   │   │
│  │  └──────────────────────┬───────────────────────────────┘   │   │
│  └─────────────────────────┼────────────────────────────────────┘   │
│                            │ (SDK manages internally)               │
├────────────────────────────┼────────────────────────────────────────┤
│                        Claude Code Runtime                           │
│  ┌─────────────────────────┴───────────────────────────────────┐   │
│  │              Claude Code Process (managed by SDK)            │   │
│  │   LLM calls  │  Tool execution  │  File I/O  │  Git ops    │   │
│  └─────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

## Component Responsibilities

| Component | Responsibility | Communicates With |
|-----------|----------------|-------------------|
| **Go Gateway (Gin)** | HTTP server, WebSocket hub, auth, session lifecycle orchestration, file/git queries, SQLite persistence | SDK Bridge (IPC), Frontend (HTTP/WS) |
| **SDK Bridge (Node.js)** | Wraps Claude Agent SDK, translates IPC commands to SDK calls, streams messages back, handles permission callbacks | Go Gateway (IPC), Claude Code (via SDK) |
| **Session Manager** | Registry of active sessions, lifecycle (create/stop/restart), maps session IDs to SDK bridge processes | SDK Bridge processes, WebSocket Hub |
| **WebSocket Hub** | Per-session WebSocket connections, message routing, fan-out to multiple clients per session, backpressure | Frontend clients, Session Manager |
| **REST Router** | CRUD for sessions, file/git queries, auth endpoints, config management | Session Manager, File/Git Service, SQLite |
| **Auth Middleware** | Token validation on HTTP and WebSocket upgrade requests | All inbound requests |
| **File/Git Service** | Directory listing, file content, git status -- direct filesystem access, no Claude Code involvement | Filesystem, Git CLI |
| **Component Library** | React components (Chat, FileBrowser, PermissionDialog, SessionList), packaged as UMD/ESM | Go Gateway (via Connection Manager) |
| **Connection Manager** | Zustand store managing REST client, WebSocket lifecycle, reconnection, event dispatch | Go Gateway, React components |

## Recommended Project Structure

```
control-claude-code/
├── gateway/                    # Go gateway (main deliverable 1)
│   ├── cmd/
│   │   └── gateway/
│   │       └── main.go         # Entry point
│   ├── internal/
│   │   ├── api/                # HTTP handlers
│   │   │   ├── router.go
│   │   │   ├── session.go
│   │   │   ├── files.go
│   │   │   └── auth.go
│   │   ├── ws/                 # WebSocket layer
│   │   │   ├── hub.go
│   │   │   ├── client.go
│   │   │   └── protocol.go
│   │   ├── session/            # Session management
│   │   │   ├── manager.go
│   │   │   ├── bridge.go       # SDK bridge process management
│   │   │   └── types.go
│   │   ├── auth/
│   │   │   └── token.go
│   │   ├── fileservice/
│   │   │   ├── tree.go
│   │   │   └── git.go
│   │   └── store/
│   │       ├── sqlite.go
│   │       └── models.go
│   ├── go.mod
│   └── go.sum
├── sdk-bridge/                 # Node.js SDK bridge (thin wrapper)
│   ├── src/
│   │   ├── index.ts            # stdin/stdout JSON line protocol
│   │   ├── session.ts          # SDK session wrapper
│   │   └── protocol.ts         # IPC message types
│   ├── package.json
│   └── tsconfig.json
├── components/                 # React component library (deliverable 2)
│   ├── src/
│   │   ├── index.ts            # Public API exports
│   │   ├── components/
│   │   │   ├── ChatPanel/
│   │   │   ├── FileBrowser/
│   │   │   ├── PermissionDialog/
│   │   │   ├── SessionManager/
│   │   │   └── CommandPanel/
│   │   ├── core/               # Non-UI logic
│   │   │   ├── connection.ts
│   │   │   ├── store.ts
│   │   │   ├── events.ts
│   │   │   └── types.ts
│   │   └── styles/
│   ├── vite.config.ts          # Library mode build
│   ├── package.json
│   └── tsconfig.json
├── example/                    # Demo integration app
│   ├── src/App.tsx
│   ├── vite.config.ts
│   └── package.json
└── package.json                # Workspace root (npm workspaces)
```

### Structure Rationale

- **`gateway/`:** Standard Go project layout. Self-contained with its own `go.mod`.
- **`sdk-bridge/`:** Intentionally minimal (< 500 LOC). Translates Go IPC to Claude Agent SDK calls. One bridge process per active session.
- **`components/`:** Standalone component library. `core/` separates connection/state logic from UI. Built via Vite library mode into UMD + ESM.
- **`example/`:** Demo app that imports the component library. Serves as documentation and integration test.
- **npm workspaces:** `sdk-bridge` and `components` share TypeScript types. Go gateway lives alongside but builds independently.

## Architectural Patterns

### Pattern 1: SDK Bridge via stdin/stdout JSON Lines

**What:** Each active session spawns a dedicated Node.js process running the SDK bridge. Go communicates via stdin (commands) and stdout (events) using newline-delimited JSON.

**When to use:** Always -- primary integration between Go and Claude Agent SDK.

**Trade-offs:**
- (+) Process isolation -- crashed bridge doesn't take down gateway
- (+) Language-appropriate: TypeScript for SDK, Go for HTTP/WS
- (+) Simple IPC -- no socket setup, no port allocation
- (-) One Node.js process per session (~30-50MB each)
- (-) Requires Node.js runtime on host

**IPC Protocol:**

```
Go -> Bridge (stdin):
  {"id":"req-1","method":"query","params":{"prompt":"Fix the bug","sessionId":"abc"}}
  {"id":"req-2","method":"setPermissionMode","params":{"mode":"acceptEdits"}}
  {"id":"req-3","method":"respondToPermission","params":{"requestId":"perm-1","allow":true}}
  {"id":"req-4","method":"abort","params":{}}

Bridge -> Go (stdout):
  {"id":"req-1","type":"system","subtype":"init","sessionId":"sess-xyz"}
  {"type":"assistant","subtype":"text","text":"I'll fix that bug..."}
  {"type":"assistant","subtype":"tool_use","tool":"Edit","input":{...}}
  {"type":"permission","requestId":"perm-1","tool":"Bash","input":{...}}
  {"type":"result","text":"Done.","sessionId":"sess-xyz"}
  {"type":"error","message":"Session crashed","code":"PROCESS_EXIT"}
```

### Pattern 2: WebSocket Hub with Per-Session Rooms

**What:** Hub maintains `sessionId -> []client` map. SDK bridge events fan out to all connected clients for that session.

**When to use:** All real-time gateway-to-frontend communication.

**Trade-offs:**
- (+) Multiple browser tabs can watch same session
- (+) Hub is Claude-agnostic -- just routes messages
- (-) Must handle disconnect/reconnect gracefully
- (-) Backpressure needed for slow clients

```go
type Hub struct {
    mu       sync.RWMutex
    sessions map[string]map[*Client]bool
    bridge   chan BridgeEvent
}

func (h *Hub) routeEvent(event BridgeEvent) {
    h.mu.RLock()
    defer h.mu.RUnlock()
    for client := range h.sessions[event.SessionID] {
        select {
        case client.send <- event.Payload:
        default: // Client buffer full
        }
    }
}
```

### Pattern 3: Zustand Store with WebSocket Middleware

**What:** Component library uses Zustand stores synchronized with WebSocket. Middleware handles connection lifecycle, message parsing, and dispatch.

**When to use:** All frontend state management.

**Trade-offs:**
- (+) Components are pure UI -- read from stores, not WebSocket
- (+) Selector pattern prevents unnecessary re-renders
- (+) Store accessible outside React (host app programmatic control)
- (-) Need careful store slicing to avoid monolithic state

```typescript
const useSessionStore = create<SessionState>((set) => ({
  sessions: {},
  activeSessionId: null,
  createSession: async (workDir: string) => {
    const session = await restClient.post('/sessions', { workDir });
    set(s => ({ sessions: { ...s.sessions, [session.id]: session } }));
  },
}));

const useChatStore = create<ChatState>((set) => ({
  messages: {},  // sessionId -> Message[]
  appendMessage: (sessionId: string, msg: Message) =>
    set(s => ({
      messages: {
        ...s.messages,
        [sessionId]: [...(s.messages[sessionId] || []), msg],
      },
    })),
}));
```

### Pattern 4: Virtual Scrolling for Message Lists

**What:** Windowed rendering via `@tanstack/react-virtual`. Only render visible messages + overscan buffer. Defer syntax highlighting until code block enters viewport.

**When to use:** Always for chat message list. Core decision driven by HAPI performance issues.

**Trade-offs:**
- (+) Constant memory/DOM regardless of conversation length
- (+) Lazy syntax highlighting avoids CPU spikes
- (-) Dynamic height measurement is complex (variable message heights)
- (-) Scroll-to-bottom during streaming needs careful handling

## Data Flow

### Flow 1: User Sends Message

```
[User types in ChatPanel]
    |
    v
[ChatPanel] --dispatch--> [useChatStore.sendMessage()]
    |
    v
[Connection Manager] --WebSocket--> [Go Gateway WS Hub]
    |
    v
[Hub] --route to session--> [Session Manager]
    |
    v
[Session Manager] --stdin JSON--> [SDK Bridge process]
    |
    v
[SDK Bridge] --query()--> [Claude Agent SDK]
    |
    v
[Claude Code processes the request internally]
```

### Flow 2: AI Streams Response

```
[Claude Agent SDK emits message via async iterator]
    |
    v
[SDK Bridge] --stdout JSON line--> [Go Gateway]
    |
    v
[Session Manager] --parse--> [Event Router]
    |
    v
[Event Router] --fan out--> [WebSocket Hub]
    |
    v
[Hub] --per-session broadcast--> [All connected WS clients]
    |
    v
[Connection Manager] --parse event type--> [Zustand store dispatch]
    |
    v
[useChatStore.appendMessage()] --selector--> [MessageList re-renders]
```

### Flow 3: Permission Request

```
[Claude Code requests tool use (e.g., Bash)]
    |
    v
[SDK Bridge canUseTool callback fires]
    |
    v
[Bridge] --stdout {"type":"permission",...}--> [Go Gateway]
    |
    v
[Hub] --broadcast--> [Frontend WS client]
    |
    v
[usePermissionStore] --triggers--> [PermissionDialog renders]
    |
    v
[User clicks Approve/Deny]
    |
    v
[PermissionDialog] --dispatch--> [usePermissionStore.respond()]
    |
    v
[Connection Manager] --WebSocket--> [Go Gateway]
    |
    v
[Session Manager] --stdin JSON--> [SDK Bridge]
    |
    v
[Bridge resolves canUseTool promise] --SDK continues-->
```

### Flow 4: File Change Detection

```
[Claude Code writes/edits a file via SDK tools]
    |
    v
[SDK Bridge hook (afterToolUse) detects file operation]
    |
    v
[Bridge] --stdout {"type":"fileChange",...}--> [Go Gateway]
    |
    v
[Hub] --broadcast--> [Frontend]
    |
    v
[useFileStore.markChanged()] --selector--> [FileBrowser highlights changed file]
```

### WebSocket Message Protocol (Gateway <-> Frontend)

```typescript
// All messages have a type discriminator
type WSMessage =
  // Server -> Client
  | { type: "assistant.text"; sessionId: string; text: string }
  | { type: "assistant.tool_use"; sessionId: string; tool: string; input: unknown }
  | { type: "assistant.tool_result"; sessionId: string; tool: string; output: string }
  | { type: "session.status"; sessionId: string; status: "running"|"idle"|"stopped"|"error" }
  | { type: "permission.request"; sessionId: string; requestId: string; tool: string; input: unknown }
  | { type: "file.changed"; sessionId: string; path: string; operation: "create"|"edit"|"delete" }
  | { type: "result"; sessionId: string; text: string }
  | { type: "error"; sessionId: string; message: string; code: string }
  // Client -> Server
  | { type: "message.send"; sessionId: string; text: string }
  | { type: "permission.respond"; sessionId: string; requestId: string; allow: boolean }
  | { type: "session.subscribe"; sessionId: string }
  | { type: "session.unsubscribe"; sessionId: string }
  | { type: "permission_mode.set"; sessionId: string; mode: "default"|"acceptEdits"|"bypassPermissions" }
  | { type: "abort"; sessionId: string }
```

### REST API Resources

```
POST   /api/sessions              # Create session (workDir, permissionMode)
GET    /api/sessions              # List all sessions
GET    /api/sessions/:id          # Get session details
DELETE /api/sessions/:id          # Stop and remove session
POST   /api/sessions/:id/resume   # Resume a stopped session

GET    /api/sessions/:id/files         # Directory tree for session's workDir
GET    /api/sessions/:id/files/*path   # File content
GET    /api/sessions/:id/git/status    # Git status for session's workDir

POST   /api/auth/token            # Generate access token
GET    /api/health                # Gateway health check

WS     /api/ws?token=<token>      # WebSocket upgrade endpoint
```

## Scaling Considerations

| Scale | Architecture Adjustments |
|-------|--------------------------|
| 1-3 sessions | Default setup. Each session = 1 Node.js bridge process + 1 Claude Code process. ~100-200MB per session. Fine for single developer. |
| 5-10 sessions | Monitor memory. Consider session idle timeout to auto-stop inactive sessions and free resources. SQLite handles this load trivially. |
| 10+ sessions | Likely hitting memory limits (2-4GB for bridges alone). Implement session pooling with max concurrent limit. Queue excess requests. |

### Scaling Priorities

1. **First bottleneck: Memory** -- Each session is ~100-200MB (Node.js bridge + Claude Code process). On a 16GB machine, practical limit is ~10-15 concurrent sessions. Mitigation: idle timeout, session stop/resume.
2. **Second bottleneck: WebSocket fan-out** -- If many clients watch the same session during heavy streaming, the hub's broadcast loop could lag. Mitigation: buffered channels with drop-on-full policy, or per-client goroutine write pumps (already in the pattern).
3. **Not a bottleneck: SQLite** -- Only stores session config and preferences, not conversation data. Write volume is negligible.

## Anti-Patterns

### Anti-Pattern 1: Parsing CLI stdout Directly

**What people do:** Spawn `claude` CLI and parse its terminal output (ANSI codes, markdown, progress indicators) to extract structured data.
**Why it's wrong:** CLI output format is not a stable API. It changes between versions, contains ANSI escape codes, and mixes human-readable text with structured data. Leads to fragile regex parsing that breaks on updates.
**Do this instead:** Use the Claude Agent SDK which provides typed, structured message streaming with a stable API contract.

### Anti-Pattern 2: Single Monolithic WebSocket Connection

**What people do:** One WebSocket connection carries all sessions' traffic, with client-side demuxing by session ID.
**Why it's wrong:** A slow session's traffic blocks fast sessions. Connection failure kills all sessions. No way to apply per-session backpressure.
**Do this instead:** One WebSocket connection per client is fine, but use the subscribe/unsubscribe pattern so the hub only sends events for sessions the client cares about. The session ID in each message enables client-side routing.

### Anti-Pattern 3: Storing Conversation History in SQLite

**What people do:** Persist every message to the database for history replay.
**Why it's wrong:** Claude Code already manages its own conversation history internally (the SDK supports session resume via session ID). Duplicating this in SQLite creates sync issues, bloats the database, and adds complexity.
**Do this instead:** Rely on Claude Code's built-in session management. Store only session metadata (workDir, permissionMode, creation time) in SQLite. Use SDK's `resume` option to continue sessions.

### Anti-Pattern 4: Tight Coupling Between Components and Connection

**What people do:** Each React component manages its own WebSocket listener and REST calls.
**Why it's wrong:** Leads to multiple WebSocket connections, inconsistent error handling, and components that can't be used without the gateway.
**Do this instead:** All network logic lives in `core/connection.ts`. Components only interact with Zustand stores. This makes components testable with mock stores and reusable across different backends.

### Anti-Pattern 5: Synchronous Permission Blocking

**What people do:** Block the entire session pipeline while waiting for user permission response.
**Why it's wrong:** The SDK's `canUseTool` callback is async -- it naturally supports waiting for user input. But if the gateway blocks the IPC channel waiting for a response, no other messages (like status updates) can flow.
**Do this instead:** The bridge's `canUseTool` returns a Promise that resolves when the gateway sends back a `respondToPermission` command. Meanwhile, the bridge can still emit other messages (like heartbeats or status) on stdout.

## Integration Points

### External Services

| Service | Integration Pattern | Notes |
|---------|---------------------|-------|
| Claude Code (via SDK) | Node.js SDK bridge spawned per session | SDK handles all Claude Code lifecycle internally |
| Git | Direct CLI invocation (`git status --porcelain`) from Go | No library needed -- shell out to `git` binary |
| File System | Go `os` package for directory listing, file reading | Use `filepath.Walk` or `fs.WalkDir` for tree |
| SQLite | `mattn/go-sqlite3` (CGO) or `modernc.org/sqlite` (pure Go) | Pure Go preferred for easier cross-compilation |

### Internal Boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| Go Gateway <-> SDK Bridge | stdin/stdout JSON Lines | One bridge process per session. Go manages process lifecycle via `os/exec`. |
| Go Gateway <-> Frontend | REST (HTTP/JSON) + WebSocket | Auth token required. WS auth via query param on upgrade. |
| Component Library <-> Host App | React props + Zustand stores | Host app provides gateway URL. Components handle connection internally. |
| sdk-bridge <-> components | Shared TypeScript types (npm workspace) | Message type definitions shared at build time, not runtime. |

## Authentication Pattern

**Confidence: MEDIUM (based on established WebSocket auth patterns)**

For LAN access with token auth:

1. **Token generation:** Gateway generates a random token on first start, displays it in console. Optionally configurable via env var or config file.
2. **REST auth:** `Authorization: Bearer <token>` header on all REST requests.
3. **WebSocket auth:** Token passed as query parameter on upgrade: `/api/ws?token=<token>`. Validated during HTTP upgrade before WebSocket handshake completes. This is the standard pattern because browsers' WebSocket API doesn't support custom headers.
4. **Token storage:** Frontend stores token in localStorage after initial entry.

Why not first-message auth: Upgrading the connection before auth wastes server resources and complicates the hub's client lifecycle.

## Build Order (Dependency Chain)

The following build order respects component dependencies:

```
Phase 1: Foundation
  ├── IPC Protocol types (shared TypeScript types for message formats)
  ├── SDK Bridge (Node.js) -- can be tested standalone with Claude Code
  └── Go Gateway skeleton (Gin server, health endpoint)

Phase 2: Core Pipeline
  ├── Session Manager (spawn/stop bridge processes)
  ├── WebSocket Hub (connection management, subscribe/unsubscribe)
  └── REST API (session CRUD)
  [Milestone: can create session via REST, send message via WS, see streaming response]

Phase 3: Features
  ├── Permission flow (canUseTool -> WS -> user -> WS -> bridge)
  ├── File/Git service (directory tree, file content, git status)
  ├── Auth middleware (token generation, validation)
  └── SQLite persistence (session config, preferences)

Phase 4: Component Library
  ├── core/ (connection manager, Zustand stores, event types)
  ├── ChatPanel (message list with virtual scrolling, input, markdown)
  ├── PermissionDialog
  ├── SessionManager (list, create, stop)
  ├── FileBrowser (tree, viewer, change indicators)
  └── CommandPanel

Phase 5: Integration
  ├── Vite library mode build (UMD + ESM output)
  ├── Example app
  └── End-to-end testing
```

**Why this order:**
- Phase 1 establishes the critical IPC contract. Everything else depends on it.
- Phase 2 proves the core pipeline works end-to-end before adding features.
- Phase 3 adds gateway features that the component library will consume.
- Phase 4 builds the component library against a working gateway.
- Phase 5 packages everything for distribution.

**Key dependency:** The IPC protocol types (Phase 1) are shared between `sdk-bridge` and `components`. Define them first in a shared location so both packages can import them.

## Sources

- Claude Agent SDK official documentation: https://platform.claude.com/docs/en/agent-sdk/overview (HIGH confidence -- verified)
- Claude Agent SDK sessions: https://platform.claude.com/docs/en/agent-sdk/sessions (HIGH confidence -- verified)
- Claude Agent SDK permissions: https://platform.claude.com/docs/en/agent-sdk/permissions (HIGH confidence -- verified)
- coder/websocket (formerly nhooyr/websocket): https://pkg.go.dev/github.com/coder/websocket (HIGH confidence -- official pkg.go.dev)
- gorilla/websocket: https://github.com/gorilla/websocket (HIGH confidence -- official repo)
- Go os/exec package: https://pkg.go.dev/os/exec (HIGH confidence -- Go stdlib docs)
- fsnotify: https://github.com/fsnotify/fsnotify (HIGH confidence -- official repo)
- Vite library mode: https://vite.dev/guide/build.html (HIGH confidence -- official docs)
- Zustand: https://github.com/pmndrs/zustand (HIGH confidence -- official repo)
- Gin framework: https://github.com/gin-gonic/gin (HIGH confidence -- official repo)
- mattn/go-sqlite3: https://github.com/mattn/go-sqlite3 (HIGH confidence -- official repo)
- WebSocket authentication patterns: https://websockets.readthedocs.io/en/stable/topics/authentication.html (MEDIUM confidence -- authoritative but Python-focused)

---
*Architecture research for: Claude Code Web Controller*
*Researched: 2026-02-11*
