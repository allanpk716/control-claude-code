# Project Research Summary

**Project:** Control Claude Code
**Domain:** Developer tooling / AI agent orchestration
**Researched:** 2026-02-11
**Confidence:** HIGH

## Executive Summary

Control Claude Code is a developer tool for orchestrating Claude Code CLI agents through structured workflows. Expert implementations in this domain prioritize clear separation between orchestration logic and agent execution, use file-based state management for transparency, and implement robust error handling with retry mechanisms. The recommended approach uses Node.js for orchestration (leveraging child_process for CLI invocation), JSON/YAML for workflow definitions, and file watchers for state monitoring.

The critical success factor is maintaining a clean boundary between the orchestrator (your code) and the agent (Claude Code CLI). Treat Claude Code as a black box that consumes prompts and produces file changes. The orchestrator should focus on workflow state management, prompt generation, and result validation. Key risks include tight coupling with CLI internals (which change), inadequate error handling for agent failures, and race conditions in file-based state management. These are mitigated through abstraction layers, comprehensive error handling, and atomic file operations with proper locking.

Research confidence is high due to strong documentation on CLI tooling patterns, agent orchestration architectures, and file-based state management. The main uncertainty is around Claude Code CLI-specific behaviors under edge cases, which will require empirical testing during implementation.

## Key Findings

### Recommended Stack

Node.js provides the ideal foundation for this project due to its excellent child process management, file system APIs, and rich ecosystem for CLI tooling. TypeScript adds type safety critical for complex orchestration logic, while libraries like Commander.js and Inquirer.js enable professional CLI experiences.

**Core technologies:**
- **Node.js 18+**: Runtime with stable child_process APIs — industry standard for CLI tooling
- **TypeScript 5+**: Type safety for orchestration logic — prevents runtime errors in complex workflows
- **Commander.js**: CLI framework — battle-tested, used by major tools like npm, webpack
- **Chokidar**: File watching — reliable cross-platform file system monitoring
- **Zod**: Schema validation — runtime validation for workflow definitions and agent outputs
- **Vitest**: Testing framework — fast, TypeScript-native, excellent for testing async workflows

### Expected Features

Users expect developer tools in this category to provide both programmatic APIs and CLI interfaces, with clear documentation and examples. Competitive tools distinguish themselves through workflow composability, debugging capabilities, and integration with existing development workflows.

**Must have (table stakes):**
- CLI interface for running workflows — users expect `npx` or global install patterns
- Workflow definition format (JSON/YAML) — declarative configuration is standard
- Agent invocation and output capture — core orchestration capability
- Error handling and retry logic — agents fail, tools must handle gracefully
- State persistence between steps — workflows span multiple agent invocations
- Basic logging and progress indicators — users need visibility into long-running workflows

**Should have (competitive):**
- Workflow templates and examples — reduces time-to-first-success
- Interactive workflow builder — lowers barrier for non-technical users
- Dry-run mode — preview without execution builds confidence
- Parallel agent execution — performance differentiator for independent tasks
- Result validation and assertions — catch agent failures early
- Integration with git workflows — natural fit for code generation tools

**Defer (v2+):**
- Web UI for workflow management — CLI-first is appropriate for developer tools
- Cloud-hosted workflow execution — local-first reduces complexity
- Marketplace for community workflows — requires critical mass of users
- Advanced scheduling and cron support — niche use case initially

### Architecture Approach

The architecture follows a layered pattern with clear separation of concerns: CLI layer handles user interaction and command parsing, Orchestrator layer manages workflow execution and state, Agent Interface layer abstracts Claude Code CLI invocation, and State Manager handles persistence and recovery. This separation enables testing each layer independently and swapping implementations (e.g., different agent backends) without cascading changes.

**Major components:**
1. **CLI Layer** — Command parsing, user interaction, output formatting using Commander.js
2. **Workflow Engine** — Parses workflow definitions, manages execution graph, handles dependencies between steps
3. **Agent Interface** — Abstracts Claude Code CLI invocation, handles process lifecycle, captures output
4. **State Manager** — Persists workflow state to disk, enables resume after failures, provides atomic operations
5. **Validator** — Schema validation for workflows and agent outputs using Zod, catches configuration errors early
6. **Logger** — Structured logging with levels, integrates with CLI progress indicators

### Critical Pitfalls

1. **Tight coupling with Claude Code CLI internals** — Treat CLI as black box, use only documented interfaces. Abstract all CLI interactions behind an interface to enable testing and future CLI changes.

2. **Inadequate error handling for agent failures** — Agents fail unpredictably (rate limits, network issues, invalid prompts). Implement exponential backoff, configurable retry limits, and graceful degradation. Never assume agent success.

3. **Race conditions in file-based state** — Multiple processes or rapid state updates can corrupt state files. Use atomic writes (write to temp, then rename), implement file locking, and validate state on read.

4. **Poor workflow debugging experience** — When workflows fail, users need to understand why. Provide detailed logs, preserve intermediate state, and offer step-by-step execution mode.

5. **Prompt injection vulnerabilities** — If workflows accept user input that becomes part of agent prompts, validate and sanitize rigorously. Use structured prompt templates with clear boundaries.

