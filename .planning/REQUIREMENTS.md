# Requirements: Claude Code Web Controller

**Defined:** 2026-02-11
**Core Value:** 将 Claude Code 从终端解放到 Web 端，通过标准化网关+可嵌入组件让任何 Web 应用集成 AI 编程交互能力

## v1 Requirements

### 网关核心 (Gateway)

- [x] **GW-01**: 网关能启动 Claude Code 子进程，指定工作目录
- [x] **GW-02**: 网关能停止指定的 Claude Code 子进程
- [x] **GW-03**: 网关能监控 Claude Code 子进程状态（运行中/已停止/错误）
- [x] **GW-04**: 支持并行管理多个独立会话，每个会话对应一个 Claude Code 进程
- [x] **GW-05**: 会话崩溃时自动检测并尝试重启
- [x] **GW-06**: 跨平台进程管理（Windows Job Objects / Unix Setpgid），防止僵尸进程

### REST API

- [x] **API-01**: 创建会话接口（指定工作目录）
- [x] **API-02**: 查询会话列表及状态接口
- [x] **API-03**: 终止会话接口
- [x] **API-04**: 权限决策接口（批准/拒绝）
- [x] **API-05**: 获取 Claude Code 可用斜杠命令列表接口
- [x] **API-06**: 文件系统查询接口（目录结构、文件内容）— 预留，V1 实现基础版本供网关内部使用

### WebSocket 通信

- [x] **WS-01**: 为每个会话建立 WebSocket 双向通信通道
- [x] **WS-02**: 客户端通过 WebSocket 发送用户对话消息
- [x] **WS-03**: 客户端通过 WebSocket 发送斜杠命令和控制指令
- [x] **WS-04**: 网关流式推送 AI 回复（打字机效果）
- [x] **WS-05**: 网关推送进程状态变化事件
- [x] **WS-06**: 网关推送权限请求事件
- [x] **WS-07**: 网关推送命令执行输出
- [x] **WS-08**: 应用层心跳机制，检测静默断连
- [x] **WS-09**: 客户端断连后自动重连，恢复会话上下文

### 认证与安全

- [x] **SEC-01**: Token 认证机制，支持局域网访问
- [x] **SEC-02**: 默认绑定 localhost，可配置绑定地址
- [x] **SEC-03**: WebSocket 连接认证（Token 验证）

### 数据存储

- [x] **DB-01**: SQLite 存储会话配置（工作目录、权限模式等）
- [x] **DB-02**: SQLite 存储用户偏好设置

### 消息交互组件

- [x] **CHAT-01**: 消息输入框组件，支持发送文本消息
- [x] **CHAT-02**: AI 回复流式渲染（打字机效果）
- [x] **CHAT-03**: Markdown 渲染（react-markdown）
- [x] **CHAT-04**: 代码块语法高亮（Shiki，懒加载语言包）
- [x] **CHAT-05**: 对话历史展示，区分用户消息和 AI 回复
- [x] **CHAT-06**: 虚拟滚动渲染（React Virtuoso），几百条消息不卡顿
- [x] **CHAT-07**: 增量流式渲染，避免 Markdown 重解析风暴

### 权限控制组件

- [x] **PERM-01**: 权限请求弹窗组件，展示操作详情
- [x] **PERM-02**: 用户可对每个请求选择批准或拒绝
- [x] **PERM-03**: 权限模式切换：总是询问（默认）、自动批准、只读模式

### 命令执行组件

- [x] **CMD-01**: 命令输入组件，支持在 Claude Code 工作环境中执行 Shell 命令
- [x] **CMD-02**: 命令输出实时流式展示
- [x] **CMD-03**: 查看运行中的命令并可手动终止
- [x] **CMD-04**: 斜杠命令列表展示（获取 Claude Code 自定义命令和 /plugin 等内部命令）
- [x] **CMD-05**: 斜杠命令输入补全（输入 / 时弹出可用命令列表）

### 会话管理组件

- [ ] **SESS-01**: 会话列表组件，展示所有会话及当前状态
- [ ] **SESS-02**: 创建新会话（选择工作目录）
- [ ] **SESS-03**: 启动/停止会话操作
- [ ] **SESS-04**: 会话状态实时更新（运行中、已停止、错误、重启中）

### 组件库基础设施

