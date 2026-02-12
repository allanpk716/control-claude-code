# Phase 8: Permission System - Research

**Researched:** 2026-02-12
**Domain:** 权限请求 UI 组件、模式切换下拉菜单、前后端权限决策流程
**Confidence:** HIGH

## Summary

本阶段研究如何实现 Claude Code 的权限请求系统，核心功能包括：

1. **权限请求 UI**：嵌入式通知组件，显示工具名称、目标路径/命令、风险等级
2. **权限模式切换**：下拉菜单组件，支持 ask / auto-approve / bypassPermissions 三种模式
3. **决策回传**：通过 WebSocket 发送批准/拒绝决策，后端持久化模式设置

关键发现：Phase 7 已完成 ChatInterface 基础设施和 Radix UI Dialog，本阶段主要工作是：
- 新增权限请求卡片组件（嵌入在消息列表末尾）
- 新增权限模式切换下拉菜单（使用 @radix-ui/react-dropdown-menu）
- 扩展 WebSocket 协议支持模式切换消息
- 后端实现模式持久化到 SQLite（已有 preferences 表）

**Primary recommendation:** 使用 @radix-ui/react-dropdown-menu 实现模式切换（支持键盘导航和 RadioGroup），权限请求 UI 作为嵌入消息列表的卡片组件（非模态）。模式切换通过 REST API + WebSocket 状态同步实现持久化。

## Standard Stack

### Core - 已有依赖（无需安装）
| Library | Version | Purpose | Status |
|---------|---------|---------|--------|
| @radix-ui/react-dialog | ^1.1.15 | 确认对话框（拒绝确认） | Phase 7 已安装 |
| react-hot-toast | ^2.6.0 | Toast 通知 | Phase 7 已安装 |
| zustand | ^5.0.0 | 状态管理 | Phase 5 已安装 |

### Core - 需新增依赖
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| @radix-ui/react-dropdown-menu | ^2.x | 模式切换下拉菜单 | 支持键盘导航、RadioGroup、无障碍访问 |
| @radix-ui/react-icons | ^1.x | 图标库 | 与 Radix 组件配合使用 |

### Supporting - 后端已实现
| Component | Location | Purpose |
|-----------|----------|---------|
| API-04 ApprovePermission | gateway/internal/api/handler.go | 权限决策接口 |
| SetPermissionModeCmd | gateway/internal/protocol/messages.go | 模式切换命令 |
| Preferences Store | gateway/internal/store/store.go | 模式持久化 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| @radix-ui/react-dropdown-menu | @radix-ui/react-select | DropdownMenu 支持 RadioGroup 和自定义内容，更适合带说明的选项 |
| @radix-ui/react-dropdown-menu | 自定义 div + useEffect | Radix 处理了焦点管理、键盘导航、Portal 渲染、无障碍 |
| 嵌入式权限请求 | 模态弹窗 | CONTEXT.md 明确要求嵌入式（不中断聊天流程） |

**Installation:**
```bash
cd frontend/packages/ui
npm install @radix-ui/react-dropdown-menu @radix-ui/react-icons
```

## Architecture Patterns

