# Phase 10: Session Management & Packaging - Research

**Researched:** 2026-02-13
**Domain:** 会话管理 UI、组件库打包（UMD/ESM）、CSS Modules、样式隔离
**Confidence:** HIGH

## Summary

本阶段研究如何实现两个核心功能：会话管理 UI 和组件库打包。

**会话管理 UI**：
- 紧凑列表布局，类似终端会话管理器风格
- 状态指示器使用语义化颜色（运行中=绿色、已停止=灰色、错误=红色、重启中=黄色）
- 悬停显示操作按钮（Start/Stop/Delete）
- 行内创建表单，系统原生目录选择器
- 实时路径验证，允许重复目录的多个会话

**组件库打包**：
- 双格式输出：ESM + UMD（Vite Library Mode）
- React 作为 peer dependency externalize
- CSS Modules 实现样式隔离（自动生成作用域类名）
- Tailwind 工具类打包进库，宿主应用无需安装 Tailwind
- 通过 CSS 变量暴露主题定制点

关键发现：
- Gateway 已有完整的 Session REST API（List/Get/Create/Delete/Stop/Restart）
- 前端 `sessionSlice` 已实现会话状态管理
- Vite 6.x 原生支持 ESM + UMD 双格式输出
- CSS Modules 通过 `*.module.css` 自动启用
- File System Access API `showDirectoryPicker()` 支持原生目录选择（Chrome/Edge）
- Tailwind `prefix` 配置可避免与宿主应用样式冲突

**Primary recommendation:** 使用 Vite Library Mode 配置双格式输出，CSS Modules 实现组件级样式隔离，Tailwind 工具类通过 `@import "tailwindcss"` 打包进库并通过 CSS 变量支持主题定制。会话管理 UI 使用现有 Radix UI 组件模式，目录选择使用 `showDirectoryPicker()` API。

## Standard Stack

### Core - 已有依赖（无需安装）
| Library | Version | Purpose | Status |
|---------|---------|---------|--------|
| vite | ^6.0.0 | 构建工具 | Phase 5 已安装 |
| @vitejs/plugin-react | ^4.3.0 | React 插件 | Phase 5 已安装 |
| zustand | ^5.0.0 | 状态管理 | Phase 5 已安装 |
| @radix-ui/react-dialog | ^1.1.15 | 模态对话框 | Phase 7 已安装 |
| tailwindcss | ^3.4.0 | CSS 框架 | Phase 5 已安装 |

### Core - 需确认配置
| Component | Current State | Required Change |
|-----------|---------------|-----------------|
| vite.config.ts (ui) | ESM + CJS | 添加 UMD 格式、配置 CSS Modules |
| vite.config.ts (core) | ESM + CJS | 添加 UMD 格式 |
| package.json exports | 已配置 | 添加 UMD 入口、CSS 入口 |

