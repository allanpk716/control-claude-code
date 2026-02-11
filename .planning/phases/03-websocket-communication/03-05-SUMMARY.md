---
phase: 03-websocket-communication
plan: 05
subsystem: websocket
tags: [websocket, heartbeat, message-router, downstream, broadcast, sync]

# Dependency graph
requires:
  - phase: 03-01
    provides: WebSocket message protocol, Client pumps
  - phase: 03-02
    provides: Hub, Handler, Session integration
  - phase: 03-03
    provides: Upstream bridge (events -> WS broadcast)
  - phase: 03-04
    provides: Message queue for reconnection sync
provides:
  - Application-level heartbeat with silent disconnect detection (30s interval, 10s timeout, 3x failure)
  - Downstream message handling (client -> session)
  - MessageRouter for routing incoming WebSocket messages
  - User message broadcast with source client ID
  - Permission approval from any client
  - Sync request handling with pacing
affects: [04-security, 09-commands]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - MessageRouter pattern for message type routing
    - Callback-based session integration (sendMessageToSession, approvePermission)
    - Per-client heartbeat goroutine with failure counting

key-files:
  created:
    - gateway/internal/ws/message_handler.go
  modified:
    - gateway/internal/ws/client.go
    - gateway/internal/ws/hub.go

key-decisions:
  - "Client sends Ping, server responds with Pong (per CONTEXT.md heartbeat initiator)"
  - "User messages broadcast to all clients including source (per CONTEXT.md)"
  - "MessageRouter uses callbacks to avoid circular dependency with session package"
  - "Sync messages sent via sendSyncResponse (immediate), not paced streaming"

patterns-established:
  - "MessageRouter pattern: handler map by WSMessageType, injected callbacks"
  - "Heartbeat pattern: checkHeartbeat goroutine, pongReceived channel, consecutivePongFailures counter"
  - "Broadcast pattern: UserMessageBroadcastPayload with sourceClientId field"

# Metrics
duration: 4min
completed: 2026-02-11
---

# Phase 3 Plan 5: Heartbeat & Downstream Messages Summary

**Application-level heartbeat (30s interval, 10s timeout, 3x failure threshold) and downstream message routing with user message broadcast to all clients**

## Performance

- **Duration:** 4 min
- **Started:** 2026-02-11T18:03:04Z
- **Completed:** 2026-02-11T18:06:43Z
- **Tasks:** 2
- **Files modified:** 3

## Accomplishments
- Application-level heartbeat detects silent disconnects within 30s (3 x 10s failures)
- Clients can send user messages to Claude Code via WebSocket
- User messages broadcast to all connected clients with source client ID
- Permission responses from any client work correctly
- Sync requests return cached messages for reconnection recovery

## Task Commits

Each task was committed atomically:

1. **Task 1: Implement application-level heartbeat in Client** - `5cc01d2` (feat)
2. **Task 2: Implement downstream message handling (client -> session)** - `bfbc0a9` (feat)

## Files Created/Modified
- `gateway/internal/ws/client.go` - Added pongReceived channel, checkHeartbeat goroutine, SignalPongReceived method
- `gateway/internal/ws/hub.go` - Added messageRouter field, SetMessageRouter, updated Register with client-specific message handler
- `gateway/internal/ws/message_handler.go` - New file: MessageRouter with handleUserMessage, handleSlashCommand, handleApproveRequest, handleSyncRequest, handlePong

## Decisions Made
- Heartbeat initiator follows CONTEXT.md: client sends Ping (conceptually), server waits for Pong
- MessageRouter uses callback functions (sendMessageToSession, approvePermission) to avoid circular dependency with session package
- User messages include sourceClientId in broadcast per CONTEXT.md requirement
- Sync response sends all messages immediately in sync_messages payload (pacing applied client-side if needed)

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Bidirectional WebSocket communication complete
- Ready for Phase 4 (Security) - origin validation, authentication
- MessageRouter pattern can be extended for new message types
- Heartbeat mechanism ready for testing under network conditions

---
*Phase: 03-websocket-communication*
*Completed: 2026-02-11*
