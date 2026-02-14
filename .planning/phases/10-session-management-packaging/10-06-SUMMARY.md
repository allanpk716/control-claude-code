---
phase: 10-session-management-packaging
plan: 06
subsystem: testing
tags: [integration-test, vite, react, npm-link, esm, umd]

# Dependency graph
requires:
  - phase: 10-04
    provides: UMD/ESM build outputs for core and ui packages
  - phase: 10-05
    provides: CSS isolation with styles.css output
provides:
  - Integration test scaffold verifying third-party app compatibility
  - Verification that React externalization works correctly
  - Confirmation that CSS loads without 404 errors
affects: []

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Integration test using file: path for local package linking
    - Vite dev server with proxy configuration for gateway API

key-files:
  created:
    - tmp/integration-test/package.json
    - tmp/integration-test/index.html
    - tmp/integration-test/vite.config.js
    - tmp/integration-test/main.jsx
  modified:
    - frontend/packages/ui/vite.config.ts

key-decisions:
  - "vite.config.ts outDir changed from '../../dist/ui' to 'dist' to match package.json exports"

patterns-established:
  - "Integration test pattern: third-party React app using file: dependencies to test local packages"

# Metrics
duration: 8min
completed: 2026-02-14
---

# Phase 10 Plan 06: Integration Smoke Test Summary

**Integration test scaffold verifying @control-claude-code/ui works in third-party Vite React app with proper React externalization and CSS loading**

## Performance

- **Duration:** 8 min
- **Started:** 2026-02-14T10:00:00Z
- **Completed:** 2026-02-14T10:08:00Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments

- Created integration test scaffold in tmp/integration-test/ with Vite + React setup
- Verified ESM imports from @control-claude-code/ui and @control-claude-code/core work correctly
- Confirmed React externalization prevents "Invalid hook call" errors
- Verified CSS styles.css loads without 404 errors
- Fixed build output path mismatch in vite.config.ts

## Task Commits

Each task was committed atomically:

1. **Task 1: Create integration test app scaffold** - `c088f49` (feat)
2. **Task 2: Create test app entry point** - included in `c088f49` (feat)

**Bug fix commit:** `bdf7af0` (fix: correct ui package outDir for integration test)

## Files Created/Modified

- `tmp/integration-test/package.json` - Test app dependencies with file: links to local packages
- `tmp/integration-test/index.html` - HTML entry point with root div
- `tmp/integration-test/vite.config.js` - Vite config with API proxy to gateway
- `tmp/integration-test/main.jsx` - React app importing ChatInterface, SessionList, useSessions
- `frontend/packages/ui/vite.config.ts` - Fixed outDir from '../../dist/ui' to 'dist'

## Decisions Made

- **vite.config.ts outDir fix**: Changed outDir from relative path `../../dist/ui` to `dist` to match package.json exports configuration. This ensures the built files are placed where package.json expects them.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed incorrect build output directory**
- **Found during:** Integration test verification
- **Issue:** vite.config.ts had outDir set to `../../dist/ui` but package.json exports pointed to `./dist/index.js`. This caused npm package resolution to fail when importing from third-party app.
- **Fix:** Changed outDir to `dist` in frontend/packages/ui/vite.config.ts
- **Files modified:** frontend/packages/ui/vite.config.ts
- **Verification:** npm install succeeds, imports resolve correctly, no module not found errors
- **Committed in:** bdf7af0

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Fix was necessary for package exports to work correctly. No scope creep.

## Issues Encountered

None - plan executed smoothly after the build path fix.

## Verification Results

Integration test verification completed successfully:

1. **Page Load**: Browser opens to http://localhost:5173 with title "Claude Code UI Integration Test"
2. **React Rendering**: Root element contains children (React renders correctly)
3. **No React Hook Errors**: Console shows no "Invalid hook call" warnings - React externalization works
4. **No CSS 404 Errors**: styles.css loads correctly from @control-claude-code/ui/styles.css
5. **Backend Connection Errors**: Expected (gateway not running during test) - WebSocket connection refused is normal

Build outputs verified:
- `frontend/packages/ui/dist/index.js` (ESM format)
- `frontend/packages/ui/dist/index.cjs` (CommonJS format)
- `frontend/packages/ui/dist/index.umd.js` (UMD format)
- `frontend/packages/ui/dist/styles.css` (CSS Modules output)

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Phase 10 complete - all packaging and integration testing verified
- Library is ready for third-party consumption via npm publish or file: linking
- Documentation could be enhanced with usage examples (optional future work)

---
*Phase: 10-session-management-packaging*
*Completed: 2026-02-14*
