# Phase 12: Command & Session Integration Fix - Research

**Researched:** 2026-02-14
**Domain:** Backend-Frontend Integration, Command Execution Flow, Session Lifecycle Management
**Confidence:** HIGH

## Summary

Phase 12 是一个 gap closure 阶段，专注于修复命令执行和会话管理的集成缺口。研究发现两个主要集成缺口：

1. **命令执行缺口**：前端的 `execute_command` WebSocket 消息可以到达 `MessageRouter`，但 `MessageRouter.executeCommand` callback 没有被连接到 `Session.CommandExecutor`。当前 `handler.go` 中创建 `MessageRouter` 时只设置了 `sendMessageToSession` 和 `approvePermission` 回调，没有设置 `WithExecuteCommand` 和 `WithTerminateCommand` options。

2. **会话重启缺口**：前端 `useSessions.ts` 中的 `startSession` 函数只是乐观更新 UI，实际没有调用后端 API。后端 `SessionManager.RestartSession` 方法已存在，但没有暴露 REST API endpoint。需要添加 `POST /api/v1/sessions/{id}/restart` endpoint。

**Primary recommendation:** 连接 `MessageRouter` 的命令回调到 `Session` 的 `CommandExecutor`，并添加会话重启 REST API endpoint。

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| go-chi/chi | v5 | HTTP routing | Already in use, REST API endpoint registration |
| gorilla/websocket | v1.5 | WebSocket | Already in use, command execution via WebSocket |
| Zustand | 4.x | State management | Already in use, session state in frontend |

### Existing Components (Already Implemented)
| Component | Location | Purpose |
|-----------|----------|---------|
| CommandExecutor | `gateway/internal/session/executor.go` | Shell command execution with streaming output |
| MessageRouter | `gateway/internal/ws/message_handler.go` | WebSocket message routing to handlers |
| SessionManager | `gateway/internal/session/manager.go` | Session lifecycle management including RestartSession |
| commandsSlice | `frontend/packages/core/src/store/commandsSlice.ts` | Frontend command state management |
| useSessions | `frontend/packages/ui/src/hooks/useSessions.ts` | Frontend session management hook |

## Architecture Patterns

### Current Command Execution Flow (Gap Identified)

```
Frontend                          Gateway
--------                          -------
ChatInput.tsx
    | execute_command WS message
    v
ConnectionManager.ts
    | WebSocket send
    v
ws.Handler -> ws.Hub -> MessageRouter.handleExecuteCommand()
                              |
                              | executeCommand callback = nil (NOT CONNECTED!)
                              v
                           [MISSING] Session.CommandExecutor.Execute()
```

### Required Fix: Connect MessageRouter to CommandExecutor

```
Frontend                          Gateway
--------                          -------
ChatInput.tsx
    | execute_command WS message
    v
ConnectionManager.ts
    | WebSocket send
    v
ws.Handler -> ws.Hub -> MessageRouter.handleExecuteCommand()
                              |
                              | executeCommand callback (NEW)
                              v
                           SessionManager.ExecuteCommand(sessionID, commandID, command)
                              |
                              v
                           Session.ExecuteCommand(commandID, command)
                              |
                              v
                           CommandExecutor.Execute(commandID, command)
                              |
                              | onOutput callback
                              v
                           Hub.BroadcastAll(command_output WS message)
```

### Session Restart Flow (Gap Identified)

```
Frontend                          Gateway
--------                          -------
useSessions.startSession()
    | Optimistic UI update only
    | [MISSING] No API call
    v
[NOT CONNECTED]

```

### Required Fix: Add Restart API Endpoint

```
Frontend                          Gateway
--------                          -------
useSessions.startSession()
    | POST /api/v1/sessions/{id}/restart
    v
api.Handler.RestartSession()
    |
    v
SessionManager.RestartSession(id)
    |
    v
Session.Restart() -> State transition -> Bridge restart
```

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Command execution | Custom process management | Existing CommandExecutor | Already handles context cancellation, stdout/stderr streaming, timeout |
| Session restart | Custom restart logic | SessionManager.RestartSession | Already implements state validation, bridge recreation |
| WebSocket message routing | Custom message handler | Existing MessageRouter | Already has message type routing, just needs callback wiring |
| Frontend state updates | Manual state sync | Zustand store + WebSocket events | Already connected via connectStoreToManager |

