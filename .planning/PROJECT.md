# Claude Code Web Controller

## What This Is

一个 Claude Code 的网关服务与可复用 Web 交互组件库。网关用 Go/Gin 构建，负责启动、停止和监控 Claude Code 进程，通过 REST API + WebSocket 对外暴露标准化的 AI 交互能力。前端用 React 构建为 UMD/ESM 组件库，包含聊天对话框、文件浏览器、权限控制弹窗等组件，可被任何 Web 应用"即插即用"地集成。

## Core Value

将 Claude Code 从终端解放出来，通过标准化网关 + 可嵌入组件，让任何 Web 应用都能快速集成 AI 编程交互能力。

## Requirements

### Validated

(None yet — ship to validate)

### Active

**网关核心能力：**
- [ ] 网关能启动、停止和监控 Claude Code 进程
- [ ] 支持并行管理多个独立会话，每个会话对应一个项目目录
- [ ] 通过 REST API 提供会话管理（创建、查询、终止）
- [ ] 通过 WebSocket 建立双向实时通信通道
- [ ] 流式推送 Claude Code 的 AI 回复（打字机效果）
- [ ] 实时推送进程状态变化、权限请求、文件变更、命令输出等事件
- [ ] 支持客户端发送消息、执行命令、发送控制指令（终止命令、切换权限模式）
- [ ] 提供文件系统查询接口（目录结构、文件内容）
- [ ] 提供 Git 状态查询接口（修改、新增、删除文件）
- [ ] 权限决策接口（批准/拒绝）
- [ ] 局域网访问支持，Token 认证
- [ ] 会话崩溃自动重启
- [ ] 会话配置和用户偏好持久化（SQLite）

**Web 组件库：**
- [ ] 聊天对话组件：消息输入、流式回复展示、Markdown 渲染、代码块语法高亮
- [ ] 对话历史展示，区分用户消息和 AI 回复
- [ ] 文件浏览器组件：树形目录结构、文件内容查看（语法高亮）、文件变更视觉提示
- [ ] Git 状态展示（已修改、新文件、已删除）
- [ ] 权限请求弹窗组件：操作详情展示、批准/拒绝操作
- [ ] 权限模式切换：总是询问（默认）、自动批准、只读模式
- [ ] 命令执行组件：输入命令、实时输出展示、终止运行中的命令
- [ ] 会话列表与状态展示组件
- [ ] 虚拟滚动渲染，确保几百条消息不卡顿
- [ ] 代码块语法高亮懒加载（视口外不计算）
- [ ] 打包为 UMD/ESM 库，可被其他项目引入

### Out of Scope

- 桌面应用（Wails 打包）— V1 聚焦网关 + 组件库，桌面应用放后续版本
- OAuth / 第三方登录 — Token 认证足够满足局域网场景
- 对话历史持久化 — 依赖 Claude Code 自身的历史管理
- 移动端适配 — Web 优先
- 实时协作（多用户同时操作同一会话）— 本地/局域网工具，不需要
- 插件系统 — 增加复杂度，不在 V1 范围

## Context

- Claude Code 是 Anthropic 的 CLI AI 编程助手，目前只能通过终端交互
- 参考项目 HAPI（架构参考：CLI + Server + Web）和 Happy（UI/UX 参考），用户对它们有粗略了解
- HAPI 的 Web 端在长对话时存在严重卡顿问题，前端性能是本项目的重点关注点
- 网关需要直接管理 Claude Code 子进程（启动/停止/监控），不是连接已有进程
- 对话历史不做持久化，只存会话配置和用户偏好到 SQLite
- 网关默认绑定本机但支持局域网访问，需要 Token 认证机制

## Constraints

- **Tech Stack (Backend)**: Go + Gin + SQLite — 静态编译、跨平台、无外部依赖
- **Tech Stack (Frontend)**: React + Vite — 组件化能力强，打包为 UMD/ESM 库
- **Tech Stack (Desktop, future)**: Wails — 与 Go 后端语言统一，留待后续版本
- **Communication**: REST API + WebSocket — 管理操作走 REST，实时交互走 WebSocket
- **Security**: 局域网 + Token 认证 — 不暴露公网，本地数据本地存储
- **Performance**: 前端必须支持虚拟滚动，几百条消息规模下保持流畅 — HAPI 的卡顿问题是前车之鉴

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| V1 只做网关 + Web 组件库 | 先把核心能力做好，桌面应用是集成层，后面加 | — Pending |
| React 而非 Vue | 生态最大，组件库选择多，UMD/ESM 打包成熟 | — Pending |
| Gin 而非 Echo | 最流行的 Go Web 框架，中间件生态丰富 | — Pending |
| WebSocket 而非 SSE | 需要真正的双向通信，客户端也要主动推送消息和命令 | — Pending |
| 对话历史不持久化 | 减少复杂度，Claude Code 自身管理历史 | — Pending |
| 局域网 + Token 认证 | 超越纯本机使用，但不需要复杂的用户系统 | — Pending |
| 虚拟滚动作为核心架构决策 | HAPI 长对话卡顿是已知痛点，必须从架构层面解决 | — Pending |

---
*Last updated: 2026-02-11 after initialization*
