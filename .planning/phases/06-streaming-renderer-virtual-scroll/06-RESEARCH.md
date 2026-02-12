# Phase 6: Streaming Renderer & Virtual Scroll - Research

**Researched:** 2026-02-12
**Domain:** React streaming Markdown rendering + virtual scrolling for chat UI
**Confidence:** HIGH

## Summary

本阶段研究如何实现流式增量 Markdown 渲染和虚拟滚动，核心挑战是：

1. **流式渲染**：AI 流式输出时增量渲染 Markdown，不重新解析已完成内容
2. **虚拟滚动**：500+ 消息保持 60fps 滚动流畅度
3. **自动滚动**：用户滚动行为与自动滚动的智能交互

关键发现：Vercel 的 **Streamdown** 库是专门为 AI 流式内容设计的 react-markdown 替代品，内置了不完整 Markdown 处理、流式动画指示器、以及块级 memoization。结合 **use-stick-to-bottom** 或 **React Virtuoso** 可以完美实现聊天界面的滚动需求。

**Primary recommendation:** 使用 Streamdown（含 code/math/mermaid 插件）处理流式 Markdown，配合 use-stick-to-bottom 实现智能粘底滚动。如果需要虚拟化长列表，考虑 React Virtuoso 的 VirtuosoMessageList 组件。

## Standard Stack

### Core - 流式 Markdown 渲染
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| streamdown | latest | AI 流式 Markdown 渲染 | Vercel 官方，专为 AI 流式设计，内置不完整块处理 |
| @streamdown/code | latest | 代码块插件 | 内置 Shiki 高亮、复制按钮、语言标签 |
| @streamdown/math | latest | 数学公式插件 | KaTeX 支持，$ 和 $$ 语法 |
| @streamdown/mermaid | latest | Mermaid 图表插件 | 流程图、时序图等 |

### Core - 虚拟滚动与自动滚动
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| use-stick-to-bottom | latest | 智能粘底滚动 hook | StackBlitz 出品，专为聊天设计，支持用户逃逸检测 |
| react-virtuoso | ^4.x | 虚拟列表（备选） | 内置 followOutput、VirtuosoMessageList 专门用于聊天 |

### Supporting - Markdown 扩展
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| remend | latest | 不完整 Markdown 修复 | Streamdown 内置使用，可独立使用 |
| remark-gfm | ^4.x | GFM 扩展 | 如果不用 Streamdown，需要手动添加 |
| rehype-katex | ^7.x | KaTeX 渲染 | 如果不用 @streamdown/math |
| katex | ^0.16.x | LaTeX 渲染引擎 | 数学公式支持 |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Streamdown | react-markdown + 自定义流式处理 | Streamdown 已解决不完整块、memoization、动画等问题 |
| use-stick-to-bottom | TanStack Virtual + 自定义逻辑 | TanStack 无内置粘底逻辑，需要大量自定义代码 |
| React Virtuoso | TanStack Virtual | Virtuoso 有 VirtuosoMessageList 专门针对聊天，followOutput 开箱即用 |
| Shiki | react-syntax-highlighter | Shiki 使用 TextMate 语法，高亮更准确，Streamdown 内置支持 |

**Installation:**
```bash
# Streamdown 核心
npm install streamdown @streamdown/code @streamdown/math

# 智能粘底滚动
npm install use-stick-to-bottom

# KaTeX 样式（数学公式需要）
npm install katex
# 在入口文件导入: import 'katex/dist/katex.min.css'

# 如果需要虚拟化长列表
npm install react-virtuoso

# 如果不用 Streamdown，手动配置 react-markdown
npm install react-markdown remark-gfm remark-math rehype-katex shiki @shikijs/rehype
```

## Architecture Patterns

### Recommended Project Structure
```
frontend/packages/ui/src/
├── components/
│   ├── chat/
│   │   ├── ChatContainer.tsx        # 主聊天容器，包含 StickToBottom
│   │   ├── MessageList.tsx          # 消息列表（可选虚拟化）
│   │   ├── MessageItem.tsx          # 单条消息渲染
│   │   ├── StreamingMessage.tsx     # 流式消息渲染器（使用 Streamdown）
│   │   ├── ScrollToBottom.tsx       # "跳转到底部" 浮动按钮
│   │   └── index.ts
│   └── markdown/
│       ├── MarkdownRenderer.tsx     # Streamdown 封装组件
│       ├── CodeBlock.tsx            # 自定义代码块（如需要）
│       └── index.ts
├── hooks/
│   ├── useAutoScroll.ts             # 滚动状态管理 hook
│   └── useStreamingContent.ts       # 流式内容处理 hook
└── styles/
    └── markdown.css                 # Markdown 样式覆盖
```

