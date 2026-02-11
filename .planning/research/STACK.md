# Stack Research

**Domain:** Web Gateway for AI CLI Tool (Claude Code) + Reusable React Component Library
**Researched:** 2026-02-11
**Confidence:** HIGH (all core recommendations verified via official sources)

## Recommended Stack

### Go Backend — Core Technologies

| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Go | 1.26.0 | Language runtime | Current stable. Excellent subprocess management via `os/exec` + `context`. Goroutines are ideal for per-connection WebSocket handling and process monitoring. |
| Gin | 1.11.0 | HTTP framework | De facto Go web framework. 79k+ stars. v1.11.0 adds HTTP/3, custom JSON codecs. Minimal overhead, battle-tested middleware ecosystem. Requires Go 1.21+. |
| coder/websocket | 1.8.14 | WebSocket server | **Winner over gorilla and gobwas.** First-class `context.Context` support (critical for subprocess lifecycle binding), concurrent writes, proper close handshake, 1.75x faster masking, zero external deps. Maintained by Coder (enterprise backing). |
| modernc.org/sqlite | 1.45.0 | Database (config/sessions) | **Winner over mattn/go-sqlite3.** Pure Go, zero CGO — dramatically simplifies cross-compilation and CI. Bundles SQLite 3.51.2. v1.45.0 published 2026-02-07. |

### Go Backend — Supporting Libraries

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| golang.org/x/sync/errgroup | latest | Goroutine lifecycle | Managing concurrent subprocess monitors with error propagation. Use for "start N watchers, cancel all if one fails" patterns. |
| crypto/rand + encoding/hex | stdlib | Token generation | LAN auth token generation. No external dependency needed — stdlib is sufficient for random token auth. |
| encoding/json | stdlib | JSON serialization | REST API request/response. Gin uses this internally. For hot paths, consider `github.com/goccy/go-json` as Gin's custom JSON codec. |
| github.com/rs/cors | latest | CORS middleware | Cross-origin requests from embedded component. Gin has built-in CORS middleware too, but rs/cors is more configurable. |

### React Frontend — Core Technologies

| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| React | 19.2.4 | UI framework | Current stable. Project constraint. React 19 brings use() hook, server components (not needed here but ecosystem alignment matters). |
| TypeScript | 5.9.3 | Type safety | Current stable. Non-negotiable for a component library — consumers expect `.d.ts` type definitions. |
| Vite | 6.x (create-vite 8.3.0) | Build tooling | Library mode natively outputs ESM + UMD from single config. Rollup-based production builds. Fast HMR for development. |
| Zustand | 5.0.11 | State management | Tiny (1KB), hook-based, no Provider wrapper needed. Critical for embeddable components — no context pollution in host app. Vanilla store option for non-React internals. |

### React Frontend — UI Libraries

| Library | Version | Purpose | Why Recommended |
|---------|---------|---------|-----------------|
| @tanstack/react-virtual | 3.13.18 | Virtual scrolling | **Winner over react-window for this project.** Headless (no DOM opinions), supports dynamic row heights (critical for variable-length AI messages), 10-15KB. Smooth 60FPS. |
| react-markdown | 10.1.0 | Markdown rendering | Safe by default (no dangerouslySetInnerHTML). Plugin architecture via remark/rehype ecosystem. 100% CommonMark + GFM via plugin. |
| remark-gfm | 4.x | GFM support | Adds tables, task lists, strikethrough, footnotes, autolinks to react-markdown. Essential for AI code assistant output. |
| @shikijs/rehype | (shiki 3.22.0) | Code syntax highlighting | **Winner over Prism/highlight.js.** TextMate grammar accuracy (same as VS Code), lazy-loads languages on demand, dual theme support (light/dark). Integrates directly into react-markdown via rehype plugin pipeline. |
| partysocket | latest | WebSocket client | Auto-reconnection with message buffering, configurable retry with exponential backoff. Drop-in WebSocket API replacement. Multi-platform. Actively maintained fork of reconnecting-websocket. |

### Build & Development Tools

