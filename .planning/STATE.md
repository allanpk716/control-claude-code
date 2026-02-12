# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-02-11)

**Core value:** 将 Claude Code 从终端解放到 Web 端，通过标准化网关+可嵌入组件让任何 Web 应用集成 AI 编程交互能力
**Current focus:** Phase 6 — Streaming Renderer & Virtual Scroll

## Current Position

Phase: 6 of 10 (Streaming Renderer & Virtual Scroll) - In Progress
Plan: 01 of 3 complete
Status: Plan 06-01 complete
Last activity: 2026-02-12 - Completed 06-01-PLAN.md

Progress: [████████████░] 80%

## Performance Metrics

**Velocity:**
- Total plans completed: 26
- Average duration: 6.1 min
- Total execution time: 2.7 hours

**By Phase:**

| Phase | Plans | Complete | Total | Avg/Plan |
|-------|-------|----------|-------|----------|
| 01    | 5     | 5        | 5     | 10.2 min |
| 02    | 4     | 4        | 4     | 3.5 min  |
| 03    | 7     | 7        | 7     | 4.4 min  |
| 04    | 2     | 2        | 2     | 6.5 min  |
| 05    | 3     | 3        | 3     | 8.3 min  |
| 06    | 1     | 1        | 3     | 4.4 min  |

**Recent Trend:**
- Last 3 plans: 05-03 (12 min), 06-01 (4 min)
- Trend: Phase 6 in progress, streaming renderer foundation complete