### Pattern 1: Streamdown 流式消息渲染

**What:** 使用 Streamdown 组件渲染流式 AI 响应，自动处理不完整 Markdown
**When to use:** AI 流式输出场景，需要增量渲染 Markdown

**Example:**
```tsx
// Source: Context7 - /vercel/streamdown
import { Streamdown } from 'streamdown';
import { code } from '@streamdown/code';
import { math } from '@streamdown/math';
import { mermaid } from '@streamdown/mermaid';
import 'katex/dist/katex.min.css';

interface StreamingMessageProps {
  content: string;
  isStreaming: boolean;
}

export function StreamingMessage({ content, isStreaming }: StreamingMessageProps) {
  return (
    <Streamdown
      plugins={{ code, math, mermaid }}
      isAnimating={isStreaming}
      caret="block"                    // 流式时显示光标 ▋
      mode="streaming"
      parseIncompleteMarkdown={true}   // 使用 remend 处理不完整语法
      shikiTheme={['github-light', 'github-dark']}
      controls={{
        table: true,                   // 表格排序/过滤
        code: true,                    // 代码块复制按钮
        mermaid: {
          download: true,
          copy: true,
          fullscreen: true,
          panZoom: true,
        },
      }}
      className="prose dark:prose-invert max-w-none"
    >
      {content}
    </Streamdown>
  );
}
```

### Pattern 2: remend 不完整 Markdown 处理

**What:** remend 自动补全不完整的 Markdown 语法
**When to use:** 流式输出时遇到未闭合的语法（如 `**bold` 或 ```code）

**Example:**
```typescript
// Source: Context7 - /vercel/streamdown (remend package)
import remend from 'remend';

// 不完整粗体 -> 自动补全
const partialBold = 'This is **bold text';
const completedBold = remend(partialBold);
// Result: "This is **bold text**"

// 不完整链接 -> 占位符 URL
const partialLink = 'Check out [this link](https://exampl';
const completedLink = remend(partialLink);
// Result: "Check out [this link](streamdown:incomplete-link)"

// 不完整代码块 -> 自动闭合
const partialCode = 'Here is `some code';
const completedCode = remend(partialCode);
// Result: "Here is `some code`"

// 自定义配置
const customCompleted = remend(partialBold, {
  links: false,        // 禁用链接补全
  katex: false,        // 禁用 KaTeX 补全
  bold: true,
  italic: true,
  linkMode: 'text-only', // 链接只显示文本，不添加占位符
});
```

### Pattern 3: use-stick-to-bottom 智能粘底

**What:** 使用 use-stick-to-bottom 实现聊天界面的智能粘底滚动
**When to use:** 聊天界面需要自动滚动，但尊重用户手动滚动

**Example:**
```tsx
// Source: Context7 - /stackblitz-labs/use-stick-to-bottom
import { StickToBottom, useStickToBottomContext } from 'use-stick-to-bottom';

function ChatContainer() {
  return (
    <StickToBottom
      className="h-screen flex flex-col"
      resize="smooth"    // 内容大小变化时平滑滚动
      initial="smooth"   // 初始加载时平滑滚动
    >
      <StickToBottom.Content className="flex-1 flex flex-col gap-4 p-4">
        {messages.map((message) => (
          <MessageItem key={message.id} message={message} />
        ))}
      </StickToBottom.Content>

      <ScrollToBottomButton />
      <ChatInput />
    </StickToBottom>
  );
}

function ScrollToBottomButton() {
  const { isAtBottom, scrollToBottom, escapedFromLock } = useStickToBottomContext();

  // 用户在底部时隐藏，或用户手动滚离后保持隐藏
  if (isAtBottom) return null;

  return (
    <button
      onClick={() => scrollToBottom({ animation: 'smooth' })}
      className="fixed bottom-24 right-4 bg-blue-500 text-white px-4 py-2 rounded-full shadow-lg"
    >
      Jump to Bottom
    </button>
  );
}