- [ ] **LIB-01**: Vite library mode 打包为 UMD/ESM，externalize React
- [ ] **LIB-02**: Zustand 状态管理层，无 Provider 包装
- [ ] **LIB-03**: WebSocket 连接管理器（连接、重连、心跳、状态机）
- [ ] **LIB-04**: 组件 core 层（连接管理、stores）与 UI 层分离
- [ ] **LIB-05**: CSS 独立打包，不污染宿主应用样式

## v2 Requirements

### 文件系统与版本控制

- **FILE-01**: 树形文件浏览器组件，展示项目目录结构
- **FILE-02**: 文件内容查看组件，支持语法高亮
- **FILE-03**: AI 修改文件后的视觉变更提示
- **FILE-04**: Git 状态展示（已修改、新文件、已删除）
- **FILE-05**: Diff 视图组件，展示文件变更前后对比
- **FILE-06**: 文件变更接受/拒绝操作

### 桌面应用

- **DESK-01**: Wails 打包为桌面应用
- **DESK-02**: 跨平台支持（Windows, macOS, Linux）
- **DESK-03**: 开箱即用，无需额外安装配置

### 增强功能

- **ENH-01**: 主题系统，样式可定制
- **ENH-02**: 键盘快捷键支持
- **ENH-03**: 响应式布局

## Out of Scope

| Feature | Reason |
|---------|--------|
| 完整代码编辑器 | 会变成 VS Code 竞品，偏离核心价值 |
| 多用户协作编辑 | 本地/局域网工具，不需要实时协作 |
| OAuth / 第三方登录 | Token 认证足够满足局域网场景 |
| 对话历史持久化 | 依赖 Claude Code 自身的历史管理，减少复杂度 |
| 移动端适配 | Web 桌面优先 |
| 插件系统 | 增加复杂度，不在 V1 范围 |
| 全自动批准（无确认） | 安全风险，研究明确标记为 anti-feature |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| GW-01 | Phase 1 | Complete |
| GW-02 | Phase 1 | Complete |
| GW-03 | Phase 1 | Complete |
| GW-04 | Phase 1 | Complete |
| GW-05 | Phase 1 | Complete |
| GW-06 | Phase 1 | Complete |
| API-01 | Phase 2 | Complete |
| API-02 | Phase 2 | Complete |
| API-03 | Phase 2 | Complete |
| API-04 | Phase 2 | Complete |
| API-05 | Phase 9 | Complete |
| API-06 | Phase 2 | Complete |
| WS-01 | Phase 3 | Complete |
| WS-02 | Phase 3 | Complete |
| WS-03 | Phase 3 | Complete |
| WS-04 | Phase 3 | Complete |
| WS-05 | Phase 3 | Complete |
| WS-06 | Phase 3 | Complete |
| WS-07 | Phase 3 | Complete |
| WS-08 | Phase 3 | Complete |
| WS-09 | Phase 3 | Complete |
| SEC-01 | Phase 4 | Complete |
| SEC-02 | Phase 4 | Complete |
| SEC-03 | Phase 4 | Complete |
| DB-01 | Phase 2 | Complete |
| DB-02 | Phase 2 | Complete |
| CHAT-01 | Phase 7 | Complete |
| CHAT-02 | Phase 6 | Complete |
| CHAT-03 | Phase 7 | Complete |
| CHAT-04 | Phase 7 | Complete |
| CHAT-05 | Phase 7 | Complete |
| CHAT-06 | Phase 6 | Complete |
| CHAT-07 | Phase 6 | Complete |
| PERM-01 | Phase 8 | Complete |
| PERM-02 | Phase 8 | Complete |
| PERM-03 | Phase 8 | Complete |
| CMD-01 | Phase 9 | Complete |
| CMD-02 | Phase 9 | Complete |
| CMD-03 | Phase 9 | Complete |
| CMD-04 | Phase 9 | Complete |
| CMD-05 | Phase 9 | Complete |
| SESS-01 | Phase 10 | Pending |
| SESS-02 | Phase 10 | Pending |
| SESS-03 | Phase 10 | Pending |
| SESS-04 | Phase 10 | Pending |
| LIB-01 | Phase 10 | Pending |
| LIB-02 | Phase 5 | Complete |
| LIB-03 | Phase 5 | Complete |
| LIB-04 | Phase 5 | Complete |
| LIB-05 | Phase 10 | Pending |

**Coverage:**
- v1 requirements: 46 total
- Mapped to phases: 46
- Unmapped: 0

---
*Requirements defined: 2026-02-11*
*Last updated: 2026-02-13 (Phase 9 completed - CMD-01 to CMD-05, API-05)*