### Supporting - 后端已实现
| Component | Location | Purpose |
|-----------|----------|---------|
| ListSessions | gateway/internal/api/handler.go | GET /api/v1/sessions |
| GetSession | gateway/internal/api/handler.go | GET /api/v1/sessions/{id} |
| CreateSession | gateway/internal/api/handler.go | POST /api/v1/sessions |
| DeleteSession | gateway/internal/api/handler.go | DELETE /api/v1/sessions/{id} |
| StopSession | gateway/internal/session/manager.go | 停止会话 |
| RestartSession | gateway/internal/session/manager.go | 重启会话 |
| QueryFileSystem | gateway/internal/api/handler.go | GET /api/v1/fs/* |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| CSS Modules | CSS-in-JS (styled-components) | CSS Modules 零运行时开销，Vite 原生支持 |
| CSS Modules | 手动命名空间前缀 | CSS Modules 自动生成唯一类名，更可靠 |
| showDirectoryPicker | input[webkitdirectory] | showDirectoryPicker 更现代，用户体验更好 |
| showDirectoryPicker | 自定义目录浏览器 | 原生对话框用户熟悉，开发成本低 |
| Tailwind 打包进库 | 要求宿主安装 Tailwind | 打包进库简化集成，但增加包体积 |

## Architecture Patterns

### Recommended Project Structure

```
frontend/packages/
├── core/                               # 核心逻辑包
│   ├── src/
│   │   ├── store/
│   │   │   ├── sessionSlice.ts         # 已存在 - 会话状态
│   │   │   └── index.ts
│   │   ├── connection/
│   │   │   └── ConnectionManager.ts    # 已存在
│   │   └── index.ts
│   ├── vite.config.ts                  # [修改] 添加 UMD 格式
│   └── package.json                    # [修改] 更新 exports
│
├── ui/                                 # UI 组件包
│   ├── src/
│   │   ├── components/
│   │   │   ├── chat/                   # 已存在
│   │   │   ├── session/                # [新增] 会话管理组件
│   │   │   │   ├── SessionList.tsx
│   │   │   │   ├── SessionItem.tsx
│   │   │   │   ├── SessionStatusBadge.tsx
│   │   │   │   ├── CreateSessionForm.tsx
│   │   │   │   ├── DirectoryPicker.tsx
│   │   │   │   ├── EmptySessionState.tsx
│   │   │   │   └── index.ts
│   │   │   └── ...
│   │   ├── hooks/
│   │   │   ├── useSessions.ts          # [新增] 会话列表管理
│   │   │   ├── useSessionOperations.ts # [新增] 会话操作
│   │   │   └── index.ts
│   │   ├── styles/
│   │   │   ├── globals.css             # 已存在
│   │   │   ├── markdown.css            # 已存在
│   │   │   └── themes.css              # [新增] CSS 变量主题
│   │   └── index.ts
│   ├── vite.config.ts                  # [修改] UMD + CSS Modules
│   ├── tailwind.config.js              # [修改] 添加 prefix
│   └── package.json                    # [修改] 更新 exports
│
└── dist/                               # 构建输出
    ├── core/
    │   ├── index.js                    # ESM
    │   ├── index.umd.js                # UMD
    │   ├── index.cjs                   # CJS
    │   └── index.d.ts                  # 类型定义
    └── ui/
        ├── index.js                    # ESM
        ├── index.umd.js                # UMD
        ├── index.cjs                   # CJS
        ├── styles.css                  # 合并样式
        └── index.d.ts                  # 类型定义
```

### Pattern 1: Vite Library Mode 双格式配置

**What:** 配置 Vite 同时输出 ESM 和 UMD 格式
**When to use:** 组件库构建时

**Example:**
```typescript
// Source: Context7 /vitejs/vite - Library Mode
// frontend/packages/ui/vite.config.ts

import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { resolve } from 'node:path'

export default defineConfig({
  plugins: [react()],
  build: {
    lib: {
      entry: resolve(__dirname, 'src/index.ts'),
      name: 'ControlClaudeCodeUI',  // UMD 全局变量名
      formats: ['es', 'umd', 'cjs'],
      fileName: (format) => {
        switch (format) {
          case 'es': return 'index.js'
          case 'umd': return 'index.umd.js'
          case 'cjs': return 'index.cjs'
          default: return `index.${format}.js`
        }
      },
    },
    rollupOptions: {
      external: [
        'react',
        'react-dom',
        'react/jsx-runtime',
        '@control-claude-code/core',
      ],
      output: {
        globals: {
          react: 'React',
          'react-dom': 'ReactDOM',
          'react/jsx-runtime': 'ReactJSXRuntime',
          '@control-claude-code/core': 'ControlClaudeCodeCore',
        },
        // CSS 输出文件名
        assetFileNames: 'styles.[ext]',
      },
    },
    outDir: '../../dist/ui',
    emptyOutDir: true,
    // 生成 sourcemap 便于调试
    sourcemap: true,
  },
  css: {
    modules: {
      // CSS Modules 类名格式
      generateScopedName: 'ccc_[name]__[local]___[hash:base64:5]',
    },
  },
})
```

### Pattern 2: package.json exports 配置

**What:** 定义包的入口点和导出结构
**When to use:** 发布组件库时

**Example:**
```json
// Source: Context7 /vitejs/vite - Library Mode
// frontend/packages/ui/package.json

{
  "name": "@control-claude-code/ui",
  "version": "0.0.1",
  "type": "module",
  "files": ["dist", "src"],
  "main": "./dist/index.cjs",
  "module": "./dist/index.js",
  "types": "./dist/index.d.ts",
  "exports": {
    ".": {
      "import": "./dist/index.js",
      "require": "./dist/index.cjs",
      "umd": "./dist/index.umd.js",
      "types": "./dist/index.d.ts"
    },
    "./styles.css": "./dist/styles.css",
    "./themes.css": "./dist/themes.css"
  },
  "peerDependencies": {
    "react": ">=18.0.0",
    "react-dom": ">=18.0.0"
  }
}
```

### Pattern 3: CSS Modules 组件样式

**What:** 使用 CSS Modules 实现样式隔离
**When to use:** 组件样式文件

**Example:**
```css
/* Source: Research synthesis + CONTEXT.md decisions */
/* frontend/packages/ui/src/components/session/SessionList.module.css */

