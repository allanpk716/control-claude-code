# Pitfalls Research

**Domain:** AI Coding Assistant Web Gateway & Component Library (Claude Code Web Controller)
**Researched:** 2026-02-11
**Confidence:** HIGH (based on official Go/React documentation, library source analysis, and known production patterns)

## Critical Pitfalls

### Pitfall 1: Markdown Re-parse Storm on Streaming Content (The HAPI Problem)

**What goes wrong:**
Every streaming token (sometimes arriving 10-50 times per second) triggers a full markdown AST re-parse and React reconciliation of the entire message. With react-markdown, each update rebuilds the unified syntax tree from scratch. In a conversation with 200+ messages, each containing code blocks, this means:
- Full markdown parse on every token arrival
- React diffing the entire virtualized + non-virtualized DOM
- Syntax highlighter re-running on every code block in the active message
- Accumulated closure references from streaming callbacks never getting GC'd

This is almost certainly what makes HAPI unusable on long conversations. It's not just "DOM bloat" — it's the compounding cost of re-parsing markdown * re-highlighting code * re-rendering React tree, multiplied by token frequency.

**Why it happens:**
Developers treat streaming AI responses like static content: `setMessage(prev + newToken)` → pass entire string to `<ReactMarkdown>`. This is the naive approach and it works fine for short conversations. The cost is O(totalTokens * messageLength * numCodeBlocks) per render cycle, which grows quadratically as messages get longer.

**How to avoid:**
1. Only re-render the message currently being streamed — completed messages are immutable, wrap them in `React.memo` with a stable key
2. For the active streaming message, debounce markdown parsing (batch tokens, parse every 50-100ms, not every token)
3. Use incremental markdown parsing: maintain a parsed AST and only re-parse the delta (the new tokens appended), not the entire message. Libraries like `mdast-util-from-markdown` support this pattern
4. Defer syntax highlighting: don't highlight code blocks until the message is complete or the code block's closing fence is detected. Show plain monospace text during streaming
5. Separate the "streaming buffer" (raw text accumulator) from the "rendered content" (parsed markdown). The buffer updates on every token; the rendered content updates on a throttled schedule

**Warning signs:**
- React DevTools Profiler shows >16ms render times on message updates
- CPU usage spikes during streaming responses
- Scrolling becomes janky while AI is responding
- Memory usage climbs steadily during a conversation and never drops
- `performance.measure()` on markdown parse shows >5ms per parse

**Phase to address:**
Phase 1 (Foundation) — This must be an architectural decision from day one. Retrofitting incremental rendering onto a naive implementation requires rewriting the entire message rendering pipeline.

---

### Pitfall 2: Zombie Process Trees on Subprocess Termination

**What goes wrong:**
`exec.CommandContext` in Go calls `os.Process.Kill` which sends SIGKILL (Unix) or `TerminateProcess` (Windows) to the direct child process only. Claude Code itself may spawn child processes (language servers, shell commands, file watchers). When you kill the Claude Code process, its children become orphans — still running, still consuming resources, potentially still holding file locks.

On Windows this is especially severe: `TerminateProcess` has no concept of process groups by default. On Linux/macOS, SIGKILL cannot be caught or forwarded to children.

**Why it happens:**
Go's `exec.Command` does not create a process group by default. Developers test with simple commands (`echo`, `ls`) that have no children, so the problem never surfaces during development. It only appears in production when Claude Code spawns complex subprocess trees.

**How to avoid:**
1. On Linux/macOS: Set `cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}` to create a new process group. Kill the entire group with `syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)` (negative PID = process group)
2. On Windows: Set `cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}` and use Windows Job Objects to track and terminate the entire process tree
3. Implement a two-phase shutdown: SIGTERM first (allow graceful cleanup), then SIGKILL after timeout via `cmd.WaitDelay`
4. Maintain a process registry: track all spawned PIDs, periodically audit for orphans, clean up on gateway shutdown
5. Use `cmd.Cancel` to customize the cancellation behavior:
```go
cmd.Cancel = func() error {
    // Send SIGTERM to process group, not just the process
    return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}
cmd.WaitDelay = 5 * time.Second // Force kill after 5s
```

