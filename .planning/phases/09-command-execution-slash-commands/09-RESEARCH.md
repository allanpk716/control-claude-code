# Phase 9: Command Execution & Slash Commands - Research

**Researched:** 2026-02-13
**Domain:** Shell 命令执行、ANSI 输出渲染、Slash 命令自动补全、命令历史管理
**Confidence:** HIGH

## Summary

本阶段研究如何实现命令执行和 Slash 命令自动补全功能，核心功能包括：

1. **命令执行**：在会话工作目录中执行 shell 命令，实时流式显示输出
2. **ANSI 输出渲染**：解析终端 ANSI 转义序列，还原颜色、加粗、下划线等样式
3. **Slash 命令自动补全**：输入 `/` 时弹出命令列表，支持模糊匹配和键盘导航
4. **命令历史**：浏览器 localStorage 存储，按工作目录隔离

关键发现：
- 已有 `WSMsgCommandOutput` 消息类型和 `CommandOutputPayload` 结构
- 已有 `SlashCommandPayload` 和 `handleSlashCommand` 处理器
- 前端 `ChatInput` 组件已实现键盘事件处理和 localStorage 持久化
- 需要 `ansi-sequence-parser` 库处理 ANSI 输出
- 需要 `fuse.js` 库实现模糊匹配

**Primary recommendation:** 使用 `ansi-sequence-parser` 解析 ANSI 输出为 HTML，使用 `fuse.js` 实现命令模糊匹配，使用自定义 Popover 组件（基于现有 Radix UI）实现跟随光标的自动补全下拉菜单。命令历史存储在 localStorage，按工作目录的 hash 值作为 key 隔离。

## Standard Stack

### Core - 已有依赖（无需安装）
| Library | Version | Purpose | Status |
|---------|---------|---------|--------|
| @radix-ui/react-dialog | ^1.1.15 | 模态对话框（命令确认） | Phase 7 已安装 |
| @radix-ui/react-dropdown-menu | ^2.1.16 | 下拉菜单 | Phase 8 已安装 |
| zustand | ^5.0.0 | 状态管理 | Phase 5 已安装 |
| use-local-storage-state | ^19.5.0 | localStorage 持久化 | Phase 7 已安装 |
| react-textarea-autosize | ^8.5.9 | 自适应文本框 | Phase 7 已安装 |

### Core - 需新增依赖
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| ansi-sequence-parser | ^3.x | ANSI 转义序列解析 | TypeScript 原生支持，支持 256 色和 24 位 RGB |
| fuse.js | ^7.x | 模糊搜索 | 轻量级零依赖，适合客户端命令过滤 |

### Supporting - 后端已实现
| Component | Location | Purpose |
|-----------|----------|---------|
| WSMsgCommandOutput | gateway/internal/ws/message.go | 命令输出消息类型 |
| CommandOutputPayload | gateway/internal/ws/message.go | 命令输出负载数据 |
| SlashCommandPayload | gateway/internal/ws/message.go | Slash 命令负载 |
| handleSlashCommand | gateway/internal/ws/message_handler.go | Slash 命令处理器 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| ansi-sequence-parser | ansi-to-html | ansi-to-html 是 CommonJS 模块，ansi-sequence-parser 是 ESM/TypeScript 原生 |
| ansi-sequence-parser | 自定义正则解析 | ANSI 规范复杂，自定义实现容易遗漏边界情况 |
| fuse.js | 自定义模糊匹配 | fuse.js 提供成熟的评分算法和配置选项 |
| fuse.js | fzf (WASM) | fuse.js 更轻量，无需 WASM 运行时 |

**Installation:**
```bash
cd frontend/packages/ui
npm install ansi-sequence-parser fuse.js
```

## Architecture Patterns