| Tool | Purpose | Notes |
|------|---------|-------|
| Vite (library mode) | Component library build | `build.lib` config outputs ESM + UMD. Externalize `react` and `react-dom`. CSS bundled as separate importable file. |
| Rollup (via Vite) | Production bundling | Vite uses Rollup internally for library builds. Tree-shaking, code splitting handled automatically. |
| vite-plugin-dts | Type declaration generation | Generates `.d.ts` files from TypeScript source for library consumers. |
| Vitest | Testing | Vite-native test runner. Same config, same transforms. Fast. |
| ESLint + Prettier | Code quality | Standard for React/TS projects. |

## Architecture-Specific Stack Decisions

### WebSocket: coder/websocket (HIGH confidence)

**Decision:** Use `coder/websocket` v1.8.14, not gorilla/websocket or gobwas/ws.

**Detailed rationale:**

| Criterion | coder/websocket | gorilla/websocket | gobwas/ws |
|-----------|----------------|-------------------|-----------|
| Context support | First-class `context.Context` | Manual via goroutine | None |
| Concurrent writes | Built-in | Requires mutex | Manual |
| Maintenance | Coder (enterprise) | Community (v1.5.3, Jun 2024) | Community |
| Close handshake | Proper implementation | Partial | Manual |
| Memory per conn | ~2KB overhead | Lower | Lowest |
| API surface | Minimal, idiomatic | Larger, callback-based | Low-level |
| Compression | Full permessage-deflate | No-context-takeover only | Via wsflate pkg |

**Why context.Context matters here:** Each WebSocket connection maps to a Claude Code subprocess. When the WebSocket disconnects, `context.Context` cancellation naturally propagates to kill the subprocess. With gorilla, you'd need manual goroutine management for this — error-prone and harder to reason about.

**Why NOT gobwas/ws:** It's the fastest (zero-allocation), but it's a low-level toolkit. You'd rebuild connection management, close handshake, and context integration yourself. Not worth it for <1000 concurrent connections (LAN tool).

### SQLite: modernc.org/sqlite (HIGH confidence)

**Decision:** Use `modernc.org/sqlite` v1.45.0, not mattn/go-sqlite3.

| Criterion | modernc.org/sqlite | mattn/go-sqlite3 |
|-----------|-------------------|------------------|
| CGO required | No (pure Go) | Yes |
| Cross-compilation | Trivial | Painful (need C toolchain per target) |
| CI complexity | Standard `go build` | Need gcc, platform-specific setup |
| SQLite version | 3.51.2 | 3.x (varies) |
| Performance | ~10-20% slower than C | Native C speed |
| Windows build | Just works | Requires MinGW/MSYS2 |

**Why pure Go matters here:** This is a developer tool that ships as a single binary. CGO-free means `GOOS=windows GOARCH=amd64 go build` just works. No C compiler needed on any platform. The 10-20% SQLite performance difference is irrelevant — we're storing config and session metadata, not running analytics queries.

**Caveat:** modernc.org/sqlite has a fragile dependency on `modernc.org/libc`. Pin the exact version from their go.mod. Don't let `go get -u` blindly upgrade it.

### Virtual Scrolling: @tanstack/react-virtual (HIGH confidence)

**Decision:** Use `@tanstack/react-virtual` v3.13.18, not react-window.

| Criterion | @tanstack/react-virtual | react-window |
|-----------|------------------------|--------------|
| Dynamic row heights | Native `estimateSize` + measurement | Requires `VariableSizeList` + manual measurement |
| Headless | Yes (no DOM opinions) | No (renders wrapper divs) |
| Horizontal/grid | Single hook handles all | Separate components |
| Bundle size | 10-15KB | ~6KB |
| Styling freedom | Complete (you render everything) | Limited (fixed wrapper structure) |
| React 19 compat | Yes | Yes (v2.2.6) |

**Why headless matters here:** As an embeddable component library, we can't impose DOM structure on host apps. @tanstack/virtual gives us a virtualizer that returns "which items to render and where" — we control all markup. react-window forces its own wrapper divs and scroll containers.

**Why dynamic heights matter:** AI chat messages vary wildly in length — a one-line response vs. a 200-line code block. @tanstack/virtual's `estimateSize` + measurement callback handles this natively. react-window's `VariableSizeList` requires you to pre-calculate or cache heights manually, which is the exact pattern that causes HAPI's UI lag.