*Updated after each plan completion*

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- [Roadmap]: 10 phases derived from 46 requirements — backend phases 1-4, frontend phases 5-10
- [Roadmap]: Streaming renderer + virtual scroll (Phase 6) separated from Chat UI (Phase 7) — architecture before features
- [Roadmap]: UMD/ESM packaging deferred to Phase 10 — needs all components built first, but LIB-04 (core/UI separation) addressed in Phase 5
- [01-01]: Go module path derived from git remote: github.com/allanpk716/control-claude-code/gateway
- [01-01]: Default config values: 127.0.0.1:8080, 5 max sessions, 30s timeouts, 30min idle timeout
- [01-01]: Health check interval: 30 seconds (following research recommendation)
- [01-01]: JSON Lines buffer: 10MB scanner buffer (research pitfall #2)
- [01-01]: Node.js minimum: v18.0.0 (SDK requirement)
- [01-02]: ES Module configuration ("type": "module") for SDK compatibility
- [01-02]: Permission timeout: 5 minutes (300000ms) for user response
- [01-02]: SDK's SDKUserMessage type used directly for correct message structure
- [01-04]: CREATE_BREAKAWAY_FROM_JOB on Windows to allow Job Object assignment
- [01-04]: Job Object ERROR_ACCESS_DENIED handled gracefully - process managed by manual termination
- [01-04]: Unique temp directory per extraction using os.MkdirTemp with cc-bridge-* prefix
- [01-04]: Force-kill fallback after graceful timeout to prevent hangs
- [01-05]: Event subscriber pattern (pub/sub) for multi-client WebSocket support
- [01-05]: Store interface defined in session package to break circular dependency
- [01-05]: StoredSession type alias for cross-package interface compatibility
- [01-05]: Session.Info() returns value not pointer to avoid race conditions
- [02-01]: Using chi v5 for HTTP routing - lightweight, idiomatic Go, excellent middleware support
- [02-01]: RFC 7807 style error responses with application/problem+json content type
- [02-02]: Response wrapper {"data": ...} for consistent success responses
- [02-02]: Middleware stack: RequestID → RealIP → Logger → Recoverer → CleanPath → 60s Timeout
- [02-02]: Default pagination: page=1, limit=20 (max 100)
- [02-03]: HTTP server integrated in main.go with graceful shutdown (server 30s timeout, then manager)
- [02-03]: FS query V1 basic: file info + directory listing, no recursion/symlinks/permissions (deferred)
- [02-03]: camelCase JSON fields for all API structs (toolUseId, sessionId, createdAt, etc.)
- [02-03]: Permission endpoints return 404 SESSION_NOT_FOUND, 409 SESSION_NOT_RUNNING for state errors
- [02-04]: Session restore from SQLite on gateway startup - sessions in stopped state persist
- [02-04]: StopSession keeps session in map (stopped state); DeleteSession fully removes session
- [02-04]: Restore failure is non-blocking - gateway continues startup with warning
- [03-01]: UUID v4 for WebSocket message and client IDs
- [03-01]: camelCase JSON tags for WebSocket message payloads (toolUseId, messageId)
- [03-01]: WebSocket-level PingMessage (not application-level ping) for connection health
- [03-01]: Non-blocking Send() drops messages on full channel to prevent Hub blocking
- [03-01]: readPump/writePump pattern for concurrent-safe WebSocket (single reader/writer constraint)
- [03-02]: WSHub interface in session package to avoid circular dependency with ws package
- [03-02]: Hub.Register accepts interface{} to satisfy WSHub interface contract
- [03-02]: GetOrCreateWSHub in SessionManager for lazy Hub creation with factory pattern
- [03-02]: Non-blocking channel send in Broadcast to prevent slow clients from blocking
- [03-04]: Unlimited message queue storage until reconnect or session ends (per CONTEXT.md)
- [03-04]: Sync basis: message ID; sync order: strictly guaranteed
- [03-04]: Sync pacing bounds: 50ms minimum (UI stability), 500ms maximum (sync performance)
- [03-05]: Application-level heartbeat: 30s interval, 10s timeout, 3 consecutive failures = disconnect
- [03-05]: MessageRouter pattern with handler map and callback injection for session integration
- [03-05]: User messages broadcast to all clients with sourceClientId field (per CONTEXT.md)
- [03-06]: MessageRouter created inside Hub factory with session callbacks (sendMessageToSession, approvePermission)
- [03-07]: Goroutine-based sync pacing with SyncMessagesWithPacing for typewriter experience
- [04-01]: JWT tokens are permanent (no expiration) for simplicity
- [04-01]: Keys stored in SQLite for single-instance deployment
- [04-01]: Key rotation is manual only via API
- [04-01]: 32-byte (256-bit) keys for HS256 algorithm
- [04-01]: kid header in JWT for key rotation support
- [04-02]: WebSocket token via query parameter ?token=xxx (browser limitation)
- [04-02]: Shared rate limiter between HTTP and WebSocket for unified security
- [04-02]: Auth routes bypass auth middleware (localhost check is sufficient)
- [04-02]: RequiresAuth() based on bind address (127.0.0.1/::1/localhost = no auth)
- [04-02]: Rate limit: 3 failures / 1 minute window, configurable lockout duration
- [05-01]: npm workspaces for monorepo (Node.js built-in, no extra tooling)
- [05-01]: Strictest TypeScript configuration (noUncheckedIndexedAccess, exactOptionalPropertyTypes)
- [05-01]: All 13 WebSocket message types defined with camelCase matching backend JSON
- [05-01]: Vite proxy configuration for /api and /ws to avoid CORS
- [05-01]: Zustand for state management
- [05-02]: ConnectionStatus has 4 states: connecting, connected, disconnected, reconnecting
- [05-02]: Exponential backoff: 1s -> 2s -> 4s -> 8s -> 16s -> 30s (capped)
- [05-02]: Jitter: ±10% to prevent thundering herd
- [05-02]: Connection timeout: 10 seconds (configurable)
- [05-02]: Heartbeat: respond to server ping with pong
- [05-03]: Zustand slices pattern for modular state management
- [05-03]: Unified reset function overrides individual slice resets
- [05-03]: Devtools enabled only in development mode via import.meta.env.DEV
- [05-03]: Store-to-manager connection via event subscription
- [06-01]: react-markdown over streamdown per CONTEXT.md LOCKED decision
- [06-01]: MathJax via better-react-mathjax for complex LaTeX support (not KaTeX)
- [06-01]: Shiki dual-theme with github-light/github-dark via CSS variables
- [06-01]: Block-level memoization using paragraph boundary split
- [06-01]: remarkMath for math syntax parsing, MathJax for rendering

### Pending Todos

None

### Blockers/Concerns

None

## Session Continuity

Last session: 2026-02-12
Current activity: Phase 6 (Streaming Renderer & Virtual Scroll) - Plan 01 complete
Resume file: None
Next plan: 06-02-PLAN.md (Message Streaming State Management)