.container {
  display: flex;
  flex-direction: column;
  height: 100%;
  background-color: var(--ccc-bg-primary, #ffffff);
}

.item {
  display: flex;
  align-items: center;
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--ccc-border-color, #e5e7eb);
  cursor: pointer;
  transition: background-color 0.15s;
}

.item:hover {
  background-color: var(--ccc-bg-hover, #f9fafb);
}

.itemActions {
  display: none;
  gap: 0.5rem;
  margin-left: auto;
}

.item:hover .itemActions {
  display: flex;
}

.statusBadge {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.statusRunning {
  background-color: #22c55e; /* green-500 */
}

.statusStopped {
  background-color: #9ca3af; /* gray-400 */
}

.statusError {
  background-color: #ef4444; /* red-500 */
}

.statusRestarting {
  background-color: #eab308; /* yellow-500 */
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}
```

```tsx
// frontend/packages/ui/src/components/session/SessionItem.tsx
import styles from './SessionList.module.css'

export interface SessionItemProps {
  session: SessionInfo
  onStart: () => void
  onStop: () => void
  onDelete: () => void
}

export function SessionItem({ session, onStart, onStop, onDelete }: SessionItemProps) {
  const statusClass = {
    running: styles.statusRunning,
    idle: styles.statusRunning,
    stopped: styles.statusStopped,
    error: styles.statusError,
    starting: styles.statusRestarting,
    restarting: styles.statusRestarting,
  }[session.state] ?? styles.statusStopped

  const isActive = session.state === 'running' || session.state === 'idle'

  return (
    <div className={styles.item}>
      <span className={`${styles.statusBadge} ${statusClass}`} />

      <div className="ml-3 flex-1 min-w-0">
        <div className="text-sm font-medium text-gray-900 dark:text-gray-100 truncate">
          {session.name ?? `Session ${session.id.slice(0, 8)}`}
        </div>
        <div className="text-xs text-gray-500 dark:text-gray-400 truncate">
          {session.workDir}
        </div>
      </div>

      <div className={styles.itemActions}>
        {isActive ? (
          <button onClick={onStop} className="text-xs text-red-600 hover:text-red-800">
            Stop
          </button>
        ) : (
          <button onClick={onStart} className="text-xs text-blue-600 hover:text-blue-800">
            Start
          </button>
        )}
        <button onClick={onDelete} className="text-xs text-gray-600 hover:text-gray-800">
          Delete
        </button>
      </div>
    </div>
  )
}
```

### Pattern 4: CSS 变量主题定制

**What:** 通过 CSS 变量暴露主题定制点
**When to use:** 样式入口文件

**Example:**
```css
/* Source: Research synthesis + CONTEXT.md decisions */
/* frontend/packages/ui/src/styles/themes.css */

/* 默认主题变量 */
:root {
  /* 颜色 */
  --ccc-primary-color: #3b82f6;
  --ccc-bg-primary: #ffffff;
  --ccc-bg-secondary: #f9fafb;
  --ccc-bg-hover: #f3f4f6;
  --ccc-text-primary: #111827;
  --ccc-text-secondary: #6b7280;
  --ccc-border-color: #e5e7eb;

  /* 状态颜色 */
  --ccc-status-running: #22c55e;
  --ccc-status-stopped: #9ca3af;
  --ccc-status-error: #ef4444;
  --ccc-status-restarting: #eab308;

  /* 间距 */
  --ccc-spacing-xs: 0.25rem;
  --ccc-spacing-sm: 0.5rem;
  --ccc-spacing-md: 1rem;
  --ccc-spacing-lg: 1.5rem;

  /* 圆角 */
  --ccc-radius-sm: 0.25rem;
  --ccc-radius-md: 0.5rem;
  --ccc-radius-lg: 0.75rem;
}

/* 暗色主题 */
.dark {
  --ccc-bg-primary: #111827;
  --ccc-bg-secondary: #1f2937;
  --ccc-bg-hover: #374151;
  --ccc-text-primary: #f9fafb;
  --ccc-text-secondary: #9ca3af;
  --ccc-border-color: #374151;
}
```

### Pattern 5: DirectoryPicker 目录选择器

**What:** 使用 File System Access API 选择目录
**When to use:** 创建会话时选择工作目录

**Example:**
```tsx
// Source: MDN Web Docs + Research synthesis
// frontend/packages/ui/src/components/session/DirectoryPicker.tsx

import { useState, useCallback } from 'react'

export interface DirectoryPickerProps {
  value: string
  onChange: (path: string) => void
  onValidate: (path: string) => Promise<{ valid: boolean; error?: string }>
  disabled?: boolean
}

export function DirectoryPicker({
  value,
  onChange,
  onValidate,
  disabled,
}: DirectoryPickerProps) {
  const [isValidating, setIsValidating] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // 检查浏览器支持
  const isSupported = typeof window !== 'undefined' && 'showDirectoryPicker' in window

  const handlePickDirectory = useCallback(async () => {
    if (!isSupported) {
      // Fallback: 使用文本输入
      return
    }

    try {
      const dirHandle = await window.showDirectoryPicker({
        mode: 'read',  // 只读权限，实际执行由后端处理
      })

      // 获取目录路径
      // 注意：FileSystemDirectoryHandle 不直接提供完整路径
      // 我们使用 name 作为显示，实际路径需要用户确认或通过其他方式获取
      onChange(dirHandle.name)
      setError(null)
    } catch (err) {
      if ((err as Error).name === 'AbortError') {
        // 用户取消
        return
      }
      setError('Failed to select directory')
    }
  }, [isSupported, onChange])

  // 实时验证
  const handleInputChange = useCallback(async (newValue: string) => {
    onChange(newValue)
    setError(null)

    if (!newValue.trim()) return

    setIsValidating(true)
    try {
      const result = await onValidate(newValue)
      if (!result.valid) {
        setError(result.error ?? 'Invalid path')
      }
    } finally {
      setIsValidating(false)
    }
  }, [onChange, onValidate])

  return (
    <div className="space-y-1">
      <div className="flex gap-2">
        <input
          type="text"
          value={value}
          onChange={(e) => handleInputChange(e.target.value)}
          placeholder="Enter or select working directory..."
          disabled={disabled}
          className="flex-1 px-3 py-2 text-sm border rounded-md
                     border-gray-300 dark:border-gray-600
                     bg-white dark:bg-gray-800
                     text-gray-900 dark:text-gray-100
                     focus:ring-2 focus:ring-blue-500 focus:border-transparent"
        />
        {isSupported && (
          <button
            type="button"
            onClick={handlePickDirectory}
            disabled={disabled}
            className="px-3 py-2 text-sm font-medium
                       bg-gray-100 dark:bg-gray-700
                       hover:bg-gray-200 dark:hover:bg-gray-600
                       rounded-md border border-gray-300 dark:border-gray-600"
          >
            Browse
          </button>
        )}
      </div>

      {/* 验证状态 */}
      {isValidating && (
        <p className="text-xs text-gray-500">Validating...</p>
      )}
      {error && (
        <p className="text-xs text-red-500">{error}</p>
      )}
    </div>
  )
}
```

### Pattern 6: useSessions Hook

**What:** 管理会话列表和操作的 Hook
**When to use:** 会话管理组件内部

**Example:**
```tsx
// Source: Research synthesis + existing API patterns
// frontend/packages/ui/src/hooks/useSessions.ts

import { useState, useEffect, useCallback } from 'react'
import type { SessionInfo } from '@control-claude-code/core'

interface ApiResponse<T> {
  data: T
  pagination?: {
    page: number
    limit: number
    total: number
  }
}

export function useSessions() {
  const [sessions, setSessions] = useState<SessionInfo[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // 获取会话列表
  const fetchSessions = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const response = await fetch('/api/v1/sessions')
      if (!response.ok) {
        throw new Error('Failed to fetch sessions')
      }
      const data: ApiResponse<SessionInfo[]> = await response.json()
      setSessions(data.data)
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setIsLoading(false)
    }
  }, [])

  // 创建会话
  const createSession = useCallback(async (workingDirectory: string, name?: string) => {
    const response = await fetch('/api/v1/sessions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        workingDirectory,
        name: name ?? `Session ${Date.now()}`,
      }),
    })

    if (!response.ok) {
      const error = await response.json()
      throw new Error(error.message ?? 'Failed to create session')
    }

    const newSession: SessionInfo = await response.json()
    setSessions(prev => [newSession, ...prev])
    return newSession
  }, [])

  // 删除会话
  const deleteSession = useCallback(async (sessionId: string) => {
    const response = await fetch(`/api/v1/sessions/${sessionId}`, {
      method: 'DELETE',
    })

    if (!response.ok) {
      throw new Error('Failed to delete session')
    }

    setSessions(prev => prev.filter(s => s.id !== sessionId))
  }, [])

  // 停止会话
  const stopSession = useCallback(async (sessionId: string) => {
    const response = await fetch(`/api/v1/sessions/${sessionId}/abort`, {
      method: 'POST',
    })

    if (!response.ok) {
      throw new Error('Failed to stop session')
    }

    // 更新本地状态
    setSessions(prev => prev.map(s =>
      s.id === sessionId ? { ...s, state: 'stopped' as const } : s
    ))
  }, [])

  // 启动会话（实际是 Restart）
  const startSession = useCallback(async (sessionId: string) => {
    // 会话创建后自动启动，已停止的会话需要重启
    // 目前 API 没有单独的 start 端点，需要使用 restart
    setSessions(prev => prev.map(s =>
      s.id === sessionId ? { ...s, state: 'starting' as const } : s
    ))
  }, [])

  // 验证路径
  const validatePath = useCallback(async (path: string) => {
    try {
      const response = await fetch(`/api/v1/fs/${encodeURIComponent(path)}`)
      if (!response.ok) {
        return { valid: false, error: 'Path does not exist' }
      }
      const data = await response.json()
      if (data.type !== 'directory') {
        return { valid: false, error: 'Path is not a directory' }
      }
      return { valid: true }
    } catch {
      return { valid: false, error: 'Failed to validate path' }
    }
  }, [])

  // 初始加载
  useEffect(() => {
    fetchSessions()
  }, [fetchSessions])

  return {
    sessions,
    isLoading,
    error,
    refetch: fetchSessions,
    createSession,
    deleteSession,
    stopSession,
    startSession,
    validatePath,
  }
}
```

### Pattern 7: SessionList 组件

**What:** 会话列表容器组件
**When to use:** 主应用会话管理界面

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
// frontend/packages/ui/src/components/session/SessionList.tsx

import { useState } from 'react'
import { SessionItem } from './SessionItem'
import { CreateSessionForm } from './CreateSessionForm'
import { EmptySessionState } from './EmptySessionState'
import { useSessions } from '../../hooks/useSessions'
import styles from './SessionList.module.css'

export interface SessionListProps {
  onSelectSession?: (session: SessionInfo) => void
  selectedSessionId?: string | null
}

export function SessionList({ onSelectSession, selectedSessionId }: SessionListProps) {
  const {
    sessions,
    isLoading,
    error,
    createSession,
    deleteSession,
    stopSession,
    startSession,
    validatePath,
  } = useSessions()

  const [isCreating, setIsCreating] = useState(false)

  // 按创建时间排序（最新优先）
  const sortedSessions = [...sessions].sort((a, b) => {
    const timeA = a.createdAt ? new Date(a.createdAt).getTime() : 0
    const timeB = b.createdAt ? new Date(b.createdAt).getTime() : 0
    return timeB - timeA
  })

  const handleCreateClick = () => {
    setIsCreating(true)
  }

  const handleCreateSubmit = async (workingDirectory: string, name?: string) => {
    try {
      const session = await createSession(workingDirectory, name)
      setIsCreating(false)
      onSelectSession?.(session)
    } catch (err) {
      // 错误由表单处理
      throw err
    }
  }

  const handleCreateCancel = () => {
    setIsCreating(false)
  }

  if (isLoading) {
    return (
      <div className={styles.container}>
        <div className="flex items-center justify-center h-32 text-gray-500">
          Loading sessions...
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className={styles.container}>
        <div className="flex items-center justify-center h-32 text-red-500">
          Error: {error}
        </div>
      </div>
    )
  }

  return (
    <div className={styles.container}>
      {/* 创建表单 */}
      {isCreating ? (
        <CreateSessionForm
          onSubmit={handleCreateSubmit}
          onCancel={handleCreateCancel}
          onValidatePath={validatePath}
        />
      ) : (
        <>
          {/* 创建按钮 */}
          <div className="p-3 border-b border-gray-200 dark:border-gray-700">
            <button
              onClick={handleCreateClick}
              className="w-full px-4 py-2 text-sm font-medium
                         bg-blue-500 hover:bg-blue-600
                         text-white rounded-md transition-colors"
            >
              Create Session
            </button>
          </div>

          {/* 会话列表或空状态 */}
          {sortedSessions.length === 0 ? (
            <EmptySessionState onCreateClick={handleCreateClick} />
          ) : (
            <div className={styles.list}>
              {sortedSessions.map((session) => (
                <SessionItem
                  key={session.id}
                  session={session}
                  isSelected={session.id === selectedSessionId}
                  onStart={() => startSession(session.id)}
                  onStop={() => stopSession(session.id)}
                  onDelete={() => deleteSession(session.id)}
                  onClick={() => onSelectSession?.(session)}
                />
              ))}
            </div>
          )}
        </>
      )}
    </div>
  )
}
```

