import { useMemo, memo, type ComponentProps } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import rehypeRaw from 'rehype-raw'
import { MathJax } from 'better-react-mathjax'
import { CodeBlock } from './CodeBlock'

export interface StreamingMarkdownRendererProps {
  /** Markdown content to render */
  content: string
  /** Whether the content is still being streamed */
  isStreaming?: boolean
  /** Additional CSS class names */
  className?: string
}

/**
 * Streaming markdown renderer using react-markdown with MathJax support.
 *
 * Features:
 * - Block-level memoization to prevent re-rendering completed content
 * - Streaming cursor indicator when isStreaming=true
 * - GFM extensions (tables, task lists, strikethrough)
 * - Shiki-based syntax highlighting for code blocks
 * - MathJax for math formula rendering (supports complex LaTeX)
 * - Copy button on code blocks
 * - Links open in new tab
 *
 * IMPORTANT: This component requires MathJaxContext to be set up at the app root level.
 * The consuming app should wrap its root with:
 *   import { MathJaxContext } from 'better-react-mathjax'
 *   <MathJaxContext>
 *     <App />
 *   </MathJaxContext>
 */
export function StreamingMarkdownRenderer({
  content,
  isStreaming = false,
  className,
}: StreamingMarkdownRendererProps) {
  // Split content into completed blocks and streaming tail
  const { completedBlocks, streamingTail } = useMemo(() => {
    return splitContentForStreaming(content)
  }, [content])

  return (
    <MathJax>
      <div className={`markdown-content ${className ?? ''}`}>
        {/* Completed blocks - memoized, won't re-render */}
        {completedBlocks.map((block, index) => (
          <MemoizedBlock
            key={`block-${index}`}
            content={block}
          />
        ))}

        {/* Currently streaming block */}
        {streamingTail && (
          <div className="relative">
            <MemoizedBlock content={streamingTail} />
            {/* Streaming cursor indicator */}
            {isStreaming && (
              <span className="inline-block w-0.5 h-5 bg-blue-500 ml-0.5 animate-pulse align-bottom" />
            )}
          </div>
        )}
      </div>
    </MathJax>
  )
}

/**
 * Memoized block to prevent re-rendering completed content.
 * Only re-renders when content changes.
 *
 * Note: MathJax component at parent level handles math typesetting.
 * remarkMath plugin parses $...$ and $$...$$ syntax into math elements.
 * MathJax then typesets these elements on render.
 */
const MemoizedBlock = memo(function MemoizedBlock({
  content,
}: {
  content: string
}) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm, remarkMath]}
      rehypePlugins={[rehypeRaw]}
      components={markdownComponents}
      // Links open in new tab
      linkTarget="_blank"
      rel="noopener noreferrer"
    >
      {content}
    </ReactMarkdown>
  )
})

/**
 * Custom components for react-markdown.
 */
const markdownComponents: ComponentProps<typeof ReactMarkdown>['components'] = {
  // Code blocks with Shiki highlighting
  code({ className, children, ...props }) {
    const match = /language-(\w+)/.exec(className || '')
    const language = match ? match[1] : 'text'
    const codeString = String(children).replace(/\n$/, '')

    // Inline code - detect by checking if there's no className and text is short
    // or if it doesn't look like a block code
    const isInline = !className && typeof children === 'string' && !children.includes('\n')

    if (isInline) {
      return (
        <code
          className="bg-gray-100 dark:bg-gray-800 px-1.5 py-0.5 rounded text-sm
            text-pink-600 dark:text-pink-400"
          {...props}
        >
          {children}
        </code>
      )
    }

    // Block code with Shiki highlighting
    return <CodeBlock code={codeString} language={language} />
  },

  // Pre tag - override to remove default styling
  pre({ children }) {
    return <>{children}</>
  },

  // Links open in new tab with external indicator
  a({ href, children, ...props }) {
    const isExternal = href?.startsWith('http')
    return (
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        className="text-blue-600 dark:text-blue-400 hover:underline"
        {...props}
      >
        {children}
        {isExternal && <span className="text-xs opacity-60"> ↗</span>}
      </a>
    )
  },

  // Tables with proper styling
  table({ children }) {
    return (
      <div className="overflow-x-auto my-4">
        <table className="min-w-full border-collapse">{children}</table>
      </div>
    )
  },

  th({ children }) {
    return (
      <th className="bg-gray-50 dark:bg-gray-800 font-semibold text-left
        px-3 py-2 border-b border-gray-200 dark:border-gray-700">
        {children}
      </th>
    )
  },

  td({ children }) {
    return (
      <td className="px-3 py-2 border-b border-gray-100 dark:border-gray-800">
        {children}
      </td>
    )
  },

  // Blockquotes with left border
  blockquote({ children }) {
    return (
      <blockquote className="border-l-4 border-blue-500 pl-4 italic
        text-gray-600 dark:text-gray-400 my-4">
        {children}
      </blockquote>
    )
  },
}

/**
 * Split content into completed blocks and streaming tail.
 *
 * Strategy:
 * - Completed blocks end with double newline (paragraph boundary)
 * - The last incomplete block becomes the streaming tail
 */
function splitContentForStreaming(content: string): {
  completedBlocks: string[]
  streamingTail: string
} {
  // If content is empty, return empty arrays
  if (!content.trim()) {
    return { completedBlocks: [], streamingTail: '' }
  }

  // Split on paragraph boundaries (double newlines)
  const blocks = content.split(/\n\n+/)

  // If only one block, it's the streaming tail
  if (blocks.length <= 1) {
    return { completedBlocks: [], streamingTail: content }
  }

  // All but last block are "completed"
  const completedBlocks = blocks.slice(0, -1)
  const streamingTail = blocks[blocks.length - 1]

  // Filter out empty blocks
  const nonEmptyBlocks = completedBlocks.filter(b => b.trim())

  return {
    completedBlocks: nonEmptyBlocks,
    streamingTail,
  }
}
