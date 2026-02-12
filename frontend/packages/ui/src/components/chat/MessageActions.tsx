import { useState, useCallback } from 'react'
import toast from 'react-hot-toast'

export interface MessageActionsProps {
  content: string
  isAi?: boolean
  onRetry?: () => void
}

/**
 * Hover actions for message items - copy and retry buttons.
 * Appears on hover with opacity transition.
 */
export function MessageActions({ content, isAi, onRetry }: MessageActionsProps) {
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
    <div
      className="absolute -top-2 right-2 opacity-0 group-hover:opacity-100
                 flex items-center gap-1 bg-white dark:bg-gray-800 rounded-lg
                 shadow-md border border-gray-200 dark:border-gray-700 p-1
                 transition-opacity"
    >
      <button
        type="button"
        onClick={handleCopy}
        title="Copy message"
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-700
                   text-gray-500 dark:text-gray-400 transition-colors"
      >
        {copied ? (
          <CheckIcon className="w-4 h-4 text-green-500" />
        ) : (
          <CopyIcon className="w-4 h-4" />
        )}
      </button>

      {isAi && onRetry && (
        <button
          type="button"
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

/**
 * Copy icon - clipboard outline
 */
function CopyIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      strokeWidth={2}
    >
      <rect x={9} y={9} width={13} height={13} rx={2} ry={2} />
      <path d="M5 15H4a2 2 0 01-2-2V4a2 2 0 012-2h9a2 2 0 012 2v1" />
    </svg>
  )
}

/**
 * Check icon - confirmation symbol
 */
function CheckIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      strokeWidth={2}
    >
      <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
    </svg>
  )
}

/**
 * Refresh icon - retry/regenerate symbol
 */
function RefreshIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      strokeWidth={2}
    >
      <path
        strokeLinecap="round"
        strokeLinejoin="round"
        d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
      />
    </svg>
  )
}
