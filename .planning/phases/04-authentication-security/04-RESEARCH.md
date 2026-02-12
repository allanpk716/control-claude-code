# Phase 4: Authentication & Security - Research

**Researched:** 2026-02-12
**Domain:** Go JWT 认证、速率限制、网络绑定安全、WebSocket 认证
**Confidence:** HIGH

## Summary

本阶段研究为 Phase 4 Authentication & Security 提供技术基础。研究涵盖 Go JWT 库选型、认证中间件模式、速率限制实现、密钥管理策略以及 WebSocket 认证方案。

根据 CONTEXT.md 中锁定的决策：
- Token 格式使用 JWT，HS256 对称加密算法
- Token 永久有效，通过手动轮换实现撤销
- 认证失败使用 RFC 7807 格式响应（与 Phase 2 一致）
- 速率限制：3 次失败 / 1 分钟窗口，基于 IP 地址
- 网络绑定默认 localhost，非 localhost 时强制认证

**Primary recommendation:** 使用 `github.com/golang-jwt/jwt/v5` 作为 JWT 库，配合自定义 chi 中间件实现认证。使用 `github.com/go-chi/httprate` 进行速率限制。密钥存储在 SQLite 中以复用现有数据层。WebSocket 认证采用 query parameter 方式传递 token。

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/golang-jwt/jwt/v5 | v5.2.0+ | JWT 生成和验证 | Go 生态最成熟的 JWT 库，原 dgrijalva/jwt-go 的官方维护版本，20K+ 项目使用 |
| github.com/go-chi/httprate | latest | 速率限制中间件 | chi 生态官方支持，基于滑动窗口算法，支持按 IP/端点限制 |
| github.com/go-chi/chi/v5 | v5.2.5 (已有) | HTTP 路由 | 项目已使用，中间件兼容性好 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| crypto/rand | stdlib | 密钥生成 | 生成安全的随机密钥 |
| modernc.org/sqlite | existing | 密钥持久化 | 复用现有 Store 基础设施 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| golang-jwt/jwt | go-chi/jwtauth | jwtauth 更高层的封装，但使用 lestrrat-go/jwx 作为底层，迁移成本较高；golang-jwt/jwt 更直接 |
| golang-jwt/jwt | lcobucci/jwt | lcobucci/jwt 更现代但主要用于 PHP；golang-jwt/jwt 是 Go 标准 |
| go-chi/httprate | golang.org/x/time/rate | x/time/rate 更底层需要自己封装中间件；httprate 直接提供 chi 中间件 |
| SQLite 密钥存储 | 独立文件 | 文件更简单但需要额外管理；SQLite 复用现有基础设施，支持事务 |

**Installation:**
```bash
cd gateway && go get github.com/golang-jwt/jwt/v5@latest
cd gateway && go get github.com/go-chi/httprate@latest
```

## Architecture Patterns

### Recommended Project Structure

```
gateway/internal/
├── auth/                   # 新增：认证模块
│   ├── jwt.go             # JWT 服务（生成、验证、密钥管理）
│   ├── middleware.go      # 认证中间件（HTTP + WebSocket）
│   ├── ratelimit.go       # 认证失败速率限制
│   ├── token_store.go     # Token 元数据存储（可选，用于管理 API）
│   └── key_manager.go     # 密钥生命周期管理
├── api/
│   ├── handler.go         # 扩展现有 handler
│   ├── router.go          # 扩展路由（添加认证端点）
│   └── auth_handler.go    # 新增：Token 生成/管理 API
├── ws/
│   └── handler.go         # 扩展：添加 token 验证
├── config/
│   └── config.go          # 扩展：添加认证配置
└── store/
    └── migrations.go      # 扩展：添加密钥/token 表
```

### Pattern 1: JWT 服务封装

**What:** 封装 JWT 生成和验证逻辑，支持密钥轮换

**When to use:** 所有 JWT 操作

