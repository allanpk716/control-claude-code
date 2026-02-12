---
phase: 06-streaming-renderer-virtual-scroll
plan: 03
subsystem: ui
tags: [react, use-stick-to-bottom, auto-scroll, chat, scroll-behavior]

# Dependency graph
requires:
  - phase: 06-02
    provides: MessageList with Virtuoso for virtualized rendering
provides:
  - ChatContainer with intelligent stick-to-bottom behavior
  - ScrollToBottom floating button component
  - useAutoScroll hook for scroll state management
affects: [07-input-composer]

# Tech tracking
tech-stack:
  added: [use-stick-to-bottom@1.1.3]
  patterns: [stick-to-bottom pattern, user scroll detection, escape tracking]

key-files:
  created:
    - frontend/packages/ui/src/hooks/useAutoScroll.ts
    - frontend/packages/ui/src/hooks/index.ts
    - frontend/packages/ui/src/components/chat/ScrollToBottom.tsx
    - frontend/packages/ui/src/components/chat/ChatContainer.tsx
  modified:
    - frontend/packages/ui/src/components/chat/index.ts
    - frontend/packages/ui/src/index.ts

key-decisions:
  - "use-stick-to-bottom library for scroll behavior (handles resize, streaming, edge cases)"
  - "StickToBottom component wrapper with smooth resize/initial animation"
  - "ScrollToBottom button appears when escapedFromLock or not at bottom"
  - "useAutoScroll hook as standalone utility for custom scroll scenarios"

patterns-established:
  - "Stick-to-bottom: Auto-scroll when at bottom, stop when user scrolls up"
  - "Escape tracking: Detect user scroll-up gesture to disable auto-follow"
  - "Floating button: Bottom-right scroll-to-bottom button with message count badge"

# Metrics
duration: 4min
completed: 2026-02-12
---

# Phase 6 Plan 3: Auto-Scroll & Scroll-To-Bottom Summary

**Intelligent auto-scroll behavior using use-stick-to-bottom with user scroll detection, escape tracking, and floating scroll-to-bottom button**

## Performance

- **Duration:** 4 min
- **Started:** 2026-02-12T11:15:44Z
- **Completed:** 2026-02-12T11:19:47Z
- **Tasks:** 4
- **Files modified:** 6

## Accomplishments
- Installed use-stick-to-bottom library for intelligent scroll behavior
- Created useAutoScroll hook with at-bottom detection and escape tracking
- Built ScrollToBottom floating button component with message count badge
- Integrated ChatContainer with MessageList and store for streaming auto-follow

## Task Commits

Each task was committed atomically:

1. **Task 1: Install use-stick-to-bottom** - `fb98791` (chore)
2. **Task 2: Create useAutoScroll hook** - `9599907` (feat)
3. **Task 3: Create ScrollToBottom component** - `23b7eaa` (feat)
4. **Task 4: Create ChatContainer component** - `13be12c` (feat)

## Files Created/Modified
- `frontend/packages/ui/src/hooks/useAutoScroll.ts` - Auto-scroll state hook with threshold detection
- `frontend/packages/ui/src/hooks/index.ts` - Barrel export for hooks
- `frontend/packages/ui/src/components/chat/ScrollToBottom.tsx` - Floating scroll-to-bottom button
- `frontend/packages/ui/src/components/chat/ChatContainer.tsx` - Main chat container with stick-to-bottom
- `frontend/packages/ui/src/components/chat/index.ts` - Updated barrel export
- `frontend/packages/ui/src/index.ts` - Updated package exports

## Decisions Made
- Used use-stick-to-bottom library instead of custom scroll implementation (handles edge cases like window resize, content height changes, scroll gesture detection)
- useAutoScroll hook kept as standalone utility for scenarios where StickToBottom component isn't suitable
- ScrollToBottom button shows at fixed bottom-right position (bottom-24 right-6) to avoid input area overlap
- ChatContainer uses render props pattern with MessageListContent for context access

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Auto-scroll behavior complete with intelligent user scroll detection
- ChatContainer ready for input slot integration (Phase 7)
- All chat components (ChatContainer, MessageList, MessageItem, ScrollToBottom) exported from @control-claude-code/ui

---
*Phase: 06-streaming-renderer-virtual-scroll*
*Completed: 2026-02-12*