function ChatInput() {
  const { scrollToBottom, isAtBottom } = useStickToBottomContext();

  const handleSend = (message: string) => {
    // 发送消息后滚动到底部
    scrollToBottom({
      animation: 'smooth',
      wait: 100, // 等待 DOM 更新
    });
  };

  return <input ... />;
}
```

### Pattern 4: 流式响应时强制跟随

**What:** AI 流式输出时强制滚动跟随，忽略用户逃逸
**When to use:** 确保用户看到 AI 正在生成的内容

**Example:**
```tsx
// Source: Context7 - /stackblitz-labs/use-stick-to-bottom
function StreamingResponse() {
  const { scrollToBottom, isAtBottom } = useStickToBottomContext();
  const [response, setResponse] = useState('');
  const [isStreaming, setIsStreaming] = useState(false);

  const streamResponse = async () => {
    setIsStreaming(true);

    // 流式期间忽略用户逃逸，强制跟随
    const scrollPromise = scrollToBottom({
      animation: { damping: 0.9, stiffness: 0.03, mass: 1 },
      ignoreEscapes: true,  // 忽略用户滚动
      duration: 3000,       // 持续跟随 3 秒
    });

    // 模拟流式输出
    for (let i = 0; i < fullText.length; i++) {
      await new Promise(resolve => setTimeout(resolve, 50));
      setResponse(fullText.slice(0, i + 1));
    }

    setIsStreaming(false);
    const reachedBottom = await scrollPromise;
  };
}
```

### Pattern 5: React Virtuoso 虚拟化消息列表

**What:** 使用 VirtuosoMessageList 实现虚拟化的聊天消息列表
**When to use:** 消息数量超过 500 条，需要保持 60fps 滚动

**Example:**
```tsx
// Source: Context7 - /petyosi/react-virtuoso
import { Virtuoso, VirtuosoMessageList } from 'react-virtuoso';

// 简单版本：使用 Virtuoso + followOutput
function SimpleChatList({ messages }) {
  return (
    <Virtuoso
      style={{ height: '100%' }}
      data={messages}
      followOutput="smooth"              // 自动滚动到底部
      initialTopMostItemIndex={messages.length - 1}  // 初始显示最新
      itemContent={(index, message) => (
        <MessageItem message={message} />
      )}
    />
  );
}

// 完整版本：VirtuosoMessageList + 条件滚动
function ChatMessageList({ messages, setMessages }) {
  const [autoScroll, setAutoScroll] = useState(true);

  return (
    <VirtuosoMessageList
      data={messages}
      context={{ currentUser }}
      components={{
        ItemContent: ({ data }) => <MessageItem message={data} />,
      }}
      scrollModifier={
        autoScroll
          ? {
              type: 'auto-scroll-to-bottom',
              autoScroll: ({ atBottom, scrollInProgress }) => {
                if (atBottom || scrollInProgress) {
                  return 'smooth';
                }
                return false; // 用户滚离后停止自动滚动
              },
            }
          : undefined
      }
    />
  );
}

// 性能优化：固定/默认高度提示
function OptimizedChatList({ messages }) {
  return (
    <Virtuoso
      data={messages}
      defaultItemHeight={80}       // 提示默认高度，优化测量
      overscan={5}                 // 视口外预渲染 5 条
      followOutput={(isAtBottom) => isAtBottom ? 'smooth' : false}
      itemContent={(index, message) => <MessageItem message={message} />}
    />
  );
}
```

### Pattern 6: Streamdown Memoization 优化

**What:** 利用 Streamdown 的块级 memoization 优化流式渲染性能
**When to use:** 长内容流式渲染，避免重复渲染已完成块

**Example:**
```tsx
// Source: Context7 - /vercel/streamdown
// Streamdown 自动实现了多层 memoization：

// 1. 组件级：React.memo 包装，只在 children/shikiTheme/isAnimating 变化时重渲染
// 2. 块级：每个 Markdown 块独立 memoize，已完成的块不会重新解析

function ChatMessages({ messages, streamingId }) {
  return (
    <>
      {messages.map((message) => (
        <div key={message.id}>
          <Streamdown
            isAnimating={message.id === streamingId}
            caret={message.id === streamingId ? 'block' : undefined}
          >
            {message.content}
          </Streamdown>
        </div>
      ))}
    </>
  );
}