### Recommended Project Structure
```
frontend/packages/ui/src/
├── components/
│   ├── chat/
│   │   ├── ChatInterface.tsx        # 已存在 - 集成权限 UI
│   │   ├── MessageList.tsx          # 已存在 - 末尾追加权限请求
│   │   ├── PermissionRequest.tsx    # [新增] 权限请求卡片
│   │   ├── PermissionQueueIndicator.tsx  # [新增] 队列指示器
│   │   └── index.ts
│   ├── toolbar/
│   │   ├── PermissionModeSelector.tsx    # [新增] 模式切换下拉菜单
│   │   └── index.ts
│   └── dialogs/
│       ├── ConfirmDialog.tsx        # 已存在 - 拒绝确认
│       └── index.ts
├── hooks/
│   ├── usePermissionDecision.ts     # [新增] 批准/拒绝逻辑
│   ├── usePermissionMode.ts         # [新增] 模式切换逻辑
│   └── index.ts
└── styles/
    └── permission.css               # [新增] 权限组件样式

frontend/packages/core/src/
├── store/
│   ├── permissionsSlice.ts          # 已存在 - 扩展 setMode 远程同步
│   └── index.ts
├── types/
│   └── messages.ts                  # 已存在 - 添加 set_permission_mode 消息类型
└── connection/
    └── ConnectionManager.ts         # 已存在 - 处理模式切换响应

gateway/internal/
├── api/
│   └── handler.go                   # 已存在 - 添加 SetPermissionMode REST 端点
├── session/
│   └── session.go                   # 已存在 - 添加 SetPermissionMode 方法
└── ws/
    └── message_handler.go           # 已存在 - 处理 permission_mode_change 消息
```

### Pattern 1: PermissionRequest 卡片组件

**What:** 嵌入式权限请求卡片，显示在消息列表末尾（非模态）
**When to use:** 当 SDK 发来 permission_request 事件时

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
import { useState, useCallback } from 'react'
import { ConfirmDialog } from '../dialogs/ConfirmDialog'
import type { PermissionRequest } from '@control-claude-code/core'

export interface PermissionRequestProps {
  request: PermissionRequest
  queueCount: number  // 后续排队请求数量
  onApprove: (toolUseId: string) => void
  onReject: (toolUseId: string) => void
}

// 风险等级配置
const riskConfig = {
  low: {
    color: 'border-green-500 dark:border-green-400',
    bgColor: 'bg-green-50 dark:bg-green-900/20',
    icon: ShieldCheckIcon,
    label: 'Low Risk',
  },
  medium: {
    color: 'border-yellow-500 dark:border-yellow-400',
    bgColor: 'bg-yellow-50 dark:bg-yellow-900/20',
    icon: ShieldExclamationIcon,
    label: 'Medium Risk',
  },
  high: {
    color: 'border-red-500 dark:border-red-400',
    bgColor: 'bg-red-50 dark:bg-red-900/20',
    icon: ShieldXIcon,
    label: 'High Risk',
  },
}

// 工具风险映射
const toolRiskMap: Record<string, 'low' | 'medium' | 'high'> = {
  Read: 'low',
  Glob: 'low',
  Grep: 'low',
  LS: 'low',
  Write: 'medium',
  Edit: 'medium',
  Bash: 'high',
  WebFetch: 'medium',
  WebSearch: 'low',
}