### Recommended Project Structure
```
frontend/packages/ui/src/
├── components/
│   ├── chat/
│   │   ├── ChatInput.tsx           # 已存在 - 添加 slash 命令补全
│   │   ├── MessageList.tsx         # 已存在 - 支持命令消息类型
│   │   ├── MessageItem.tsx         # 已存在 - 渲染命令输出
│   │   ├── CommandOutput.tsx       # [新增] 命令输出渲染组件
│   │   ├── CommandHistory.tsx      # [新增] 命令历史列表
│   │   ├── SlashCommandMenu.tsx    # [新增] Slash 命令补全菜单
│   │   └── index.ts
│   └── ...
├── hooks/
│   ├── useCommandHistory.ts        # [新增] 命令历史管理
│   ├── useSlashCommands.ts         # [新增] Slash 命令列表获取
│   ├── useSlashCommandFilter.ts    # [新增] 模糊过滤逻辑
│   └── index.ts
├── utils/
│   ├── ansiToHtml.ts               # [新增] ANSI 转 HTML 工具
│   ├── commandHistory.ts           # [新增] 命令历史存储
│   └── index.ts
└── styles/
    └── command.css                 # [新增] 命令组件样式

frontend/packages/core/src/
├── types/
│   └── messages.ts                 # 已存在 - CommandOutputPayload 已定义
├── store/
│   ├── commandsSlice.ts            # [新增] 命令状态管理
│   └── index.ts
└── connection/
    └── ConnectionManager.ts        # 已存在 - 处理命令输出消息

gateway/internal/
├── api/
│   └── handler.go                  # 已存在 - 添加 slash-commands 端点
├── ws/
│   └── message.go                  # 已存在 - CommandOutputPayload 已定义
└── session/
    └── session.go                  # 已存在 - 命令执行方法
```

### Pattern 1: ANSI 输出转 HTML

**What:** 将终端 ANSI 输出转换为带样式的 HTML
**When to use:** 渲染命令输出时

**Example:**
```tsx
// Source: Context7 /blake-mealey/ansi-sequence-parser
import { parseAnsiSequences, createColorPalette, DecorationType } from 'ansi-sequence-parser'

const palette = createColorPalette()

export function ansiToHtml(input: string): string {
  const tokens = parseAnsiSequences(input)

  return tokens.map((token) => {
    const styles: string[] = []

    if (token.foreground) {
      styles.push(`color: ${palette.value(token.foreground)}`)
    }
    if (token.background) {
      styles.push(`background-color: ${palette.value(token.background)}`)
    }

    // 装饰样式映射
    const decorationMap: Record<DecorationType, string> = {
      bold: 'font-weight: bold',
      dim: 'opacity: 0.7',
      italic: 'font-style: italic',
      underline: 'text-decoration: underline',
      reverse: '',
      hidden: 'visibility: hidden',
      strikethrough: 'text-decoration: line-through',
      overline: 'text-decoration: overline',
    }

    token.decorations.forEach((decoration) => {
      if (decorationMap[decoration]) {
        styles.push(decorationMap[decoration])
      }
    })

    // HTML 转义
    const escapedValue = token.value
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/\n/g, '<br>')

    if (styles.length > 0) {
      return `<span style="${styles.join('; ')}">${escapedValue}</span>`
    }
    return escapedValue
  }).join('')
}
```

### Pattern 2: CommandOutput 组件

**What:** 渲染命令输出，支持固定高度和折叠展开
**When to use:** 消息类型为命令输出时

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
import { useState, useRef, useEffect, useMemo } from 'react'
import { ansiToHtml } from '../../utils/ansiToHtml'
import type { CommandOutputPayload } from '@control-claude-code/core'

export interface CommandOutputProps {
  command: string
  outputs: CommandOutputPayload[]
  isComplete: boolean
  exitCode?: number
}

