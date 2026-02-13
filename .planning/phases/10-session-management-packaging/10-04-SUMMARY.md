---
phase: 10-session-management-packaging
plan: 04
subsystem: [build, packaging]
tags: [vite, umd, esm, cjs, css-modules, library-build]

# Dependency graph
requires:
  - phase: 05-ui-foundation
    provides: UI package structure with Tailwind CSS
provides:
  - Dual-format library builds (ESM, CJS, UMD)
  - CSS Modules configuration with ccc_ prefix
  - UMD global variables for legacy environments
affects: [packaging, distribution]

# Tech tracking
tech-stack:
  added: []
  patterns: [vite-library-mode, css-modules, umd-globals, esbuild-workaround]

key-files:
  created: []
  modified:
    - frontend/packages/core/vite.config.ts
    - frontend/packages/core/package.json
    - frontend/packages/ui/vite.config.ts
    - frontend/packages/ui/package.json

key-decisions:
  - "Use custom Vite plugin to skip esbuild transpile for UMD format (Vite 6 workaround)"
  - "Single entry point for core package to support UMD (sacrificed multi-entry for UMD compatibility)"
  - "CSS Modules with ccc_ prefix for scoped class names"
  - "sideEffects: false for core, sideEffects: ['*.css'] for UI"

patterns-established:
  - "UMD global variable naming: ControlClaudeCodeCore, ControlClaudeCodeUI"
  - "CSS output as styles.css via assetFileNames configuration"
  - "React and core dependencies externalized in library builds"

# Metrics
duration: 15min
completed: 2026-02-13
---

# Phase 10 Plan 04: Dual UMD + ESM Build Configuration Summary

**Configured Vite for dual UMD + ESM output with React externalized and CSS Modules enabled for both core and ui packages**

## Performance

- **Duration:** 15 min
- **Started:** 2026-02-13T14:48:50Z
- **Completed:** 2026-02-13T15:04:10Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments
- Core package builds to ESM, CJS, and UMD formats with ControlClaudeCodeCore global
- UI package builds to ESM, CJS, and UMD formats with ControlClaudeCodeUI global
- CSS Modules configured with ccc_ prefix for scoped class names
- React and core dependencies externalized (not bundled) in all formats
- package.json exports updated for all three formats plus CSS

## Task Commits

Each task was committed atomically:

1. **Task 1: Update core package Vite config for UMD** - `5c0864c` (feat)
2. **Task 2: Update ui package Vite config and package.json for UMD** - `a7d02d1` (feat)

_Note: Task 2 commit was part of a previous plan execution that included the same configuration_

## Files Created/Modified
- `frontend/packages/core/vite.config.ts` - Added UMD format, sourcemap, single entry point
- `frontend/packages/core/package.json` - Added UMD export, sideEffects: false
- `frontend/packages/ui/vite.config.ts` - Added UMD format, CSS Modules, skip esbuild plugin
- `frontend/packages/ui/package.json` - Added UMD export, sideEffects for CSS

## Decisions Made
- Used custom Vite plugin to skip esbuild transpile for UMD format (required due to Shiki's large JSON language data causing esbuild parse errors)
- Changed core package from multi-entry to single entry point to support UMD (sacrificed connection/store subpath exports for UMD compatibility)
- CSS Modules scoped class name format: ccc_[name]__[local]___[hash:base64:5]

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Vite 6 esbuild transpile failure for UMD format**
- **Found during:** Task 2 (UI package UMD build)
- **Issue:** Vite 6's esbuild transpile fails on large JSON data embedded in Shiki language files, causing "Expected ';' but found '.'" error at line 62738
- **Fix:** Created custom Vite plugin `skipEsbuildForUmd` that sets `__vite_skip_esbuild__` flag for UMD output format, bypassing the problematic esbuild transpile step
- **Files modified:** frontend/packages/ui/vite.config.ts
- **Verification:** Build succeeds with index.umd.js output (11.9MB due to Shiki data)
- **Committed in:** a7d02d1 (Task 2 commit)

**2. [Rule 3 - Blocking] Multi-entry points incompatible with UMD format**
- **Found during:** Task 1 (Core package UMD build)
- **Issue:** Vite Library Mode does not support multiple entry points with UMD format - throws "Multiple entry points are not supported when output formats include 'umd' or 'iife'"
- **Fix:** Changed core package from multi-entry (index, connection, store) to single entry (index.ts only)
- **Files modified:** frontend/packages/core/vite.config.ts, frontend/packages/core/package.json
- **Verification:** Build succeeds with single index.umd.js output
- **Committed in:** 5c0864c (Task 1 commit)

---

**Total deviations:** 2 auto-fixed (both Rule 3 - Blocking)
**Impact on plan:** Both fixes required for UMD support. Multi-entry removal is a trade-off documented in decisions.

## Issues Encountered
- Vite 6 internal esbuild transpile fails on large JSON strings in UMD format - resolved with custom plugin using internal `__vite_skip_esbuild__` flag
- UMD format fundamentally incompatible with multi-entry library builds - resolved by simplifying to single entry point

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Both packages build successfully with 3 formats (ESM, CJS, UMD)
- CSS output configured as styles.css
- Ready for package publishing/distribution

---
*Phase: 10-session-management-packaging*
*Completed: 2026-02-13*