```go
// Source: Based on golang-jwt/jwt v5 documentation + best practices
package auth

import (
    "crypto/rand"
    "encoding/base64"
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

// Claims 定义 JWT payload，仅包含标准 claims（CONTEXT.md 决策）
type Claims struct {
    jwt.RegisteredClaims
}

// JWTService 处理 JWT 生成和验证
type JWTService struct {
    keyManager *KeyManager
    issuer     string
}

// NewJWTService 创建 JWT 服务
func NewJWTService(keyManager *KeyManager, issuer string) *JWTService {
    return &JWTService{
        keyManager: keyManager,
        issuer:     issuer,
    }
}

// GenerateToken 生成永久有效的 JWT token
func (s *JWTService) GenerateToken(subject string) (string, error) {
    now := time.Now()

    claims := Claims{
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    s.issuer,                           // iss: 签发者
            Subject:   subject,                            // sub: 主题（用户标识）
            IssuedAt:  jwt.NewNumericDate(now),            // iat: 签发时间
            NotBefore: jwt.NewNumericDate(now),            // nbf: 生效时间
            // 注意：不设置 ExpiresAt，token 永久有效（CONTEXT.md 决策）
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    // 设置 key ID 支持密钥轮换
    token.Header["kid"] = s.keyManager.CurrentKeyID()

    tokenString, err := token.SignedString(s.keyManager.CurrentKey())
    if err != nil {
        return "", err
    }

    return tokenString, nil
}

// ValidateToken 验证 JWT token
func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
    // 第一阶段：不验证具体 claims，只验证签名
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        // 验证签名算法
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }

        // 获取 key ID
        kid, ok := token.Header["kid"].(string)
        if !ok {
            // 兼容无 kid 的旧 token，使用当前密钥
            return s.keyManager.CurrentKey(), nil
        }

        // 根据 kid 获取对应密钥
        key, err := s.keyManager.GetKey(kid)
        if err != nil {
            return nil, fmt.Errorf("unknown key id: %s", kid)
        }

        return key, nil
    })

    if err != nil {
        if errors.Is(err, jwt.ErrTokenMalformed) {
            return nil, errors.New("invalid token format")
        }
        if errors.Is(err, jwt.ErrTokenSignatureInvalid) {
            return nil, errors.New("invalid token signature")
        }
        return nil, err
    }

    if !token.Valid {
        return nil, errors.New("invalid token")
    }

    claims, ok := token.Claims.(*Claims)
    if !ok {
        return nil, errors.New("invalid claims type")
    }

    return claims, nil
}
```

### Pattern 2: 密钥管理器（支持轮换）

**What:** 管理签名密钥的生命周期，支持新旧密钥共存

**When to use:** JWT 服务的密钥管理

```go
// Source: Best practices for JWT key rotation
package auth

import (
    "crypto/rand"
    "encoding/base64"
    "sync"
    "time"
)

// KeyManager 管理签名密钥，支持轮换
type KeyManager struct {
    mu         sync.RWMutex
    keys       map[string]*KeyInfo  // kid -> KeyInfo
    currentKID string
    store      KeyStore             // 持久化接口
}

// KeyInfo 存储密钥元数据
type KeyInfo struct {
    ID        string    `json:"id"`
    Key       []byte    `json:"key"`
    CreatedAt time.Time `json:"created_at"`
    Status    string    `json:"status"` // "active", "previous", "revoked"
}

// KeyStore 定义密钥持久化接口
type KeyStore interface {
    SaveKey(info *KeyInfo) error
    LoadKeys() (map[string]*KeyInfo, error)
    SetCurrentKeyID(kid string) error
    GetCurrentKeyID() (string, error)
}

// NewKeyManager 创建密钥管理器
func NewKeyManager(store KeyStore) (*KeyManager, error) {
    km := &KeyManager{
        keys:  make(map[string]*KeyInfo),
        store: store,
    }

    // 从存储加载密钥
    keys, err := store.LoadKeys()
    if err != nil {
        return nil, err
    }

    if len(keys) == 0 {
        // 首次启动：自动生成密钥
        if err := km.generateAndStoreKey(); err != nil {
            return nil, err
        }
    } else {
        km.keys = keys
        currentKID, _ := store.GetCurrentKeyID()
        km.currentKID = currentKID
    }

    return km, nil
}

// CurrentKey 返回当前活跃密钥
func (km *KeyManager) CurrentKey() []byte {
    km.mu.RLock()
    defer km.mu.RUnlock()

    if info, ok := km.keys[km.currentKID]; ok {
        return info.Key
    }
    return nil
}

// CurrentKeyID 返回当前密钥 ID
func (km *KeyManager) CurrentKeyID() string {
    km.mu.RLock()
    defer km.mu.RUnlock()
    return km.currentKID
}

// GetKey 根据 ID 获取密钥（用于验证旧 token）
func (km *KeyManager) GetKey(kid string) ([]byte, error) {
    km.mu.RLock()
    defer km.mu.RUnlock()

    if info, ok := km.keys[kid]; ok {
        if info.Status == "revoked" {
            return nil, fmt.Errorf("key %s has been revoked", kid)
        }
        return info.Key, nil
    }
    return nil, fmt.Errorf("key %s not found", kid)
}

// RotateKey 轮换密钥（新旧共存）
func (km *KeyManager) RotateKey() error {
    km.mu.Lock()
    defer km.mu.Unlock()

    // 将当前密钥标记为 previous
    if current, ok := km.keys[km.currentKID]; ok {
        current.Status = "previous"
        if err := km.store.SaveKey(current); err != nil {
            return err
        }
    }

    // 生成新密钥
    newKey, err := generateSecureKey(32) // 256 bits
    if err != nil {
        return err
    }

    newKID := generateKeyID()
    newKeyInfo := &KeyInfo{
        ID:        newKID,
        Key:       newKey,
        CreatedAt: time.Now(),
        Status:    "active",
    }

    // 保存到存储
    if err := km.store.SaveKey(newKeyInfo); err != nil {
        return err
    }
    if err := km.store.SetCurrentKeyID(newKID); err != nil {
        return err
    }

    // 更新内存
    km.keys[newKID] = newKeyInfo
    km.currentKID = newKID

    return nil
}

// generateSecureKey 生成加密安全的随机密钥
func generateSecureKey(length int) ([]byte, error) {
    key := make([]byte, length)
    _, err := rand.Read(key)
    if err != nil {
        return nil, err
    }
    return key, nil
}

// generateKeyID 生成密钥 ID
func generateKeyID() string {
    b := make([]byte, 8)
    rand.Read(b)
    return base64.URLEncoding.EncodeToString(b)
}
```

