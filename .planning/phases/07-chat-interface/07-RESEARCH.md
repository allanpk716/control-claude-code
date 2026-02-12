# Phase 7: Chat Interface - Research

**Researched:** 2026-02-12
**Domain:** React 聊天界面组件（消息输入、气泡设计、交互反馈）
**Confidence:** HIGH

## Summary

本阶段研究如何构建完整的聊天界面，核心组件包括：

1. **消息输入组件**：支持自动高度调整、拖拽 resize、快捷键、格式化工具栏、草稿保存
2. **消息气泡组件**：用户/AI 消息差异化样式、时间戳、悬停操作
3. **交互反馈系统**：发送状态、错误处理、网络状态指示、打断/终止机制

关键发现：Phase 6 已完成 Markdown 渲染和虚拟滚动基础设施，本阶段主要工作是构建输入层和交互逻辑。推荐使用 **react-textarea-autosize** 处理自动高度，**use-local-storage-state** 实现草稿保存，**react-hot-toast** 处理通知反馈。

**Primary recommendation:** 使用 react-textarea-autosize + 自定义拖拽 resize 实现输入框高度调整，配合 use-local-storage-state 保存草稿，react-hot-toast 处理通知。终止机制通过 AbortController + WebSocket 消息实现。

## Standard Stack

### Core - 输入组件
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| react-textarea-autosize | ^8.5.x | 自动高度 textarea | 5.2M 周下载量，1.3KB gzipped，支持 minRows/maxRows |
| re-resizable | ^6.x | 拖拽 resize 容器 | 支持方向限制、边界约束、onResizeStop 回调 |
| use-local-storage-state | ^19.x | localStorage 持久化 hook | 689B brotlied，SSR 支持，React 19 兼容 |

### Core - 交互反馈
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| react-hot-toast | ^2.x | Toast 通知 | 106 个代码示例，支持 promise 状态、自定义样式 |
| @radix-ui/react-dialog | ^1.x | 确认对话框 | 无障碍支持，焦点陷阱，Portal 渲染 |

### Supporting - 现有基础设施（Phase 6 已安装）
| Library | Version | Purpose | Status |
|---------|---------|---------|--------|
| react-markdown | ^10.1.0 | Markdown 渲染 | 已集成 |
| react-virtuoso | ^4.x | 虚拟滚动 | 已集成 |
| use-stick-to-bottom | ^1.1.3 | 自动滚动 | 已集成 |
| better-react-mathjax | ^3.0.0 | 数学公式 | 已集成 |
| shiki | ^3.22.0 | 代码高亮 | 已集成 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| react-textarea-autosize | @mui/base/TextareaAutosize | MUI 需要额外依赖，react-textarea-autosize 更轻量 |
| react-hot-toast | react-toastify | react-hot-toast 更现代，动画更流畅，promise 支持更好 |
| use-local-storage-state | 自定义 useState + useEffect hook | use-local-storage-state 已处理 SSR、错误回退、跨 tab 同步 |
| re-resizable | CSS resize: both | re-resizable 支持方向限制、回调、边界约束 |
| 自定义工具栏 | Tiptap 编辑器 | Tiptap 过于重量级，聊天输入只需简单 Markdown 快捷键 |

**Installation:**
```bash
# 输入组件依赖
npm install react-textarea-autosize re-resizable use-local-storage-state

# 交互反馈依赖
npm install react-hot-toast @radix-ui/react-dialog
```

## Architecture Patterns

