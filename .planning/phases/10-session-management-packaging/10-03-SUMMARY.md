---
phase: 10-session-management-packaging
plan: 03
subsystem: hooks
tags: [react, hooks, rest-api, websocket, typescript]

# Dependency graph
requires:
  - phase: core
    provides: SessionInfo, SessionState, BoundStore types from @control-claude-code/core
provides:
  - useSessions hook with full CRUD operations
  - PathValidationResult type
  - UseSessionsReturn type
  - Real-time session list updates via WebSocket
affects: [session-management, session-list-component]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Custom hook pattern for API integration
    - Zustand store integration for real-time updates
    - REST API CRUD operations
    - WebSocket message handling for session_list_update

key-files:
  created:
    - frontend/packages/ui/src/hooks/useSessions.ts
  modified:
    - frontend/packages/core/src/store/sessionSlice.ts
    - frontend/packages/core/src/store/index.ts
    - frontend/packages/core/src/types/messages.ts
    - frontend/packages/core/src/index.ts
    - frontend/packages/ui/src/hooks/index.ts
    - frontend/packages/ui/src/index.ts

key-decisions:
  - "Use Zustand store for session list state to enable real-time updates via WebSocket"
  - "Add session_list_update WebSocket message type for broadcasting session state changes"
  - "startSession as optimistic update only - actual restart requires gateway restart"
  - "validatePath uses /api/v1/fs endpoint for directory validation"

patterns-established:
  - "useShallow from zustand for optimized store subscriptions"
  - "transformSessionResponse for API response normalization"
  - "Conditional error property assignment for exactOptionalPropertyTypes"

# Metrics
duration: 16min
completed: 2026-02-13
---

# Phase 10 Plan 03: useSessions Hook Summary

**Session list management hook with REST API integration and real-time WebSocket updates for CRUD operations**

## Performance

- **Duration:** 16 min
- **Started:** 2026-02-13T14:48:47Z
- **Completed:** 2026-02-13T15:05:03Z
- **Tasks:** 3
- **Files modified:** 7

## Accomplishments

- Added updateAvailableSessionState and updateAvailableSessions actions to sessionSlice
- Added session_list_update WebSocket message handling in store
- Created useSessions hook with fetchSessions, createSession, deleteSession, stopSession, startSession, validatePath
- Exported useSessions, UseSessionsReturn, PathValidationResult from package index
- Updated core package build to generate TypeScript declaration files

## Task Commits

Each task was committed atomically:

| Task | Commit | Description |
|------|--------|-------------|
| 1 | e775391 | Add session list real-time update mechanism to Redux store |
| 3 | 17e8f24 | Export useSessions from package index |

Note: Task 2 (useSessions hook) was already implemented in commit c975477 as part of plan 10-01.

## API Endpoints Used

| Operation | Endpoint | Method |
|-----------|----------|--------|
| List sessions | /api/v1/sessions | GET |
| Create session | /api/v1/sessions | POST |
| Delete session | /api/v1/sessions/{id} | DELETE |
| Stop session | /api/v1/sessions/{id}/abort | POST |
| Validate path | /api/v1/fs/{path} | GET |

## WebSocket Messages

| Type | Direction | Purpose |
|------|-----------|---------|
| session_list_update | Server -> Client | Broadcast session state changes |

## Deviations from Plan

None - plan executed as designed. Task 2's useSessions hook was already implemented in a prior commit.

## Next Phase Readiness

- [x] useSessions hook provides all session operations needed by SessionList
- [x] API integration matches gateway endpoints
- [x] Real-time session list updates via WebSocket
- [x] Ready for SessionList component integration

## Key Files

### frontend/packages/ui/src/hooks/useSessions.ts
Main hook implementation with:
- `sessions`: SessionInfo[] - list of available sessions
- `isLoading`: boolean - loading state
- `error`: string | null - error message
- `refetch()`: Promise<void> - reload sessions from API
- `createSession(workingDirectory, name?)`: Promise<SessionInfo>
- `deleteSession(sessionId)`: Promise<void>
- `stopSession(sessionId)`: Promise<void>
- `startSession(sessionId)`: void (optimistic only)
- `validatePath(path)`: Promise<PathValidationResult>

### frontend/packages/core/src/store/sessionSlice.ts
Added:
- `updateAvailableSessionState`: Update individual session in availableSessions list
- `updateAvailableSessions`: Bulk update availableSessions list

### frontend/packages/core/src/store/index.ts
Added:
- Handler for `session_list_update` WebSocket message type