### Pattern 3: HTTP 认证中间件

**What:** chi 中间件验证 JWT token

**When to use:** 保护需要认证的 REST API 端点

```go
// Source: Based on chi middleware patterns + golang-jwt/jwt docs
package auth

import (
    "context"
    "net/http"
    "strings"
)

// ContextKey 类型安全的 context key
type ContextKey string

const (
    ClaimsContextKey ContextKey = "claims"
)

// AuthMiddleware 创建 JWT 认证中间件
func AuthMiddleware(jwtService *JWTService, logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ctx := r.Context()

            // 提取 token
            tokenString, err := extractToken(r)
            if err != nil {
                logger.DebugContext(ctx, "failed to extract token", "error", err)
                respondAuthError(w, "UNAUTHORIZED", "Missing or invalid authorization header")
                return
            }

            // 验证 token
            claims, err := jwtService.ValidateToken(tokenString)
            if err != nil {
                logger.DebugContext(ctx, "token validation failed", "error", err)
                respondAuthError(w, "UNAUTHORIZED", "Invalid or expired token")
                return
            }

            // 将 claims 添加到 context
            ctx = context.WithValue(ctx, ClaimsContextKey, claims)

            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// extractToken 从请求中提取 JWT token
func extractToken(r *http.Request) (string, error) {
    // 从 Authorization header 提取
    authHeader := r.Header.Get("Authorization")
    if authHeader != "" {
        // Bearer token format
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
            return parts[1], nil
        }
    }

    return "", errors.New("no token found")
}

// respondAuthError 发送 RFC 7807 格式的认证错误响应
func respondAuthError(w http.ResponseWriter, code, message string) {
    w.Header().Set("Content-Type", "application/problem+json")
    w.Header().Set("WWW-Authenticate", "Bearer")
    w.WriteHeader(http.StatusUnauthorized)

    json.NewEncoder(w).Encode(map[string]interface{}{
        "type":   "about:blank",
        "title":  "Authentication Error",
        "status": http.StatusUnauthorized,
        "detail": message,
        "code":   code,
    })
}

// GetClaimsFromContext 从 context 获取 claims
func GetClaimsFromContext(ctx context.Context) (*Claims, bool) {
    claims, ok := ctx.Value(ClaimsContextKey).(*Claims)
    return claims, ok
}
```

### Pattern 4: 认证失败速率限制

**What:** 跟踪认证失败次数，超过阈值后锁定

**When to use:** 保护认证端点免受暴力攻击