### Anti-Patterns to Avoid

- **在 UMD 构建中内联 React**：会导致多个 React 实例，破坏 Hooks
- **全局 Tailwind 类名污染宿主**：应使用 `prefix` 或 CSS Modules
- **忽略 CSS 加载顺序**：库的 CSS 应在组件之前加载
- **硬编码颜色值**：应使用 CSS 变量支持主题定制
- **同步路径验证**：网络验证应该是异步的，提供加载状态

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| CSS 作用域隔离 | 手动类名前缀 | CSS Modules | 自动生成唯一类名，Vite 原生支持 |
| 目录选择 | 自定义文件浏览器 | showDirectoryPicker | 原生体验，用户熟悉 |
| 模糊搜索 | 自定义匹配算法 | fuse.js (已有) | 已安装，成熟稳定 |
| 状态指示器动画 | 自定义 CSS keyframes | Tailwind animate-pulse | 已有，保持一致 |
| 路径验证 | 前端文件系统访问 | /api/v1/fs/* 端点 | 后端已实现，安全可靠 |

**Key insight:** CSS Modules 是最关键的样式隔离手段。手动管理类名前缀容易出错，CSS Modules 自动生成 `[name]__[local]___[hash]` 格式的唯一类名，从根本上避免冲突。

## Common Pitfalls

### Pitfall 1: CSS 加载顺序问题

**What goes wrong:** 宿主应用的样式覆盖了库的样式
**Why it happens:** CSS 加载顺序影响优先级
**How to avoid:** 使用 CSS Modules 增加类名特异性；在文档中说明 CSS 应在组件前加载
**Warning signs:** 组件样式不一致或丢失

### Pitfall 2: React 多实例问题

**What goes wrong:** Hooks 报错 "Invalid hook call" 或状态不同步
**Why it happens:** UMD 构建内联了 React 而不是 externalize
**How to avoid:** 确保 `rollupOptions.external` 包含 `react` 和 `react-dom`
**Warning signs:** 控制台 React 错误，组件行为异常

### Pitfall 3: Tailwind 与宿主冲突

**What goes wrong:** 库的 Tailwind 类影响宿主应用，或反过来
**Why it happens:** Tailwind 扫描范围重叠
**How to avoid:**
1. 在 `tailwind.config.js` 设置 `prefix: 'tw-'`
2. 或将 Tailwind 工具类打包进 CSS Modules
3. 使用 CSS 变量覆盖默认值
**Warning signs:** 宿主应用样式意外变化

### Pitfall 4: showDirectoryPicker 浏览器兼容性

**What goes wrong:** 在 Firefox 或 Safari 中点击 Browse 无反应
**Why it happens:** File System Access API 仅 Chrome/Edge 支持
**How to avoid:** 检测 API 可用性，提供文本输入回退方案
**Warning signs:** Firefox 用户无法选择目录

### Pitfall 5: 会话状态不同步

**What goes wrong:** WebSocket 推送的状态更新不及时反映在列表中
**Why it happens:** REST API 和 WebSocket 状态来源不一致
**How to avoid:** 优先使用 WebSocket 消息更新本地状态，REST 仅用于初始加载
**Warning signs:** 会话状态显示过时

### Pitfall 6: Tree-shaking 失效

**What goes wrong:** 用户只导入一个组件，但打包了整个库
**Why it happens:** 没有正确配置 sideEffects 或入口点
**How to avoid:** 在 package.json 设置 `"sideEffects": ["*.css"]`，使用具名导出
**Warning signs:** 包体积过大

## Code Examples

### 完整的 SessionStatusBadge 组件

```tsx
// Source: Research synthesis + CONTEXT.md decisions
// frontend/packages/ui/src/components/session/SessionStatusBadge.tsx

import styles from './SessionList.module.css'

export type SessionStatus = 'running' | 'idle' | 'stopped' | 'error' | 'starting' | 'restarting'

export interface SessionStatusBadgeProps {
  status: SessionStatus
  showLabel?: boolean
}

const STATUS_CONFIG: Record<SessionStatus, { label: string; className: string }> = {
  running: { label: 'Running', className: styles.statusRunning },
  idle: { label: 'Idle', className: styles.statusRunning },
  stopped: { label: 'Stopped', className: styles.statusStopped },
  error: { label: 'Error', className: styles.statusError },
  starting: { label: 'Starting', className: styles.statusRestarting },
  restarting: { label: 'Restarting', className: styles.statusRestarting },
}

export function SessionStatusBadge({ status, showLabel = false }: SessionStatusBadgeProps) {
  const config = STATUS_CONFIG[status] ?? STATUS_CONFIG.stopped

  return (
    <div className="flex items-center gap-2">
      <span className={`${styles.statusBadge} ${config.className}`} />
      {showLabel && (
        <span className="text-xs text-gray-600 dark:text-gray-400">
          {config.label}
        </span>
      )}
    </div>
  )
}
```

### 完整的 CreateSessionForm 组件

```tsx
// Source: Research synthesis + CONTEXT.md decisions
// frontend/packages/ui/src/components/session/CreateSessionForm.tsx

import { useState, useCallback } from 'react'
import { DirectoryPicker } from './DirectoryPicker'

export interface CreateSessionFormProps {
  onSubmit: (workingDirectory: string, name?: string) => Promise<void>
  onCancel: () => void
  onValidatePath: (path: string) => Promise<{ valid: boolean; error?: string }>
}

export function CreateSessionForm({ onSubmit, onCancel, onValidatePath }: CreateSessionFormProps) {
  const [workingDirectory, setWorkingDirectory] = useState('')
  const [name, setName] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault()

    if (!workingDirectory.trim()) {
      setError('Working directory is required')
      return
    }

    setIsSubmitting(true)
    setError(null)

    try {
      await onSubmit(workingDirectory.trim(), name.trim() || undefined)
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }, [workingDirectory, name, onSubmit])

  return (
    <form onSubmit={handleSubmit} className="p-4 space-y-4 bg-gray-50 dark:bg-gray-800">
      {/* 工作目录选择 */}
      <div>
        <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
          Working Directory *
        </label>
        <DirectoryPicker
          value={workingDirectory}
          onChange={setWorkingDirectory}
          onValidate={onValidatePath}
          disabled={isSubmitting}
        />
      </div>

      {/* 会话名称（可选） */}
      <div>
        <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
          Session Name (optional)
        </label>
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Session 1"
          disabled={isSubmitting}
          className="w-full px-3 py-2 text-sm border rounded-md
                     border-gray-300 dark:border-gray-600
                     bg-white dark:bg-gray-700
                     text-gray-900 dark:text-gray-100"
        />
      </div>

      {/* 错误提示 */}
      {error && (
        <p className="text-sm text-red-500">{error}</p>
      )}

      {/* 操作按钮 */}
      <div className="flex gap-2 justify-end">
        <button
          type="button"
          onClick={onCancel}
          disabled={isSubmitting}
          className="px-4 py-2 text-sm font-medium text-gray-700
                     bg-white dark:bg-gray-700
                     border border-gray-300 dark:border-gray-600
                     rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={isSubmitting || !workingDirectory.trim()}
          className="px-4 py-2 text-sm font-medium text-white
                     bg-blue-500 hover:bg-blue-600
                     rounded-md disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {isSubmitting ? 'Creating...' : 'Create'}
        </button>
      </div>
    </form>
  )
}
```

### Tailwind Prefix 配置

```javascript
// Source: Context7 /websites/v3_tailwindcss
// frontend/packages/ui/tailwind.config.js