// 流式时只有当前消息会重新渲染
// 历史消息因为 isAnimating=false 且 content 不变，不会重渲染
```

### Anti-Patterns to Avoid

- **每次流式更新都重新渲染整个消息列表**：使用 memoization 或虚拟化隔离更新
- **scrollIntoView 在流式输出时频繁调用**：会导致滚动抖动，应使用 smooth 动画或批量处理
- **虚拟列表中 key 使用数组索引**：消息插入/删除时会破坏虚拟化，应使用稳定 ID
- **忽略用户滚动逃逸**：强制滚动会打断用户浏览历史，应尊重用户意图
- **固定高度虚拟列表用于动态内容**：导致内容截断或空白，应使用动态高度测量

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| 流式 Markdown 渲染 | react-markdown + 手动追加 | Streamdown | 不完整块处理、memoization、动画都已内置 |
| 不完整语法补全 | 正则匹配 + 字符串拼接 | remend | 已处理所有边界情况（嵌套、转义等） |
| 自动滚动到底部 | useEffect + scrollIntoView | use-stick-to-bottom | 用户逃逸检测、resize 处理、平滑动画 |
| 虚拟滚动列表 | 自实现位置计算 | React Virtuoso / TanStack Virtual | 动态高度测量、回收复用、滚动恢复 |
| 代码语法高亮 | Prism/Highlight.js 手动调用 | @streamdown/code (Shiki) | 已集成到 Markdown 管道，支持双主题 |
| 数学公式渲染 | MathJax API 调用 | @streamdown/math (KaTeX) | 流式安全、错误处理、样式隔离 |

**Key insight:** Streamdown 是 Vercel 专门为 AI 聊天设计的，它解决了流式渲染的所有难题。不要重新发明轮子。

## Common Pitfalls

### Pitfall 1: 流式输出时频繁触发滚动

**What goes wrong:** 每次内容更新都调用 scrollIntoView，导致滚动抖动或卡顿
**Why it happens:** 流式输出频率高（50-100ms），频繁 DOM 操作导致性能问题
**How to avoid:** 使用 use-stick-to-bottom 的 ignoreEscapes + duration 或 React Virtuoso 的 followOutput
**Warning signs:** 滚动条跳动、CPU 占用高、滚动不流畅

### Pitfall 2: 用户滚动与自动滚动冲突

**What goes wrong:** 用户浏览历史消息时被强制滚动回底部
**Why it happens:** 没有检测用户滚动行为，持续执行自动滚动
**How to avoid:**
- use-stick-to-bottom: 检查 escapedFromLock 状态
- Virtuoso: followOutput 回调检查 isAtBottom 参数
**Warning signs:** 用户投诉"无法查看历史消息"

```tsx
// 正确做法
const { escapedFromLock, isAtBottom } = useStickToBottomContext();

useEffect(() => {
  if (escapedFromLock) {
    // 用户已逃逸，停止自动滚动
    setAutoScrollEnabled(false);
  }
}, [escapedFromLock]);
```

### Pitfall 3: 不完整 Markdown 导致渲染错误

**What goes wrong:** 流式输出 `**bold` 时显示原始文本或报错
**Why it happens:** 标准 Markdown 解析器期望完整语法
**How to avoid:** 使用 Streamdown 的 parseIncompleteMarkdown=true（默认）或手动调用 remend
**Warning signs:** 流式时显示 `**未闭合的粗体` 而不是渲染

### Pitfall 4: 虚拟列表高度测量不准确

**What goes wrong:** 滚动位置跳跃、内容重叠或空白
**Why it happens:** 动态内容高度估算偏差大
**How to avoid:**
- React Virtuoso: 不设置 fixedItemHeight，让其自动测量
- TanStack Virtual: 使用 measureElement 回调
- 提供合理的 estimateSize / defaultItemHeight 作为初始值
**Warning signs:** 滚动时出现空白区域或内容跳动

### Pitfall 5: 流式动画指示器不消失

**What goes wrong:** AI 输出完成后光标仍在闪烁
**Why it happens:** isAnimating 状态没有正确同步
**How to avoid:** 确保流式结束时设置 isAnimating=false
**Warning signs:** 完成的消息仍有闪烁光标

```tsx
<Streamdown
  isAnimating={isStreaming && message.id === streamingMessageId}
  caret={message.id === streamingMessageId ? 'block' : undefined}
>
  {message.content}