**Warning signs:**
- `ps aux | grep claude` shows processes after session termination
- File locks persist after session ends (can't delete project files)
- Memory/CPU usage grows over time even with no active sessions
- Port conflicts when restarting sessions (child process still bound)

**Phase to address:**
Phase 1 (Foundation) — Process lifecycle is the core of the gateway. Must be correct from the start, with platform-specific implementations behind a clean interface.

---

### Pitfall 3: WebSocket Connection State Desynchronization

**What goes wrong:**
The client thinks the connection is alive but the server has already cleaned up the session (or vice versa). This manifests as:
- User types a message, it appears to send, but nothing happens
- Reconnection creates a new session but the UI still shows the old conversation
- Multiple WebSocket connections accumulate (tab backgrounded, reconnect on focus, old connection not closed)
- Event listeners from previous connections fire on the new connection, causing ghost updates

**Why it happens:**
WebSocket connections die silently. TCP keepalive defaults are too long (often 2+ hours). Browser tabs get suspended, mobile networks switch, proxies timeout. The gorilla/websocket library requires active reading to detect close frames — if the read loop stalls, the connection appears alive but is actually dead. On the client side, `onclose` doesn't fire reliably on network drops (only on clean closes).

**How to avoid:**
1. Implement application-level heartbeat: server sends ping every 15-30s, client must pong within 5s. No pong = connection dead, trigger cleanup
2. Client-side: maintain a single connection manager (singleton). On reconnect, explicitly close the old WebSocket, remove all event listeners, then create new connection
3. Use a connection ID protocol: server assigns a connection ID on handshake, client sends it on reconnect. Server can then resume or reject based on session state
4. Implement an outbound message queue on the client: messages sent during reconnection are queued and replayed after connection is re-established
5. Server-side: use gorilla/websocket's `SetPongHandler` and `SetReadDeadline` together:
```go
conn.SetReadDeadline(time.Now().Add(pongWait))
conn.SetPongHandler(func(string) error {
    conn.SetReadDeadline(time.Now().Add(pongWait))
    return nil
})
```

**Warning signs:**
- Users report "messages disappear" or "nothing happens when I send"
- Server logs show increasing connection count over time
- Memory usage grows proportional to total connections ever created (not active connections)
- Client console shows multiple WebSocket `onmessage` handlers firing

**Phase to address:**
Phase 2 (WebSocket layer) — Must be designed as a proper state machine with explicit states: CONNECTING, CONNECTED, RECONNECTING, DISCONNECTED. Not an afterthought bolted onto a simple WebSocket wrapper.

---

### Pitfall 4: Memory Leaks from Accumulated Event Listeners and Closures

**What goes wrong:**
Each WebSocket message handler, each streaming callback, each React effect cleanup that doesn't run — these accumulate closures that reference large objects (message history, DOM nodes, parsed ASTs). Over a multi-hour coding session with dozens of conversations, memory grows from 100MB to 2GB+. The page becomes unresponsive, GC pauses become visible, and eventually the tab crashes.

**Why it happens:**
Three compounding sources:
1. WebSocket `onmessage` handlers that capture the entire message array in closure scope. Each reconnection adds a new handler without removing the old one
2. React `useEffect` cleanup functions that don't run because the component never unmounts (it's always visible in a chat app). Streaming subscriptions, timers, and event listeners accumulate
3. Syntax highlighter instances that cache parsed token arrays. With hundreds of code blocks, this cache grows unbounded

**How to avoid:**
1. Use a single message dispatch function (not inline closures) for WebSocket handlers. The dispatch function reads from a ref, not a closure-captured variable
2. Implement explicit cleanup in the WebSocket manager: `removeAllListeners()` on disconnect, verified with a listener count assertion
3. For streaming: use `AbortController` pattern — each stream gets a controller, abort previous before starting new
4. Completed messages should store pre-rendered HTML (or a serialized AST), not raw markdown that gets re-parsed. This eliminates the need for markdown parser instances to stay in memory
5. Implement a memory budget: monitor `performance.memory` (Chrome) and trigger cleanup (evict off-screen message renders, clear syntax highlight caches) when approaching threshold
6. Use WeakRef or WeakMap for caches that reference DOM nodes or large objects

**Warning signs:**
- Chrome DevTools Memory tab shows "Detached DOM tree" entries growing
- Heap snapshots show increasing "Closure" count over time
- `performance.memory.usedJSHeapSize` trends upward without plateau
- Users report "it was fine this morning but now it's slow"