### Syntax Highlighting: Shiki via @shikijs/rehype (HIGH confidence)

**Decision:** Use Shiki 3.22.0 via `@shikijs/rehype`, not Prism or highlight.js.

| Criterion | Shiki | Prism | highlight.js |
|-----------|-------|-------|-------------|
| Accuracy | TextMate grammars (VS Code level) | Regex-based (misses edge cases) | Regex-based |
| Theme system | VS Code themes directly | Custom CSS | Custom CSS |
| Lazy loading | Per-language on demand | All or manual chunks | All or manual |
| Bundle impact | ~200KB initial + per-lang | ~20KB + languages | ~30KB + languages |
| react-markdown integration | Native via rehype plugin | Requires custom component | Requires custom component |
| Dark/light mode | Dual theme built-in | Manual CSS switching | Manual CSS switching |

**Why Shiki for an AI code assistant:** Users will see code in dozens of languages. Shiki's TextMate grammars produce VS Code-identical highlighting — users see the same colors they see in their editor. Prism/highlight.js use regex approximations that break on complex syntax (nested template literals, decorators, etc.).

**Bundle size concern:** Shiki's initial load is ~200KB (WASM + core). For a chat UI that's already loading React, this is acceptable. Languages load on-demand (~5-50KB each), so you only pay for languages actually used in the conversation.

**Integration pattern:**
```tsx
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import rehypeShiki from '@shikijs/rehype'

<ReactMarkdown
  remarkPlugins={[remarkGfm]}
  rehypePlugins={[[rehypeShiki, {
    themes: { light: 'github-light', dark: 'github-dark' }
  }]]}
>
  {message.content}
</ReactMarkdown>
```

### State Management: Zustand (HIGH confidence)

**Decision:** Use Zustand 5.0.11, not Redux, Jotai, or React Context.

