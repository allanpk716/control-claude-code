# Roadmap: Claude Code Web Controller

## Overview

This roadmap delivers a Go gateway + React component library that brings Claude Code from the terminal to the web. The journey starts with cross-platform process management and CLI interaction, builds up real-time WebSocket communication, then layers a high-performance frontend with virtual scrolling and incremental streaming — the architecture choices that prevent the long-conversation lag that plagued HAPI. Ten phases, each delivering a coherent, verifiable capability.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Gateway Foundation** - Go project scaffold, cross-platform process manager, Claude Code CLI interaction
- [x] **Phase 2: REST API & Persistence** - Session lifecycle endpoints and SQLite storage
- [x] **Phase 3: WebSocket Communication** - Bidirectional real-time channel with heartbeat, state machine, backpressure
- [x] **Phase 4: Authentication & Security** - Token auth spanning REST and WebSocket, network binding config
- [x] **Phase 5: Frontend Scaffold & Connection Layer** - Vite library mode, Zustand stores, WebSocket connection manager
- [x] **Phase 6: Streaming Renderer & Virtual Scroll** - Incremental markdown rendering and virtualized message list
- [x] **Phase 7: Chat Interface** - Message input, conversation history, code highlighting
- [x] **Phase 8: Permission System** - Permission request UI and mode switching, wired to gateway
- [x] **Phase 9: Command Execution & Slash Commands** - Shell command UI, slash command discovery, autocomplete
- [x] **Phase 10: Session Management & Packaging** - Session list UI, UMD/ESM build, CSS isolation, integration verification
- [x] **Phase 11: WebSocket Connection Fix** - Fix frontend-backend WebSocket URL path mismatch (Gap Closure)
- [x] **Phase 12: Command & Session Integration Fix** - Connect command execution, FIFO queue, and session restart API (Gap Closure)

## Phase Details

### Phase 1: Gateway Foundation
**Goal**: A running Go gateway that can start, stop, and monitor Claude Code child processes across Windows and Unix
**Depends on**: Nothing (first phase)
**Requirements**: GW-01, GW-02, GW-03, GW-04, GW-05, GW-06
**Success Criteria** (what must be TRUE):
  1. User can start the gateway and it launches a Claude Code process in a specified project directory
  2. User can stop a running Claude Code process through the gateway without leaving zombie/orphan processes
  3. User can see the current status of each managed process (running, stopped, error)
  4. Gateway automatically detects a crashed Claude Code process and transitions it to error state, allowing user to decide whether to restart
  5. Multiple Claude Code processes can run simultaneously, each in its own project directory
**Plans:** 5 plans

Plans:
- [x] 01-01-PLAN.md — Monorepo scaffold, Go project, YAML config, protocol codec
- [x] 01-02-PLAN.md — Node.js SDK Bridge (Claude Agent SDK wrapper)
- [x] 01-03-PLAN.md — Session state machine (TDD, 6-state FSM)
- [x] 01-04-PLAN.md — Cross-platform process management + bridge embedding
- [x] 01-05-PLAN.md — Session manager, SQLite store, gateway integration

### Phase 2: REST API & Persistence
**Goal**: External clients can manage sessions and query state through HTTP endpoints, with configuration persisted in SQLite
**Depends on**: Phase 1
**Requirements**: API-01, API-02, API-03, API-04, API-06, DB-01, DB-02
**Success Criteria** (what must be TRUE):
  1. Client can create a new session via POST request and get back a session ID
  2. Client can list all sessions with their current status via GET request
  3. Client can terminate a session via DELETE request and the underlying process is cleaned up
  4. Session configuration and user preferences survive gateway restart (persisted in SQLite)
  5. Client can query basic file system information for a session's working directory
**Plans:** 4 plans

Plans:
- [x] 02-01-PLAN.md — HTTP API foundation with chi router, response helpers, and route registration
- [x] 02-02-PLAN.md — Session CRUD handlers (create, list, get, delete) with table-driven tests
- [x] 02-03-PLAN.md — Permission/FS handlers + HTTP server integration with graceful shutdown
- [ ] 02-04-PLAN.md — Session restoration from SQLite on gateway startup (gap closure)