```go
// Source: Based on go-chi/httprate patterns + authentication security best practices
package auth

import (
    "net/http"
    "sync"
    "time"
)

// AuthRateLimiter 认证失败速率限制器
type AuthRateLimiter struct {
    mu            sync.RWMutex
    failures      map[string]*failureRecord  // IP -> 失败记录
    maxFailures   int                        // 最大失败次数（3）
    window        time.Duration              // 时间窗口（1 分钟）
    lockDuration  time.Duration              // 锁定时长（可配置）
    store         RateLimitStore             // 可选：持久化存储
}

type failureRecord struct {
    count       int
    firstFail   time.Time
    lockedUntil time.Time
}

// NewAuthRateLimiter 创建认证速率限制器
func NewAuthRateLimiter(maxFailures int, window, lockDuration time.Duration) *AuthRateLimiter {
    return &AuthRateLimiter{
        failures:     make(map[string]*failureRecord),
        maxFailures:  maxFailures,
        window:       window,
        lockDuration: lockDuration,
    }
}

// RecordFailure 记录一次认证失败
func (rl *AuthRateLimiter) RecordFailure(ip string) {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    now := time.Now()
    record, exists := rl.failures[ip]

    if !exists || now.Sub(record.firstFail) > rl.window {
        // 新窗口或首次失败
        rl.failures[ip] = &failureRecord{
            count:     1,
            firstFail: now,
        }
        return
    }

    // 窗口内累加
    record.count++

    // 检查是否需要锁定
    if record.count >= rl.maxFailures {
        record.lockedUntil = now.Add(rl.lockDuration)
    }
}

// IsLocked 检查 IP 是否被锁定
func (rl *AuthRateLimiter) IsLocked(ip string) bool {
    rl.mu.RLock()
    defer rl.mu.RUnlock()

    record, exists := rl.failures[ip]
    if !exists {
        return false
    }

    if record.lockedUntil.IsZero() {
        return false
    }

    if time.Now().Before(record.lockedUntil) {
        return true
    }

    return false
}

// ResetFailure 重置失败计数（认证成功后调用）
func (rl *AuthRateLimiter) ResetFailure(ip string) {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    delete(rl.failures, ip)
}

// RateLimitMiddleware 创建认证速率限制中间件
func (rl *AuthRateLimiter) Middleware(logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ctx := r.Context()
            ip := getRealIP(r)

            // 检查是否被锁定
            if rl.IsLocked(ip) {
                logger.WarnContext(ctx, "IP locked due to too many auth failures",
                    "ip", ip)
                respondRateLimitError(w, rl.lockDuration)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

func respondRateLimitError(w http.ResponseWriter, retryAfter time.Duration) {
    w.Header().Set("Content-Type", "application/problem+json")
    w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
    w.WriteHeader(http.StatusTooManyRequests)

    json.NewEncoder(w).Encode(map[string]interface{}{
        "type":       "about:blank",
        "title":      "Too Many Requests",
        "status":     http.StatusTooManyRequests,
        "detail":     "Too many authentication failures. Please try again later.",
        "code":       "RATE_LIMITED",
        "retryAfter": int(retryAfter.Seconds()),
    })
}

func getRealIP(r *http.Request) string {
    // 优先使用 X-Forwarded-For（ chi middleware.RealIP 已处理）
    if ip := r.Header.Get("X-Real-IP"); ip != "" {
        return ip
    }
    // 从 RemoteAddr 提取
    if idx := strings.LastIndex(r.RemoteAddr, ":"); idx != -1 {
        return r.RemoteAddr[:idx]
    }
    return r.RemoteAddr
}
```

### Pattern 5: WebSocket Token 认证

**What:** 通过 query parameter 传递 token 并验证

**When to use:** WebSocket 连接认证

```go
// Source: WebSocket authentication best practices
package auth

import (
    "net/http"
    "strings"
)

// WebSocketAuthMiddleware WebSocket 连接前的 token 验证
// 注意：WebSocket 握手后无法修改 header，所以 token 需要在握手时传递
type WebSocketAuthMiddleware struct {
    jwtService     *JWTService
    rateLimiter    *AuthRateLimiter
    logger         *slog.Logger
    requireAuth    func(bindAddr string) bool  // 判断是否需要认证
}

// NewWebSocketAuthMiddleware 创建 WebSocket 认证中间件
func NewWebSocketAuthMiddleware(
    jwtService *JWTService,
    rateLimiter *AuthRateLimiter,
    logger *slog.Logger,
    requireAuth func(bindAddr string) bool,
) *WebSocketAuthMiddleware {
    return &WebSocketAuthMiddleware{
        jwtService:  jwtService,
        rateLimiter: rateLimiter,
        logger:      logger,
        requireAuth: requireAuth,
    }
}

// Authenticate 验证 WebSocket 连接请求
// 返回 claims（认证成功）或 nil（无需认证/认证失败）
func (m *WebSocketAuthMiddleware) Authenticate(w http.ResponseWriter, r *http.Request) (*Claims, bool) {
    ctx := r.Context()
    ip := getRealIP(r)

    // 检查速率限制
    if m.rateLimiter.IsLocked(ip) {
        m.logger.WarnContext(ctx, "WebSocket auth blocked: IP locked", "ip", ip)
        respondWSError(w, http.StatusTooManyRequests, "RATE_LIMITED",
            "Too many authentication failures")
        return nil, false
    }

    // 从 query parameter 提取 token
    tokenString := r.URL.Query().Get("token")
    if tokenString == "" {
        m.logger.DebugContext(ctx, "WebSocket auth: no token provided")
        respondWSError(w, http.StatusUnauthorized, "UNAUTHORIZED",
            "Authentication token required")
        m.rateLimiter.RecordFailure(ip)
        return nil, false
    }

    // 验证 token
    claims, err := m.jwtService.ValidateToken(tokenString)
    if err != nil {
        m.logger.DebugContext(ctx, "WebSocket auth: token validation failed",
            "error", err, "ip", ip)
        m.rateLimiter.RecordFailure(ip)
        respondWSError(w, http.StatusUnauthorized, "UNAUTHORIZED",
            "Invalid or expired token")
        return nil, false
    }

    // 认证成功，重置失败计数
    m.rateLimiter.ResetFailure(ip)

    m.logger.InfoContext(ctx, "WebSocket authenticated",
        "ip", ip, "subject", claims.Subject)

    return claims, true
}

// respondWSError 发送 WebSocket 端点错误响应（升级前）
func respondWSError(w http.ResponseWriter, code int, errorCode, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)

    response := struct {
        Error struct {
            Code    string `json:"code"`
            Message string `json:"message"`
        } `json:"error"`
    }{}
    response.Error.Code = errorCode
    response.Error.Message = message

    json.NewEncoder(w).Encode(response)
}
```