</Streamdown>
```

## Code Examples

### 完整聊天容器组件

```tsx
// Source: Research synthesis + Context7 patterns
import { StickToBottom, useStickToBottomContext } from 'use-stick-to-bottom';
import { Streamdown } from 'streamdown';
import { code, math, mermaid } from 'streamdown';
import 'katex/dist/katex.min.css';

interface Message {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp: number;
  isStreaming?: boolean;
}

export function ChatContainer({ messages, streamingId }: {
  messages: Message[];
  streamingId: string | null;
}) {
  return (
    <StickToBottom
      className="h-full flex flex-col"
      resize="smooth"
      initial="smooth"
    >
      <StickToBottom.Content className="flex-1 overflow-y-auto p-4 space-y-4">
        {messages.map((message) => (
          <MessageItem
            key={message.id}
            message={message}
            isStreaming={message.id === streamingId}
          />
        ))}
      </StickToBottom.Content>

      <ScrollToBottomButton />
    </StickToBottom>
  );
}

function MessageItem({ message, isStreaming }: {
  message: Message;
  isStreaming: boolean;
}) {
  return (
    <div className={`flex ${message.role === 'user' ? 'justify-end' : 'justify-start'}`}>
      <div className={`max-w-2xl rounded-lg p-4 ${
        message.role === 'user'
          ? 'bg-blue-500 text-white'
          : 'bg-gray-100 dark:bg-gray-800'
      }`}>
        <Streamdown
          plugins={{ code, math, mermaid }}
          isAnimating={isStreaming}
          caret={isStreaming ? 'block' : undefined}
          parseIncompleteMarkdown={true}
          shikiTheme={['github-light', 'github-dark']}
          controls={{ code: true }}
          className={message.role === 'user' ? 'prose-invert' : 'prose dark:prose-invert'}
        >
          {message.content}
        </Streamdown>
      </div>
    </div>
  );
}

function ScrollToBottomButton() {
  const { isAtBottom, scrollToBottom, state } = useStickToBottomContext();

  if (isAtBottom) return null;

  return (
    <button
      onClick={() => scrollToBottom({ animation: 'smooth' })}
      className="absolute bottom-20 right-4 bg-blue-500 hover:bg-blue-600
                 text-white px-4 py-2 rounded-full shadow-lg
                 flex items-center gap-2 transition-colors"
    >
      <span>New messages</span>
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 14l-7 7m0 0l-7-7m7 7V3" />
      </svg>
    </button>
  );
}
```

### Zustand Store 集成流式消息

```tsx
// Source: Phase 5 store + streaming integration
import { useEffect } from 'react';
import { useStore, useMessages, useConnection } from '@control-claude-code/core';
import { StickToBottom, useStickToBottomContext } from 'use-stick-to-bottom';

export function useChatScroll() {
  const { streamingMessageId } = useMessages();
  const { scrollToBottom } = useStickToBottomContext();

  // 流式消息更新时自动滚动
  useEffect(() => {
    if (streamingMessageId) {
      scrollToBottom({
        animation: 'smooth',
        ignoreEscapes: false, // 尊重用户逃逸
      });
    }
  }, [streamingMessageId, scrollToBottom]);
}

export function ChatWithStore() {
  const { items, streamingMessageId } = useMessages();

  return (
    <StickToBottom className="h-full">
      <StickToBottom.Content>
        {items.map((message) => (
          <MessageItem
            key={message.id}
            message={message}
            isStreaming={message.messageId === streamingMessageId}
          />
        ))}
      </StickToBottom.Content>
    </StickToBottom>
  );
}
```

### 超长消息折叠

```tsx
// Source: CONTEXT.md 要求 - 超长代码块显示"展开更多"
import { useState, useRef, useEffect } from 'react';

const MAX_HEIGHT = 400; // 最大高度 px