export function PermissionRequestCard({
  request,
  queueCount,
  onApprove,
  onReject,
}: PermissionRequestProps) {
  const [showRejectConfirm, setShowRejectConfirm] = useState(false)

  // 计算风险等级
  const riskLevel = toolRiskMap[request.tool] ?? 'medium'
  const risk = riskConfig[riskLevel]
  const RiskIcon = risk.icon

  // 提取目标路径/命令
  const target = extractTarget(request.tool, request.input)

  // 批准操作 - 直接执行
  const handleApprove = useCallback(() => {
    onApprove(request.toolUseId)
  }, [onApprove, request.toolUseId])

  // 拒绝操作 - 需要确认
  const handleReject = useCallback(() => {
    setShowRejectConfirm(true)
  }, [])

  const confirmReject = useCallback(() => {
    setShowRejectConfirm(false)
    onReject(request.toolUseId)
  }, [onReject, request.toolUseId])

  return (
    <div className={`animate-in fade-in slide-in-from-bottom-4 duration-300
                     border-l-4 ${risk.color} ${risk.bgColor}
                     rounded-lg p-4 m-4 shadow-sm`}>
      {/* 标题行 */}
      <div className="flex items-center gap-2 mb-2">
        <RiskIcon className={`w-5 h-5 ${
          riskLevel === 'high' ? 'text-red-500' :
          riskLevel === 'medium' ? 'text-yellow-500' : 'text-green-500'
        }`} />
        <span className="font-medium text-gray-900 dark:text-gray-100">
          Permission Request
        </span>
        <span className={`ml-auto text-xs px-2 py-0.5 rounded-full ${
          riskLevel === 'high' ? 'bg-red-100 text-red-700 dark:bg-red-900/50 dark:text-red-300' :
          riskLevel === 'medium' ? 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900/50 dark:text-yellow-300' :
          'bg-green-100 text-green-700 dark:bg-green-900/50 dark:text-green-300'
        }`}>
          {risk.label}
        </span>
      </div>

      {/* 工具信息 */}
      <div className="text-sm space-y-1">
        <div className="flex items-center gap-2">
          <span className="text-gray-500 dark:text-gray-400">Tool:</span>
          <code className="px-1.5 py-0.5 bg-gray-100 dark:bg-gray-800 rounded text-gray-900 dark:text-gray-100">
            {request.tool}
          </code>
        </div>
        {target && (
          <div className="flex items-start gap-2">
            <span className="text-gray-500 dark:text-gray-400 shrink-0">Target:</span>
            <code className="px-1.5 py-0.5 bg-gray-100 dark:bg-gray-800 rounded text-gray-900 dark:text-gray-100
                            break-all text-xs">
              {target}
            </code>
          </div>
        )}
      </div>

      {/* 操作按钮 */}
      <div className="flex items-center justify-between mt-4">
        {/* 队列指示器 */}
        {queueCount > 0 && (
          <span className="text-xs text-gray-500 dark:text-gray-400">
            {queueCount} more request{queueCount > 1 ? 's' : ''} waiting
          </span>
        )}

        <div className="flex gap-2 ml-auto">
          <button
            onClick={handleReject}
            className="px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300
                       bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600
                       rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700
                       transition-colors"
          >
            Reject
          </button>
          <button
            onClick={handleApprove}
            className="px-3 py-1.5 text-sm font-medium text-white
                       bg-blue-600 hover:bg-blue-700
                       rounded-lg transition-colors"
          >
            Approve
          </button>
        </div>
      </div>

      {/* 拒绝确认对话框 */}
      {showRejectConfirm && (
        <ConfirmDialog
          title="Reject Permission?"
          message="Rejecting may prevent Claude from completing the task. Claude will try an alternative approach if available."
          confirmLabel="Reject"
          cancelLabel="Cancel"
          onConfirm={confirmReject}
          onCancel={() => setShowRejectConfirm(false)}
          variant="warning"
        />
      )}
    </div>
  )
}

// 从 input 中提取目标路径/命令
function extractTarget(tool: string, input: unknown): string | null {
  if (!input || typeof input !== 'object') return null

  const inp = input as Record<string, unknown>

  switch (tool) {
    case 'Read':
    case 'Write':
    case 'Edit':
      return (inp.file_path as string) ?? null
    case 'Bash':
      return (inp.command as string) ?? null
    case 'Glob':
    case 'Grep':
      return (inp.path as string) ?? null
    case 'LS':
      return (inp.path as string) ?? null
    case 'WebFetch':
      return (inp.url as string) ?? null
    default:
      return null
  }
}

// 图标组件
function ShieldCheckIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round"
            d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
    </svg>
  )
}

function ShieldExclamationIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round"
            d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
    </svg>
  )
}

function ShieldXIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round"
            d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
    </svg>
  )
}
```

### Pattern 2: PermissionModeSelector 下拉菜单

**What:** 权限模式切换下拉菜单，显示在聊天顶部工具栏
**When to use:** 用户需要切换权限模式时

**Example:**
```tsx
// Source: Radix UI DropdownMenu + CONTEXT.md decisions
import * as React from 'react'
import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import { CheckIcon, ChevronDownIcon } from '@radix-ui/react-icons'
import { usePermissionMode } from '../../hooks/usePermissionMode'