export function CommandOutput({
  command,
  outputs,
  isComplete,
  exitCode,
}: CommandOutputProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const [isCollapsed, setIsCollapsed] = useState(false)
  const [shouldAutoScroll, setShouldAutoScroll] = useState(true)

  // 合并所有输出
  const fullOutput = useMemo(() => {
    return outputs.map(o => o.output).join('')
  }, [outputs])

  // 转换 ANSI 为 HTML
  const htmlContent = useMemo(() => {
    return ansiToHtml(fullOutput)
  }, [fullOutput])

  // 自动滚动到底部
  useEffect(() => {
    if (shouldAutoScroll && containerRef.current && !isCollapsed) {
      containerRef.current.scrollTop = containerRef.current.scrollHeight
    }
  }, [fullOutput, shouldAutoScroll, isCollapsed])

  // 检测用户滚动行为
  const handleScroll = () => {
    if (!containerRef.current) return
    const { scrollTop, scrollHeight, clientHeight } = containerRef.current
    const isAtBottom = scrollHeight - scrollTop - clientHeight < 10
    setShouldAutoScroll(isAtBottom)
  }

  // 退出码颜色
  const exitCodeColor = exitCode === 0
    ? 'text-green-500'
    : exitCode !== undefined
      ? 'text-red-500'
      : ''

  return (
    <div className="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden my-2">
      {/* 命令头部 */}
      <div
        className="flex items-center justify-between px-3 py-2 bg-gray-50 dark:bg-gray-800 cursor-pointer"
        onClick={() => setIsCollapsed(!isCollapsed)}
      >
        <div className="flex items-center gap-2">
          <span className="text-gray-500 dark:text-gray-400">$</span>
          <code className="text-sm text-gray-900 dark:text-gray-100 font-mono">
            {command}
          </code>
        </div>
        <div className="flex items-center gap-2">
          {isComplete && exitCode !== undefined && (
            <span className={`text-xs ${exitCodeColor}`}>
              Exit: {exitCode}
            </span>
          )}
          {!isComplete && (
            <span className="text-xs text-blue-500 animate-pulse">
              Running...
            </span>
          )}
          <svg
            className={`w-4 h-4 text-gray-500 transition-transform ${isCollapsed ? '' : 'rotate-180'}`}
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
          </svg>
        </div>
      </div>

      {/* 输出内容 */}
      {!isCollapsed && (
        <div
          ref={containerRef}
          onScroll={handleScroll}
          className="h-48 overflow-auto bg-gray-900 dark:bg-gray-950 p-3 font-mono text-sm"
        >
          <pre
            className="text-gray-100 whitespace-pre-wrap break-all"
            dangerouslySetInnerHTML={{ __html: htmlContent }}
          />
        </div>
      )}
    </div>
  )
}
```

### Pattern 3: SlashCommandMenu 自动补全菜单

**What:** 跟随光标位置的 Slash 命令补全下拉菜单
**When to use:** 输入框第一个字符为 `/` 时

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
import { useState, useEffect, useRef, useMemo, useCallback } from 'react'
import Fuse from 'fuse.js'
import type { SlashCommand } from '../../hooks/useSlashCommands'

export interface SlashCommandMenuProps {
  commands: SlashCommand[]
  inputValue: string
  cursorPosition: number
  onSelect: (command: SlashCommand) => void
  onClose: () => void
  anchorRef: React.RefObject<HTMLTextAreaElement>
}

export function SlashCommandMenu({
  commands,
  inputValue,
  cursorPosition,
  onSelect,
  onClose,
  anchorRef,
}: SlashCommandMenuProps) {
  const [selectedIndex, setSelectedIndex] = useState(0)
  const menuRef = useRef<HTMLDivElement>(null)
  const [position, setPosition] = useState({ top: 0, left: 0 })

  // 提取查询字符串（去掉开头的 /）
  const query = inputValue.startsWith('/') ? inputValue.slice(1) : ''

  // 模糊匹配
  const fuse = useMemo(() => {
    return new Fuse(commands, {
      keys: ['name'],
      threshold: 0.4,
      ignoreLocation: true,
      minMatchCharLength: 1,
    })
  }, [commands])

  const filteredCommands = useMemo(() => {
    if (!query) return commands.slice(0, 5)
    return fuse.search(query).slice(0, 5).map(r => r.item)
  }, [fuse, query, commands])

  // 计算菜单位置（跟随光标）
  useEffect(() => {
    if (!anchorRef.current) return

    const textarea = anchorRef.current
    const rect = textarea.getBoundingClientRect()

    // 简化：显示在输入框上方
    setPosition({
      top: rect.top - 8, // 8px gap
      left: rect.left,
    })
  }, [anchorRef])

  // 键盘导航
  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    switch (e.key) {
      case 'ArrowDown':
        e.preventDefault()
        setSelectedIndex(i => (i + 1) % filteredCommands.length)
        break
      case 'ArrowUp':
        e.preventDefault()
        setSelectedIndex(i => (i - 1 + filteredCommands.length) % filteredCommands.length)
        break
      case 'Tab':
      case 'Enter':
        e.preventDefault()
        if (filteredCommands[selectedIndex]) {
          onSelect(filteredCommands[selectedIndex])
        }
        break
      case 'Escape':
        e.preventDefault()
        onClose()
        break
    }
  }, [filteredCommands, selectedIndex, onSelect, onClose])

  useEffect(() => {
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [handleKeyDown])

  // 点击外部关闭
  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        onClose()
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [onClose])

  // 重置选中索引
  useEffect(() => {
    setSelectedIndex(0)
  }, [filteredCommands])

  if (filteredCommands.length === 0) return null

  return (
    <div
      ref={menuRef}
      className="fixed z-50 min-w-[150px] max-w-[300px] bg-white dark:bg-gray-800
                 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700
                 py-1 animate-in fade-in-0 zoom-in-95"
      style={{
        top: `${position.top}px`,
        left: `${position.left}px`,
        transform: 'translateY(-100%)',
      }}
    >
      {filteredCommands.map((cmd, index) => (
        <button
          key={cmd.name}
          className={`w-full px-3 py-1.5 text-left text-sm font-mono
                      ${index === selectedIndex
                        ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
                        : 'text-gray-900 dark:text-gray-100 hover:bg-gray-50 dark:hover:bg-gray-700'
                      }`}
          onClick={() => onSelect(cmd)}
        >
          {cmd.name}
          {cmd.placeholder && (
            <span className="text-gray-400 dark:text-gray-500 ml-1">
              {cmd.placeholder}
            </span>
          )}
        </button>
      ))}
    </div>
  )
}
```