**Why Zustand for an embeddable component library:**
- No `<Provider>` wrapper needed — critical for embeddable components. Redux/Context require wrapping the host app or component tree.
- Vanilla store mode — WebSocket message handlers can update state outside React render cycle. No `useEffect` chains.
- Selector-based subscriptions — only re-render components that care about changed state. Essential for chat performance (new message shouldn't re-render the entire message list).
- 1KB gzipped — negligible addition to library bundle.

### WebSocket Client: partysocket (MEDIUM confidence)

**Decision:** Use `partysocket` for browser WebSocket client, not raw WebSocket or reconnecting-websocket.

**Rationale:** partysocket is an actively maintained fork of reconnecting-websocket (last release 2020, effectively unmaintained). Same API, but with:
- Active maintenance and bug fixes
- Message buffering during disconnection
- Configurable exponential backoff
- Drop-in WebSocket API compatibility

**Alternative:** If you want zero dependencies, the native `WebSocket` API + a 50-line reconnection wrapper is viable. But partysocket handles edge cases (buffering, timeout, backoff) that you'd eventually reimplement.

## Installation

### Go Backend

```bash
# Initialize module
go mod init github.com/user/control-claude-code

# Core dependencies
go get github.com/gin-gonic/gin@v1.11.0
go get nhooyr.io/websocket@v1.8.14  # coder/websocket import path
go get modernc.org/sqlite@v1.45.0

# Supporting
go get github.com/rs/cors
go get golang.org/x/sync
```

### React Frontend

```bash
# Core
npm install react@^19.2.4 react-dom@^19.2.4 zustand@^5.0.11

# UI libraries
npm install @tanstack/react-virtual@^3.13.18 react-markdown@^10.1.0 remark-gfm@^4.0.0 @shikijs/rehype@^3.22.0

# WebSocket client
npm install partysocket

# Dev dependencies
npm install -D typescript@^5.9.3 vite@^6.0.0 @vitejs/plugin-react vitest vite-plugin-dts
npm install -D eslint prettier @types/react @types/react-dom
```

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| coder/websocket | gorilla/websocket v1.5.3 | If you need the absolute lowest memory per connection (millions of conns). Not relevant for LAN tool. |
| coder/websocket | gobwas/ws | If you need zero-allocation performance at massive scale (100K+ conns) and are willing to build connection management yourself. |
| modernc.org/sqlite | mattn/go-sqlite3 | If you need maximum SQLite performance (heavy query workloads) and don't mind CGO cross-compilation complexity. |
| @tanstack/react-virtual | react-window v2.2.6 | If all rows are fixed height and you want the smallest bundle (~6KB). Not suitable for variable-height chat messages. |
| Shiki | Prism | If bundle size is the absolute top priority and you only need ~5 languages. Prism is ~20KB vs Shiki's ~200KB initial. |
| Shiki | highlight.js | Same as Prism. Slightly larger than Prism but more languages out of box. |
| Zustand | Jotai | If you prefer atomic state model. Both are from pmndrs. Zustand is better for "one store, many selectors" pattern (chat state). Jotai is better for "many independent atoms" pattern. |
| partysocket | reconnecting-websocket | Never. partysocket is its maintained successor. |
| partysocket | Native WebSocket | If you want zero deps and are willing to write reconnection logic yourself. Viable for simple cases. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| gorilla/websocket | No context.Context support. Callback-based ping/pong. Requires manual mutex for concurrent writes. Community-maintained with slower release cadence. | coder/websocket |
| mattn/go-sqlite3 | Requires CGO. Cross-compilation needs C toolchain per platform. Windows builds need MinGW. CI setup is painful. | modernc.org/sqlite |
| Redux / Redux Toolkit | Provider wrapper required — breaks embeddable component pattern. Massive boilerplate for simple state. ~10KB+ added to library bundle. | Zustand |
| React Context for global state | Re-renders entire subtree on any state change. No selector support. Performance disaster for chat with 1000+ messages. | Zustand |
| socket.io (Go + JS) | Overkill. Adds custom protocol layer over WebSocket. Larger bundle. You don't need rooms, namespaces, or fallback polling for a LAN tool. | coder/websocket + partysocket |
| Prism (for this project) | Regex-based highlighting misses edge cases in complex syntax. No native react-markdown integration (requires custom component override). Manual dark/light theme switching. | Shiki via @shikijs/rehype |
| react-virtualized | Predecessor to react-window. Massive bundle (~100KB). Unmaintained. | @tanstack/react-virtual |
| marked (for React) | Not a React component — outputs raw HTML string requiring dangerouslySetInnerHTML. XSS risk. No plugin ecosystem for rehype integration. | react-markdown |

## Stack Patterns by Variant

**If embedding in Electron/Tauri (desktop app):**
- SQLite path can be absolute filesystem path
- WebSocket connects to localhost — no TLS needed
- Consider `file://` protocol for static assets

**If deploying as standalone web service (not just LAN):**
- Add TLS termination (reverse proxy or Gin's TLS config)
- Replace token auth with proper session management
- Consider rate limiting middleware for Gin
- Add CSRF protection

**If component library needs SSR support (Next.js consumers):**
- Shiki supports SSR natively (runs in Node.js)
- @tanstack/react-virtual supports SSR
- Zustand has SSR-compatible patterns
- Ensure partysocket only initializes client-side

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| Gin v1.11.0 | Go >= 1.21 | Minimum Go version bumped in v1.11.0 |
| coder/websocket v1.8.14 | Go >= 1.21 | Uses generics and modern stdlib features |
| modernc.org/sqlite v1.45.0 | Go >= 1.21 | Pin `modernc.org/libc` version from their go.mod |
| React 19.2.4 | react-dom 19.2.4 | Must match exactly |
| react-markdown 10.1.0 | React >= 18 | Uses modern React features |
| @tanstack/react-virtual 3.13.18 | React >= 18 | Hooks-based API |
| Zustand 5.0.11 | React >= 18 | v5 dropped React 17 support |
| Shiki 3.22.0 | Any (framework-agnostic) | rehype plugin works with react-markdown 10.x |
| Vite 6.x | Node >= 18 | Library mode outputs ESM + UMD |
| TypeScript 5.9.3 | Vite 6.x, React 19 | Full support for React 19 types |

## Vite Library Mode Configuration

```typescript
// vite.config.ts for component library
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import dts from 'vite-plugin-dts'
import { resolve } from 'path'

export default defineConfig({
  plugins: [
    react(),
    dts({ rollupTypes: true }) // Bundle .d.ts into single file
  ],
  build: {
    lib: {
      entry: resolve(__dirname, 'src/index.ts'),
      name: 'ClaudeCodeUI', // Global name for UMD
      fileName: (format) => `claude-code-ui.${format}.js`
    },
    rollupOptions: {
      external: ['react', 'react-dom', 'react/jsx-runtime'],
      output: {
        globals: {
          react: 'React',
          'react-dom': 'ReactDOM',
          'react/jsx-runtime': 'jsxRuntime'
        }
      }
    }
  }
})
```

```json
// package.json exports
{
  "name": "@anthropic/claude-code-ui",
  "type": "module",
  "main": "./dist/claude-code-ui.umd.cjs",
  "module": "./dist/claude-code-ui.es.js",
  "types": "./dist/index.d.ts",
  "exports": {
    ".": {
      "import": "./dist/claude-code-ui.es.js",
      "require": "./dist/claude-code-ui.umd.cjs",
      "types": "./dist/index.d.ts"
    },
    "./style.css": "./dist/style.css"
  },
  "peerDependencies": {
    "react": ">=18.0.0",
    "react-dom": ">=18.0.0"
  }
}
```

## Sources

- [coder/websocket GitHub](https://github.com/coder/websocket) — v1.8.14, features, comparison with gorilla (HIGH confidence)
- [gorilla/websocket GitHub](https://github.com/gorilla/websocket) — v1.5.3, maintenance status (HIGH confidence)
- [gobwas/ws GitHub](https://github.com/gobwas/ws) — v1.x, zero-allocation features (HIGH confidence)
- [modernc.org/sqlite pkg.go.dev](https://pkg.go.dev/modernc.org/sqlite) — v1.45.0, CGO-free, SQLite 3.51.2 (HIGH confidence)
- [mattn/go-sqlite3 GitHub releases](https://github.com/mattn/go-sqlite3/releases) — v1.14.16 (HIGH confidence)
- [Gin GitHub releases](https://github.com/gin-gonic/gin/releases) — v1.11.0, Go 1.21 requirement (HIGH confidence)
- [React GitHub releases](https://github.com/facebook/react/releases) — v19.2.4 (HIGH confidence)
- [TypeScript GitHub releases](https://github.com/microsoft/TypeScript/releases) — v5.9.3 (HIGH confidence)
- [Vite GitHub releases](https://github.com/vitejs/vite/releases) — create-vite 8.3.0 (HIGH confidence)
- [Vite build docs](https://vite.dev/guide/build.html) — Library mode configuration (HIGH confidence)
- [Zustand GitHub releases](https://github.com/pmndrs/zustand/releases) — v5.0.11 (HIGH confidence)
- [@tanstack/react-virtual GitHub](https://github.com/TanStack/virtual) — v3.13.18, headless virtual scrolling (HIGH confidence)
- [react-window GitHub releases](https://github.com/bvaughn/react-window/releases) — v2.2.6, actively maintained (HIGH confidence)
- [Shiki install docs](https://shiki.style/guide/install) — v3.22.0, lazy loading (HIGH confidence)
- [@shikijs/rehype docs](https://shiki.style/packages/rehype) — rehype plugin integration (HIGH confidence)
- [react-markdown GitHub](https://github.com/remarkjs/react-markdown) — v10.1.0 (HIGH confidence)
- [remark-gfm GitHub](https://github.com/remarkjs/remark-gfm) — v4.x, GFM features (HIGH confidence)
- [partysocket GitHub](https://github.com/partykit/partykit/tree/main/packages/partysocket) — reconnecting WebSocket (MEDIUM confidence)
- [reconnecting-websocket GitHub](https://github.com/pladaria/reconnecting-websocket) — v4.4.0, unmaintained since 2020 (HIGH confidence)
- [Go downloads](https://go.dev/dl/) — Go 1.26.0 (HIGH confidence)

---
*Stack research for: Claude Code Web Controller — AI CLI Gateway + React Component Library*
*Researched: 2026-02-11*
