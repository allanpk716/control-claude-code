# Phase 11: WebSocket Connection Fix - Research

**Researched:** 2026-02-14
**Domain:** WebSocket URL Path Alignment, Frontend-Backend Integration
**Confidence:** HIGH

## Summary

This research investigates the WebSocket URL path mismatch between the frontend `ConnectionManager` and the backend `chi.Router` configuration. The issue was identified in the v1.0 Milestone Audit as a critical blocker that prevents all real-time communication between frontend and backend.

**Problem Identified:**
- Frontend builds URL: `{baseUrl}/ws/sessions/{sessionId}`
- Backend expects route: `/api/v1/sessions/{id}/ws`

This mismatch results in 404 errors when the frontend attempts to establish WebSocket connections, breaking all dependent functionality including AI responses, permission requests, and command output streaming.

**Primary recommendation:** Fix the URL path in `ConnectionManager.buildWsUrl()` method to align with the backend RESTful route convention.

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| chi.Router (go-chi/chi/v5) | v5.x | Backend HTTP routing | RESTful routing with URL parameters |
| native WebSocket | Browser API | Frontend WebSocket | No dependencies, built-in browser support |
| gorilla/websocket | v1.5.x | Backend WebSocket upgrade | Industry standard for Go WebSocket |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Zustand | v4.x | Frontend state management | Already used for store |

### Key Files Involved

| File | Role | Current State |
|------|------|---------------|
| `frontend/packages/core/src/connection/ConnectionManager.ts` | Builds WS URL | **BROKEN** - Uses wrong path |
| `gateway/internal/api/handler.go:677` | Registers WS route | `/api/v1/sessions/{id}/ws` |
| `gateway/internal/ws/handler.go` | Handles WS upgrade | Expects session ID from chi.URLParam |
| `frontend/packages/core/test/connection/ConnectionManager.test.ts` | Unit tests | Tests wrong URL format |

## Architecture Patterns

### Backend Route Structure (source of truth)
```
/api/v1
  /sessions
    GET    /              -> ListSessions
    POST   /              -> CreateSession
    /{id}
      GET    /            -> GetSession
      DELETE /            -> DeleteSession
      POST   /approve     -> ApprovePermission
      POST   /abort       -> AbortSession
      PUT    /permission-mode -> SetPermissionMode
      GET    /slash-commands -> GetSlashCommands
      GET    /ws          -> HandleWebSocket  <-- WebSocket endpoint
  /fs/*
      GET    /fs/*        -> QueryFileSystem
```

### Frontend URL Construction (current - incorrect)
```typescript
// ConnectionManager.ts:136-145
private buildWsUrl(): string {
  // WebSocket endpoint: /ws/sessions/{sessionId}
  let url = `${this.baseUrl}/ws/sessions/${this.sessionId}`
  // Result: ws://127.0.0.1:8080/ws/sessions/test-session-id
  // ...
}
```

### Correct URL Pattern (aligned with backend)
```typescript
private buildWsUrl(): string {
  // WebSocket endpoint: /api/v1/sessions/{sessionId}/ws
  let url = `${this.baseUrl}/api/v1/sessions/${this.sessionId}/ws`
  // Result: ws://127.0.0.1:8080/api/v1/sessions/test-session-id/ws
  // ...
}
```

### Anti-Patterns to Avoid
- **Do not** change the backend route to match frontend - backend follows RESTful convention
- **Do not** add a second route for backward compatibility - creates maintenance burden
- **Do not** make the URL configurable at runtime - adds unnecessary complexity

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| URL construction | Complex URL builder | Simple string template | Single place to change |
| Route matching | Custom route matching | chi.Router pattern | Already works correctly |

**Key insight:** This is a one-line fix. No complex refactoring needed.

## Common Pitfalls

### Pitfall 1: Inconsistent URL Convention Between Phases
**What goes wrong:** Phase 5 (frontend) and Phase 3 (backend) were developed independently without coordinating the URL convention.
**Why it happens:** Different developers or AI agents working on separate phases don't always align on API contracts.
**How to avoid:** Document API contracts in a shared location before implementation begins.
**Warning signs:** 404 errors in browser console when WebSocket connection is attempted.

### Pitfall 2: Unit Tests Encode Wrong Behavior
**What goes wrong:** The unit test comments reference the wrong URL format, cementing the bug in test documentation.
**Why it happens:** Tests were written following the same incorrect mental model.
**How to avoid:** Tests should verify actual network behavior, not just internal logic.
**Warning signs:** Test comments say "In real browser, URL would be: ws://localhost:8080/ws/sessions/test-session-id" which is wrong.

### Pitfall 3: Comment vs Code Drift
**What goes wrong:** The comment says "WebSocket endpoint: /ws/sessions/{sessionId}" but this doesn't match backend.
**Why it happens:** Comments written before backend route was finalized, never updated.
**How to avoid:** Keep comments minimal, prefer self-documenting code, or use constants from a shared spec.
**Warning signs:** Comment describes different path than code implements.

## Code Examples

### Current Implementation (Broken)
```typescript
// frontend/packages/core/src/connection/ConnectionManager.ts:136-145
private buildWsUrl(): string {
  // WebSocket endpoint: /ws/sessions/{sessionId}
  let url = `${this.baseUrl}/ws/sessions/${this.sessionId}`

  // Add token as query parameter if provided (browser WebSocket limitation)
  if (this.token) {
    url += `?token=${encodeURIComponent(this.token)}`
  }

  return url
}
```