### Pattern 4: useCommandHistory Hook

**What:** 命令历史管理，按工作目录隔离
**When to use:** ChatInput 组件内部

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
import { useCallback, useMemo } from 'react'
import useLocalStorageState from 'use-local-storage-state'

// 简单 hash 函数用于工作目录隔离
function hashWorkDir(workDir: string): string {
  let hash = 0
  for (let i = 0; i < workDir.length; i++) {
    const char = workDir.charCodeAt(i)
    hash = ((hash << 5) - hash) + char
    hash = hash & hash
  }
  return Math.abs(hash).toString(36)
}

export interface CommandHistoryItem {
  command: string
  timestamp: number
}

const MAX_HISTORY = 50

export function useCommandHistory(workDir: string) {
  const storageKey = useMemo(() => {
    return `cmd-history-${hashWorkDir(workDir)}`
  }, [workDir])

  const [history, setHistory] = useLocalStorageState<CommandHistoryItem[]>(storageKey, {
    defaultValue: [],
  })

  // 添加命令到历史
  const addCommand = useCallback((command: string) => {
    if (!command.trim()) return

    setHistory(prev => {
      const newHistory = [
        { command, timestamp: Date.now() },
        ...(prev || []).filter(h => h.command !== command),
      ].slice(0, MAX_HISTORY)
      return newHistory
    })
  }, [setHistory])

  // 获取历史命令列表
  const getHistory = useCallback(() => {
    return history || []
  }, [history])

  // 清空历史
  const clearHistory = useCallback(() => {
    setHistory([])
  }, [setHistory])

  // 导航历史（用于上下键）
  const [navIndex, setNavIndex] = useState(-1)

  const navigateUp = useCallback(() => {
    const hist = getHistory()
    if (hist.length === 0) return null
    const newIndex = Math.min(navIndex + 1, hist.length - 1)
    setNavIndex(newIndex)
    return hist[newIndex]?.command ?? null
  }, [navIndex, getHistory])

  const navigateDown = useCallback(() => {
    const hist = getHistory()
    if (navIndex <= 0) {
      setNavIndex(-1)
      return ''
    }
    const newIndex = navIndex - 1
    setNavIndex(newIndex)
    return hist[newIndex]?.command ?? null
  }, [navIndex, getHistory])

  const resetNavigation = useCallback(() => {
    setNavIndex(-1)
  }, [])

  return {
    addCommand,
    getHistory,
    clearHistory,
    navigateUp,
    navigateDown,
    resetNavigation,
    historyCount: (history || []).length,
  }
}
```

### Pattern 5: useSlashCommands Hook

**What:** 获取和管理 Slash 命令列表
**When to use:** ChatInput 组件内部

**Example:**
```tsx
// Source: Research synthesis + CONTEXT.md decisions
import { useState, useEffect, useCallback } from 'react'

export interface SlashCommand {
  name: string
  placeholder?: string
}

