# Feature Research

**Domain:** AI Coding Assistant Web Gateway & Embeddable UI Components
**Researched:** 2026-02-11
**Confidence:** MEDIUM-HIGH

## Feature Landscape

### Table Stakes (Users Expect These)

Features users assume exist. Missing these = product feels incomplete.

#### Chat & Conversation

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Streaming message display (SSE) | Every AI chat streams tokens in real-time; batch responses feel broken | MEDIUM | Gateway must proxy Claude Code's stdout as SSE/WebSocket stream. React component needs incremental DOM updates without re-rendering entire message |
| Markdown rendering in messages | Claude Code outputs markdown natively; raw text is unreadable | LOW | Use `react-markdown` + `remark-gfm`. Must handle nested code blocks, tables, lists |
| Syntax-highlighted code blocks | Primary use case is code — unhighlighted code is unusable | LOW | `highlight.js` or `Prism.js` via rehype plugin. Must support 30+ languages minimum |
| Code block copy button | Universal in every AI chat UI (ChatGPT, Claude.ai, Copilot Chat) | LOW | One-click clipboard copy on each code block. Show "Copied!" feedback |
| Conversation history / session list | Users expect to resume previous sessions; Copilot Chat, Open WebUI, NextChat all persist history | MEDIUM | Gateway needs session persistence (SQLite or file-based). Component needs session list sidebar |
| Multi-turn conversation context | Claude Code is inherently multi-turn; single-shot would break the mental model | LOW | Gateway maintains the Claude Code process per session; context is automatic |
| Message input with keyboard submit | Enter to send, Shift+Enter for newline — universal convention | LOW | Textarea with keyboard event handling |
| Loading / thinking indicator | Users need to know the AI is working, especially for long tool-use chains | LOW | Animated indicator during Claude Code's "thinking" and tool execution phases |

#### File System Interaction

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| File tree / workspace browser | Cursor, Windsurf, VS Code extension all show project structure; users need spatial awareness of what Claude is touching | HIGH | Gateway must expose filesystem listing API. React tree component with expand/collapse, file icons by type |
| File content preview | When Claude references or edits a file, users want to see it | MEDIUM | Read-only code viewer with syntax highlighting. Monaco Editor (read-only mode) or lighter alternative |
| Diff view for file changes | Cursor shows inline diffs, VS Code extension shows side-by-side diffs — this is how users verify AI edits | HIGH | Gateway must capture before/after state of edits. Use Monaco diff editor or custom unified diff renderer |
| File change accept/reject | VS Code extension and Cursor both let users accept or reject individual changes | HIGH | Requires Gateway to buffer changes and apply only on approval. Component needs accept/reject buttons per change |

#### Permission & Approval

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Tool-use approval prompts | Claude Code's core safety model — it asks before writing files, running commands. Web UI MUST replicate this | HIGH | Gateway intercepts Claude Code's permission prompts from stdin/stdout, surfaces them as structured approval requests. Component renders approve/deny UI with context (what tool, what args) |
| Approval with context display | Users need to see WHAT is being approved (file path, command, etc.) | MEDIUM | Parse Claude Code's permission prompt format. Show tool name, arguments, affected paths |
| "Always allow" / allowlist management | Claude Code supports `Bash(npm run *)` style allowlists; web UI should too | MEDIUM | Gateway writes to `.claude/settings.local.json`. Component needs "Always allow this" checkbox on approval prompts |

#### Session & Process Management

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Session start/stop | Users must be able to start a new Claude Code session and terminate it | MEDIUM | Gateway manages Claude Code child processes. Clean process lifecycle (spawn, monitor, kill) |
| Session status indicator | Is Claude Code running? Idle? Processing? Users need to know | LOW | Gateway reports process state via API. Component shows status badge |
| Working directory selection | Claude Code operates in a project directory; users must choose which project | LOW | Directory picker or path input at session creation |
| Error display and recovery | When Claude Code crashes or errors, users need clear feedback and a way to restart | MEDIUM | Gateway detects process exit, captures stderr. Component shows error state with "Restart" action |

### Differentiators (Competitive Advantage)