**Phase to address:**
Phase 2-3 — Design the cleanup architecture in Phase 2 (WebSocket + streaming), enforce it in Phase 3 (component library). Add memory monitoring in Phase 4 (polish).

---

### Pitfall 5: Cross-Platform Process Management Divergence

**What goes wrong:**
Code that works perfectly on macOS during development fails on Windows in production (or vice versa). Specific failure modes:
- `syscall.Kill(-pid, SIGTERM)` doesn't exist on Windows — compilation fails
- Windows batch files need `cmd.exe /C` wrapping; Unix doesn't
- Path separators in subprocess arguments (`/` vs `\`)
- Environment variable expansion (`$VAR` vs `%VAR%`)
- Claude Code itself may behave differently across platforms (different shell, different file paths)
- `SysProcAttr` fields are completely different between platforms (Setpgid on Unix, CreationFlags on Windows)

**Why it happens:**
Go's `os/exec` package abstracts away some platform differences but `SysProcAttr` is explicitly platform-specific. Developers typically develop on one platform and discover issues on others late. The Go compiler won't catch runtime platform differences — `syscall.Kill` compiles on all platforms but the negative-PID process group trick is Unix-only.

**How to avoid:**
1. Create a `process` package with platform-specific implementations behind a common interface:
```go
type ProcessManager interface {
    Start(ctx context.Context, cmd string, args []string, dir string) (Session, error)
    Stop(session Session, graceful bool) error
    IsRunning(session Session) bool
}
```
2. Use build tags (`//go:build windows`, `//go:build !windows`) for platform-specific code from day one
3. On Windows, use Job Objects (via `golang.org/x/sys/windows`) to manage process trees — this is the only reliable way to kill a process tree on Windows
4. CI must run tests on all three platforms (GitHub Actions supports windows-latest, macos-latest, ubuntu-latest)
5. Never use `syscall` directly for cross-platform code — use `golang.org/x/sys/unix` and `golang.org/x/sys/windows` which provide typed, platform-appropriate APIs

**Warning signs:**
- Any direct `syscall.Kill` or `syscall.SysProcAttr` usage without build tags
- Tests only run on one platform in CI
- Path strings constructed with `"/"` instead of `filepath.Join`
- Hardcoded shell commands (`/bin/sh -c` without Windows equivalent)

**Phase to address:**
Phase 1 (Foundation) — The process management abstraction layer must be cross-platform from the first line of code. This is not something you can "add Windows support" to later.

---

### Pitfall 6: Streaming Backpressure Collapse

**What goes wrong:**
Claude Code produces output faster than the WebSocket can transmit it (or faster than the client can render it). Without backpressure handling:
- Server-side: goroutine per session accumulates unbounded message queue → OOM
- Client-side: message queue grows, each message triggers a render, render queue backs up, UI freezes, browser kills the tab
- The WebSocket write buffer fills up, writes block, the stdout reader from Claude Code blocks, Claude Code's output buffer fills, Claude Code itself stalls

**Why it happens:**
Streaming AI output is bursty — long pauses followed by rapid token bursts. The gorilla/websocket library has no built-in backpressure mechanism. Write operations block when the buffer is full, but there's no signal back to the producer. Developers test with short responses and never encounter the burst scenario.

**How to avoid:**
1. Server-side: use a bounded channel (e.g., `make(chan []byte, 100)`) between the Claude Code stdout reader and the WebSocket writer. When the channel is full, drop oldest messages or batch them
2. Implement message coalescing: if multiple tokens arrive before the WebSocket write completes, batch them into a single message
3. Client-side: use `requestAnimationFrame` for render scheduling, not immediate state updates. Batch incoming tokens and render at most once per frame (16ms)
4. Set `WriteDeadline` on WebSocket writes — if a write takes too long, the connection is likely dead or the client can't keep up:
```go
conn.SetWriteDeadline(time.Now().Add(writeWait))
err := conn.WriteMessage(websocket.TextMessage, message)
```
5. Monitor queue depth as a health metric. Alert when queue depth exceeds threshold

**Warning signs:**
- Server memory grows during long AI responses
- Client UI freezes during rapid output, then "catches up" in a burst
- WebSocket write errors increase under load
- Claude Code process appears to "hang" (actually blocked on stdout write)

**Phase to address:**
Phase 2 (WebSocket + Streaming) — Backpressure must be designed into the message pipeline from the start. The bounded channel pattern is the foundation.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| `dangerouslySetInnerHTML` for markdown | Fast rendering, skip React reconciliation | XSS vulnerabilities, no React component composition, breaks virtual DOM diffing | Never — use react-markdown or similar safe renderer |
| Single goroutine per connection (no read/write split) | Simpler code | Can't send pings while waiting for reads, connection health detection breaks | Never — gorilla/websocket requires separate read/write goroutines |
| Storing full message history in React state | Simple state management | Every state update copies the entire array, O(n) on every new message | Only for MVP with <50 messages; must migrate to normalized store |
| Polling instead of WebSocket for status | Simpler implementation | Latency, wasted bandwidth, server load scales with clients * poll frequency | Only for non-real-time endpoints (session list refresh) |
| Bundling CSS into JS for component library | No separate CSS import needed | CSS-in-JS runtime overhead, specificity wars with host app, SSR complications | Never for a reusable library — ship separate CSS file |
| Skipping virtual scrolling "for now" | Faster initial development | Performance cliff at ~100 messages, requires full rewrite of message list | Never — virtual scrolling must be the foundation, not a retrofit |
| Single SQLite connection (no pool) | Simple setup | Write contention under concurrent sessions, SQLITE_BUSY errors | Only during early development with single-session testing |
| Hardcoded `localhost` binding | Works for local dev | Breaks LAN access requirement, requires config change to enable | Only in dev mode; production must read from config |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Claude Code CLI stdin/stdout | Treating stdout as line-buffered text | Claude Code outputs structured JSON events. Parse as newline-delimited JSON (NDJSON), handle partial reads, buffer until complete JSON object |
| gorilla/websocket concurrent writes | Writing from multiple goroutines | Use a dedicated write goroutine with a channel. `WriteMessage` is not concurrent-safe. Only `WriteControl` and `Close` can be called concurrently |
| React syntax highlighter | Importing full language bundle | Use async light build of react-syntax-highlighter — import only needed languages. Full bundle adds 500KB+ to library size |
| SQLite from Go | Using `database/sql` with default settings | Must set `_journal_mode=WAL`, `_busy_timeout=5000`, and `PRAGMA synchronous=NORMAL`. Without WAL, concurrent reads block writes |
| Vite library mode externals | Forgetting to externalize React | Must add `react` and `react-dom` to `build.rollupOptions.external`. Otherwise consumers get duplicate React instances → hooks crash |
| Token authentication on WebSocket | Sending token in URL query parameter | Query params appear in server logs and browser history. Send token in first WebSocket message after connection, or use a short-lived ticket obtained via authenticated REST endpoint |
| Process stdout/stderr merging | Using `CombinedOutput()` for simplicity | Stdout and stderr have different semantics. Stdout = structured data, stderr = logs/errors. Merge them and you can't parse structured output reliably |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Re-rendering entire message list on new token | UI jank during streaming, high CPU | Isolate streaming message in separate component tree, `React.memo` on completed messages | >20 messages with code blocks |
| Syntax highlighting during streaming | CPU spikes, dropped frames | Defer highlighting until message complete or code fence closed. Show monospace placeholder | Any code block >50 lines while streaming |
| Unbounded WebSocket message buffer (server) | Server OOM after long sessions | Bounded channel with drop-oldest policy, message coalescing | >10 concurrent sessions with active streaming |
| Full markdown re-parse on every token | Quadratic time complexity per message | Incremental parsing or throttled full parse (50-100ms debounce) | Messages >2000 tokens |
| Creating new objects/arrays in render props | React.memo becomes useless, everything re-renders | `useMemo`/`useCallback` for object/function props, or use React Compiler | Any component tree >3 levels deep |
| SQLite without WAL mode | Write operations block all reads, UI hangs on session list | Enable WAL mode at connection init: `PRAGMA journal_mode=WAL` | >2 concurrent sessions |
| Synchronous file reads for file browser | Gateway blocks on large directories, WebSocket stalls | Use goroutines for file I/O, stream directory listings, set read timeouts | Directories with >1000 files |
| Not virtualizing the file tree | DOM node explosion on large projects | Use virtualized tree component (react-arborist or similar) | Projects with >500 files |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Passing user input directly to `exec.Command` args | Command injection — user crafts input that escapes argument boundaries | Never interpolate user input into command strings. Use `exec.Command(binary, arg1, arg2)` with separate args. Validate all inputs against allowlist |
| No Origin header validation on WebSocket upgrade | Cross-Site WebSocket Hijacking — malicious page connects to local gateway | Validate Origin header in Gin middleware. For LAN access, maintain allowlist of expected origins. Reject requests without Origin header |
| File path traversal in file browser API | Attacker reads `/etc/passwd` or `C:\Windows\System32` via `../../` in path | Resolve all paths with `filepath.Clean` then verify they're within the allowed project directory using `strings.HasPrefix(resolved, projectRoot)` |
| Token in URL query string | Token leaks via server logs, browser history, Referer header | Use Authorization header for REST. For WebSocket, use ticket-based auth: client gets short-lived ticket via REST, sends ticket in first WS message |
| No rate limiting on WebSocket messages | Client floods server with messages, DoS | Implement per-connection message rate limiter. Max N messages per second, disconnect on violation |
| Serving on 0.0.0.0 without explicit opt-in | Gateway exposed to entire network without user awareness | Default to 127.0.0.1. Require explicit `--host 0.0.0.0` flag or config to enable LAN access. Show warning when LAN mode is active |
| Subprocess inherits gateway's environment | Claude Code gets access to gateway's secrets, tokens, API keys | Explicitly construct the child process environment. Only pass necessary variables. Never pass `os.Environ()` directly |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| No visual indicator of connection state | User types messages into void when disconnected | Persistent connection status indicator. Disable input when disconnected. Show reconnection progress |
| Streaming text jumps/reflows during render | Disorienting reading experience, user loses their place | Reserve layout space for streaming content. Use CSS `content-visibility: auto` for off-screen messages. Anchor scroll position to bottom during streaming |
| Permission popup blocks entire UI | User can't read the AI's explanation while deciding on permission | Permission requests should be non-modal — inline in the conversation flow or in a side panel. User can scroll back to read context before deciding |
| No way to cancel a long-running AI response | User stuck waiting for unwanted output to finish | Prominent "Stop" button that sends interrupt signal. Must work even when UI is under streaming load (use a separate control channel, not the same message handler) |
| Code blocks without copy button | User manually selects and copies code, error-prone | Every code block gets a copy-to-clipboard button. Show "Copied!" feedback. For multi-file diffs, offer "Apply all" action |
| Auto-scroll fights manual scroll | User scrolls up to read earlier messages, new streaming content yanks them back to bottom | Detect manual scroll-up (user intent). Pause auto-scroll. Show "New messages below" indicator. Resume auto-scroll only when user scrolls back to bottom |

## "Looks Done But Isn't" Checklist

- [ ] **Virtual scrolling:** Works with fixed-height items but breaks with variable-height messages (code blocks, images). Verify with messages containing 500-line code blocks
- [ ] **WebSocket reconnection:** Reconnects, but doesn't re-subscribe to the active session's event stream. Verify by killing the server, restarting, and checking if streaming resumes
- [ ] **Process cleanup:** Session stop works, but orphan child processes remain. Verify with `ps` / Task Manager after stopping a session that was running shell commands
- [ ] **Token auth:** Token validates on REST endpoints but WebSocket upgrade bypasses auth middleware. Verify by connecting WebSocket without token
- [ ] **Streaming markdown:** Renders correctly for complete messages but breaks mid-stream (unclosed code fences, partial links, incomplete tables). Verify by pausing stream mid-code-block
- [ ] **Cross-platform paths:** File browser works on dev machine but paths break on other OS. Verify by running file browser tests on Windows with `C:\` paths and Unix with `/home/` paths
- [ ] **Concurrent sessions:** Single session works but two sessions to the same project directory cause file lock conflicts. Verify by opening two sessions to the same project
- [ ] **Large file handling:** File viewer works for small files but hangs on 10MB+ files. Verify with large log files or minified JS bundles
- [ ] **Component library isolation:** Components work in the demo app but CSS conflicts with host application styles. Verify by embedding in an app that uses Tailwind or Bootstrap

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Markdown re-parse storm (no incremental rendering) | HIGH | Requires rewriting message rendering pipeline. Introduce streaming buffer layer, throttled parse, memo'd completed messages. 2-3 week effort |
| Zombie processes | MEDIUM | Add process group management and registry. Existing sessions need restart. Write cleanup script for orphans. 3-5 day effort |
| WebSocket state desync | MEDIUM | Implement connection state machine and heartbeat. Existing connections need reconnect. 1 week effort |
| Memory leaks from closures | HIGH | Requires auditing every useEffect, every event listener, every closure. Add WeakRef patterns. Ongoing effort, hard to fully resolve retroactively |
| Cross-platform process failures | HIGH | Requires introducing build tags and platform abstraction layer. May need to restructure entire process package. 1-2 week effort if done late |
| Backpressure collapse | MEDIUM | Add bounded channels and message coalescing. Mostly server-side changes. 3-5 day effort |
| Component library CSS conflicts | MEDIUM | Add CSS namespace prefix or switch to CSS Modules. Requires touching every component's styles. 1 week effort |
| SQLite contention | LOW | Enable WAL mode, add busy timeout. One-line fix if caught early. Migration needed if schema was created without WAL |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| Markdown re-parse storm | Phase 1: Architecture decision for streaming message renderer | Profiler test: 200 messages, streaming active, render time <16ms per frame |
| Zombie process trees | Phase 1: Process manager with platform-specific kill-tree | Integration test: start session, spawn child, kill session, verify no orphans on all 3 OS |
| Cross-platform divergence | Phase 1: ProcessManager interface with build tags | CI matrix: tests pass on windows-latest, macos-latest, ubuntu-latest |
| WebSocket state desync | Phase 2: Connection state machine with heartbeat | Test: kill server mid-stream, restart, verify client reconnects and resumes |
| Backpressure collapse | Phase 2: Bounded channel + message coalescing | Load test: 10 concurrent sessions streaming simultaneously, server memory stable |
| Memory leaks / closures | Phase 2-3: Cleanup architecture, AbortController pattern | Memory test: 1-hour simulated session, heap size stays within 2x of baseline |
| Component library packaging | Phase 3: Vite library mode with externals, separate CSS | Integration test: embed components in a fresh CRA/Vite app, no console errors, no style conflicts |
| SQLite contention | Phase 1: WAL mode enabled at DB init | Concurrent test: 5 sessions writing preferences simultaneously, no SQLITE_BUSY errors |
| Security (injection, traversal, CSWH) | Phase 2: Auth middleware, input validation, path sanitization | Security test suite: attempt path traversal, command injection, unauthenticated WS upgrade |
| UX (scroll, connection indicator, cancel) | Phase 3-4: Component behavior polish | Manual QA: long conversation, disconnect/reconnect, cancel mid-stream, scroll during stream |

## Sources

- [Go os/exec package documentation](https://pkg.go.dev/os/exec) — Process lifecycle, CommandContext, WaitDelay, Cancel, cross-platform SysProcAttr (HIGH confidence)
- [gorilla/websocket documentation](https://github.com/gorilla/websocket/blob/main/doc.go) — Concurrency model (one reader, one writer), control message handling, buffer management (HIGH confidence)
- [gorilla/websocket issues](https://github.com/gorilla/websocket/issues) — OOM crashes (#1002), concurrent write issues (#858, #828), connection lifecycle problems (#997, #962) (HIGH confidence)
- [coder/websocket (nhooyr)](https://github.com/coder/websocket) — Alternative with concurrent write support, zero-alloc I/O, context cancellation (MEDIUM confidence)
- [React.memo documentation](https://react.dev/reference/react/memo) — Shallow comparison, object/function prop pitfalls, React Compiler making manual memo unnecessary (HIGH confidence)
- [react-syntax-highlighter](https://github.com/react-syntax-highlighter/react-syntax-highlighter) — Light build, async build for performance, bundle size considerations (HIGH confidence)
- [react-window](https://github.com/bvaughn/react-window) — Virtual scrolling, variable-height limitations, dynamic row height performance overhead (HIGH confidence)
- [Vite library mode documentation](https://vite.dev/guide/build.html#library-mode) — Externals, dual format builds, CSS handling, package.json exports (HIGH confidence)
- [SQLite WAL mode documentation](https://www.sqlite.org/wal.html) — Concurrent read/write, checkpoint behavior, single-writer constraint (HIGH confidence)
- [MDN WebSocket security guide](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API/Writing_WebSocket_servers) — Origin validation, masking, authentication before upgrade (HIGH confidence)

---
*Pitfalls research for: Claude Code Web Controller (AI Coding Assistant Web Gateway & Component Library)*
*Researched: 2026-02-11*