// 内置命令列表（CONTEXT.md 决定从网关获取）
const BUILTIN_COMMANDS: SlashCommand[] = [
  { name: '/help', placeholder: '' },
  { name: '/clear', placeholder: '' },
  { name: '/commit', placeholder: '<message>' },
  { name: '/review-pr', placeholder: '<pr-number>' },
  { name: '/plan', placeholder: '' },
  { name: '/fast', placeholder: '' },
  { name: '/compact', placeholder: '' },
  { name: '/memory', placeholder: '' },
  { name: '/permissions', placeholder: '' },
  { name: '/init', placeholder: '' },
  { name: '/mcp', placeholder: '' },
  { name: '/vim', placeholder: '' },
  { name: '/doctor', placeholder: '' },
  { name: '/config', placeholder: '' },
  { name: '/terminal-setup', placeholder: '' },
  { name: '/sketch', placeholder: '' },
]

export function useSlashCommands(sessionId: string | null) {
  const [commands, setCommands] = useState<SlashCommand[]>(BUILTIN_COMMANDS)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // 从网关获取命令列表（可选，未来 API-05）
  const fetchCommands = useCallback(async () => {
    if (!sessionId) return

    setIsLoading(true)
    setError(null)

    try {
      const response = await fetch(`/api/v1/sessions/${sessionId}/slash-commands`)
      if (!response.ok) {
        throw new Error('Failed to fetch slash commands')
      }
      const data = await response.json()
      // 合并内置命令和自定义命令
      const customCommands = data.commands || []
      setCommands([...BUILTIN_COMMANDS, ...customCommands])
    } catch (err) {
      // 获取失败时使用内置命令
      console.warn('Failed to fetch slash commands, using built-in:', err)
      setCommands(BUILTIN_COMMANDS)
    } finally {
      setIsLoading(false)
    }
  }, [sessionId])

  // 会话变化时获取命令
  useEffect(() => {
    fetchCommands()
  }, [fetchCommands])

  return {
    commands,
    isLoading,
    error,
    refetch: fetchCommands,
  }
}
```

### Pattern 6: 集成到 ChatInput

**What:** 在 ChatInput 中集成 Slash 命令补全和命令历史
**When to use:** ChatInput 组件中

**Example:**
```tsx
// Source: Research synthesis + existing ChatInput pattern
import { useState, useCallback, useRef } from 'react'
import { SlashCommandMenu } from './SlashCommandMenu'
import { useSlashCommands } from '../../hooks/useSlashCommands'
import { useCommandHistory } from '../../hooks/useCommandHistory'

export function ChatInput({ onSend, ...props }: ChatInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const [draft, setDraft] = useState('')
  const [showSlashMenu, setShowSlashMenu] = useState(false)

  const { commands } = useSlashCommands(sessionId)
  const { addCommand, navigateUp, navigateDown, resetNavigation } = useCommandHistory(workDir)

  // 检测是否应该显示 slash 菜单
  const shouldShowSlashMenu = draft.startsWith('/') && draft.indexOf(' ') === -1

  // 处理 slash 命令选择
  const handleSlashCommandSelect = useCallback((cmd: SlashCommand) => {
    setDraft(cmd.name + ' ')
    setShowSlashMenu(false)
    textareaRef.current?.focus()
  }, [])

  // 处理键盘事件
  const handleKeyDown = useCallback((e: React.KeyboardEvent) => {
    // 如果 slash 菜单打开，由菜单处理导航
    if (showSlashMenu) return

    // 上下键导航历史
    if (e.key === 'ArrowUp' && !e.shiftKey) {
      e.preventDefault()
      const cmd = navigateUp()
      if (cmd !== null) setDraft(cmd)
      return
    }
    if (e.key === 'ArrowDown' && !e.shiftKey) {
      e.preventDefault()
      const cmd = navigateDown()
      if (cmd !== null) setDraft(cmd ?? '')
      return
    }

    // ... 其他键盘处理 ...
  }, [showSlashMenu, navigateUp, navigateDown])

  // 发送消息
  const handleSend = useCallback(() => {
    const trimmed = draft.trim()
    if (trimmed && !disabled) {
      onSend(trimmed)
      addCommand(trimmed)
      setDraft('')
      resetNavigation()
      setShowSlashMenu(false)
    }
  }, [draft, disabled, onSend, addCommand, resetNavigation])

  // 监听草稿变化
  const handleDraftChange = useCallback((e: React.ChangeEvent<HTMLTextAreaElement>) => {
    const value = e.target.value
    setDraft(value)
    setShowSlashMenu(value.startsWith('/') && value.indexOf(' ') === -1)
  }, [])

  return (
    <div className="relative">
      {/* Slash 命令菜单 */}
      {showSlashMenu && (
        <SlashCommandMenu
          commands={commands}
          inputValue={draft}
          cursorPosition={draft.length}
          onSelect={handleSlashCommandSelect}
          onClose={() => setShowSlashMenu(false)}
          anchorRef={textareaRef}
        />
      )}

      {/* 原有 textarea */}
      <TextareaAutosize
        ref={textareaRef}
        value={draft}
        onChange={handleDraftChange}
        onKeyDown={handleKeyDown}
        // ... 其他 props ...
      />
    </div>
  )
}
```

### Pattern 7: 后端 Slash Commands API

**What:** REST API 端点返回可用的 Slash 命令列表
**When to use:** 前端初始化时获取命令列表

**Example (Go):**
```go
// Source: Research synthesis + existing handler patterns
// gateway/internal/api/handler.go