// 模式配置
const modes = [
  {
    value: 'bypassPermissions',
    label: 'bypassPermissions',
    description: 'Auto-approve all requests (recommended)',
  },
  {
    value: 'ask',
    label: 'ask',
    description: 'Ask for every permission request',
  },
] as const

type PermissionMode = typeof modes[number]['value']

export function PermissionModeSelector() {
  const { mode, setMode, isLoading, error } = usePermissionMode()

  // 找到当前模式的配置
  const currentMode = modes.find(m => m.value === mode) ?? modes[0]

  // 模式颜色映射
  const modeColors: Record<PermissionMode, string> = {
    bypassPermissions: 'text-green-600 dark:text-green-400',
    ask: 'text-yellow-600 dark:text-yellow-400',
  }

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          className="flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium
                     rounded-lg border border-gray-200 dark:border-gray-700
                     bg-white dark:bg-gray-800
                     hover:bg-gray-50 dark:hover:bg-gray-700
                     transition-colors focus:outline-none focus:ring-2
                     focus:ring-blue-500 focus:ring-offset-2"
          disabled={isLoading}
        >
          <span className={modeColors[mode]}>Permission:</span>
          <span className="text-gray-900 dark:text-gray-100">
            {currentMode.label}
          </span>
          <ChevronDownIcon className="w-4 h-4 text-gray-500" />
        </button>
      </DropdownMenu.Trigger>

      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className="min-w-[280px] bg-white dark:bg-gray-800 rounded-lg
                     shadow-lg border border-gray-200 dark:border-gray-700
                     p-1 z-50
                     animate-in fade-in-0 zoom-in-95"
          sideOffset={5}
          align="end"
        >
          <DropdownMenu.RadioGroup value={mode} onValueChange={(v) => setMode(v as PermissionMode)}>
            {modes.map((m) => (
              <DropdownMenu.RadioItem
                key={m.value}
                value={m.value}
                className="flex items-start gap-3 px-3 py-2.5 rounded-md
                           cursor-pointer outline-none
                           hover:bg-gray-100 dark:hover:bg-gray-700
                           focus:bg-gray-100 dark:focus:bg-gray-700
                           data-[state=checked]:bg-blue-50 dark:data-[state=checked]:bg-blue-900/20"
              >
                <DropdownMenu.ItemIndicator className="mt-0.5">
                  <CheckIcon className="w-4 h-4 text-blue-600 dark:text-blue-400" />
                </DropdownMenu.ItemIndicator>
                <div className="flex-1">
                  <div className="font-medium text-gray-900 dark:text-gray-100">
                    {m.label}
                  </div>
                  <div className="text-xs text-gray-500 dark:text-gray-400">
                    {m.description}
                  </div>
                </div>
              </DropdownMenu.RadioItem>
            ))}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}
```

### Pattern 3: usePermissionMode Hook

**What:** 权限模式切换逻辑，包含远程同步和本地状态更新
**When to use:** PermissionModeSelector 组件内部

**Example:**
```tsx
// Source: Research synthesis + existing patterns
import { useCallback, useState } from 'react'
import { useStore, useConnection } from '@control-claude-code/core'
import toast from 'react-hot-toast'

type PermissionMode = 'bypassPermissions' | 'ask'