### Pattern 6: 条件认证（Localhost 保护）

**What:** 根据 bind 地址决定是否需要认证

**When to use:** 实现 "绑定到非 localhost 时强制要求认证" 的需求

```go
// Source: CONTEXT.md 决策实现
package auth

import (
    "net"
    "strings"
)

// AuthRequirement 认证需求检查器
type AuthRequirement struct {
    bindAddr string
}

// NewAuthRequirement 创建认证需求检查器
func NewAuthRequirement(bindAddr string) *AuthRequirement {
    return &AuthRequirement{bindAddr: bindAddr}
}

// RequiresAuth 检查是否需要认证
// 逻辑：如果绑定地址不是 localhost（127.0.0.1 或 ::1），则需要认证
func (ar *AuthRequirement) RequiresAuth() bool {
    host, _, err := net.SplitHostPort(ar.bindAddr)
    if err != nil {
        // 解析失败，保守起见要求认证
        return true
    }

    // 检查是否为 localhost
    switch host {
    case "127.0.0.1", "::1", "localhost":
        return false
    case "0.0.0.0", "::":
        // 绑定所有接口，需要认证
        return true
    default:
        // 绑定到特定 IP，检查是否为回环地址
        ip := net.ParseIP(host)
        if ip != nil && ip.IsLoopback() {
            return false
        }
        return true
    }
}

// IsLocalhostRequest 检查请求是否来自 localhost
func IsLocalhostRequest(r *http.Request) bool {
    ip := getRealIP(r)
    return ip == "127.0.0.1" || ip == "::1"
}
```

### Pattern 7: Token 生成 API（仅 localhost）

**What:** 只允许从 localhost 访问的 token 生成端点

**When to use:** POST /api/v1/auth/tokens

