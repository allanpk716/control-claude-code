export type MessageSendStatus = 'sending' | 'sent' | 'failed'

export interface MessageStatusProps {
  status: MessageSendStatus
  timestamp: number
  isUser: boolean
}

/**
 * Displays message status indicator: sending animation, failed error, or timestamp.
 */
export function MessageStatus({ status, timestamp, isUser }: MessageStatusProps) {
  if (status === 'sending') {
    return (
      <span className="text-xs animate-pulse flex items-center gap-1">
        <span className="w-1.5 h-1.5 rounded-full bg-current animate-bounce" />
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
    <span className={`text-xs ${
      isUser ? 'text-blue-100' : 'text-gray-400 dark:text-gray-500'
    }`}>
      {formatTimestamp(timestamp)}
    </span>
  )
}

/**
 * Format timestamp to human-readable string.
 */
function formatTimestamp(timestamp: number): string {
  const date = new Date(timestamp)
  const now = new Date()
  const isToday = date.toDateString() === now.toDateString()

  if (isToday) {
    return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }

  return date.toLocaleDateString([], {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/**
 * Simple exclamation icon for failed status.
 */
function ExclamationIcon({ className }: { className?: string }) {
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
        d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
      />
    </svg>
  )
}
