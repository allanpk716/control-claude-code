# Phase 02: REST API & Persistence - Research

**Researched:** 2026-02-11
**Domain:** Go HTTP REST API + SQLite integration
**Confidence:** HIGH

## Summary

本阶段需要为 Gateway 添加 HTTP REST API 层，使外部客户端能够通过标准 HTTP 端点管理会话生命周期。研究聚焦于 Go 生态中的标准 HTTP 路由器、REST API 设计模式、错误处理规范和测试方法。

**核心发现：**
1. **路由器选择**：`go-chi/chi` 是最适合本项目的选择 - 轻量级、完全兼容 `net/http`、提供优秀的中介件支持和优雅的 API 设计
2. **错误处理**：RFC 7807 (Problem Details for HTTP APIs) 是 Go REST API 错误响应的行业标准，推荐使用 `hproblem` 库实现
3. **响应格式**：成功响应包装在 `data` 字段中，错误响应使用 RFC 7807 格式
4. **依赖注入**：通过构造函数传递依赖（SessionManager、Store、Logger）是 Go HTTP handler 的标准模式
5. **测试**：使用 `net/http/httptest` 包和表驱动测试是 Go HTTP API 测试的标准实践

**Primary recommendation:** 使用 `go-chi/chi` v5 作为 HTTP 路由器，配合 RFC 7807 标准的错误处理，采用依赖注入模式构建 handler。

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| go-chi/chi | v5 | HTTP 路由器 | 轻量级、idiomatic Go、完全兼容 net/http、优秀的中介件生态、活跃维护 |
| net/http | stdlib | HTTP 服务器 | Go 标准库，稳定可靠，所有第三方路由器的基础 |
| modernc.org/sqlite | existing | SQLite 驱动 | Phase 1 已使用，纯 Go 实现，无 CGO 依赖 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| askeladdk/hproblem | latest | RFC 7807 错误响应 | API 错误响应需要标准化格式时 |
| github.com/WQGroup/logger | existing | 日志记录 | 项目指定的日志库，基于 logrus |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| chi | gin | Gin 性能更高但 API 更重，需要更多依赖；chi 更轻量且与标准库完全兼容 |
| chi | gorilla/mux | gorilla/mux 功能更多（子路由器、路由反向）但已不活跃维护；chi 更活跃 |
| chi | http.ServeMux | 标准库够用但缺少自定义 404/405 处理和中介件分组功能 |

**Installation:**
```bash
# Chi router (likely already added)
go get github.com/go-chi/chi/v5

# RFC 7807 error handling
go get github.com/askeladdk/hproblem

# Logger (per project rules)
go get github.com/WQGroup/logger
```

## Architecture Patterns

### Recommended Project Structure

```
gateway/
├── cmd/gateway/main.go          # 主入口 - 整合 HTTP 服务器
├── internal/
│   ├── api/                     # 新增：HTTP API 层
│   │   ├── handler.go           # HTTP handlers 定义
│   │   ├── router.go            # 路由设置
│   │   ├── middleware.go        # 自定义中介器
│   │   ├── response.go          # 响应包装器
│   │   └── handler_test.go      # API 测试
│   ├── config/                  # 已存在：配置
│   ├── session/                 # 已存在：会话管理
│   ├── store/                   # 已存在：持久化
│   └── protocol/                # 已存在：协议定义
```

### Pattern 1: HTTP Handler with Dependency Injection

**What:** 通过构造函数将依赖（SessionManager、Store、Logger）注入到 handler 结构体中

**When to use:** 所有需要访问业务逻辑的 HTTP handlers

**Example:**
```go
// Source: chi documentation + common Go patterns
package api

import (
    "net/http"
    "github.com/go-chi/chi/v5"
)

// Handler 聚合所有 HTTP handlers 及其依赖
type Handler struct {
    manager *session.SessionManager
    store   *store.Store
    logger  *slog.Logger
}

// NewHandler 创建带有依赖注入的 Handler
func NewHandler(sm *session.SessionManager, s *store.Store, logger *slog.Logger) *Handler {
    return &Handler{
        manager: sm,
        store:   s,
        logger:  logger,
    }
}

// RegisterRoutes 在路由器上注册所有 API 端点
func (h *Handler) RegisterRoutes(r chi.Router) {
    r.Route("/api/v1", func(r chi.Router) {
        r.Route("/sessions", func(r chi.Router) {
            r.Get("/", h.ListSessions)      // GET /api/v1/sessions
            r.Post("/", h.CreateSession)    // POST /api/v1/sessions

            r.Route("/{id}", func(r chi.Router) {
                r.Get("/", h.GetSession)        // GET /api/v1/sessions/:id
                r.Delete("/", h.DeleteSession)  // DELETE /api/v1/sessions/:id

                r.Post("/approve", h.ApprovePermission)  // POST /api/v1/sessions/:id/approve
                r.Post("/abort", h.AbortSession)         // POST /api/v1/sessions/:id/abort
            })
        })

        r.Get("/fs/*", h.QueryFileSystem)  // GET /api/v1/fs/*
    })
}
```