export function usePermissionMode() {
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const mode = useStore((s) => s.mode)
  const setModeLocal = useStore((s) => s.setMode)
  const { status } = useConnection()

  // 切换模式（阻塞式等待响应）
  const setMode = useCallback(async (newMode: PermissionMode) => {
    if (status !== 'connected') {
      toast.error('Not connected to server')
      return
    }

    setIsLoading(true)
    setError(null)

    try {
      // 通过 REST API 发送模式切换请求
      const response = await fetch('/api/v1/sessions/default-session/permission-mode', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ mode: newMode }),
      })

      if (!response.ok) {
        throw new Error(`Failed to set permission mode: ${response.statusText}`)
      }

      // 更新本地状态
      setModeLocal(newMode as any)
      // 无需 toast 反馈（CONTEXT.md 决定）

    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to set permission mode'
      setError(msg)
      toast.error(msg)
    } finally {
      setIsLoading(false)
    }
  }, [status, setModeLocal])

  return {
    mode: mode as PermissionMode,
    setMode,
    isLoading,
    error,
  }
}
```

### Pattern 4: usePermissionDecision Hook

**What:** 处理批准/拒绝权限请求的逻辑
**When to use:** PermissionRequestCard 组件内部

**Example:**
```tsx
// Source: Research synthesis + existing ConnectionManager pattern
import { useCallback } from 'react'
import { useStore, useConnection } from '@control-claude-code/core'
import toast from 'react-hot-toast'

export function usePermissionDecision() {
  const pendingRequests = useStore((s) => s.pendingRequests)
  const removeRequest = useStore((s) => s.removePermissionRequest)
  const { status, send } = useConnection()

  // 批准权限请求
  const approve = useCallback((toolUseId: string) => {
    if (status !== 'connected') {
      toast.error('Not connected to server')
      return
    }

    // 发送批准消息
    send({
      type: 'approve_request',
      payload: {
        toolUseId,
        approved: true,
      },
    })

    // 从队列中移除
    removeRequest(toolUseId)
  }, [status, send, removeRequest])

  // 拒绝权限请求
  const reject = useCallback((toolUseId: string) => {
    if (status !== 'connected') {
      toast.error('Not connected to server')
      return
    }

    // 发送拒绝消息
    send({
      type: 'approve_request',
      payload: {
        toolUseId,
        approved: false,
      },
    })

    // 从队列中移除
    removeRequest(toolUseId)
  }, [status, send, removeRequest])

  return {
    pendingRequests,
    currentRequest: pendingRequests[0] ?? null,
    queueCount: Math.max(0, pendingRequests.length - 1),
    approve,
    reject,
  }
}
```

### Pattern 5: 集成到 ChatInterface

**What:** 在 ChatInterface 中集成权限请求 UI 和模式切换
**When to use:** ChatInterface 组件中

**Example:**
```tsx
// Source: Research synthesis + existing ChatInterface
import { PermissionRequestCard } from './PermissionRequest'
import { PermissionModeSelector } from '../toolbar/PermissionModeSelector'
import { usePermissionDecision } from '../../hooks/usePermissionDecision'

export function ChatInterface({ ... }: ChatInterfaceProps) {
  // ... 现有代码 ...

  // 权限决策
  const { currentRequest, queueCount, approve, reject } = usePermissionDecision()

  return (
    <div className="h-full flex flex-col bg-white dark:bg-gray-900">
      {/* 顶部工具栏 */}
      <div className="flex justify-between items-center p-2 border-b border-gray-200 dark:border-gray-700">
        <NetworkStatus />
        <PermissionModeSelector />  {/* 新增：模式切换 */}
      </div>

      {/* 聊天容器 */}
      <div className="flex-1 overflow-hidden">
        <ChatContainer
          messages={messages}
          streamingMessageId={streamingMessageId}
          inputSlot={<ChatInput ... />}
          footerSlot={currentRequest && (  // 新增：权限请求卡片
            <PermissionRequestCard
              request={currentRequest}
              queueCount={queueCount}
              onApprove={approve}
              onReject={reject}
            />
          )}
        />
      </div>

      {/* 确认对话框 */}
      {confirmDialog}
    </div>
  )
}
```

### Pattern 6: 后端 SetPermissionMode REST API

**What:** 添加 REST API 端点处理模式切换
**When to use:** 用户切换权限模式时

**Example (Go):**
```go
// Source: Research synthesis + existing handler patterns
// gateway/internal/api/handler.go

// SetPermissionModeRequest represents the request body for setting permission mode.
type SetPermissionModeRequest struct {
    Mode string `json:"mode"`
}