## Common Pitfalls

### Pitfall 1: Forgetting to Wire Callbacks
**What goes wrong:** MessageRouter options not applied, handlers silently do nothing
**Why it happens:** Functional options pattern requires explicit opt-in at construction time
**How to avoid:** In `handler.go` NewHandler, add `WithExecuteCommand` and `WithTerminateCommand` options when creating MessageRouter
**Warning signs:** WebSocket message received but no command execution logs

### Pitfall 2: Command Output Not Broadcasting
**What goes wrong:** CommandExecutor runs but frontend never receives output
**Why it happens:** `onOutput` callback not connected to Hub broadcast
**How to avoid:** When Session creates CommandExecutor, pass callback that broadcasts via Hub
**Warning signs:** Command runs in background, no output in UI

### Pitfall 3: Session Restart Race Condition
**What goes wrong:** Restart called while commands still running
**Why it happens:** RestartSession doesn't check for running commands
**How to avoid:** Per CONTEXT.md decision, terminate all commands before restart, wait for completion
**Warning signs:** Zombie processes after restart, port conflicts

### Pitfall 4: Optimistic UI Without Rollback
**What goes wrong:** UI shows "starting" but backend restart fails, UI stuck
**Why it happens:** Frontend only does optimistic update, no error handling
**How to avoid:** Add error handling in startSession, rollback to "stopped" state on API failure
**Warning signs:** Session shows "starting" forever after failed restart

## Code Examples

### Connecting MessageRouter to CommandExecutor

```go
// In handler.go NewHandler(), when creating MessageRouter:

// Factory function to create a new Hub
hub := ws.NewHub(sid, logger)

// Create message router with callbacks to session manager
router := ws.NewMessageRouter(
    sid,
    hub,
    logger,
    func(sessionID string, message string) error {
        return sm.SendMessage(sessionID, message)
    },
    func(sessionID string, toolUseID string, approved bool) error {
        return sm.ApprovePermission(sessionID, toolUseID, approved)
    },
    // ADD THESE TWO OPTIONS:
    ws.WithExecuteCommand(func(sessionID string, commandID string, command string) error {
        return sm.ExecuteCommand(sessionID, commandID, command)
    }),
    ws.WithTerminateCommand(func(sessionID string, commandID string) error {
        return sm.TerminateCommand(sessionID, commandID)
    }),
)
```

### Adding ExecuteCommand to SessionManager

```go
// In session/manager.go, add these methods:

// ExecuteCommand executes a shell command in the session's working directory.
func (m *SessionManager) ExecuteCommand(sessionID string, commandID string, command string) error {
    m.mu.RLock()
    sess, exists := m.sessions[sessionID]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("session %s not found", sessionID)
    }

    return sess.ExecuteCommand(commandID, command)
}

// TerminateCommand terminates a running command.
func (m *SessionManager) TerminateCommand(sessionID string, commandID string) error {
    m.mu.RLock()
    sess, exists := m.sessions[sessionID]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("session %s not found", sessionID)
    }

    return sess.TerminateCommand(commandID)
}
```

### Adding CommandExecutor to Session

```go
// In session/session.go, add:

type Session struct {
    // ... existing fields ...
    commandExecutor *CommandExecutor
}

// ExecuteCommand executes a shell command.
func (s *Session) ExecuteCommand(commandID string, command string) error {
    s.mu.RLock()
    defer s.mu.RUnlock()

    currentState := s.stateMachine.Current()
    if currentState != StateRunning && currentState != StateIdle {
        return fmt.Errorf("cannot execute command in state %s", currentState)
    }

    return s.commandExecutor.Execute(commandID, command)
}

// TerminateCommand terminates a running command.
func (s *Session) TerminateCommand(commandID string) error {
    if !s.commandExecutor.Terminate(commandID) {
        return fmt.Errorf("command %s not found", commandID)
    }
    return nil
}
```

### Adding Restart Session API Endpoint

