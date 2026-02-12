import { useEffect, useState, useRef, useCallback, memo } from 'react'
import { codeToHtml, type BundledLanguage } from 'shiki'

export interface CodeBlockProps {
  /** Code content to highlight */
  code: string
  /** Programming language for syntax highlighting */
  language?: string
  /** Whether to show line numbers (default: false) */
  showLineNumbers?: boolean
  /** Additional CSS classes */
  className?: string
}

/**
 * Shiki-highlighted code block with copy button.
 *
 * Features:
 * - Dual-theme support (light/dark via CSS variables)
 * - Copy button in top-right corner
 * - Optional line numbers
 * - Lazy-loaded highlighter for performance
 */
export const CodeBlock = memo(function CodeBlock({
  code,
  language = 'text',
  showLineNumbers = false,
  className,
}: CodeBlockProps) {
  const [html, setHtml] = useState<string>('')
  const [copied, setCopied] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)

  // Highlight code with Shiki
  useEffect(() => {
    let cancelled = false

    async function highlight() {
      try {
        const highlighted = await codeToHtml(code, {
          lang: language as BundledLanguage,
          themes: {
            light: 'github-light',
            dark: 'github-dark',
          },
          defaultColor: false,
        })

        if (!cancelled) {
          setHtml(highlighted)
        }
      } catch (error) {
        // Fallback to plain text if language not supported
        if (!cancelled) {
          setHtml(`<pre class="shiki"><code>${escapeHtml(code)}</code></pre>`)
        }
      }
    }

    highlight()

    return () => {
      cancelled = true
    }
  }, [code, language])

  // Copy to clipboard
  const handleCopy = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch (error) {
      console.error('Failed to copy:', error)
    }
  }, [code])

  return (
    <div
      ref={containerRef}
      className={`relative group rounded-lg overflow-hidden ${className ?? ''}`}
    >
      {/* Language badge */}
      {language !== 'text' && (
        <span className="absolute top-2 left-3 text-xs text-gray-400 dark:text-gray-500 font-mono">
          {language}
        </span>
      )}

      {/* Copy button */}
      <button
        onClick={handleCopy}
        className="absolute top-2 right-2 px-2 py-1 text-xs
          bg-gray-700 dark:bg-gray-600 hover:bg-gray-600 dark:hover:bg-gray-500
          text-gray-200 rounded opacity-0 group-hover:opacity-100
          transition-opacity duration-200"
        title={copied ? 'Copied!' : 'Copy code'}
      >
        {copied ? 'Copied!' : 'Copy'}
      </button>

      {/* Highlighted code */}
      <div
        className={`shiki-container text-sm leading-relaxed overflow-x-auto
          ${showLineNumbers ? 'with-line-numbers' : ''}`}
        dangerouslySetInnerHTML={{ __html: html }}
      />
    </div>
  )
})

// Escape HTML for fallback rendering
function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;')
}