Features that set the product apart. Not required, but valuable.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Embeddable component library (UMD/ESM) | Core differentiator — no competitor offers drop-in React components for Claude Code integration. Cursor/Windsurf are monolithic IDEs, not component libraries | HIGH | Must design clean component API: `<ClaudeChat />`, `<FileTree />`, `<DiffViewer />`, `<ApprovalPrompt />`. UMD bundle for script-tag usage, ESM for bundlers |
| Multi-session dashboard | Manage multiple Claude Code sessions simultaneously — like having multiple terminal tabs but with richer UI | MEDIUM | Gateway supports multiple concurrent Claude Code processes. Dashboard component shows all sessions with status |
| Headless Gateway API (REST/WebSocket) | Gateway usable without the React components — enables custom UIs, CLI tools, automation scripts, CI/CD integration | MEDIUM | Well-documented OpenAPI spec. WebSocket for streaming. This is what makes the project a platform, not just an app |
| Theme system (light/dark/custom) | Developer preference is strong; dark mode is near-mandatory for dev tools | MEDIUM | CSS custom properties based theming. Ship light + dark. Allow custom theme objects |
| Keyboard shortcut system | Power users expect keyboard-driven workflows (Cmd+K, Cmd+Enter, etc.) | LOW | Configurable shortcut map. Focus management between chat input, file tree, diff view |
| Terminal output rendering | Claude Code runs shell commands; showing raw terminal output with ANSI colors is valuable | HIGH | xterm.js integration for rich terminal rendering. Or simplified ANSI-to-HTML for lighter weight |
| Responsive / mobile-friendly layout | Access Claude Code from tablet or phone in a pinch | MEDIUM | CSS Grid/Flexbox responsive breakpoints. Collapsible sidebar. Touch-friendly approval buttons |
| Cost/token usage display | Claude Code consumes API tokens; visibility into cost is valuable for teams | LOW | Gateway tracks token counts from Claude Code output. Component shows running total per session |
| Conversation export (markdown/JSON) | Share or archive coding sessions | LOW | Gateway endpoint to export session history. Component adds export button |
| @ mentions for file context | Cursor and Windsurf both support @file, @folder references; intuitive for directing AI attention | MEDIUM | Autocomplete dropdown triggered by @. Gateway resolves paths and injects into Claude Code context |
| Image/screenshot paste support | Copilot Chat and Claude Code both support image input; paste a screenshot to discuss UI | MEDIUM | Clipboard paste handler, image upload to Gateway, forward to Claude Code as image input |

### Anti-Features (Commonly Requested, Often Problematic)

Features that seem good but create problems.

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Built-in code editor (full IDE) | "Let me edit files directly in the web UI" | Scope explosion — you're building VS Code. Monaco is 5MB+. Editing conflicts with Claude's edits. You become responsible for save/undo/conflict resolution | Read-only file preview + diff view. Users edit in their real IDE; this UI is for AI interaction and review |
| Real-time collaborative editing | "Multiple users editing with Claude simultaneously" | Requires CRDT/OT infrastructure (massive complexity). Claude Code is single-process, single-user by design | Single-user sessions. Share session view (read-only) for pair programming observation |
| Auto-approve all operations | "I trust Claude, just let it run" | Defeats the safety model. One bad `rm -rf` away from disaster. Claude Code's permission system exists for good reason | "Always allow" rules for specific safe patterns (e.g., `Bash(npm test)`). Never blanket auto-approve |
| Git UI (commit, push, branch, merge) | "Full git workflow in the web UI" | Massive scope. Git UIs are their own product category. Claude Code already handles git via commands | Show git status/diff as read-only info. Let Claude Code execute git commands with approval |
| Plugin/extension system | "Let users add custom features" | V1 complexity killer. API surface becomes a contract. Backward compatibility burden before you know what the API should be | Well-designed component props and Gateway API. Plugin system is a v3+ consideration after API stabilizes |
| Syntax-aware code editing with LSP | "Autocomplete and error checking in the web viewer" | Requires running language servers, massive infrastructure per language. Not the product's job | Read-only syntax highlighting is sufficient. The AI is the "language server" here |
| Persistent cloud workspace | "Store my projects in the cloud" | You become a cloud IDE (Gitpod/Codespaces competitor). Storage, security, billing complexity | Gateway connects to local filesystem. Desktop app (Wails) for local-first experience |
| Voice input | "Talk to Claude Code" | Browser speech-to-text is unreliable. Adds complexity for a niche use case in V1 | Text input only for V1. Voice is a v2+ consideration if demand materializes |

## Feature Dependencies