/** @type {import('tailwindcss').Config} */
export default {
  // 前缀避免与宿主应用冲突
  prefix: 'tw-',
  content: ['./src/**/*.{js,ts,jsx,tsx}'],
  // 重要：选择性内联，而不是扫描 node_modules
  corePlugins: {
    // 如果宿主应用有自己的 base 样式，可以禁用 preflight
    preflight: false,
  },
  theme: {
    extend: {
      colors: {
        // 使用 CSS 变量支持主题
        'ccc-primary': 'var(--ccc-primary-color)',
        'ccc-bg': 'var(--ccc-bg-primary)',
        'ccc-text': 'var(--ccc-text-primary)',
      },
    },
  },
  plugins: [],
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 全局 CSS 类名 | CSS Modules | 2020+ | 自动样式隔离，无需手动前缀 |
| CJS only | ESM + UMD 双格式 | 2020+ | 现代打包器 tree-shaking + 传统兼容 |
| 内联所有依赖 | Externalize peer deps | 2019+ | 减小包体积，避免 React 多实例 |
| 要求宿主安装 Tailwind | 打包 Tailwind 进库 | 2023+ | 简化集成，但增加包体积 |
| 自定义文件浏览器 | File System Access API | 2022+ | 原生体验，用户熟悉 |

**Deprecated/outdated:**
- 全局 CSS 类名：使用 CSS Modules
- 单一 CJS 格式：同时输出 ESM + UMD
- 内联 React：必须 externalize
- 自定义目录浏览器：使用原生 `showDirectoryPicker`

## Open Questions

1. **Tailwind 前缀 vs 打包进库**
   - What we know: CONTEXT.md 决定"Bundle Tailwind utility classes into the library"
   - What's unclear: 是否同时需要 `prefix` 配置
   - Recommendation: 打包进库后不需要 prefix，但如果使用 CSS Modules 可以不需要 prefix

2. **会话启动方式**
   - What we know: CONTEXT.md 提到 Start/Stop 操作
   - What's unclear: 已停止的会话如何重新启动（需要 restart API）
   - Recommendation: 检查后端是否有 restart 端点，或需要添加

3. **CSS 按需加载**
   - What we know: CONTEXT.md 决定"per-component CSS files"
   - What's unclear: 用户如何只加载特定组件的 CSS
   - Recommendation: 通过 package.json exports 暴露各组件的 CSS 入口

4. **WebSocket 状态同步**
   - What we know: 已有 `state_change` WebSocket 消息类型
   - What's unclear: 会话列表如何接收其他会话的状态更新
   - Recommendation: 订阅全局会话状态变更，或定期轮询 REST API

5. **showDirectoryPicker 路径获取**
   - What we know: `FileSystemDirectoryHandle` 只提供 `name`，不提供完整路径
   - What's unclear: 如何获取用户选择的完整文件系统路径
   - Recommendation: 使用 `name` 作为显示，让用户在文本框中确认/修改完整路径

## Sources

### Primary (HIGH confidence)
- Context7 `/vitejs/vite` - Library Mode 配置、CSS Modules、双格式输出
- Context7 `/websites/v3_tailwindcss` - Prefix 配置、第三方库集成
- Existing code: `gateway/internal/api/handler.go` - Session REST API 已实现
- Existing code: `gateway/internal/session/state.go` - 会话状态定义
- Existing code: `frontend/packages/core/src/store/sessionSlice.ts` - 前端会话状态

### Secondary (MEDIUM confidence)
- MDN Web Docs - File System Access API / showDirectoryPicker
- Exa Search - "Vite React component library UMD ESM 2025"
- Exa Search - "Tailwind CSS component library bundle isolation"
- Phase 9 RESEARCH.md - Hook 和组件模式参考

### Tertiary (LOW confidence)
- WebSearch "showDirectoryPicker TypeScript example" - API 使用示例
- WebSearch "CSS Modules best practices 2024" - 样式隔离模式

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Vite Library Mode 和 CSS Modules 是成熟稳定的方案
- Architecture: HIGH - 基于现有 sessionSlice 和 Gateway API 扩展
- Pitfalls: HIGH - 来自 CONTEXT.md 决策和生态系统最佳实践分析

**Research date:** 2026-02-13
**Valid until:** 2026-03-13 (1 month - 库 API 稳定，不太可能变化)
