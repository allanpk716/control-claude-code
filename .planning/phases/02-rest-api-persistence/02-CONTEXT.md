# Phase 2: REST API & Persistence - Context

**Gathered:** 2026-02-11
**Status:** Ready for planning

<domain>
## Phase Boundary

外部客户端可以通过 HTTP 端点管理会话的生命周期（创建、列表、终止），并将配置持久化到 SQLite。不包含消息历史持久化、WebSocket 通信（Phase 3）、身份验证（Phase 4）。

</domain>

<decisions>
## Implementation Decisions

### API 设计风格
- 使用版本化路由：`/api/v1/sessions`
- 严格 RESTful：会话终止使用 `DELETE /sessions/:id`
- JSON 字段命名使用 camelCase（如 `sessionId`, `createdAt`, `isActive`）
- 会话列表使用分页：默认每页 20 条，通过 `?page=1&limit=20` 参数控制

### 响应格式
- 成功响应包装在 `data` 字段中：
  ```json
  {"data": {"id": "123", "status": "running"}}
  ```
- 错误响应使用 RFC 7807 风格：
  ```json
  {"error": {"code": "SESSION_NOT_FOUND", "message": "...", "details": {}}}
  ```
- 列表端点返回最小视图（仅核心字段，详情需要单独查询）

### 持久化边界
- 持久化内容：会话配置、工作目录、创建时间、用户偏好设置
- 不持久化：消息历史、工具调用记录（这些属于会话运行时状态）
- 已停止的会话记录永久保留（不自动删除）
- 配置结构：两层（全局配置 + 每个会话的偏好设置）
- 数据库 schema 变更时自动迁移（启动时检测版本并执行迁移）

### 错误处理
- 错误信息技术详细（包含技术细节、堆栈跟踪、内部状态）
- 可重试错误在响应头中指示（如 `Retry-After: 60` 或自定义 `retryable: true`）
- 服务端日志级别可配置（通过 config.yaml）
- 系统错误（如数据库连接失败）暴露具体错误类型和消息

### Claude's Discretion
- HTTP 状态码使用方式：根据操作类型选择最合适的语义化状态码
- 响应字段的具体结构
- 分页参数的默认值和最大值限制
- 迁移脚本的具体实现策略
- 错误日志的格式和输出目标
- 系统错误的选择性暴露策略

</decisions>

<specifics>
## Specific Ideas

无特定参考或示例 — 使用标准 REST API 最佳实践

</specifics>

<deferred>
## Deferred Ideas

无 — 讨论保持在 Phase 2 范围内（REST API 端点和 SQLite 持久化）

</deferred>

---

*Phase: 02-rest-api-persistence*
*Context gathered: 2026-02-11*