### Pattern 2: Response Wrapper Pattern

**What:** 统一包装成功和错误响应的格式

**When to use:** 所有 API 端点，确保一致的响应格式

**Example:**
```go
// Success response wrapper
type SuccessResponse struct {
    Data interface{} `json:"data"`
}

// Error response (RFC 7807 style)
type ErrorResponse struct {
    Error struct {
        Code    string                 `json:"code"`
        Message string                 `json:"message"`
        Details map[string]interface{} `json:"details,omitempty"`
    } `json:"error"`
}

// Helper functions
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(SuccessResponse{Data: data})
}

func respondError(w http.ResponseWriter, statusCode int, code, message string) {
    w.Header().Set("Content-Type", "application/problem+json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(ErrorResponse{
        Error: struct {
            Code    string                 `json:"code"`
            Message string                 `json:"message"`
            Details map[string]interface{} `json:"details,omitempty"`
        }{
            Code:    code,
            Message: message,
        },
    })
}
```

### Pattern 3: Chi Router with Middleware Stack

**What:** 使用 Chi 的中介件链设置生产就绪的 HTTP 服务器

**When to use:** 主服务器初始化

**Example:**
```go
// Source: chi middleware documentation
package main

import (
    "context"
    "net/http"
    "time"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func newServer(handler *api.Handler) *http.Server {
    r := chi.NewRouter()

    // 全局中介件
    r.Use(middleware.RequestID)      // 请求 ID
    r.Use(middleware.RealIP)         // 真实 IP
    r.Use(middleware.Logger)         // 请求日志
    r.Use(middleware.Recoverer)      // Panic 恢复
    r.Use(middleware.CleanPath)      // 路径清理
    r.Use(middleware.Timeout(60 * time.Second))

    // 注册 API 路由
    handler.RegisterRoutes(r)

    return &http.Server{
        Addr:    cfg.BindAddr(),
        Handler: r,
    }
}

// Graceful shutdown
func runServer(server *http.Server) error {
    // 启动服务器
    go func() {
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("server error", err)
        }
    }()

    // 等待中断信号
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt)
    <-quit

    // 优雅关闭
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    return server.Shutdown(ctx)
}
```

### Pattern 4: Pagination Handler Pattern

**What:** 处理分页请求的标准模式

**When to use:** 列表端点

**Example:**
```go
// Pagination parameters
type PaginationParams struct {
    Page  int `json:"page"`
    Limit int `json:"limit"`
}

type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Pagination struct {
        Page       int `json:"page"`
        Limit      int `json:"limit"`
        Total      int `json:"total"`
        TotalPages int `json:"totalPages"`
    } `json:"pagination,omitempty"`
}

// Parse pagination from query params with defaults
func parsePagination(r *http.Request) PaginationParams {
    page := parseIntQuery(r, "page", 1)
    limit := parseIntQuery(r, "limit", 20)

    // Clamp values
    if page < 1 { page = 1 }
    if limit < 1 { limit = 20 }
    if limit > 100 { limit = 100 } // Max limit

    return PaginationParams{Page: page, Limit: limit}
}
```

### Anti-Patterns to Avoid

- **在 handler 中直接创建依赖**：应该通过依赖注入接收，便于测试和解耦
- **忽略 context 取消**：长时间操作应该检查 `r.Context().Done()`
- **硬编码响应格式**：应该使用统一的响应包装器
- **跳过中介件**：日志、恢复等中介件应该在所有路由上启用
- **忽略 404/405 处理**：应该提供自定义的错误处理程序

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| HTTP 路由 | 自定义路由匹配逻辑 | chi router | 边界情况处理（trailing slash、路径清理、405 响应）复杂且容易出错 |
| JSON 响应包装 | 手动构建 JSON | RFC 7807 库 | 标准格式、一致性、错误详情结构化 |
| 中介件 | 自定义 panic 恢复、日志 | chi middleware | 经过生产验证、功能完整、社区支持 |
| HTTP 测试 | 手动创建请求/响应 | net/http/httptest | 标准库工具、易于使用、完整模拟 |
| 参数解析 | 手动解析查询字符串 | chi.URLParam | 统一 API、处理转义和验证 |