// SlashCommandResponse represents a slash command in API responses.
type SlashCommandResponse struct {
    Name        string `json:"name"`
    Description string `json:"description,omitempty"`
    Placeholder string `json:"placeholder,omitempty"`
}

// GetSlashCommands handles GET /api/v1/sessions/{id}/slash-commands requests.
func (h *Handler) GetSlashCommands(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    sessionID := chi.URLParam(r, "id")
    if sessionID == "" {
        respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
        return
    }

    // 验证会话存在
    _, err := h.manager.GetSession(sessionID)
    if err != nil {
        respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", err.Error())
        return
    }

    // 返回内置命令（未来可从 SDK 获取自定义命令）
    commands := []SlashCommandResponse{
        {Name: "/help", Description: "Show available commands"},
        {Name: "/clear", Description: "Clear chat history"},
        {Name: "/commit", Description: "Create a git commit", Placeholder: "<message>"},
        {Name: "/review-pr", Description: "Review a pull request", Placeholder: "<pr-number>"},
        {Name: "/plan", Description: "Enter plan mode"},
        {Name: "/fast", Description: "Toggle fast mode"},
        {Name: "/compact", Description: "Compact conversation history"},
        {Name: "/memory", Description: "Manage memory"},
        {Name: "/permissions", Description: "Manage permissions"},
        {Name: "/init", Description: "Initialize project"},
        {Name: "/mcp", Description: "Manage MCP servers"},
        {Name: "/vim", Description: "Toggle vim mode"},
        {Name: "/doctor", Description: "Run diagnostics"},
        {Name: "/config", Description: "Configure settings"},
        {Name: "/terminal-setup", Description: "Setup terminal integration"},
        {Name: "/sketch", Description: "Create UI sketch"},
    }

    respondJSON(w, http.StatusOK, map[string]interface{}{
        "commands": commands,
    })
}