### Recommended Project Structure
```
frontend/packages/ui/src/
├── components/
│   ├── chat/
│   │   ├── ChatContainer.tsx        # 已存在 - 主聊天容器
│   │   ├── MessageList.tsx          # 已存在 - 虚拟化消息列表
│   │   ├── MessageItem.tsx          # 已存在 - 单条消息渲染
│   │   ├── ScrollToBottom.tsx       # 已存在 - 滚动到底部按钮
│   │   ├── CollapsibleMessage.tsx   # 已存在 - 长消息折叠
│   │   ├── ChatInput.tsx            # [新增] 消息输入组件
│   │   ├── FormatToolbar.tsx        # [新增] 格式化工具栏
│   │   ├── StopButton.tsx           # [新增] 终止按钮
│   │   ├── MessageStatus.tsx        # [新增] 消息状态指示器
│   │   └── index.ts
│   └── dialogs/
│       ├── ConfirmDialog.tsx        # [新增] 确认对话框
│       └── index.ts
├── hooks/
│   ├── useAutoScroll.ts             # 已存在
│   ├── useChatInput.ts              # [新增] 输入逻辑 hook
│   ├── useDraft.ts                  # [新增] 草稿保存 hook
│   ├── useStopGeneration.ts         # [新增] 终止生成 hook
│   └── index.ts
└── styles/
    ├── markdown.css                 # 已存在
    └── chat-input.css               # [新增] 输入组件样式
```

### Pattern 1: ChatInput 组件（自动高度 + 拖拽 resize）

**What:** 消息输入组件，支持自动高度、拖拽调整、快捷键、格式化工具栏
**When to use:** 聊天界面的主要输入方式

**Example:**
```tsx
// Source: Research synthesis + react-textarea-autosize + re-resizable docs
import { useState, useCallback, useRef, useEffect } from 'react'
import TextareaAutosize from 'react-textarea-autosize'
import { Resizable } from 're-resizable'
import useLocalStorageState from 'use-local-storage-state'
import { FormatToolbar } from './FormatToolbar'

export interface ChatInputProps {
  onSend: (message: string) => void
  onStop?: () => void
  isStreaming?: boolean
  disabled?: boolean
  placeholder?: string
  className?: string
}

// 存储键
const INPUT_HEIGHT_KEY = 'chat-input-height'
const DRAFT_KEY = 'chat-draft'

export function ChatInput({
  onSend,
  onStop,
  isStreaming = false,
  disabled = false,
  placeholder = 'Type a message...',
  className,
}: ChatInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const [enterMode, setEnterMode] = useLocalStorageState<'send' | 'newline'>('enter-mode', {
    defaultValue: 'send',
  })

  // 草稿保存
  const [draft, setDraft] = useLocalStorageState<string>(DRAFT_KEY, {
    defaultValue: '',
  })

  // 输入框高度持久化
  const [inputHeight, setInputHeight] = useLocalStorageState<number>(INPUT_HEIGHT_KEY, {
    defaultValue: 120,
  })

  // 字符计数
  const charCount = draft.length

  // 发送消息
  const handleSend = useCallback(() => {
    const trimmed = draft.trim()
    if (!trimmed || disabled) return

    onSend(trimmed)
    setDraft('')

    // 发送后重新聚焦
    textareaRef.current?.focus()
  }, [draft, disabled, onSend, setDraft])

  // 键盘快捷键
  const handleKeyDown = useCallback((e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    // ESC 终止
    if (e.key === 'Escape' && isStreaming && onStop) {
      e.preventDefault()
      onStop()
      return
    }

    // Enter 处理
    if (e.key === 'Enter' && !e.shiftKey) {
      if (enterMode === 'send') {
        e.preventDefault()
        handleSend()
      }
      // enterMode === 'newline' 时默认行为（换行）
    }

    // Ctrl+Enter 强制发送
    if (e.key === 'Enter' && e.ctrlKey) {
      e.preventDefault()
      handleSend()
    }
  }, [enterMode, handleSend, isStreaming, onStop])

  // 页面加载后自动聚焦
  useEffect(() => {
    textareaRef.current?.focus()
  }, [])

  return (
    <div className={`chat-input-container ${className ?? ''}`}>
      {/* 格式化工具栏 */}
      <FormatToolbar
        onFormat={(format) => applyFormat(textareaRef.current, format, setDraft)}
        enterMode={enterMode}
        onEnterModeChange={setEnterMode}
      />

      {/* 可拖拽调整高度的容器 */}
      <Resizable
        size={{ width: '100%', height: inputHeight }}
        minHeight={80}
        maxHeight={400}
        enable={{ top: false, right: false, bottom: true, left: false }}
        onResizeStop={(_e, _dir, _ref, d) => {
          setInputHeight(prev => Math.min(400, Math.max(80, (prev ?? 120) + d.height)))
        }}
        className="relative"
      >
        <TextareaAutosize
          ref={textareaRef}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={placeholder}
          disabled={disabled}
          minRows={2}
          maxRows={15}
          className="w-full h-full p-3 resize-none border-0 focus:outline-none
                     bg-white dark:bg-gray-900 text-gray-900 dark:text-gray-100
                     placeholder:text-gray-400 dark:placeholder:text-gray-500"
        />

        {/* 字符计数 */}
        <div className="absolute bottom-1 right-3 text-xs text-gray-400">
          {charCount} chars
        </div>
      </Resizable>

      {/* 底部操作栏 */}
      <div className="flex items-center justify-between p-2 border-t border-gray-200 dark:border-gray-700">
        {/* 快捷键提示 */}
        <span className="text-xs text-gray-400">
          {enterMode === 'send'
            ? 'Enter to send, Shift+Enter for newline'
            : 'Ctrl+Enter to send'}
        </span>

        {/* 发送/终止按钮 */}
        {isStreaming ? (
          <button
            onClick={onStop}
            className="px-4 py-1.5 bg-red-500 hover:bg-red-600 text-white rounded-lg
                       flex items-center gap-2 transition-colors"
          >
            <StopIcon className="w-4 h-4" />
            Stop
          </button>
        ) : (
          <button
            onClick={handleSend}
            disabled={!draft.trim() || disabled}
            className="px-4 py-1.5 bg-blue-500 hover:bg-blue-600 disabled:bg-gray-300
                       disabled:dark:bg-gray-700 disabled:cursor-not-allowed
                       text-white rounded-lg transition-colors"
          >
            Send
          </button>
        )}
      </div>
    </div>
  )
}

// 格式化应用函数
function applyFormat(
  textarea: HTMLTextAreaElement | null,
  format: 'bold' | 'italic' | 'code' | 'link',
  setDraft: (value: string) => void
) {
  if (!textarea) return

  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const value = textarea.value

  const formatMap = {
    bold: { prefix: '**', suffix: '**' },
    italic: { prefix: '_', suffix: '_' },
    code: { prefix: '`', suffix: '`' },
    link: { prefix: '[', suffix: '](url)' },
  }

  const { prefix, suffix } = formatMap[format]
  const selectedText = value.slice(start, end)
  const newText = value.slice(0, start) + prefix + selectedText + suffix + value.slice(end)

  setDraft(newText)

  // 恢复光标位置
  setTimeout(() => {
    textarea.focus()
    textarea.setSelectionRange(start + prefix.length, end + prefix.length)
  }, 0)
}

function StopIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="currentColor" viewBox="0 0 20 20">
      <rect x="4" y="4" width="12" height="12" rx="2" />
    </svg>
  )
}
```