```go
// In api/handler.go, add:

// RestartSession handles POST /api/v1/sessions/{id}/restart requests.
func (h *Handler) RestartSession(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    sessionID := chi.URLParam(r, "id")
    if sessionID == "" {
        h.logger.WarnContext(ctx, "missing session id in URL")
        respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
        return
    }

    err := h.manager.RestartSession(sessionID)
    if err != nil {
        errMsg := err.Error()
        if strings.Contains(errMsg, "not found") {
            respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
            return
        }
        if strings.Contains(errMsg, "cannot restart session in state") {
            respondError(w, http.StatusConflict, "INVALID_STATE", errMsg)
            return
        }
        h.logger.ErrorContext(ctx, "failed to restart session", "error", err)
        respondError(w, http.StatusInternalServerError, "RESTART_FAILED", errMsg)
        return
    }

    h.logger.InfoContext(ctx, "session restarted", "id", sessionID)
    respondJSON(w, http.StatusOK, map[string]string{"status": "restarted"})
}

// In RegisterRoutes, add:
r.Route("/{id}", func(r chi.Router) {
    // ... existing routes ...
    r.Post("/restart", h.RestartSession)  // ADD THIS
})
```

### Updating Frontend startSession

```typescript
// In useSessions.ts, update startSession:

const startSession = useCallback(async (sessionId: string): Promise<void> => {
  // Optimistic update - mark as starting
  updateAvailableSessionState({
    sessionId,
    state: 'starting',
  })

  try {
    const response = await fetch(`/api/v1/sessions/${sessionId}/restart`, {
      method: 'POST',
    })

    if (!response.ok) {
      // Rollback on error
      const errorData = await response.json().catch(() => ({}))
      updateAvailableSessionState({
        sessionId,
        state: 'error',
        error: errorData.message ?? `Failed to restart: ${response.statusText}`,
      })
      throw new Error(errorData.message ?? `Failed to restart session: ${response.statusText}`)
    }

    // WebSocket will confirm the state change to 'running'
  } catch (err) {
    // Rollback on network error
    updateAvailableSessionState({
      sessionId,
      state: 'error',
      error: err instanceof Error ? err.message : 'Failed to restart session',
    })
    throw err
  }
}, [updateAvailableSessionState])
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Command execution via inline handlers | MessageRouter with functional options | Phase 9 | Clean separation, testable |
| Optimistic session restart only | API-backed restart with error handling | Phase 12 (this) | Reliable restart with feedback |
| No command termination | TerminateCommand callback | Phase 12 (this) | User can stop long-running commands |

## Open Questions

1. **Command Output Buffering Location**
   - What we know: CONTEXT.md specifies output writes to temp file
   - What's unclear: Exact file location and naming convention
   - Recommendation: Use `os.TempDir()` with pattern `ccc-cmd-{commandID}.out`, cleanup on command complete

2. **Progress Bar Styling**
   - What we know: CONTEXT.md specifies detailed progress bar with stages
   - What's unclear: Exact UI component library to use
   - Recommendation: Use existing Tailwind CSS + inline SVG for simplicity, match existing UI patterns

3. **Command Queue UI**
   - What we know: CONTEXT.md specifies FIFO queue with visual display
   - What's unclear: Whether queue persists across page refresh
   - Recommendation: In-memory queue only, clear on page unload for simplicity

## Sources

### Primary (HIGH confidence)
- Code review of `gateway/internal/session/executor.go` - CommandExecutor implementation
- Code review of `gateway/internal/ws/message_handler.go` - MessageRouter with execute_command handler
- Code review of `gateway/internal/api/handler.go` - Handler initialization without command callbacks
- Code review of `gateway/internal/session/manager.go` - RestartSession already implemented

### Secondary (MEDIUM confidence)
- Code review of `frontend/packages/ui/src/hooks/useSessions.ts` - startSession only optimistic update
- Code review of `frontend/packages/core/src/store/commandsSlice.ts` - Frontend command state structure

### Tertiary (LOW confidence)
- None - All findings verified by direct code review

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Using existing libraries, no new dependencies
- Architecture: HIGH - Flow analysis based on existing code, gaps clearly identified
- Pitfalls: HIGH - Based on observed code patterns and CONTEXT.md decisions

**Research date:** 2026-02-14
**Valid until:** 30 days - Stable architecture, no external dependency changes expected