```go
// Source: CONTEXT.md 决策 - Token 生成 API 仅本地访问保护
package api

// TokenHandler 处理 token 相关 API
type TokenHandler struct {
    jwtService *auth.JWTService
    store      *store.Store
    logger     *slog.Logger
}

// NewTokenHandler 创建 token handler
func NewTokenHandler(jwtService *auth.JWTService, store *store.Store, logger *slog.Logger) *TokenHandler {
    return &TokenHandler{
        jwtService: jwtService,
        store:      store,
        logger:     logger.With("component", "token_handler"),
    }
}

// GenerateToken 处理 POST /api/v1/auth/tokens
// 仅允许 localhost 访问
func (h *TokenHandler) GenerateToken(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // 检查是否来自 localhost
    if !auth.IsLocalhostRequest(r) {
        h.logger.WarnContext(ctx, "token generation blocked: not from localhost",
            "ip", auth.getRealIP(r))
        respondError(w, http.StatusForbidden, "FORBIDDEN",
            "Token generation is only allowed from localhost")
        return
    }

    // 解析请求
    var req struct {
        Subject string `json:"subject"` // 可选：指定 subject，默认生成随机
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
        return
    }

    // 生成 subject（如果未指定）
    subject := req.Subject
    if subject == "" {
        subject = uuid.New().String()
    }

    // 生成 token
    token, err := h.jwtService.GenerateToken(subject)
    if err != nil {
        h.logger.ErrorContext(ctx, "failed to generate token", "error", err)
        respondError(w, http.StatusInternalServerError, "TOKEN_GENERATION_FAILED",
            "Failed to generate token")
        return
    }

    h.logger.InfoContext(ctx, "token generated", "subject", subject)

    respondJSON(w, http.StatusCreated, map[string]interface{}{
        "token":    token,
        "subject":  subject,
        "type":     "Bearer",
        "issuedAt": time.Now().Format(time.RFC3339),
    })
}

// ListTokens 处理 GET /api/v1/auth/tokens
// 列出当前有效的 token（基于密钥状态）
func (h *TokenHandler) ListTokens(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // 同样仅允许 localhost
    if !auth.IsLocalhostRequest(r) {
        respondError(w, http.StatusForbidden, "FORBIDDEN",
            "This endpoint is only accessible from localhost")
        return
    }

    // 返回当前密钥信息（无状态设计，不存储 token）
    // 实际 token 列表不可获取，返回密钥状态
    respondJSON(w, http.StatusOK, map[string]interface{}{
        "message": "Token management is stateless. Active keys support token validation.",
        "keyInfo": h.jwtService.GetKeyInfo(),
    })
}

// RotateKey 处理 POST /api/v1/auth/keys/rotate
// 手动轮换密钥
func (h *TokenHandler) RotateKey(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    if !auth.IsLocalhostRequest(r) {
        respondError(w, http.StatusForbidden, "FORBIDDEN",
            "Key rotation is only allowed from localhost")
        return
    }

    if err := h.jwtService.RotateKey(); err != nil {
        h.logger.ErrorContext(ctx, "key rotation failed", "error", err)
        respondError(w, http.StatusInternalServerError, "KEY_ROTATION_FAILED",
            "Failed to rotate key")
        return
    }

    h.logger.InfoContext(ctx, "key rotated successfully")

    respondJSON(w, http.StatusOK, map[string]string{
        "status":  "rotated",
        "message": "New key generated. Previous tokens remain valid until their key is revoked.",
    })
}
```

### Anti-Patterns to Avoid

- **在 JWT 中存储敏感信息：** JWT payload 是 base64 编码，不是加密。不要存储密码、密钥等。
- **硬编码密钥：** 密钥应该从安全存储加载，不要写死在代码中。
- **忽略算法验证：** 必须验证 `token.Method` 是预期的类型，防止算法替换攻击。
- **token 过短：** HS256 密钥应至少 256 位（32 字节）。
- **WebSocket 认证放在首条消息：** 这会增加复杂性且不安全，应该在握手时验证。
- **速率限制计数器不过期：** 会导致内存泄漏和误锁定。

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| JWT 生成/验证 | 自己实现 JWT 编解码 | golang-jwt/jwt/v5 | 处理边界情况、时间解析、claims 验证 |
| 速率限制 | 手写滑动窗口 | go-chi/httprate 或自定义封装 | httprate 提供经过验证的滑动窗口实现 |
| 密钥生成 | 使用时间戳或弱随机 | crypto/rand | 需要加密安全的随机数 |
| IP 提取 | 直接用 RemoteAddr | chi middleware.RealIP | 正确处理代理头 X-Forwarded-For |

**Key insight:** 认证和安全相关的代码不要自己发明轮子。使用经过验证的库，并遵循 OWASP 最佳实践。

## Common Pitfalls

### Pitfall 1: WebSocket Token 通过 Authorization Header 传递
**What goes wrong:** 浏览器 WebSocket API 不支持自定义 header
**Why it happens:** 开发者习惯 HTTP 的 Authorization header 模式
**How to avoid:** 使用 query parameter `?token=xxx` 或 subprotocol 传递 token
**Warning signs:** 前端 WebSocket 连接时 header 中没有 token

### Pitfall 2: 速率限制器内存泄漏
**What goes wrong:** 认证失败记录永不清理，内存持续增长
**Why it happens:** 忘记设置记录过期清理机制
**How to avoid:**
```go
// 定期清理过期记录
func (rl *AuthRateLimiter) StartCleanup(interval time.Duration) {
    go func() {
        ticker := time.NewTicker(interval)
        for range ticker.C {
            rl.cleanup()
        }
    }()
}

func (rl *AuthRateLimiter) cleanup() {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    now := time.Now()
    for ip, record := range rl.failures {
        // 清理窗口外且未锁定的记录
        if now.Sub(record.firstFail) > rl.window && record.lockedUntil.Before(now) {
            delete(rl.failures, ip)
        }
    }
}
```
**Warning signs:** 服务长时间运行后内存增长