**Key insight:** Go 的 `net/http` 已经提供了坚实的基础，第三方库应该专注于增强而非重新实现。Chi 的设计理念是对标准库的轻量级扩展，而非完全替代。

## Common Pitfalls

### Pitfall 1: 忽略 Context 取消

**What goes wrong:** 长时间运行的 handler 不检查 context，即使客户端已断开或超时仍继续执行

**Why it happens:** Go 的 context 取消需要主动检查，不会自动中断 goroutine

**How to avoid:** 在长时间操作中定期检查 `ctx.Done()`

**Warning signs:** 数据库查询或文件读取占用时间超过请求超时时间

```go
func (h *Handler) longOperation(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // 在长时间操作中检查 context
    select {
    case <-ctx.Done():
        // Context 已取消，返回
        return
    case result := <-h.doAsyncWork():
        // 继续处理
    }
}
```

### Pitfall 2: Handler 中直接调用 log.Fatal

**What goes wrong:** 任何 handler 错误导致整个服务器进程退出

**Why it happens:** 开发者习惯用 log.Fatal 处理错误，但 HTTP 服务器应该继续运行

**How to avoid:** 使用响应错误 + 日志记录，而非 log.Fatal

**Warning signs:** 服务器在单次请求失败后消失

```go
// 错误做法
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
    if err != nil {
        log.Fatal(err)  // 这会杀死整个服务器！
    }
}

// 正确做法
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
    if err != nil {
        h.logger.Error("failed to create session", "error", err)
        respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
        return
    }
}
```

### Pitfall 3: 忘记设置 Content-Type

**What goes wrong:** 客户端无法正确解析 JSON 响应

**Why it happens:** Go 的 http.ResponseWriter 默认不设置 Content-Type

**How to avoid:** 使用中介件统一设置，或在每个响应中显式设置

**Warning signs:** 浏览器显示原始 JSON 或客户端解析错误

```go
// 推荐：使用中介件
func SetJSONContentType(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        next.ServeHTTP(w, r)
    })
}
```

### Pitfall 4: SQL 注入风险

**What goes wrong:** 使用字符串拼接构建 SQL 查询

**Why it happens:** 直接格式化 SQL 语句更简单

**How to avoid:** 始终使用参数化查询

**Warning signs:** 使用 fmt.Sprintf 或 + 构建 SQL

```go
// 错误做法
query := fmt.Sprintf("SELECT * FROM sessions WHERE id = '%s'", id)

// 正确做法
var session Session
err := db.QueryRow("SELECT * FROM sessions WHERE id = ?", id).Scan(&session.ID, ...)
```

### Pitfall 5: 不处理并发写入

**What goes wrong:** 多个请求同时修改同一会话导致数据竞争

**Why it happens:** SessionManager 已有锁保护，但 handler 层可能有其他共享状态

**How to avoid:** 识别共享状态，使用适当的同步机制

**Warning signs:** race detector 报告或间歇性 panic

## Code Examples

### 完整的 API Handler 示例