### Fixed Implementation
```typescript
// frontend/packages/core/src/connection/ConnectionManager.ts:136-145
private buildWsUrl(): string {
  // WebSocket endpoint matches backend route: /api/v1/sessions/{sessionId}/ws
  let url = `${this.baseUrl}/api/v1/sessions/${this.sessionId}/ws`

  // Add token as query parameter if provided (browser WebSocket limitation)
  if (this.token) {
    url += `?token=${encodeURIComponent(this.token)}`
  }

  return url
}
```

### Backend Route Definition (Source of Truth)
```go
// gateway/internal/api/handler.go:662-684
func (h *Handler) RegisterRoutes(r chi.Router) {
  r.Route("/api/v1", func(r chi.Router) {
    r.Route("/sessions", func(r chi.Router) {
      r.Get("/", h.ListSessions)
      r.Post("/", h.CreateSession)

      r.Route("/{id}", func(r chi.Router) {
        r.Get("/", h.GetSession)
        r.Delete("/", h.DeleteSession)
        r.Post("/approve", h.ApprovePermission)
        r.Post("/abort", h.AbortSession)
        r.Put("/permission-mode", h.SetPermissionMode)
        r.Get("/slash-commands", h.GetSlashCommands)
        // WebSocket endpoint
        r.Get("/ws", h.wsHandler.HandleWebSocket)  // <-- THIS IS THE CORRECT PATH
      })
    })

    // File system query endpoint
    r.Get("/fs/*", h.QueryFileSystem)
  })
}
```

### Test Update Required
```typescript
// frontend/packages/core/test/connection/ConnectionManager.test.ts
// Update comment on line 79-80:
it('should build correct WebSocket URL with session path', () => {
  const manager = new ConnectionManager(defaultConfig)
  manager.connect()

  // The mock WebSocket captures the URL
  // In real browser, URL would be: ws://localhost:8080/api/v1/sessions/test-session-id/ws
})
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Ad-hoc URL paths | RESTful API convention | Phase 3 design | Backend now follows /api/v1/resource/{id}/action pattern |

**No deprecated patterns to worry about** - this is a straightforward fix.

## Impact Analysis

### Direct Impact
- **WebSocket Connection:** Will connect successfully after fix
- **AI Responses:** Will flow through WebSocket after connection established
- **Permission Requests:** Will be received and decisions can be sent back
- **Command Output:** Will stream to frontend in real-time

### No Breaking Changes
- The fix is a simple string change in one method
- No API contract changes
- No database schema changes
- No other frontend components need modification

### Dependent Functionality (Unblocked by This Fix)
1. Chat interface real-time message updates
2. Permission request modal interactions
3. Command execution and output streaming
4. Session state change notifications
5. Heartbeat/ping-pong connection health

## Verification Strategy

### Unit Test Verification
```bash
cd frontend/packages/core && npm test
```
Tests should still pass - they mock WebSocket and don't verify actual URL format.

### Integration Test Verification
1. Start gateway: `cd gateway && go run ./cmd/gateway`
2. Start frontend dev server
3. Open browser to application
4. Check browser console - should see successful WebSocket connection
5. Check network tab - WebSocket upgrade should return 101 Switching Protocols

### Manual Verification Checklist
- [ ] WebSocket connects without 404 error
- [ ] Connection status transitions: connecting -> connected
- [ ] Ping/pong heartbeat works (no timeout disconnections)
- [ ] AI response streaming works
- [ ] Permission requests appear in real-time
- [ ] Command output streams to UI

## Open Questions

### 1. Should we add a URL path constant?
**What we know:** The URL is currently hardcoded in `buildWsUrl()`.
**What's unclear:** Whether this should be configurable or extracted to a constant.
**Recommendation:** Keep it simple for now. Extract to constant only if needed in multiple places. The path is defined by backend contract and unlikely to change.

### 2. Should we add integration tests?
**What we know:** Unit tests mock WebSocket and don't verify actual connection.
**What's unclear:** Whether to add Playwright/Cypress tests for WebSocket flow.
**Recommendation:** Yes, but as a separate task. This fix is blocking and should be done first. Integration tests can be added in Phase 12 (Integration Test Gap Closure) if defined.

## Sources

### Primary (HIGH confidence)
- `gateway/internal/api/handler.go:662-684` - Backend route registration (source of truth)
- `frontend/packages/core/src/connection/ConnectionManager.ts:136-145` - Frontend URL builder (broken)
- `.planning/v1.0-MILESTONE-AUDIT.md` - Audit report documenting the gap

### Secondary (MEDIUM confidence)
- `frontend/packages/core/test/connection/ConnectionManager.test.ts` - Tests (encode wrong expectation)
- `frontend/packages/ui/src/components/chat/ChatInterface.tsx:77-81` - ConnectionManager instantiation

### Tertiary (LOW confidence)
- N/A - All information comes from code inspection

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Direct code inspection, no external research needed
- Architecture: HIGH - Pattern is clear from existing code
- Pitfalls: HIGH - Root cause identified in audit report
- Fix approach: HIGH - Single-line change, well-defined

**Research date:** 2026-02-14
**Valid until:** Until backend route structure changes (stable)

---

## Summary for Planner

**What needs to be done:**
1. Change one line in `ConnectionManager.buildWsUrl()`:
   - From: `${this.baseUrl}/ws/sessions/${this.sessionId}`
   - To: `${this.baseUrl}/api/v1/sessions/${this.sessionId}/ws`

2. Update the comment on the same method to reflect correct path

3. Update test comment in `ConnectionManager.test.ts:79-80` to reflect correct URL

**Estimated time:** 5-10 minutes

**Risk level:** Very low - single line change with clear before/after

**Verification:** Manual browser test to confirm WebSocket connection succeeds