### Pattern 2: FormatToolbar 组件

**What:** 格式化工具栏，支持加粗、斜体、代码、链接
**When to use:** 聊天输入框的格式化功能

**Example:**
```tsx
// Source: Research synthesis + shadcn patterns
import { useCallback } from 'react'

export interface FormatToolbarProps {
  onFormat: (format: 'bold' | 'italic' | 'code' | 'link') => void
  enterMode: 'send' | 'newline'
  onEnterModeChange: (mode: 'send' | 'newline') => void
}

export function FormatToolbar({ onFormat, enterMode, onEnterModeChange }: FormatToolbarProps) {
  const buttons = [
    { format: 'bold' as const, label: 'B', title: 'Bold (**text**)', icon: BoldIcon },
    { format: 'italic' as const, label: 'I', title: 'Italic (_text_)', icon: ItalicIcon },
    { format: 'code' as const, label: '</>', title: 'Code (`text`)', icon: CodeIcon },
    { format: 'link' as const, label: 'Link', title: 'Link ([text](url))', icon: LinkIcon },
  ]

  return (
    <div className="flex items-center gap-1 p-2 border-b border-gray-200 dark:border-gray-700">
      {/* 格式化按钮 */}
      {buttons.map(({ format, title, icon: Icon }) => (
        <button
          key={format}
          onClick={() => onFormat(format)}
          title={title}
          className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-800
                     text-gray-600 dark:text-gray-400 transition-colors"
        >
          <Icon className="w-4 h-4" />
        </button>
      ))}

      {/* 分隔符 */}
      <div className="w-px h-5 bg-gray-200 dark:bg-gray-700 mx-1" />

      {/* Enter 模式切换 */}
      <button
        onClick={() => onEnterModeChange(enterMode === 'send' ? 'newline' : 'send')}
        title={enterMode === 'send' ? 'Enter sends message' : 'Ctrl+Enter sends message'}
        className={`px-2 py-1 rounded text-xs transition-colors ${
          enterMode === 'send'
            ? 'bg-blue-100 dark:bg-blue-900 text-blue-700 dark:text-blue-300'
            : 'bg-gray-100 dark:bg-gray-800 text-gray-600 dark:text-gray-400'
        }`}
      >
        {enterMode === 'send' ? '↵ Send' : '⌃↵ Send'}
      </button>
    </div>
  )
}

// 简化图标组件
function BoldIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
            d="M6 4h8a4 4 0 014 4 4 4 0 01-4 4H6z M6 12h9a4 4 0 014 4 4 4 0 01-4 4H6z" />
    </svg>
  )
}

function ItalicIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 4h4m-2 0l-4 16m0 0h4" />
    </svg>
  )
}

function CodeIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
            d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />
    </svg>
  )
}

function LinkIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
            d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
    </svg>
  )
}
```

