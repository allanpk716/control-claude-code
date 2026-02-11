# Phase 1: Gateway Foundation - Context

**Gathered:** 2026-02-11
**Status:** Ready for planning

<domain>
## Phase Boundary

Go 网关项目脚手架、跨平台进程管理器、Claude Code CLI 交互层。网关能启动、停止、监控 Claude Code 子进程，支持多会话并行，每个会话对应一个项目目录。不包含 REST API、WebSocket、认证等能力（后续阶段）。

</domain>

<decisions>
## Implementation Decisions

### 进程生命周期策略
- 崩溃不自动重启，通知前端让用户决定是否重启
- 网关退出时（正常或异常）负责清理全部子进程，用进程组/Job Object 确保不留孤儿
- 同时运行的进程数量可配置上限（默认值由 Claude 决定）
- 6 种细粒度状态机：starting, running, idle, stopped, error, restarting
- 停止会话时先发信号等待超时，超时后强制 kill
- 每个会话一个独立的 Node.js bridge 进程，完全隔离
- 懒启动——网关启动时不启动任何 Claude Code 进程，等用户通过 API 创建会话时才启动
- 会话配置（项目目录、权限模式等）持久化到 SQLite，但网关重启后进程不自动恢复，用户需手动重启
- 监控每个会话进程的基本资源指标（内存、CPU），通过 API 可查询
- 每个会话独立日志文件，方便排查单个会话问题
- bridge 进程崩溃等同会话崩溃，通知前端让用户决定

### CLI 交互协议
- 采用 SDK Bridge 方案：Go 网关通过 Node.js SDK Bridge 与 Claude Code 交互，不直接解析 CLI stdout
- Go 与 bridge 之间用 stdin/stdout JSON Lines 通信（每行一个完整 JSON 对象）
- **Researcher 重点调查项**：全面研究 Claude Agent SDK 的完整 API、消息类型、会话管理、权限回调等，同时研究 HAPI 和 Happy 两个开源项目的实现方式作为参考
- bridge 内嵌在网关中，启动时自动释放并运行，用户只需安装 Node.js 运行时
- 网关启动时检查 Node.js 是否安装及版本，不满足则报错并给出安装指引
- 支持 session resume——用户重启会话时尝试用之前的 sessionId 恢复上下文，失败则新建
- 工具控制：默认允许所有工具，用户可通过配置限制特定工具
- 权限模式：全部 4 种模式都支持（default/acceptEdits/bypassPermissions/plan），用户可随时切换
- 权限请求无限等待，直到用户响应或会话被终止
- 支持中断当前任务（类似终端 Ctrl+C）
- Phase 1 不做 hooks 支持，后续阶段再加
- Phase 1 不做 session fork，后续阶段再加
- API Key 依赖用户环境变量或 Claude Code 自身配置，网关不管理
- MCP 服务器配置由用户自己管理，网关不干预
- bridge 的 stderr 输出传给前端作为警告事件
- 不限制单条消息大小，完整转发所有输出，前端通过虚拟滚动处理渲染性能
- 消息从 bridge 到 Go 到前端严格保序

### 项目结构与构建
- Monorepo 单仓库：gateway/、sdk-bridge/、components/ 在同一个 repo 下，npm workspaces 管理 TS 项目
- Go 网关采用标准 Go 项目布局（cmd/、internal/、pkg/）
- 跨平台构建使用 GoReleaser，支持 Windows/Linux/macOS
- 提供一键启动脚本，同时启动 Go 网关 + 前端 dev server，前端代理请求到网关

### 网关启动与配置
- 配置文件格式：YAML
- 只用配置文件 + 默认值，不做命令行参数和环境变量覆盖
- 默认绑定 127.0.0.1:8080，可在配置文件中改为 0.0.0.0 或指定 IP 以支持局域网
- 启动时打印摘要：版本、绑定地址、配置摘要、Node.js/Claude Code 检测结果等关键信息

### Claude's Discretion
- 进程数量上限的默认值
- 进程健康检查机制（心跳检测 vs 被动检测）
- 启动超时时间设定
- 流式数据转发策略（逐 chunk 实时转发 vs 微批量）
- 权限回调的异步等待流程实现
- 错误信息结构化传播方案
- SDK 版本管理策略
- 多客户端同会话连接策略
- Claude Code CLI 版本检测策略

</decisions>

<specifics>
## Specific Ideas

- 用户强调要深入研究 Claude Code CLI 的交互方式，包括官方文档、社区资源、HAPI 和 Happy 两个开源项目的方案，这是 Phase 1 的核心技术风险点
- bridge 内嵌在 Go 二进制中自动释放，用户体验上只需要一个可执行文件 + Node.js 环境
- 进程状态要足够细粒度（6 种），前端能展示丰富的状态信息

</specifics>

<deferred>
## Deferred Ideas

- Hooks 支持（工具执行前/后拦截）— 后续阶段
- Session fork（从某个对话点分叉）— 后续阶段
- 命令行参数和环境变量配置覆盖 — 如果用户反馈需要再加

</deferred>

---

*Phase: 01-gateway-foundation*
*Context gathered: 2026-02-11*