### Phase 3: WebSocket Communication
**Goal**: Clients have a reliable, real-time bidirectional channel to each session with automatic reconnection and no silent failures
**Depends on**: Phase 2
**Requirements**: WS-01, WS-02, WS-03, WS-04, WS-05, WS-06, WS-07, WS-08, WS-09
**Success Criteria** (what must be TRUE):
  1. Client can open a WebSocket connection to a session and send a message that reaches Claude Code
  2. AI responses stream back to the client in real-time as they are generated (not buffered)
  3. Process state changes, permission requests, and command output push to the client without polling
  4. If the network silently drops, both sides detect it within the heartbeat interval
  5. Client that disconnects and reconnects picks up the session without losing context
**Plans:** 7 plans (5 core + 2 gap closure)

Plans:
- [x] 03-01-PLAN.md — WebSocket message protocol and client readPump/writePump pattern
- [x] 03-02-PLAN.md — Per-Session Hub and WebSocket HTTP upgrade handler
- [x] 03-03-PLAN.md — Upstream bridge (bridge events to WebSocket broadcast)
- [x] 03-04-PLAN.md — Message queue for disconnection recovery and sync pacing
- [x] 03-05-PLAN.md — Downstream bridge, heartbeat mechanism, client message handling
- [x] 03-06-PLAN.md — Connect MessageRouter to Hub with session callbacks (gap closure)
- [x] 03-07-PLAN.md — Apply sync pacing in handleSyncRequest (gap closure)

Note: Command output streaming (WS-07) message type is defined but actual implementation is deferred to Phase 9.

### Phase 4: Authentication & Security
**Goal**: All gateway endpoints are protected by token authentication, with configurable network binding for LAN access
**Depends on**: Phase 2, Phase 3
**Requirements**: SEC-01, SEC-02, SEC-03
**Success Criteria** (what must be TRUE):
  1. Requests without a valid token are rejected with 401 on both REST and WebSocket endpoints
  2. Gateway binds to localhost by default and can be configured to bind to a LAN address
  3. WebSocket upgrade requests require token validation before the connection is established
**Plans:** 2 plans

Plans:
- [x] 04-01-PLAN.md — JWT service, key management, config and database schema for auth
- [x] 04-02-PLAN.md — HTTP/WS authentication middleware, rate limiting, token API, integration

### Phase 5: Frontend Scaffold & Connection Layer
**Goal**: A React component library project with working WebSocket connection manager and state stores that can connect to the gateway
**Depends on**: Phase 3
**Requirements**: LIB-02, LIB-03, LIB-04
**Success Criteria** (what must be TRUE):
  1. Frontend library project builds successfully with Vite in development mode
  2. Connection manager establishes a WebSocket connection to the gateway and reflects connection state (connecting, connected, disconnected, reconnecting)
  3. Zustand stores receive and hold gateway messages without requiring a React Provider wrapper
  4. Core layer (connection manager, stores) is importable independently from UI components
**Plans:** 3 plans

Plans:
- [x] 05-01-PLAN.md — Vite + React project scaffold, monorepo structure, dev server with gateway proxy
- [x] 05-02-PLAN.md — WebSocket connection manager (connect, reconnect, heartbeat client, state machine)
- [x] 05-03-PLAN.md — Zustand store architecture with slices (connection, session, messages, permissions)

### Phase 6: Streaming Renderer & Virtual Scroll
**Goal**: Messages render incrementally during streaming without re-parsing completed content, and hundreds of messages scroll smoothly via virtualization
**Depends on**: Phase 5
**Requirements**: CHAT-02, CHAT-06, CHAT-07
**Success Criteria** (what must be TRUE):
  1. During AI streaming, only the new content chunk is parsed and appended — previously rendered markdown is untouched
  2. A conversation with 500+ messages scrolls at 60fps with no visible jank
  3. Scrolling to the bottom during active streaming keeps up with new content without fighting the user
**Plans:** 3 plans

Plans:
- [x] 06-01-PLAN.md — Streaming markdown renderer with react-markdown, Shiki syntax highlighting, MathJax, copy button
- [x] 06-02-PLAN.md — Virtualized message list with React Virtuoso, collapsible long messages
- [x] 06-03-PLAN.md — Auto-scroll behavior with use-stick-to-bottom, scroll-to-bottom button, store integration

