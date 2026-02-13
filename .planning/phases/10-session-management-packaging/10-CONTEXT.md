# Phase 10: Session Management & Packaging - Context

**Gathered:** 2026-02-13
**Status:** Ready for planning

<domain>
## Phase Boundary

This phase delivers two core capabilities: (1) Session management UI where users can view, create, start, and stop multiple sessions with real-time status indicators, and (2) Component library packaging as UMD/ESM bundles with isolated styles ready for third-party integration. Authentication, WebSocket communication, and core chat features are handled by earlier phases.

</domain>

<decisions>
## Implementation Decisions

### Session List Interface

- **Layout style:** Compact list layout (similar to terminal session lists) — one session per row with efficient space usage
- **Status indicators:** Colored dot badges using standard semantic colors:
  - Running: green
  - Stopped: gray
  - Error: red
  - Restarting: yellow
- **Information density:** Each session item displays:
  - Session name (user-defined)
  - Status (via colored dot badge)
  - Working directory path
  - Creation timestamp
  - Last activity timestamp
- **Operation triggers:** Hover to reveal action buttons (Start/Stop/Delete) — buttons hidden by default to reduce visual noise
- **Empty state:** Friendly empty state with icon, explanatory text, and a "Create Session" button
- **Sorting:** Sessions sorted by creation time (newest first)
- **Naming:** User-defined session names, default to "Session 1", "Session 2", etc. if not specified
- **Color scheme:** Standard semantic colors — no user customization needed

### Session Creation Flow

- **Directory selection:** System directory picker dialog — native OS file browser for folder selection
- **Validation timing:** Real-time validation — check path existence as user selects/inputs, immediate feedback
- **Duplicate handling:** Allow multiple sessions for the same directory — each session is independent
- **UI entry point:** Inline form at top of session list — expands when "Create Session" clicked, collapses after creation

### Build Configuration

- **Output formats:** Dual output — both UMD and ESM bundles for maximum compatibility
- **React handling:** Externalize React — treat as peer dependency, provided by host application to minimize bundle size
- **Tree-shaking verification:** Required — verify unused code is eliminated in production builds
- **Build validation:** Automated integration tests — post-build script runs minimal example to ensure output is functional

### CSS Isolation

- **Isolation strategy:** CSS Modules — Vite's built-in CSS Modules with automatically scoped class names (e.g., `ChatContainer_hash123`)
- **Tailwind handling:** Bundle Tailwind utility classes into the library — host application doesn't need Tailwind installed
- **Customization:** CSS variables — expose theming variables (e.g., `--ccc-primary-color`) for user customization
- **CSS organization:** Modular split — per-component CSS files, users only load styles for components they import

</decisions>

<specifics>
## Specific Ideas

- Session list should feel like a lightweight terminal session manager — not a heavy dashboard
- Hover-to-reveal pattern keeps the interface clean while making actions accessible
- CSS Modules chosen over manual namespacing for automated collision prevention
- Bundling Tailwind simplifies integration for users who don't use Tailwind in their apps
- Real-time path validation prevents user frustration from typos or non-existent directories

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 10-session-management-packaging*
*Context gathered: 2026-02-13*