```
[Streaming SSE/WebSocket]
    └──requires──> [Gateway Process Management]
                       └──requires──> [Claude Code Process Lifecycle]

[Diff View]
    └──requires──> [File Content Preview]
    └──requires──> [Gateway File Change Tracking]

[File Change Accept/Reject]
    └──requires──> [Diff View]
    └──requires──> [Tool-Use Approval System]

[Tool-Use Approval Prompts]
    └──requires──> [Gateway stdin/stdout Interception]
    └──requires──> [Streaming Message Display]

[Conversation History]
    └──requires──> [Session Management]
    └──requires──> [Gateway Persistence Layer]

[File Tree]
    └──requires──> [Gateway Filesystem API]

[Multi-Session Dashboard]
    └──requires──> [Session Management]
    └──enhances──> [Session Status Indicator]

[Embeddable Components]
    └──requires──> [All Table Stakes UI Components]
    └──requires──> [Theme System]

[@ Mentions]
    └──requires──> [File Tree] (for autocomplete source)
    └──enhances──> [Message Input]

[Always Allow / Allowlist]
    └──requires──> [Tool-Use Approval Prompts]
    └──requires──> [Gateway Settings Write Access]
```

### Dependency Notes

- **Streaming requires Gateway Process Management:** Without a running Claude Code process and stdout capture, there's nothing to stream.
- **Diff View requires File Change Tracking:** Gateway must snapshot file state before Claude edits and capture the after state. Without this, diffs are impossible.
- **Accept/Reject requires both Diff View and Approval System:** Users need to see what changed (diff) and have a mechanism to approve/deny (approval system).
- **Embeddable Components require Theme System:** Components shipped as a library must be themeable to fit into host applications.
- **@ Mentions enhance Message Input but require File Tree:** The autocomplete dropdown needs the file listing data that File Tree already provides.

## MVP Definition

### Launch With (v1)

Minimum viable product — what's needed to validate the concept.

- [ ] Gateway: Claude Code process lifecycle management (spawn, monitor, kill) — foundation for everything
- [ ] Gateway: stdin/stdout streaming proxy as SSE or WebSocket — the core data pipe
- [ ] Gateway: Permission prompt interception and structured forwarding — safety-critical
- [ ] Gateway: REST API for session CRUD and filesystem listing — enables all UI features
- [ ] Component: `<ClaudeChat />` — streaming messages with markdown + syntax-highlighted code blocks + copy button
- [ ] Component: `<ApprovalPrompt />` — tool-use approval with context display (tool name, args, paths)
- [ ] Component: `<SessionManager />` — start/stop sessions, select working directory, see status
- [ ] Component: `<FileTree />` — workspace file browser with expand/collapse
- [ ] Component: `<DiffViewer />` — unified or side-by-side diff for file changes
- [ ] Packaging: UMD + ESM builds with TypeScript declarations
- [ ] Theme: Light + dark mode via CSS custom properties

### Add After Validation (v1.x)

Features to add once core is working.

- [ ] File change accept/reject workflow — once diff view is solid and approval system is proven
- [ ] Multi-session dashboard — once single-session is stable
- [ ] Conversation history persistence and session list — once session management is reliable
- [ ] Keyboard shortcut system — once core interaction patterns are established
- [ ] @ mentions with file autocomplete — once file tree and chat input are stable
- [ ] Cost/token usage display — once Gateway reliably parses Claude Code's usage output
- [ ] Conversation export — low effort, high value once history exists
- [ ] "Always allow" allowlist management UI — once approval system is battle-tested

### Future Consideration (v2+)

Features to defer until product-market fit is established.