// SetPermissionMode handles PUT /api/v1/sessions/{id}/permission-mode requests.
func (h *Handler) SetPermissionMode(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // Extract session ID from URL
    sessionID := chi.URLParam(r, "id")
    if sessionID == "" {
        h.logger.WarnContext(ctx, "missing session id in URL")
        respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
        return
    }

    // Decode JSON body
    var req SetPermissionModeRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        h.logger.WarnContext(ctx, "failed to decode request", "error", err)
        respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON in request body")
        return
    }

    // Validate mode
    validModes := map[string]bool{
        "default": true,
        "acceptEdits": true,
        "bypassPermissions": true,
        "plan": true,
        "ask": true,
        "auto-approve": true,
    }
    if !validModes[req.Mode] {
        respondError(w, http.StatusBadRequest, "INVALID_MODE", "Invalid permission mode")
        return
    }

    // Update mode via manager
    err := h.manager.SetPermissionMode(sessionID, protocol.PermissionMode(req.Mode))
    if err != nil {
        errMsg := err.Error()
        if strings.Contains(errMsg, "not found") {
            respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
            return
        }
        h.logger.ErrorContext(ctx, "failed to set permission mode", "error", err)
        respondError(w, http.StatusInternalServerError, "MODE_SET_FAILED", errMsg)
        return
    }

    // Persist to store
    cfg, err := h.store.GetSession(sessionID)
    if err == nil {
        cfg.PermissionMode = protocol.PermissionMode(req.Mode)
        h.store.SaveSession(sessionID, *cfg)
    }

    h.logger.InfoContext(ctx, "permission mode set", "id", sessionID, "mode", req.Mode)
    respondJSON(w, http.StatusOK, map[string]string{"mode": req.Mode})
}

// RegisterRoutes 添加新路由
func (h *Handler) RegisterRoutes(r chi.Router) {
    r.Route("/api/v1", func(r chi.Router) {
        r.Route("/sessions", func(r chi.Router) {
            // ... existing routes ...
            r.Route("/{id}", func(r chi.Router) {
                // ... existing routes ...
                r.Put("/permission-mode", h.SetPermissionMode)  // 新增
            })
        })
    })
}
```

### Anti-Patterns to Avoid

- **模态弹窗中断用户**：CONTEXT.md 明确要求嵌入式，不要使用 modal
- **拒绝无确认**：拒绝可能导致任务失败，必须确认
- **模式切换无持久化**：刷新后模式应保持，需要持久化到后端
- **批准显示 toast**：CONTEXT.md 决定批准静默消失，无需 toast
- **多个权限请求同时显示**：CONTEXT.md 决定单队列 FIFO，一次显示一个
- **快捷键与系统冲突**：Ctrl+P 可能与打印冲突，确保只在聊天聚焦时生效

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 下拉菜单 | 自定义 div + useEffect | @radix-ui/react-dropdown-menu | 键盘导航、焦点管理、Portal、无障碍 |
| 确认对话框 | 自定义 modal | @radix-ui/react-dialog | 已安装，支持焦点陷阱和 ESC 关闭 |
| 状态管理 | useState + Context | Zustand (已有) | 已集成，支持 devtools |
| 风险颜色映射 | 硬编码 | 配置对象 | 可扩展，易于维护 |
| 工具名称提取 | 复杂 switch | 工具映射表 | 可扩展新工具 |

**Key insight:** Radix UI 提供了完整的无障碍支持，包括键盘导航（方向键选择、Enter 确认、ESC 关闭）和屏幕阅读器支持。不要自己实现这些复杂的交互逻辑。

## Common Pitfalls

### Pitfall 1: 权限请求卡住 AI 生成

**What goes wrong:** 权限请求出现后 AI 继续生成内容
**Why it happens:** 后端没有正确实现阻塞逻辑
**How to avoid:** SDK 层面等待权限决策，前端收到 permission_request 后 AI 响应流应暂停
**Warning signs:** 权限请求显示时仍有 ai_response 消息到达

### Pitfall 2: 模式切换不同步

**What goes wrong:** 前端显示的模式与后端实际模式不一致
**Why it happens:** 只更新了本地状态，没有持久化
**How to avoid:** 模式切换通过 REST API，成功后更新本地状态，失败则回滚
**Warning signs:** 刷新页面后模式重置

### Pitfall 3: 队列顺序混乱

**What goes wrong:** 多个权限请求时处理顺序不一致
**Why it happens:** 没有使用 FIFO 队列
**How to avoid:** 使用 pendingRequests 数组，shift() 取出第一个，处理完后移除
**Warning signs:** 用户批准的请求不是当前显示的

### Pitfall 4: 快捷键全局冲突

**What goes wrong:** Ctrl+P 触发浏览器打印
**Why it happens:** 没有阻止默认行为
**How to avoid:** 在事件处理器中 `e.preventDefault()`，且只在聊天区域聚焦时生效
**Warning signs:** 按下快捷键触发非预期行为

### Pitfall 5: 拒绝后无反馈

**What goes wrong:** 用户拒绝后不知道接下来会发生什么
**Why it happens:** 没有解释拒绝的后果
**How to avoid:** 确认对话框说明 "Claude will try an alternative approach if available"
**Warning signs:** 用户犹豫是否拒绝

## Code Examples

### ChatContainer 扩展 - footerSlot

```tsx
// Source: Research synthesis
// 修改 ChatContainer 支持 footerSlot