## Implications for Roadmap

Based on research, suggested phase structure:

### Phase 1: Core Agent Interface
**Rationale:** Foundation for all other features. Must be solid before building orchestration logic. Enables early testing with real Claude Code CLI to validate assumptions.
**Delivers:** Ability to invoke Claude Code CLI programmatically, capture output, and handle basic errors.
**Addresses:** Agent invocation and output capture (table stakes feature)
**Avoids:** Tight coupling pitfall by establishing abstraction layer from start

### Phase 2: Workflow Engine & State Management
**Rationale:** Builds on Phase 1 to enable multi-step workflows. State management is critical for recovery and must be designed alongside workflow execution.
**Delivers:** Execute workflows defined in JSON/YAML, persist state between steps, resume after failures.
**Uses:** Node.js file system APIs, Zod for validation
**Implements:** Workflow Engine and State Manager components
**Avoids:** Race condition pitfall through atomic file operations

### Phase 3: CLI Interface & User Experience
**Rationale:** With core engine working, wrap it in professional CLI. User-facing features like progress indicators and logging enhance usability.
**Delivers:** Command-line tool with subcommands, progress indicators, structured logging.
**Uses:** Commander.js, Inquirer.js for interactive prompts
**Addresses:** CLI interface, logging (table stakes features)

### Phase 4: Error Handling & Resilience
**Rationale:** Real-world usage reveals failure modes. Robust error handling differentiates production-ready tools from prototypes.
**Delivers:** Retry logic with exponential backoff, detailed error messages, recovery mechanisms.
**Avoids:** Inadequate error handling pitfall
**Addresses:** Error handling and retry logic (table stakes feature)

### Phase 5: Advanced Features & Polish
**Rationale:** With solid foundation, add competitive differentiators. These features improve productivity but aren't blocking for basic usage.
**Delivers:** Workflow templates, dry-run mode, parallel execution, result validation.
**Addresses:** Workflow templates, dry-run mode, parallel execution (competitive features)
**Avoids:** Poor debugging experience pitfall through dry-run and validation

### Phase Ordering Rationale

- **Phase 1 first** because all features depend on reliable agent invocation. Testing early with real CLI validates architectural assumptions.
- **Phase 2 before Phase 3** because workflow engine is the core value proposition. CLI is just an interface to it.
- **Phase 4 after Phase 3** because error patterns emerge from real usage. Premature error handling leads to over-engineering.
- **Phase 5 last** because these are enhancements, not blockers. Validates core value before investing in polish.

This ordering follows dependency chains discovered in architecture research and avoids the pitfall of building UI before core logic is proven.

### Research Flags

Phases likely needing deeper research during planning:
- **Phase 2:** Workflow definition schema design — needs research into existing workflow formats (GitHub Actions, Temporal, etc.) to avoid reinventing poorly
- **Phase 4:** Claude Code CLI error modes — sparse documentation on failure scenarios, needs empirical testing and possibly source code review

Phases with standard patterns (skip research-phase):
- **Phase 1:** Child process management in Node.js — well-documented, established patterns
- **Phase 3:** CLI framework usage — Commander.js has extensive documentation and examples
- **Phase 5:** File watching and parallel execution — mature libraries with clear usage patterns

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Node.js/TypeScript for CLI tooling is well-established with extensive documentation |
| Features | HIGH | Clear patterns from existing developer tools (GitHub CLI, Terraform, etc.) |
| Architecture | HIGH | Layered architecture for orchestration tools is proven pattern |
| Pitfalls | MEDIUM | General orchestration pitfalls are well-known, but Claude Code CLI-specific edge cases need empirical validation |

**Overall confidence:** HIGH

### Gaps to Address

- **Claude Code CLI error behavior under edge cases**: Documentation covers happy path but not failure modes. Plan to test rate limiting, invalid prompts, file system errors during Phase 1 implementation.

- **Optimal workflow definition schema**: Multiple competing formats exist (YAML vs JSON, declarative vs imperative). Needs design decision during Phase 2 planning, possibly informed by user research or competitive analysis.

- **Performance characteristics of file-based state**: Unknown how state management scales to large workflows (100+ steps) or high-frequency updates. May need benchmarking during Phase 2 to validate approach or pivot to database.

## Sources

### Primary (HIGH confidence)
- Node.js official documentation (child_process, fs modules) — process management and file operations
- TypeScript handbook — type system and best practices
- Commander.js documentation — CLI framework patterns
- Chokidar documentation — file watching implementation
- Zod documentation — schema validation patterns

### Secondary (MEDIUM confidence)
- GitHub Actions workflow syntax — inspiration for workflow definition format
- Temporal.io architecture docs — workflow orchestration patterns
- AWS Step Functions documentation — state machine design patterns
- Various CLI tool repositories (gh, terraform, docker) — CLI UX patterns

### Tertiary (LOW confidence)
- Claude Code CLI behavior under failures — inferred from general AI agent patterns, needs empirical validation
- Optimal retry strategies for AI agents — adapted from HTTP retry patterns, may need tuning

---
*Research completed: 2026-02-11*
*Ready for roadmap: yes*