### Pitfall 3: 密钥轮换时旧 token 立即失效
**What goes wrong:** 轮换密钥后所有现有 token 失效
**Why it happens:** 只保存当前密钥，不保留旧密钥
**How to avoid:** 保留 previous 状态的密钥，验证时根据 kid 查找对应密钥
**Warning signs:** 用户报告轮换后突然需要重新登录

### Pitfall 4: X-Forwarded-For 伪造
**What goes wrong:** 客户端伪造 X-Forwarded-For 头绕过速率限制
**Why it happens:** 直接信任所有 X-Forwarded-For 值
**How to avoid:**
- 只信任来自可信代理的 X-Forwarded-For
- 使用 chi 的 middleware.RealIP（从右到左解析，取第一个非可信 IP）
- 配置受信任的代理 IP 列表
**Warning signs:** 速率限制不生效，攻击持续

### Pitfall 5: Localhost 判断不准确
**What goes wrong:** 绑定 0.0.0.0 时请求来自 127.0.0.1 但被错误要求认证
**Why it happens:** 只检查 bind 地址而非请求来源
**How to avoid:** 分离 "是否需要认证"（基于 bind 地址）和 "是否允许 token 生成"（基于请求来源 IP）
**Warning signs:** 本地开发时被强制要求 token

## Code Examples

### 完整的配置扩展

```go
// config/config.go 扩展
type Config struct {
    Server  ServerConfig  `yaml:"server"`
    Process ProcessConfig `yaml:"process"`
    Store   StoreConfig   `yaml:"store"`
    Log     LogConfig     `yaml:"log"`
    Auth    AuthConfig    `yaml:"auth"`  // 新增
}

type AuthConfig struct {
    LockoutDuration int `yaml:"lockout_duration_minutes"` // 锁定时长（分钟）
}

func DefaultConfig() *Config {
    return &Config{
        // ... 现有默认值 ...
        Auth: AuthConfig{
            LockoutDuration: 30, // 默认 30 分钟
        },
    }
}
```

### 数据库迁移扩展

```go
// store/migrations.go 扩展
const MigrationCreateTables = `
-- 现有表...
CREATE TABLE IF NOT EXISTS sessions (
    -- ...
);