function CollapsibleMessage({ content }: { content: string }) {
  const [isExpanded, setIsExpanded] = useState(false);
  const [needsCollapse, setNeedsCollapse] = useState(false);
  const contentRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (contentRef.current) {
      setNeedsCollapse(contentRef.current.scrollHeight > MAX_HEIGHT);
    }
  }, [content]);

  return (
    <div className="relative">
      <div
        ref={contentRef}
        className={`overflow-hidden transition-all ${!isExpanded && needsCollapse ? 'max-h-[400px]' : ''}`}
      >
        <Streamdown>{content}</Streamdown>
      </div>

      {needsCollapse && !isExpanded && (
        <div className="absolute bottom-0 left-0 right-0 h-20
                        bg-gradient-to-t from-white dark:from-gray-800 to-transparent
                        flex items-end justify-center pb-2">
          <button
            onClick={() => setIsExpanded(true)}
            className="text-blue-500 hover:text-blue-600 text-sm"
          >
            Show more...
          </button>
        </div>
      )}

      {isExpanded && needsCollapse && (
        <button
          onClick={() => setIsExpanded(false)}
          className="text-blue-500 hover:text-blue-600 text-sm mt-2"
        >
          Show less
        </button>
      )}
    </div>
  );
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| react-markdown + 手动流式处理 | Streamdown | 2025 | 不完整块、memoization、动画内置 |
| scrollIntoView 频繁调用 | use-stick-to-bottom hook | 2024-2025 | 用户逃逸检测、平滑动画、resize 安全 |
| react-window 固定高度 | React Virtuoso 动态高度 | 2023-2024 | 聊天消息无需估算高度 |
| Prism.js 语法高亮 | Shiki (TextMate grammar) | 2023-2024 | VS Code 同款，高亮更准确 |
| MathJax 同步渲染 | KaTeX 异步渲染 | 2022-2023 | 性能更好，流式友好 |

**Deprecated/outdated:**
- `react-markdown` for streaming: 不处理不完整语法，每次更新全量重渲染
- `scrollIntoView` in streaming: 抖动严重，不尊重用户意图
- `react-window` for chat: 固定高度不适合动态内容
- `Prism.js` for code highlighting: TextMate grammar (Shiki) 更准确

## Open Questions

1. **Streamdown vs react-markdown + 自定义处理**
   - What we know: CONTEXT.md 锁定 react-markdown + Shiki
   - What's unclear: 是否应改用 Streamdown（专门为 AI 流式设计）
   - Recommendation: Streamdown 是 react-markdown 的 drop-in 替代，建议评估迁移成本。如果坚持用 react-markdown，需要实现类似 remend 的不完整语法处理。

2. **use-stick-to-bottom vs React Virtuoso**
   - What we know: use-stick-to-bottom 更轻量，Virtuoso 有虚拟化
   - What's unclear: 500+ 消息是否必须虚拟化
   - Recommendation: 先用 use-stick-to-bottom 实现基础功能，性能测试后再决定是否需要 Virtuoso 虚拟化。

3. **冻结机制粒度**
   - What we know: CONTEXT.md 提到"冻结已完成内容"
   - What's unclear: 是消息级冻结还是块级冻结
   - Recommendation: Streamdown 已实现块级 memoization，无需额外实现。如果用 react-markdown，考虑消息级 React.memo。

4. **动态高度初始估算**
   - What we know: 短消息固定高度，长消息动态测量
   - What's unclear: 阈值如何设定（多少字符算"短消息"）
   - Recommendation: 100 字符以下使用固定高度 ~60px，以上动态测量。

## Sources

### Primary (HIGH confidence)
- Context7 `/vercel/streamdown` - 流式 Markdown 渲染、plugins、remend、memoization
- Context7 `/stackblitz-labs/use-stick-to-bottom` - 智能粘底滚动、用户逃逸、动画配置
- Context7 `/petyosi/react-virtuoso` - VirtuosoMessageList、followOutput、动态高度
- Context7 `/websites/tanstack_virtual` - 虚拟滚动 API、scrollToIndex
- Context7 `/shikijs/shiki` - 语法高亮、rehype 集成

### Secondary (MEDIUM confidence)
- Exa search "react virtual scroll chat messages auto scroll" - 2025-2026 最佳实践
- GitHub TanStack/virtual #1093 - Auto-scroll to bottom feature request discussion
- Blog LogRocket - TanStack Virtual tutorial

### Tertiary (LOW confidence)
- npm package pages (use-auto-scroller, use-stick-to-bottom alternatives)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Streamdown 和 use-stick-to-bottom 都是 2025 年专门为 AI 聊天设计的新库，文档完善
- Architecture: HIGH - Vercel AI SDK、StackBlitz 等都在使用这些模式
- Pitfalls: HIGH - 来自官方文档和实际 issue 讨论

**Research date:** 2026-02-12
**Valid until:** 2026-03-12 (1 month - Streamdown 是新库，可能有 API 变化)
