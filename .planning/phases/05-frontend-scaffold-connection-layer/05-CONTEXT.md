# Phase 5: Frontend Scaffold & Connection Layer - Context

**Gathered:** 2026-02-12
**Status:** Ready for planning

<domain>
## Phase Boundary

构建 React 组件库项目，包含可工作的 WebSocket 连接管理器和状态存储，能够连接到网关。这是一个架构基础阶段——后续所有 UI 功能都建立在这个基础之上。

</domain>

<decisions>
## Implementation Decisions

### 项目结构组织
- 前端代码位置：独立 /frontend 目录，与 gateway/、sdk-bridge/ 平级
- core/UI 分离：独立 packages（monorepo workspaces）
- 包命名约定：@scope/core 和 @scope/ui（例如 @control-claude-code/core）
- monorepo 工具：npm workspaces（Node.js 内置支持）
- 源码组织：按功能模块（如 src/connection/、src/session/、src/messages/）
- TypeScript 配置：共享基础配置（根目录 tsconfig.base.json，各 package 继承并扩展）
- 构建输出：根目录统一 dist/ 目录
- 测试组织：每个 package 独立的 test/ 目录

### 连接管理行为
- 重连策略：指数退避（首次 1s，然后 2s、4s、8s...最大 30s，连接成功后重置）
- 连接状态：简单状态，仅 exposed to UI（connected/disconnected/reconnecting），不暴露内部细节
- 初始连接超时：10 秒
- 客户端心跳：与后端一致（30s 间隔发送，10s 等待响应，3 次失败断开）

### 状态管理边界
- store 划分：单一 store 集中管理所有状态
- store 内部结构：命名空间分区（connection: {}, session: {}, messages: {}, permissions: {}）
- 通信模式：store 订阅 manager 事件（解耦依赖）
- 持久化策略：无持久化，仅在内存中，依赖重新连接恢复状态

### 开发工具配置
- Vite 代理配置：配置代理 /api 和 /ws 到网关，避免 CORS
- TypeScript 严格度：最严格模式
- React 版本：React 18
- 开发工具集成：Zustand devtools + ESLint + Prettier + Vitest
- 样式方案：Tailwind CSS
- 路径别名：使用 @/ 指向 src/，简化导入
- 环境变量：使用 .env 文件（.env.development、.env.production）
- 包管理器：npm

### Claude's Discretion
- 具体的 monorepo packages 目录名称
- TypeScript 具体编译选项细节
- 环境变量命名约定
- ESLint/Prettier 具体规则配置

</decisions>

<specifics>
## Specific Ideas

- 按功能模块组织代码使相关逻辑集中，便于维护
- 单一 store 配合命名空间分区平衡了简洁性和可维护性
- Tailwind CSS 提供了灵活的样式方案，后续 Phase 10 需要考虑 CSS isolation
- 开发代理配置让开发体验流畅，无需处理 CORS 问题

</specifics>

<deferred>
## Deferred Ideas

无——所有讨论内容均属于 Phase 5 范围内

</deferred>

---

*Phase: 05-frontend-scaffold-connection-layer*
*Context gathered: 2026-02-12*