// RegisterRoutes 添加新路由
func (h *Handler) RegisterRoutes(r chi.Router) {
    r.Route("/api/v1", func(r chi.Router) {
        r.Route("/sessions", func(r chi.Router) {
            r.Route("/{id}", func(r chi.Router) {
                // ... existing routes ...
                r.Get("/slash-commands", h.GetSlashCommands)  // 新增
            })
        })
    })
}
```

### Anti-Patterns to Avoid

- **Slash 命令补全在中间位置触发**：CONTEXT.md 明确只在输入框第一个位置输入 `/` 时触发
- **命令输出使用 textarea**：应该使用预格式化的 div + CSS，支持 ANSI 样式
- **历史不按工作目录隔离**：不同项目的命令历史应该独立
- **模糊匹配太宽松**：fuse.js threshold 设置过高会返回不相关结果
- **命令输出无限高度**：固定高度容器，避免长输出占用过多空间

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| ANSI 解析 | 正则表达式 | ansi-sequence-parser | ANSI 规范复杂，256 色、24 位 RGB、装饰样式 |
| 模糊匹配 | 自定义算法 | fuse.js | 成熟的评分算法，可配置阈值 |
| 命令历史存储 | useState | use-local-storage-state | 持久化、类型安全 |
| 光标位置计算 | getClientRects | 简化：输入框上方定位 | 实际光标像素位置计算复杂且易出错 |
| 下拉菜单 | 自定义 div | 自定义组件（基于现有 Radix 模式） | 已有样式系统，保持一致性 |

**Key insight:** ANSI 解析是最容易出错的环节。终端 ANSI 规范包括 SGR (Select Graphic Rendition) 参数、256 色表、24 位 RGB 等多种格式，自定义实现容易遗漏边界情况。ansi-sequence-parser 已经处理了这些复杂情况。

## Common Pitfalls

### Pitfall 1: ANSI 输出解析不完整

**What goes wrong:** 某些颜色或样式无法正确显示
**Why it happens:** ANSI 规范复杂，简单的正则无法覆盖所有情况
**How to avoid:** 使用 ansi-sequence-parser 库，支持完整的 ANSI 规范
**Warning signs:** 测试命令输出缺少颜色或样式

### Pitfall 2: Slash 菜单位置跳动

**What goes wrong:** 菜单位置不稳定，跟随光标计算错误
**Why it happens:** textarea 内部光标像素位置计算复杂
**How to avoid:** 简化为显示在输入框上方，避免复杂的像素计算
**Warning signs:** 菜单位置与预期不符

### Pitfall 3: 命令历史混乱

**What goes wrong:** 不同项目的命令历史混在一起
**Why it happens:** 历史未按工作目录隔离
**How to avoid:** 使用工作目录的 hash 作为 localStorage key
**Warning signs:** 切换项目后看到其他项目的命令

### Pitfall 4: 模糊匹配返回无关命令

**What goes wrong:** 输入 `/mt` 返回太多不相关结果
**Why it happens:** fuse.js threshold 设置太高
**How to avoid:** 设置 threshold: 0.4，ignoreLocation: true
**Warning signs:** 用户输入后看到奇怪的命令推荐

### Pitfall 5: 键盘事件冲突

**What goes wrong:** 上下键导航历史时与 slash 菜单导航冲突
**Why it happens:** 两个功能都监听上下键
**How to avoid:** 当 slash 菜单打开时，由菜单处理键盘事件
**Warning signs:** 上下键行为不一致

### Pitfall 6: 命令输出滚动问题

**What goes wrong:** 长输出时用户无法查看历史，或无法停止自动滚动
**Why it happens:** 没有检测用户滚动行为
**How to avoid:** 检测用户是否滚动到底部，只在底部时自动滚动
**Warning signs:** 用户滚动后被强制跳回底部

## Code Examples

### MessageItem 扩展 - 命令输出渲染

```tsx
// Source: Research synthesis
// 修改 MessageItem 支持命令输出类型

import { CommandOutput } from './CommandOutput'

export interface Message {
  id: string
  type: 'user' | 'ai' | 'system' | 'command'  // 新增 command 类型
  content: string
  timestamp: number
  // 命令消息特有字段
  command?: string
  commandOutputs?: CommandOutputPayload[]
  isCommandComplete?: boolean
  exitCode?: number
}

export function MessageItem({ message, ...props }: MessageItemProps) {
  if (message.type === 'command') {
    return (
      <div className="my-2">
        <CommandOutput
          command={message.command ?? ''}
          outputs={message.commandOutputs ?? []}
          isComplete={message.isCommandComplete ?? true}
          exitCode={message.exitCode}
        />
      </div>
    )
  }

  // ... 原有渲染逻辑 ...
}
```

### commandsSlice - 命令状态管理

```tsx
// Source: Research synthesis
// frontend/packages/core/src/store/commandsSlice.ts

import type { StateCreator } from 'zustand'
import type { CommandOutputPayload } from '../types/messages'

export interface RunningCommand {
  id: string
  command: string
  outputs: CommandOutputPayload[]
  startedAt: number
}

export interface CommandsStateData {
  runningCommands: RunningCommand[]
}

export interface CommandsActions {
  startCommand: (id: string, command: string) => void
  appendCommandOutput: (id: string, output: CommandOutputPayload) => void
  completeCommand: (id: string, exitCode: number) => void
  clearCommands: () => void
  reset: () => void
}

export type CommandsSlice = CommandsStateData & CommandsActions