### Phase 7: Chat Interface
**Goal**: Users can have a full conversation with Claude Code through the web — send messages, see streaming replies with formatted markdown and highlighted code
**Depends on**: Phase 6
**Requirements**: CHAT-01, CHAT-03, CHAT-04, CHAT-05
**Success Criteria** (what must be TRUE):
  1. User can type a message and send it to Claude Code, seeing it appear in the conversation
  2. AI replies render with proper markdown formatting (headings, lists, bold, links, tables)
  3. Code blocks display with syntax highlighting appropriate to the language
  4. Conversation clearly distinguishes user messages from AI replies with visual differentiation
  5. Code block syntax highlighting loads lazily — languages not in viewport don't trigger highlight computation
**Plans:** 4 plans

Plans:
- [x] 07-01-PLAN.md — ChatInput component with auto-expand, resize, formatting toolbar, draft persistence
- [x] 07-02-PLAN.md — Stop generation mechanism with confirmation dialog, toast notifications, network status
- [x] 07-03-PLAN.md — MessageItem enhancement with hover actions, status indicators, streaming animation
- [x] 07-04-PLAN.md — ChatInterface integration connecting all components to store and connection manager

### Phase 8: Permission System
**Goal**: Users see permission requests from Claude Code in real-time and can approve, reject, or switch permission modes — decisions flow back to the gateway
**Depends on**: Phase 5, Phase 7
**Requirements**: PERM-01, PERM-02, PERM-03
**Success Criteria** (what must be TRUE):
  1. When Claude Code requests permission, an embedded card appears showing what operation is being requested (tool name, target path, risk level)
  2. User can approve or reject each permission request and the decision reaches Claude Code within seconds
  3. User can switch between permission modes (bypassPermissions, ask) and the mode persists across sessions
**Plans:** 4 plans

Plans:
- [x] 08-01-PLAN.md — Backend API and Store extension (SetPermissionMode REST API, permissionsSlice update)
- [x] 08-02-PLAN.md — PermissionRequestCard component and usePermissionDecision hook
- [x] 08-03-PLAN.md — PermissionModeSelector component and usePermissionMode hook with Radix UI dropdown
- [x] 08-04-PLAN.md — ChatInterface integration with footerSlot and Ctrl+P shortcut

### Phase 9: Command Execution & Slash Commands
**Goal**: Users can execute shell commands in the session's working directory with live output, and discover/autocomplete Claude Code slash commands
**Depends on**: Phase 5, Phase 7
**Requirements**: CMD-01, CMD-02, CMD-03, CMD-04, CMD-05, API-05
**Success Criteria** (what must be TRUE):
  1. User can type a shell command and see its output stream in real-time
  2. User can see running commands and terminate them mid-execution
  3. Typing "/" in the input shows a list of available Claude Code slash commands
  4. Selecting a slash command from the autocomplete list inserts it into the input
  5. Slash command list is fetched from the gateway and reflects what Claude Code actually supports
**Plans:** 6 plans (4 core + 2 gap closure)

Plans:
- [x] 09-01-PLAN.md — Command output component with ANSI formatting and real-time display
- [x] 09-02-PLAN.md — Commands state slice, MessageItem extension, command history hook
- [x] 09-03-PLAN.md — Gateway slash-commands API and useSlashCommands hook
- [x] 09-04-PLAN.md — SlashCommandMenu component with fuzzy matching and ChatInput integration
- [x] 09-05-PLAN.md — Shell command execution with cmd.exe on Windows (gap closure)
- [x] 09-06-PLAN.md — Command output in message list (gap closure)

### Phase 10: Session Management & Packaging
**Goal**: Users can manage multiple sessions through the UI, and the entire component library is packaged as UMD/ESM with isolated styles ready for third-party integration
**Depends on**: Phase 7, Phase 8, Phase 9
**Requirements**: SESS-01, SESS-02, SESS-03, SESS-04, LIB-01, LIB-05
**Success Criteria** (what must be TRUE):
  1. User can see all sessions in a list with real-time status indicators (running, stopped, error, restarting)
  2. User can create a new session by specifying a working directory, and start/stop sessions from the UI
  3. Component library builds as both UMD and ESM bundles with React externalized
  4. Library CSS is scoped/namespaced and does not leak styles into or absorb styles from the host application
  5. A third-party React app can import the library, render the chat component, and connect to a running gateway
