# Phase 4: Authentication & Security - Context

**Gathered:** 2026-02-12
**Status:** Ready for planning

<domain>
## Phase Boundary

为所有网关端点（REST 和 WebSocket）提供 token 认证保护，支持可配置的网络绑定以实现局域网访问。这是安全基础设施层，不涉及用户管理、权限系统或加密通信（TLS/HTTPS）。

</domain>

<decisions>
## Implementation Decisions

### Token 生命周期管理

- **Token 格式**：JWT (JSON Web Token)
- **签名算法**：HS256（对称加密）
- **有效期策略**：永久有效，手动轮换
- **数量限制**：单一用户单一 token
- **生成方式**：REST API 端点生成
- **JWT Payload**：最小化 payload，仅包含标准 claims（iss, sub, iat）
- **生成 API 保护**：仅本地访问保护（localhost only）
- **轮换策略**：新旧 token 共存，支持渐进式迁移
- **密钥管理**：首次启动自动生成并持久化存储
- **Token 存储**：无状态设计，不在服务端存储
- **撤销机制**：通过轮换管理 token 实现
- **管理 API**：提供 REST API 列出当前有效 token
- **部署模式**：单实例优先，不考虑多实例密钥共享

### 认证失败处理

- **错误响应格式**：RFC 7807 格式（与 Phase 2 保持一致）
- **速率限制**：启用速率限制
- **速率阈值**：3 次失败 / 1 分钟时间窗口
- **锁定机制**：启用锁定机制
- **锁定时长**：可配置（在配置文件中设置）
- **作用范围**：基于客户端 IP 地址
- **日志记录**：详细记录
- **日志内容**：完整审计信息（失败时间、来源 IP、请求路径、User-Agent）

### 网络绑定配置

- **默认绑定地址**：127.0.0.1 (localhost)
- **默认端口**：8080（沿用 Phase 1 配置）
- **配置方式**：仅配置文件（YAML）
- **配置格式**：host 和 port 分离配置
- **验证机制**：严格验证（启动时验证，失败则报错退出）
- **LAN 安全**：绑定到非 localhost 时强制要求认证
- **LAN 检测**：检查绑定地址是否为 localhost（127.0.0.1 或 ::1）

### WebSocket 认证方式

- **实现自由度**：Claude 根据最佳实践和项目上下文决定以下方面：
  - Token 传递方式（query param vs 首条消息）
  - 认证失败处理策略
  - 运行时 token 更换支持
  - 认证超时要求
  - 认证消息格式设计
  - 错误消息格式
  - 认证成功通知
  - WebSocket 与 HTTP 失败统计的关联
  - WebSocket 与 REST token 一致性
  - 重连认证要求
  - Token 过期时的连接处理
  - WebSocket token 刷新机制

### Claude's Discretion

以下方面 Claude 可以根据最佳实践和实现便利性自行决定：
- JWT 密钥存储位置（SQLite vs 独立文件）
- 密钥轮换触发机制（仅手动 vs 自动+手动）
- JWT token 长度和 payload 大小限制
- WebSocket 认证的完整实现细节（如上所列）

</decisions>

<specifics>
## Specific Ideas

- **安全优先**：默认 localhost 绑定 + 强制认证，确保开箱即用的安全性
- **简单实用**：JWT 永久有效 + 手动轮换，适合个人开发环境，避免复杂的 token 刷新流程
- **一致性**：认证失败响应使用 RFC 7807，与现有错误处理体系一致
- **可审计**：完整的认证失败日志，便于安全审计和问题排查

</specifics>

<deferred>
## Deferred Ideas

None — 讨论严格限定在 Phase 4 范围内（认证和网络绑定）

</deferred>

---

*Phase: 04-authentication-security*
*Context gathered: 2026-02-12*