export const initialCommandsState: CommandsStateData = {
  runningCommands: [],
}

export const createCommandsSlice: StateCreator<
  CommandsSlice,
  [],
  [],
  CommandsSlice
> = (set) => ({
  ...initialCommandsState,

  startCommand: (id, command) =>
    set((state) => ({
      ...state,
      runningCommands: [
        ...state.runningCommands,
        { id, command, outputs: [], startedAt: Date.now() },
      ],
    })),

  appendCommandOutput: (id, output) =>
    set((state) => ({
      ...state,
      runningCommands: state.runningCommands.map((cmd) =>
        cmd.id === id
          ? { ...cmd, outputs: [...cmd.outputs, output] }
          : cmd
      ),
    })),

  completeCommand: (id, exitCode) =>
    set((state) => ({
      ...state,
      runningCommands: state.runningCommands.map((cmd) =>
        cmd.id === id
          ? { ...cmd, exitCode }
          : cmd
      ),
    })),

  clearCommands: () => set(initialCommandsState),
  reset: () => set(initialCommandsState),
})
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 自定义 ANSI 解析 | ansi-sequence-parser | 2024+ | 完整支持 ANSI 规范，减少 bug |
| 简单字符串匹配 | fuse.js 模糊搜索 | 2023+ | 更智能的命令匹配 |
| 全局命令历史 | 按工作目录隔离 | 2024+ | 不同项目独立历史 |
| 光标跟随菜单 | 输入框上方定位 | 2024+ | 简化实现，避免计算错误 |

**Deprecated/outdated:**
- 自定义 ANSI 正则解析：使用 ansi-sequence-parser
- 简单 includes 匹配：使用 fuse.js 模糊匹配
- 全局命令历史：按工作目录隔离

## Open Questions

1. **命令执行的触发方式**
   - What we know: CONTEXT.md 说命令在会话工作目录中执行
   - What's unclear: 是否需要特殊的命令前缀（如 `!` 或 `>`）
   - Recommendation: Slash 命令（`/`）发给 Claude，Shell 命令需要明确前缀

2. **命令终止的实现**
   - What we know: CONTEXT.md 提到"查看运行中的命令并可手动终止"
   - What's unclear: 后端如何实现进程终止
   - Recommendation: 需要在后端维护进程 ID，发送 SIGTERM/SIGKILL

3. **多命令输出的堆叠方式**
   - What we know: CONTEXT.md 决定"堆叠列表方式"
   - What's unclear: 是否需要命令之间的分隔线或标题
   - Recommendation: 每个命令作为独立的消息块，带有折叠功能

4. **Slash 命令列表来源**
   - What we know: API-05 要求"从网关获取"
   - What's unclear: 是否需要动态获取 SDK 的自定义命令
   - Recommendation: Phase 9 先使用内置命令列表，未来扩展为从 SDK 获取

## Sources

### Primary (HIGH confidence)
- Context7 `/blake-mealey/ansi-sequence-parser` - ANSI 解析 API 和用法
- Context7 `/websites/fusejs_io` - Fuse.js 模糊搜索配置和用法
- Existing code: `gateway/internal/ws/message.go` - CommandOutputPayload 已定义
- Existing code: `gateway/internal/ws/message_handler.go` - handleSlashCommand 已实现
- Existing code: `frontend/packages/ui/src/components/chat/ChatInput.tsx` - 现有键盘处理模式

### Secondary (MEDIUM confidence)
- Context7 `/websites/radix-ui` - Popover 定位模式参考
- Phase 8 RESEARCH.md - usePermissionMode Hook 模式参考
- Phase 7 RESEARCH.md - ChatInput 和 localStorage 持久化模式

### Tertiary (LOW confidence)
- WebSearch "terminal emulator web implementation" - 终端模拟器实现参考
- WebSearch "command palette UI patterns" - 命令面板设计参考

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - ansi-sequence-parser 和 fuse.js 是成熟的库，Context7 文档完整
- Architecture: HIGH - 基于现有 ChatInput 和 Zustand store 扩展，模式清晰
- Pitfalls: HIGH - 来自 CONTEXT.md 决策和 ANSI/Fuse.js 文档分析

**Research date:** 2026-02-13
**Valid until:** 2026-03-13 (1 month - 库 API 稳定，不太可能变化)