- [ ] Terminal output rendering (xterm.js) — high complexity, evaluate demand first
- [ ] Image/screenshot paste support — depends on Claude Code's image input stability
- [ ] Responsive mobile layout — evaluate if mobile use case materializes
- [ ] Desktop app (Wails) — explicitly scoped as future deliverable
- [ ] Plugin/extension system — only after API surface stabilizes

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Streaming chat with markdown/code | HIGH | MEDIUM | P1 |
| Tool-use approval prompts | HIGH | HIGH | P1 |
| Session start/stop/status | HIGH | MEDIUM | P1 |
| File tree browser | HIGH | MEDIUM | P1 |
| Diff view for changes | HIGH | HIGH | P1 |
| Code block copy button | MEDIUM | LOW | P1 |
| Loading/thinking indicator | MEDIUM | LOW | P1 |
| Error display and recovery | MEDIUM | MEDIUM | P1 |
| Working directory selection | MEDIUM | LOW | P1 |
| UMD/ESM packaging | HIGH | MEDIUM | P1 |
| Light/dark theme | MEDIUM | MEDIUM | P1 |
| File change accept/reject | HIGH | HIGH | P2 |
| Conversation history | MEDIUM | MEDIUM | P2 |
| Multi-session dashboard | MEDIUM | MEDIUM | P2 |
| Keyboard shortcuts | MEDIUM | LOW | P2 |
| @ mentions | MEDIUM | MEDIUM | P2 |
| Cost/token display | LOW | LOW | P2 |
| Conversation export | LOW | LOW | P2 |
| Allowlist management UI | MEDIUM | MEDIUM | P2 |
| Terminal rendering (xterm.js) | MEDIUM | HIGH | P3 |
| Image paste support | LOW | MEDIUM | P3 |
| Mobile responsive layout | LOW | MEDIUM | P3 |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

## Competitor Feature Analysis

| Feature | Cursor | Windsurf | Copilot Chat (VS Code) | Claude Code VS Code Ext | Open WebUI | Aider | Our Approach |
|---------|--------|----------|------------------------|------------------------|------------|-------|--------------|
| Streaming chat | Yes (inline + panel) | Yes (Cascade panel) | Yes (chat panel) | Yes (chat panel) | Yes | Terminal only | SSE/WebSocket streamed to React component |
| Code diff view | Inline ghost diffs | Inline diffs + codelens | Inline diffs | Side-by-side diffs | N/A | Git diff | Unified + side-by-side diff component |
| File tree | Full IDE tree | Full IDE tree | VS Code native | VS Code native | N/A | N/A | Lightweight read-only tree component |
| Permission/approval | Implicit (IDE context) | Implicit (IDE context) | Accept/reject edits | Accept/reject edits | N/A | Git commit approval | Explicit approval prompts mirroring Claude Code CLI |
| Multi-model | Yes (many models) | Yes (many models) | Yes (model picker) | Claude only | Yes (many) | Yes (many) | Claude Code only (by design — it IS Claude Code) |
| Session management | Workspace-based | Workspace-based | Chat history | Session resume | Full history | Git-based | Explicit session lifecycle with persistence |
| Embeddable | No (monolithic IDE) | No (monolithic IDE) | No (VS Code only) | No (VS Code only) | Self-hosted app | CLI tool | Yes — core differentiator. Drop-in React components |
| Headless API | No | No | No | No | REST API | CLI | Yes — REST + WebSocket Gateway |
| Terminal output | Built-in terminal | Built-in terminal | VS Code terminal | VS Code terminal | N/A | Native terminal | xterm.js component (v2) |
| Themes | IDE themes | IDE themes | VS Code themes | VS Code themes | Light/dark | Terminal colors | CSS custom properties, light/dark + custom |

## Sources

- [Aider GitHub Repository](https://github.com/Aider-AI/aider) — terminal-based AI coding, git integration patterns
- [GitHub Copilot Chat Documentation](https://docs.github.com/en/copilot/using-github-copilot/asking-github-copilot-questions-in-your-ide) — conversation modes, context references, approval UX
- [Cursor Features](https://cursor.com/features) — Tab, Composer, Agent mode, codebase understanding, Mission Control
- [Windsurf Features](https://windsurf.com/windsurf) — Cascade, inline commands, terminal integration, live preview
- [Open WebUI GitHub](https://github.com/open-webui/open-webui) — multi-model chat, RAG, streaming, responsive PWA, role-based access
- [NextChat GitHub](https://github.com/ChatGPTNextWeb/ChatGPT-Next-Web) — lightweight chat UI, markdown/LaTeX, PWA, Tauri desktop
- [Claude Code Documentation](https://code.claude.com/docs/en/overview) — CLI features, permission system, VS Code extension, web interface
- [Claude Code Settings](https://code.claude.com/docs/en/settings) — permission hierarchy, allowlist/deny patterns, sandboxing
- [xterm.js GitHub](https://github.com/xtermjs/xterm.js) — browser terminal emulation, addon architecture, streaming
- [Monaco Editor GitHub](https://github.com/microsoft/monaco-editor) — browser code editor, diff view, syntax highlighting, embeddability

---
*Feature research for: AI Coding Assistant Web Gateway & Embeddable UI Components*
*Researched: 2026-02-11*