```go
package api

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
)

type CreateSessionRequest struct {
    WorkingDirectory string          `json:"workingDirectory"`
    PermissionMode   string          `json:"permissionMode"`
    AllowedTools     []string        `json:"allowedTools,omitempty"`
    SystemPrompt     string          `json:"systemPrompt,omitempty"`
    MaxTurns         int             `json:"maxTurns,omitempty"`
    Model            string          `json:"model,omitempty"`
}

type SessionResponse struct {
    ID              string `json:"sessionId"`
    State           string `json:"state"`
    WorkDir         string `json:"workDir"`
    PermissionMode  string `json:"permissionMode"`
    CreatedAt       string `json:"createdAt"`
    IsActive        bool   `json:"isActive"`
}

// CreateSession handles POST /api/v1/sessions
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
    var req CreateSessionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
        return
    }

    // 验证必填字段
    if req.WorkingDirectory == "" {
        respondError(w, http.StatusBadRequest, "MISSING_FIELD", "workingDirectory is required")
        return
    }

    // 构建会话配置
    cfg := protocol.SessionConfig{
        WorkingDirectory: req.WorkingDirectory,
        PermissionMode:   protocol.PermissionMode(req.PermissionMode),
        AllowedTools:     req.AllowedTools,
        SystemPrompt:     req.SystemPrompt,
        MaxTurns:         req.MaxTurns,
        Model:            req.Model,
    }

    // 生成会话 ID（或从请求获取）
    sessionID := generateSessionID()

    // 创建会话
    info, err := h.manager.CreateSession(sessionID, cfg)
    if err != nil {
        h.logger.Error("failed to create session", "error", err)
        respondError(w, http.StatusInternalServerError, "SESSION_CREATE_FAILED", err.Error())
        return
    }

    // 返回会话信息
    respondJSON(w, http.StatusCreated, toSessionResponse(info))
}

// ListSessions handles GET /api/v1/sessions
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
    // 解析分页参数
    params := parsePagination(r)

    // 获取会话列表
    sessions := h.manager.ListSessions()

    // 应用分页
    total := len(sessions)
    start := (params.Page - 1) * params.Limit
    end := start + params.Limit

    if start >= total {
        respondJSON(w, http.StatusOK, []SessionResponse{})
        return
    }
    if end > total {
        end = total
    }

    pagedSessions := sessions[start:end]
    responses := make([]SessionResponse, len(pagedSessions))
    for i, s := range pagedSessions {
        responses[i] = toSessionResponse(s)
    }

    // 构建分页响应
    resp := struct {
        Data       []SessionResponse `json:"data"`
        Pagination PaginationInfo    `json:"pagination"`
    }{
        Data: responses,
        Pagination: PaginationInfo{
            Page:       params.Page,
            Limit:      params.Limit,
            Total:      total,
            TotalPages: (total + params.Limit - 1) / params.Limit,
        },
    }

    respondJSON(w, http.StatusOK, resp)
}

// DeleteSession handles DELETE /api/v1/sessions/:id
func (h *Handler) DeleteSession(w http.ResponseWriter, r *http.Request) {
    sessionID := chi.URLParam(r, "id")
    if sessionID == "" {
        respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
        return
    }

    if err := h.manager.StopSession(sessionID); err != nil {
        if err.Error() == "session "+sessionID+" not found" {
            respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
            return
        }
        h.logger.Error("failed to stop session", "id", sessionID, "error", err)
        respondError(w, http.StatusInternalServerError, "SESSION_STOP_FAILED", err.Error())
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

// ApprovePermission handles POST /api/v1/sessions/:id/approve
func (h *Handler) ApprovePermission(w http.ResponseWriter, r *http.Request) {
    sessionID := chi.URLParam(r, "id")
    if sessionID == "" {
        respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
        return
    }

    var req struct {
        ToolUseID string `json:"toolUseId"`
        Approved  bool   `json:"approved"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
        return
    }

    if req.ToolUseID == "" {
        respondError(w, http.StatusBadRequest, "MISSING_FIELD", "toolUseId is required")
        return
    }

    if err := h.manager.ApprovePermission(sessionID, req.ToolUseID, req.Approved); err != nil {
        h.logger.Error("failed to approve permission", "id", sessionID, "error", err)
        respondError(w, http.StatusInternalServerError, "APPROVE_FAILED", err.Error())
        return
    }

    respondJSON(w, http.StatusOK, map[string]bool{"approved": true})
}

// QueryFileSystem handles GET /api/v1/fs/*
func (h *Handler) QueryFileSystem(w http.ResponseWriter, r *http.Request) {
    // 提取路径参数
    path := chi.URLParam(r, "*")

    // 解析查询参数
    recursive := r.URL.Query().Get("recursive") == "true"

    // 基础实现：返回目录结构
    // 完整实现将在后续计划中完成
    respondJSON(w, http.StatusOK, map[string]interface{}{
        "path":     path,
        "type":     "directory",
        "children": []string{},
    })
}

func toSessionResponse(info session.SessionInfo) SessionResponse {
    return SessionResponse{
        ID:             info.ID,
        State:          string(info.State),
        WorkDir:        info.WorkDir,
        PermissionMode: string(info.PermissionMode),
        CreatedAt:      info.CreatedAt.Format(time.RFC3339),
        IsActive:       info.State == session.StateRunning || info.State == session.StateIdle,
    }
}
```

### 测试示例（表驱动测试）

```go
package api

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/go-chi/chi/v5"
)