### Pattern 3: 终止生成机制（AbortController + WebSocket）

**What:** 使用 AbortController 控制请求，通过 WebSocket 发送终止命令
**When to use:** 用户需要打断 AI 正在进行的响应

**Example:**
```tsx
// Source: AI SDK stopping-streams pattern + existing ConnectionManager
import { useCallback, useRef, useState } from 'react'
import { useStore } from '@control-claude-code/core'
import { ConfirmDialog } from '../dialogs/ConfirmDialog'

export function useStopGeneration(
  manager: { send: (msg: { type: string; payload: unknown }) => boolean }
) {
  const [isStopping, setIsStopping] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const pendingActionRef = useRef<(() => void) | null>(null)

  const streamingMessageId = useStore((s) => s.streamingMessageId)
  const updateStreamingMessage = useStore((s) => s.updateStreamingMessage)

  // 请求终止（显示确认对话框）
  const requestStop = useCallback((onConfirm?: () => void) => {
    pendingActionRef.current = onConfirm
    setShowConfirm(true)
  }, [])

  // 确认终止
  const confirmStop = useCallback(() => {
    setShowConfirm(false)
    setIsStopping(true)

    // 1. 保存已生成的部分内容
    // streamingMessageId 已经保存了部分内容在 store 中

    // 2. 发送终止命令到后端
    manager.send({
      type: 'stop_generation',
      payload: {
        messageId: streamingMessageId,
      },
    })

    // 3. 标记流式结束
    if (streamingMessageId) {
      // 获取当前内容并标记为完成
      const currentMessages = useStore.getState().items
      const streamingMsg = currentMessages.find((m) => m.messageId === streamingMessageId)
      if (streamingMsg) {
        updateStreamingMessage(streamingMessageId, streamingMsg.content, true)
      }
    }

    // 4. 执行回调
    pendingActionRef.current?.()
    pendingActionRef.current = null

    setIsStopping(false)
  }, [manager, streamingMessageId, updateStreamingMessage])

  // 取消终止
  const cancelStop = useCallback(() => {
    setShowConfirm(false)
    pendingActionRef.current = null
  }, [])

  return {
    isStopping,
    showConfirm,
    requestStop,
    confirmStop,
    cancelStop,
    ConfirmDialogComponent: showConfirm ? (
      <ConfirmDialog
        title="Stop Generation?"
        message="This will stop the AI from continuing. The partial response will be saved."
        confirmLabel="Stop"
        cancelLabel="Continue"
        onConfirm={confirmStop}
        onCancel={cancelStop}
        variant="warning"
      />
    ) : null,
  }
}
```