export interface ChatContainerProps {
  messages: Message[]
  streamingMessageId?: string | null
  inputSlot: React.ReactNode
  footerSlot?: React.ReactNode  // 新增：权限请求卡片插槽
  className?: string
}

export function ChatContainer({
  messages,
  streamingMessageId,
  inputSlot,
  footerSlot,
  className,
}: ChatContainerProps) {
  return (
    <div className={`h-full flex flex-col ${className ?? ''}`}>
      {/* 消息列表 */}
      <div className="flex-1 overflow-hidden">
        <MessageList
          messages={messages}
          streamingMessageId={streamingMessageId}
          followOutput="smooth"
        />
      </div>

      {/* 权限请求区域（在输入框上方） */}
      {footerSlot && (
        <div className="border-t border-gray-200 dark:border-gray-700">
          {footerSlot}
        </div>
      )}

      {/* 输入框 */}
      <div className="border-t border-gray-200 dark:border-gray-700">
        {inputSlot}
      </div>
    </div>
  )
}
```

### 完整 permissionsSlice 扩展

```tsx
// Source: Research synthesis + existing slice
// frontend/packages/core/src/store/permissionsSlice.ts

import type { StateCreator } from 'zustand'
import type { PermissionRequestPayload, WSMessage } from '../types/messages'

// 扩展模式类型（匹配后端）
export type PermissionMode = 'ask' | 'auto-approve' | 'bypassPermissions'

export interface PermissionRequest {
  toolUseId: string
  tool: string
  input: unknown
  receivedAt: number
}

export interface PermissionsStateData {
  mode: PermissionMode
  pendingRequests: PermissionRequest[]
}

export interface PermissionsActions {
  setMode: (mode: PermissionMode) => void
  addPermissionRequest: (request: PermissionRequest) => void
  removePermissionRequest: (toolUseId: string) => void
  clearPendingRequests: () => void
  reset: () => void
}

export type PermissionsSlice = PermissionsStateData & PermissionsActions

// 修改默认值：bypassPermissions（CONTEXT.md 决定）
export const initialPermissionsState: PermissionsStateData = {
  mode: 'bypassPermissions',  // 改为 bypassPermissions
  pendingRequests: [],
}

export const createPermissionsSlice: StateCreator<
  PermissionsSlice,
  [],
  [],
  PermissionsSlice