func TestCreateSession(t *testing.T) {
    tests := []struct {
        name           string
        requestBody    string
        expectedStatus int
        expectedCode   string
    }{
        {
            name:           "valid request",
            requestBody:    `{"workingDirectory": "/tmp"}`,
            expectedStatus: http.StatusCreated,
        },
        {
            name:           "missing working directory",
            requestBody:    `{"permissionMode": "default"}`,
            expectedStatus: http.StatusBadRequest,
            expectedCode:   "MISSING_FIELD",
        },
        {
            name:           "invalid JSON",
            requestBody:    `{invalid}`,
            expectedStatus: http.StatusBadRequest,
            expectedCode:   "INVALID_JSON",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 创建测试 handler
            handler := setupTestHandler(t)

            // 创建测试请求
            req := httptest.NewRequest("POST", "/api/v1/sessions", strings.NewReader(tt.requestBody))
            req.Header.Set("Content-Type", "application/json")
            w := httptest.NewRecorder()

            // 执行请求
            handler.CreateSession(w, req)

            // 验证响应
            if w.Code != tt.expectedStatus {
                t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
            }

            if tt.expectedCode != "" {
                var resp ErrorResponse
                if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
                    t.Fatal("failed to decode response:", err)
                }
                if resp.Error.Code != tt.expectedCode {
                    t.Errorf("expected error code %s, got %s", tt.expectedCode, resp.Error.Code)
                }
            }
        })
    }
}

func setupTestHandler(t *testing.T) *Handler {
    // 创建 mock SessionManager 和 Store
    // 返回配置好的 Handler
    return &Handler{
        manager: &mockSessionManager{},
        store:   &mockStore{},
        logger:  slog.Default(),
    }
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| gorilla/mux | chi/v5 | ~2022 | gorilla/mux 维护不活跃；chi 更现代、轻量 |
| 自定义错误格式 | RFC 7807 | ~2017 | 标准化错误响应格式，跨语言一致性 |
| log.Fatal | 优雅关闭 | ~Go 1.8 | 服务可以优雅关闭而不中断客户端 |
| channel 关闭 | context.Context | ~Go 1.7 | 更灵活的超时和取消机制 |

**Deprecated/outdated:**
- **gorilla/mux**: 维护不活跃，推荐迁移到 chi 或标准库
- **自定义 panic 处理**: 使用 chi 的 Recoverer 中介件
- **在 main 中定义所有路由**: 使用 Handler 结构体和路由分组

## Open Questions

1. **文件系统查询端点的具体实现**
   - What we know: API-06 要求预留文件系统查询端点，V1 实现基础版本
   - What's unclear: 是否需要递归列出、符号链接处理、权限检查
   - Recommendation: V1 实现简单的目录列表，详细设计在后续需求确定后完成

2. **权限决策端点的触发机制**
   - What we know: API-04 需要权限批准/拒绝端点
   - What's unclear: WebSocket 层（Phase 3）如何与 REST API 协作
   - Recommendation: 先实现 REST 端点，WebSocket 层在 Phase 3 通过 SessionManager 调用

3. **日志库的具体集成方式**
   - What we know: 项目规则要求使用 github.com/WQGroup/logger
   - What's unclear: 与 slog.Logger 的集成方式，是否需要适配器
   - Recommendation: 在实现时创建适配器层，使现有代码继续使用 slog，API 层使用 WQGroup/logger

## Sources

### Primary (HIGH confidence)
- **/go-chi/docs** - REST API 路由、中介件、上下文处理、分页模式
- **Alex Edwards Blog** (https://www.alexedwards.net/blog/which-go-router-should-i-use) - Go 路由器比较，2025-05-10
- **hproblem GitHub** (https://github.com/askeladdk/hproblem) - RFC 7807 Go 实现
- **WQGroup/logger GitHub** (https://github.com/WQGroup/logger) - 项目指定日志库

### Secondary (MEDIUM confidence)
- **OneUptime - Go Chi REST API** (https://oneuptime.com/blog/post/2026-01-07-go-rest-api-chi/view) - Chi 实践指南，2026
- **Gin Documentation** (https://github.com/gin-gonic/gin) - 替代方案参考
- **Go Graceful Shutdown Patterns** - 多篇 2025 年文章关于优雅关闭

### Tertiary (LOW confidence)
- **各种 Medium 文章** - 作为补充参考，未逐一验证

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - 基于 Context7 官方文档和权威博客
- Architecture: HIGH - 基于 Chi 官方文档和常见 Go 模式
- Pitfalls: HIGH - 基于官方文档和多年社区经验

**Research date:** 2026-02-11
**Valid until:** 2026-05-11 (90天 - Go 生态稳定)