### Pattern 4: 确认对话框组件

**What:** 基于 Radix UI 的可复用确认对话框
**When to use:** 终止生成、删除消息等需要用户确认的操作

**Example:**
```tsx
// Source: Radix UI Dialog pattern + React Aria best practices
import * as Dialog from '@radix-ui/react-dialog'
import { useEffect, useRef } from 'react'

export interface ConfirmDialogProps {
  open?: boolean
  title: string
  message: string
  confirmLabel?: string
  cancelLabel?: string
  onConfirm: () => void
  onCancel: () => void
  variant?: 'default' | 'warning' | 'danger'
}

export function ConfirmDialog({
  open = true,
  title,
  message,
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  onConfirm,
  onCancel,
  variant = 'default',
}: ConfirmDialogProps) {
  const confirmRef = useRef<HTMLButtonElement>(null)

  // 自动聚焦到取消按钮（安全默认）
  useEffect(() => {
    if (open) {
      // 给用户时间阅读，不立即聚焦
      const timer = setTimeout(() => {
        confirmRef.current?.focus()
      }, 100)
      return () => clearTimeout(timer)
    }
  }, [open])

  const variantStyles = {
    default: 'bg-blue-500 hover:bg-blue-600',
    warning: 'bg-orange-500 hover:bg-orange-600',
    danger: 'bg-red-500 hover:bg-red-600',
  }

  return (
    <Dialog.Root open={open} onOpenChange={(o) => !o && onCancel()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-black/50 animate-fade-in" />
        <Dialog.Content className="fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2
                                   bg-white dark:bg-gray-800 rounded-lg shadow-xl p-6 w-[90vw] max-w-md
                                   animate-scale-in">
          <Dialog.Title className="text-lg font-semibold text-gray-900 dark:text-gray-100 mb-2">
            {title}
          </Dialog.Title>
          <Dialog.Description className="text-gray-600 dark:text-gray-300 mb-6">
            {message}
          </Dialog.Description>

          <div className="flex justify-end gap-3">
            <Dialog.Close asChild>
              <button
                onClick={onCancel}
                className="px-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600
                           text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700
                           transition-colors"
              >
                {cancelLabel}
              </button>
            </Dialog.Close>
            <button
              ref={confirmRef}
              onClick={onConfirm}
              className={`px-4 py-2 rounded-lg text-white transition-colors ${variantStyles[variant]}`}
            >
              {confirmLabel}
            </button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
```

### Pattern 5: 消息状态与交互反馈

**What:** 消息发送状态、网络状态、Toast 通知
**When to use:** 提供用户操作反馈

**Example:**
```tsx
// Source: react-hot-toast docs + research synthesis
import toast, { Toaster } from 'react-hot-toast'
import { useConnection } from '@control-claude-code/core'

// Toast 配置
export function ToastProvider() {
  return (
    <Toaster
      position="bottom-center"
      toastOptions={{
        duration: 4000,
        style: {
          background: '#1f2937',
          color: '#f3f4f6',
          borderRadius: '8px',
        },
        success: {
          iconTheme: { primary: '#10b981', secondary: '#f3f4f6' },
        },
        error: {
          iconTheme: { primary: '#ef4444', secondary: '#f3f4f6' },
        },
      }}
    />
  )
}

// 发送消息的 Toast 处理
export function useMessageSender(
  sendMessage: (msg: string) => Promise<void>
) {
  const { status } = useConnection()

  return async (message: string) => {
    if (status !== 'connected') {
      toast.error('Not connected to server')
      return
    }

    const sendPromise = sendMessage(message)

    toast.promise(sendPromise, {
      loading: 'Sending message...',
      success: 'Message sent',
      error: (err) => `Failed to send: ${err.message}`,
    })
  }
}

// 网络状态指示器
export function NetworkStatus() {
  const { status, reconnectAttempts } = useConnection()

  if (status === 'connected') return null

  return (
    <div className={`px-3 py-1.5 text-sm rounded-full flex items-center gap-2 ${
      status === 'reconnecting'
        ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200'
        : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
    }`}>
      <span className={`w-2 h-2 rounded-full ${
        status === 'reconnecting' ? 'bg-yellow-500 animate-pulse' : 'bg-red-500'
      }`} />
      {status === 'reconnecting'
        ? `Reconnecting (${reconnectAttempts})...`
        : 'Disconnected'}
    </div>
  )
}

// 消息气泡状态指示
export function MessageStatus({
  status,
  timestamp,
}: {
  status: 'sending' | 'sent' | 'failed'
  timestamp: number
}) {
  if (status === 'sending') {
    return (
      <span className="text-xs text-gray-400 animate-pulse">
        Sending...
      </span>
    )
  }

  if (status === 'failed') {
    return (
      <span className="text-xs text-red-500 flex items-center gap-1">
        <ExclamationIcon className="w-3 h-3" />
        Failed
      </span>
    )
  }

  return (
    <span className="text-xs text-gray-400">
      {formatTime(timestamp)}
    </span>
  )
}
```