**Plans:** 6 plans

Plans:
- [x] 10-01-PLAN.md — Session list components (SessionList, SessionItem, SessionStatusBadge, EmptySessionState)
- [x] 10-02-PLAN.md — Session creation form with DirectoryPicker (showDirectoryPicker + fallback)
- [x] 10-03-PLAN.md — useSessions hook for session CRUD operations via REST API
- [x] 10-04-PLAN.md — Vite library mode UMD + ESM configuration, React externalized
- [x] 10-05-PLAN.md — CSS Modules + themes.css for style isolation
- [x] 10-06-PLAN.md — Integration smoke test (third-party app import verification)

### Phase 11: WebSocket Connection Fix
**Goal**: Fix the WebSocket URL path mismatch between frontend and backend to restore real-time communication
**Depends on**: Phase 5, Phase 3
**Gap Closure**: WS-01, WebSocket connection flow, chat interaction flow, permission decision flow
**Success Criteria** (what must be TRUE):
  1. Frontend constructs WebSocket URL that matches backend route: `/api/v1/sessions/{id}/ws`
  2. WebSocket connection establishes successfully when user opens chat interface
  3. Real-time AI responses, permission requests, and command output flow through WebSocket
  4. Connection state (connecting, connected, disconnected, reconnecting) reflects actual connection status
**Plans:** 1 plan

Plans:
- [x] 11-01-PLAN.md — Fix ConnectionManager WebSocket URL construction to match backend route

### Phase 12: Command & Session Integration Fix
**Goal**: Connect command execution callbacks to CommandExecutor, implement FIFO command queue, and wire session restart to backend API
**Depends on**: Phase 9, Phase 10, Phase 2
**Gap Closure**: CMD-01, CMD-02, CMD-03, SESS-03, command execution flow, session restart flow
**Success Criteria** (what must be TRUE):
  1. User can execute shell commands in session working directory and see real-time output
  2. User can terminate running commands mid-execution
  3. When a command is running, new commands are added to a FIFO queue
  4. User can see queued commands and cancel them before execution
  5. User can restart a stopped session from the UI and the session restarts with clean state
  6. Session restart terminates running commands and clears command history
  7. Command execution chain is complete: MessageRouter → Session → CommandExecutor
**Plans:** 4 plans

Plans:
- [x] 12-01-PLAN.md — Connect MessageRouter command callbacks to Session methods
- [x] 12-02-PLAN.md — Integrate CommandExecutor with FIFO command queue management
- [x] 12-03-PLAN.md — Wire session restart API with command termination and history clearing
- [x] 12-04-PLAN.md — Frontend CommandQueue UI component with cancel functionality

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 → 9 → 10 → 11 → 12

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Gateway Foundation | 5/5 | Complete | 2026-02-11 |
| 2. REST API & Persistence | 4/4 | Complete | 2026-02-12 |
| 3. WebSocket Communication | 7/7 | Complete | 2026-02-12 |
| 4. Authentication & Security | 2/2 | Complete | 2026-02-12 |
| 5. Frontend Scaffold & Connection Layer | 3/3 | Complete | 2026-02-12 |
| 6. Streaming Renderer & Virtual Scroll | 3/3 | Complete | 2026-02-12 |
| 7. Chat Interface | 4/4 | Complete | 2026-02-12 |
| 8. Permission System | 4/4 | Complete | 2026-02-13 |
| 9. Command Execution & Slash Commands | 6/6 | Complete | 2026-02-13 |
| 10. Session Management & Packaging | 6/6 | Complete | 2026-02-14 |
| 11. WebSocket Connection Fix | 1/1 | Complete | 2026-02-14 |
| 12. Command & Session Integration Fix | 4/4 | Complete | 2026-02-15 |

---
*Roadmap created: 2026-02-11*
*Last updated: 2026-02-15 (Phase 12 complete - all phases done)*