> = (set) => ({
  ...initialPermissionsState,

  setMode: (mode) =>
    set((state) => ({
      ...state,
      mode,
    })),

  addPermissionRequest: (request) =>
    set((state) => ({
      ...state,
      pendingRequests: [...state.pendingRequests, request],
    })),

  removePermissionRequest: (toolUseId) =>
    set((state) => ({
      ...state,
      pendingRequests: state.pendingRequests.filter((r) => r.toolUseId !== toolUseId),
    })),

  clearPendingRequests: () =>
    set((state) => ({
      ...state,
      pendingRequests: [],
    })),

  reset: () => set(initialPermissionsState),
})

// Helper 保持不变
export function wsMessageToPermissionRequest(wsMessage: WSMessage): PermissionRequest | null {
  if (wsMessage.type !== 'permission_request') return null

  const payload = wsMessage.payload as PermissionRequestPayload
  return {
    toolUseId: payload.toolUseId,
    tool: payload.tool,
    input: payload.input,
    receivedAt: wsMessage.timestamp,
  }
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 模态权限弹窗 | 嵌入式卡片 | 2024+ | 不中断聊天流程，用户体验更好 |
| 自定义下拉菜单 | Radix UI DropdownMenu | 2023+ | 无障碍支持、键盘导航 |
| 前端状态持久化 | 后端 SQLite | 2024+ | 多设备同步、安全可靠 |
| 单一模式 | 多模式切换 | 2024+ | 满足不同信任级别用户 |

**Deprecated/outdated:**
- 模态弹窗权限请求：使用嵌入式卡片
- 自定义 dropdown：使用 Radix UI
- 仅 localStorage 持久化：使用后端数据库

## Open Questions

1. **bypassPermissions 模式下是否还需要显示权限请求？**
   - What we know: CONTEXT.md 说默认模式是 bypassPermissions
   - What's unclear: 在此模式下是否完全不显示权限请求 UI
   - Recommendation: 完全不显示，SDK 自动批准，用户只在 ask 模式下看到请求

2. **模式名称国际化**
   - What we know: CONTEXT.md 决定使用英文原名
   - What's unclear: 是否需要支持中文翻译
   - Recommendation: Phase 8 保持英文，国际化作为后续增强

3. **权限请求超时处理**
   - What we know: CONTEXT.md 决定无超时
   - What's unclear: 如果用户长时间不响应会发生什么
   - Recommendation: 后端无限等待，前端保持显示直到用户响应

4. **风险等级的具体颜色值**
   - What we know: CONTEXT.md 提到"强调风险 — 高亮边框 + 颜色 + 图标组合"
   - What's unclear: 具体的色值规范
   - Recommendation: 使用 Tailwind 语义化颜色 (green/yellow/red)

## Sources

### Primary (HIGH confidence)
- Context7 `/websites/radix-ui-primitives` - DropdownMenu RadioGroup、键盘导航
- Existing code: `frontend/packages/core/src/store/permissionsSlice.ts` - 已有权限状态结构
- Existing code: `gateway/internal/protocol/messages.go` - PermissionMode 定义
- Existing code: `gateway/internal/store/store.go` - preferences 表实现

### Secondary (MEDIUM confidence)
- Radix UI 官方文档 - DropdownMenu 组件 API
- Phase 7 RESEARCH.md - 确认对话框、Toast 使用模式
- CONTEXT.md - 用户决策约束

### Tertiary (LOW confidence)
- WebSearch "permission request UI patterns" - 通用设计参考
- WebSearch "risk level color coding UX" - 风险颜色最佳实践

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Radix UI 是成熟的无障碍库，已有 Dialog 实践
- Architecture: HIGH - 基于现有 ChatInterface 和 Zustand store 扩展，模式清晰
- Pitfalls: HIGH - 来自 CONTEXT.md 决策和已有代码分析

**Research date:** 2026-02-12
**Valid until:** 2026-03-12 (1 month - Radix UI API 稳定，不太可能变化)