### Pattern 6: 消息气泡悬停操作

**What:** 悬停时显示复制、重试等操作按钮
**When to use:** 用户需要对消息进行操作

**Example:**
```tsx
// Source: Research synthesis + iMessage-style patterns
import { useState, useCallback } from 'react'
import toast from 'react-hot-toast'

export function MessageActions({ content, onRetry }: {
  content: string
  onRetry?: () => void
}) {
  const [copied, setCopied] = useState(false)

  const handleCopy = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(content)
      setCopied(true)
      toast.success('Copied to clipboard')
      setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Failed to copy')
    }
  }, [content])

  return (
    <div className="absolute -top-2 right-2 opacity-0 group-hover:opacity-100
                    flex items-center gap-1 bg-white dark:bg-gray-800 rounded-lg
                    shadow-md border border-gray-200 dark:border-gray-700 p-1
                    transition-opacity">
      <button
        onClick={handleCopy}
        title="Copy message"
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-700
                   text-gray-500 dark:text-gray-400 transition-colors"
      >
        {copied ? <CheckIcon className="w-4 h-4 text-green-500" /> : <CopyIcon className="w-4 h-4" />}
      </button>

      {onRetry && (
        <button
          onClick={onRetry}
          title="Regenerate response"
          className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-700
                     text-gray-500 dark:text-gray-400 transition-colors"
        >
          <RefreshIcon className="w-4 h-4" />
        </button>
      )}
    </div>
  )
}

// 使用：在 MessageItem 中包裹
function MessageItemWithActions({ message }: { message: Message }) {
  return (
    <div className="group relative">
      <MessageItem message={message} />
      <MessageActions
        content={message.content}
        onRetry={message.type === 'ai' ? () => {/* 重试逻辑 */} : undefined}
      />
    </div>
  )
}
```

### Anti-Patterns to Avoid

- **在 onChange 中直接保存 localStorage**：频繁写入影响性能，应使用 debounce
- **用 index 作为消息 key**：消息插入/删除时破坏虚拟化，应使用稳定 ID
- **终止时不保存部分内容**：用户已生成的内容丢失，应标记完成并保留
- **toast promise 在 network error 时报错信息不友好**：应捕获并显示具体错误
- **没有输入防抖**：快速输入导致过多状态更新，应使用 useDeferredValue 或 debounce

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 自动高度 textarea | 手动计算 scrollHeight | react-textarea-autosize | 已处理边界、性能、浏览器兼容 |
| 拖拽 resize | CSS resize + 监听 | re-resizable | 方向控制、边界约束、回调 |
| localStorage 持久化 | useState + useEffect + try-catch | use-local-storage-state | SSR、错误回退、跨 tab 同步 |
| Toast 通知 | 自定义 state + 动画 | react-hot-toast | promise 支持、队列管理、动画 |
| 确认对话框 | 自定义 modal | @radix-ui/react-dialog | 无障碍、焦点陷阱、Portal |
| 剪贴板复制 | document.execCommand | navigator.clipboard API | 更好的权限处理、异步支持 |