-- 新增：密钥存储表
CREATE TABLE IF NOT EXISTS jwt_keys (
    id TEXT PRIMARY KEY,
    key BLOB NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',  -- 'active', 'previous', 'revoked'
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 新增：当前密钥指针
CREATE TABLE IF NOT EXISTS jwt_config (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- 初始化当前密钥指针
INSERT OR IGNORE INTO jwt_config (key, value) VALUES ('current_key_id', '');
`
```

### 密钥存储实现

```go
// auth/key_store.go - SQLite 实现
package auth

import (
    "database/sql"
    "time"
)

// SQLiteKeyStore SQLite 密钥存储
type SQLiteKeyStore struct {
    db *sql.DB
}

func NewSQLiteKeyStore(db *sql.DB) *SQLiteKeyStore {
    return &SQLiteKeyStore{db: db}
}

func (s *SQLiteKeyStore) SaveKey(info *KeyInfo) error {
    _, err := s.db.Exec(`
        INSERT INTO jwt_keys (id, key, status, created_at)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(id) DO UPDATE SET
            key = excluded.key,
            status = excluded.status
    `, info.ID, info.Key, info.Status, info.CreatedAt)
    return err
}

func (s *SQLiteKeyStore) LoadKeys() (map[string]*KeyInfo, error) {
    rows, err := s.db.Query(`
        SELECT id, key, status, created_at
        FROM jwt_keys
        WHERE status != 'revoked'
    `)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    keys := make(map[string]*KeyInfo)
    for rows.Next() {
        var info KeyInfo
        if err := rows.Scan(&info.ID, &info.Key, &info.Status, &info.CreatedAt); err != nil {
            return nil, err
        }
        keys[info.ID] = &info
    }
    return keys, rows.Err()
}

func (s *SQLiteKeyStore) SetCurrentKeyID(kid string) error {
    _, err := s.db.Exec(`
        INSERT INTO jwt_config (key, value) VALUES ('current_key_id', ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value
    `, kid)
    return err
}

func (s *SQLiteKeyStore) GetCurrentKeyID() (string, error) {
    var kid string
    err := s.db.QueryRow(`SELECT value FROM jwt_config WHERE key = 'current_key_id'`).Scan(&kid)
    if err == sql.ErrNoRows {
        return "", nil
    }
    return kid, err
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| dgrijalva/jwt-go | golang-jwt/jwt/v5 | 2020+ | 原库停止维护，社区接手为官方版本 |
| 固定密钥 | 密钥轮换 + kid | 安全最佳实践 | 支持无停机密钥轮换 |
| 单独速率限制实例 | 分布式速率限制 (Redis) | 微服务架构 | 多实例共享限制状态 |
| 手写 JWT 中间件 | chi jwtauth 模块 | chi 生态成熟 | 标准化中间件模式 |
| Cookie 认证 | Bearer Token | REST API 标准 | 无状态、跨域友好 |

**Deprecated/outdated:**
- dgrijalva/jwt-go: 存在安全漏洞，必须迁移到 golang-jwt/jwt/v5
- 硬编码密钥: 绝对不要在生产环境使用
- 无 kid 的 JWT: 轮换困难，应该添加 kid header

## Claude's Discretion Recommendations

根据 CONTEXT.md，以下方面需要给出具体建议：

### JWT 密钥存储位置
**建议: SQLite（复用现有 Store）**
理由：
- 项目已有 SQLite 持久化基础设施（Store 类）
- 单实例部署，无需跨实例共享
- 支持事务，保证密钥操作原子性
- 减少依赖，简化部署

### WebSocket Token 传递方式
**建议: Query Parameter `?token=xxx`**
理由：
- 浏览器 WebSocket API 不支持自定义 header
- 首条消息认证需要额外状态管理，复杂度高
- 握手时验证可以立即拒绝无效连接
- 注意：生产环境应使用 WSS (WebSocket over TLS)

### WebSocket 认证超时
**建议: 握手时立即验证，无额外超时**
理由：
- HTTP upgrade 阶段已有 HandshakeTimeout（10s）
- 不需要在连接建立后再设置认证超时
- 简化实现，减少状态管理

### 认证成功通知
**建议: 发送系统消息通知客户端**
```json
{
  "type": "system",
  "subtype": "authenticated",
  "timestamp": 1234567890
}
```

### WebSocket 与 HTTP 失败统计
**建议: 共享同一个 AuthRateLimiter 实例**
理由：
- 统一的安全策略
- 攻击者无法通过切换协议绕过限制
- 简化管理

### 重连认证要求
**建议: 每次连接都需要认证**
理由：
- WebSocket 无状态，每次连接独立
- 防止连接劫持
- 实现简单

### JWT Token 长度限制
**建议: 无显式限制**
理由：
- CONTEXT.md 指定 payload 最小化（仅标准 claims）
- 预估 token 长度约 200-300 bytes，远低于常见限制
- 如需限制，HTTP header 通常限制 8KB

### 密钥轮换触发机制
**建议: 仅手动触发（通过 API）**
理由：
- CONTEXT.md 明确"手动轮换"
- 单用户场景，无需自动轮换
- 提供管理 API 供用户操作

## Open Questions

1. **Token 生成时的 subject 格式**
   - What we know: CONTEXT.md 指定"单一用户单一 token"
   - What's unclear: subject 是否需要特定格式？UUID？用户名？
   - Recommendation: 使用 UUID v4 作为 subject，支持匿名 token

2. **管理 API 返回什么信息**
   - What we know: CONTEXT.md 要求"提供 REST API 列出当前有效 token"
   - What's unclear: 无状态设计下无法列出所有 token
   - Recommendation: 返回当前密钥状态和提示信息，说明 token 管理是无状态的

3. **多客户端同时连接同一会话的认证**
   - What we know: Phase 3 支持多客户端
   - What's unclear: 多客户端是否共享同一 token？
   - Recommendation: 每个客户端可以使用相同 token，按 subject 验证

## Sources

### Primary (HIGH confidence)
- https://github.com/golang-jwt/jwt - Go JWT 标准库，官方维护版本
- https://pkg.go.dev/github.com/go-chi/httprate - chi 官方速率限制中间件
- https://context7.com/golang-jwt/jwt/llms.txt - Context7 JWT 文档

### Secondary (MEDIUM confidence)
- https://github.com/go-chi/jwtauth - chi JWT 认证中间件参考
- https://websocket.org/guides/security - WebSocket 安全最佳实践
- https://jwt.app/blog/jwt-best-practices - JWT 最佳实践 2025

### Tertiary (LOW confidence)
- https://levelup.gitconnected.com/mastering-jwt-authentication-in-go - 博客文章，作为补充参考

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - golang-jwt/jwt 和 httprate 都是成熟的官方/社区库
- Architecture: HIGH - 基于 chi 中间件模式和项目现有架构
- Pitfalls: HIGH - 基于安全最佳实践和常见错误分析
- WebSocket auth: MEDIUM - query parameter 方式有安全争议（token 可能在日志中暴露），但仍是浏览器 WebSocket 的标准做法

**Research date:** 2026-02-12
**Valid until:** 90 天（JWT 库稳定，安全最佳实践变化较慢）