**Key insight:** react-textarea-autosize 和 use-local-storage-state 是成熟的轻量级解决方案，比自己实现更可靠。react-hot-toast 的 promise 支持完美匹配发送/错误场景。

## Common Pitfalls

### Pitfall 1: 草稿保存时机不当

**What goes wrong:** 每次 onChange 都写入 localStorage，输入时出现卡顿
**Why it happens:** localStorage 是同步操作，频繁写入阻塞主线程
**How to avoid:** 使用 use-local-storage-state（内置 debounce）或手动 debounce
**Warning signs:** 快速输入时 UI 卡顿、输入延迟

```tsx
// 错误做法
onChange={(e) => {
  setValue(e.target.value)
  localStorage.setItem('draft', e.target.value) // 每次 onChange 都写
}}

// 正确做法 - use-local-storage-state 内置处理
const [draft, setDraft] = useLocalStorageState('draft', { defaultValue: '' })
onChange={(e) => setDraft(e.target.value)} // 库内部已优化
```

### Pitfall 2: 终止生成后内容丢失

**What goes wrong:** 用户终止后，已生成的部分内容不显示
**Why it happens:** 终止逻辑清空了整个消息
**How to avoid:** 终止时标记 isStreaming=false，保留 content
**Warning signs:** 终止后消息消失或变空

```tsx
// 错误做法
const handleStop = () => {
  setMessages(msgs => msgs.filter(m => m.id !== streamingId)) // 删除了部分内容
}

// 正确做法
const handleStop = () => {
  updateStreamingMessage(streamingId, currentContent, true) // isComplete=true
  // 部分内容被保留，显示"已中断"标记
}
```

### Pitfall 3: 消息气泡最大宽度不限制

**What goes wrong:** 长消息占据整个屏幕宽度，阅读困难
**Why it happens:** 没有设置 max-width
**How to avoid:** 设置 max-w-[85%] 或 max-w-2xl
**Warning signs:** 宽屏显示器上消息过长

### Pitfall 4: Enter 模式切换不持久化

**What goes wrong:** 用户切换的 Enter 模式刷新后重置
**Why it happens:** 只存储在组件 state 中
**How to avoid:** 使用 localStorage 持久化
**Warning signs:** 用户抱怨每次刷新都要重新设置

### Pitfall 5: Toast 在流式响应期间不消失

**What goes wrong:** 发送消息的 loading toast 在 AI 响应期间一直显示
**Why it happens:** toast.promise 等待的 promise 没有 resolve
**How to avoid:** 发送消息的 promise 在服务器确认收到后立即 resolve，不等待 AI 响应完成
**Warning signs:** AI 已开始回复但 toast 仍显示 "Sending..."

## Code Examples

### 完整 ChatInput 集成示例

```tsx
// Source: Research synthesis
import { ChatContainer } from './ChatContainer'
import { ChatInput } from './ChatInput'
import { useStore, useConnection, connectStoreToManager, ConnectionManager } from '@control-claude-code/core'
import { useStopGeneration } from '../hooks/useStopGeneration'
import { ToastProvider, useMessageSender } from '../feedback'
import { useState, useEffect } from 'react'

export function ChatInterface() {
  const [manager, setManager] = useState<ConnectionManager | null>(null)

  // Store hooks
  const messages = useStore((s) => s.items)
  const streamingMessageId = useStore((s) => s.streamingMessageId)
  const addMessage = useStore((s) => s.addMessage)

  // 终止生成 hook
  const { requestStop, ConfirmDialogComponent } = useStopGeneration(manager!)

  // 消息发送
  const sendMessage = useMessageSender(async (msg: string) => {
    // 添加用户消息到 store
    addMessage({
      id: `user-${Date.now()}`,
      type: 'user',
      content: msg,
      timestamp: Date.now(),
    })

    // 发送到服务器
    manager?.send({
      type: 'user_message',
      payload: { message: msg },
    })
  })

  // 初始化连接
  useEffect(() => {
    const m = new ConnectionManager({
      baseUrl: 'ws://127.0.0.1:8080',
      sessionId: 'default-session',
    })
    connectStoreToManager(m)
    m.connect()
    setManager(m)

    return () => m.disconnect()
  }, [])

  const isStreaming = streamingMessageId !== null

  return (
    <div className="h-screen flex flex-col bg-white dark:bg-gray-900">
      <ToastProvider />

      {/* 网络状态 */}
      <div className="flex justify-end p-2">
        <NetworkStatus />
      </div>

      {/* 聊天容器 */}
      <div className="flex-1 overflow-hidden">
        <ChatContainer
          messages={messages}
          streamingMessageId={streamingMessageId}
          inputSlot={
            <ChatInput
              onSend={sendMessage}
              onStop={() => requestStop()}
              isStreaming={isStreaming}
            />
          }
        />
      </div>

      {/* 终止确认对话框 */}
      {ConfirmDialogComponent}
    </div>
  )
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 固定高度 textarea | react-textarea-autosize | 2020+ | 自适应内容，用户体验更好 |
| 手动 localStorage | use-local-storage-state | 2022+ | SSR 安全，错误回退，跨 tab 同步 |
| 自定义 toast | react-hot-toast | 2020+ | promise 支持，动画流畅 |
| document.execCommand | navigator.clipboard | 2022+ | 异步、权限友好 |
| 同步剪贴板 | Async Clipboard API | 2022+ | 不阻塞主线程 |

**Deprecated/outdated:**
- `document.execCommand('copy')`: 使用 navigator.clipboard.writeText()
- CSS `resize: both`: 使用 re-resizable 获取更好的控制
- 自定义 modal 实现: 使用 Radix UI 等无障碍库

## Open Questions

1. **后端 stop_generation 消息类型**
   - What we know: WebSocket 协议定义了 user_message、ai_response 等类型
   - What's unclear: 后端是否已实现 stop_generation 消息处理
   - Recommendation: 需要与后端确认协议，可能需要新增消息类型

2. **消息发送失败重试**
   - What we know: CONTEXT.md 提到"发送失败时显示 Toast + 重试按钮"
   - What's unclear: 重试是重发整个消息还是从断点继续
   - Recommendation: 实现简单的消息重发，不追求断点续传

3. **移动端键盘弹起处理**
   - What we know: CONTEXT.md 提到"移动端优化键盘弹起时的布局"
   - What's unclear: 具体实现方案（visualViewport API vs 其他）
   - Recommendation: 使用 visualViewport API 监听键盘高度，动态调整 inputSlot 位置

4. **消息排队机制**
   - What we know: CONTEXT.md 提到"AI 思考/回复时始终可输入，发送会排队"
   - What's unclear: 排队消息的 UI 表现和取消机制
   - Recommendation: 使用队列存储待发送消息，当前消息完成后自动发送下一条

## Sources

### Primary (HIGH confidence)
- Context7 `/websites/react-hot-toast` - Toast promise、配置、样式
- Context7 `/bokuweb/re-resizable` - resize 配置、方向控制、回调
- npm react-textarea-autosize@8.5.9 - 自动高度 textarea API
- npm use-local-storage-state@19.5.0 - localStorage hook API

### Secondary (MEDIUM confidence)
- AI SDK docs (ai-sdk.dev) - stopping-streams pattern、abort signal
- BlockNote docs - formatting toolbar pattern
- MUI Base TextareaAutosize - minRows/maxRows API

### Tertiary (LOW confidence)
- WebSearch "react chat input stop abort streaming" - 社区模式参考
- WebSearch "react textarea format toolbar" - 工具栏设计参考

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - react-textarea-autosize、react-hot-toast 都是成熟库，文档完善
- Architecture: HIGH - 基于现有 Phase 6 基础设施扩展，模式清晰
- Pitfalls: HIGH - 来自实际使用经验和官方文档警告

**Research date:** 2026-02-12
**Valid until:** 2026-03-12 (1 month - 核心库稳定，API 不太可能变化)
