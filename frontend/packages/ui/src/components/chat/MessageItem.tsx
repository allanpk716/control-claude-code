import { StreamingMarkdownRenderer } from '../markdown'
import { CollapsibleMessage } from './CollapsibleMessage'

export interface Message {
  id: string
  type: 'user' | 'ai' | 'system'
  content: string
  timestamp: number
  isStreaming?: boolean
  messageId?: string
}

export interface MessageItemProps {
  /** Message data */
  message: Message
  /** Whether this message is currently being streamed */
  isStreaming?: boolean
  /** Additional CSS classes */
  className?: string
}

/**
 * Individual message item in the chat list.
 *
 * Renders user, AI, and system messages with appropriate styling.
 * Uses StreamingMarkdownRenderer for markdown content.
 * Wraps long content in CollapsibleMessage.
 */
export function MessageItem({
  message,
  isStreaming = false,
  className,
}: MessageItemProps) {
  const isUser = message.type === 'user'
  const isSystem = message.type === 'system'

  // System messages get muted styling
  if (isSystem) {
    return (
      <div className={`text-center py-2 ${className ?? ''}`}>
        <span className="text-sm text-gray-500 dark:text-gray-400 italic">
          {message.content}
        </span>
      </div>
    )
  }

  return (
    <div
      className={`flex ${isUser ? 'justify-end' : 'justify-start'} ${className ?? ''}`}
    >
      <div
        className={`max-w-[85%] md:max-w-[75%] rounded-2xl px-4 py-3 ${
          isUser
            ? 'bg-blue-500 text-white rounded-br-md'
            : 'bg-gray-100 dark:bg-gray-800 text-gray-900 dark:text-gray-100 rounded-bl-md'
        }`}
      >
        {/* Message content with markdown rendering */}
        <CollapsibleMessage>
          <StreamingMarkdownRenderer
            content={message.content}
            isStreaming={isStreaming}
            className={isUser ? 'prose-invert' : ''}
          />
        </CollapsibleMessage>

        {/* Timestamp */}
        <div
          className={`text-xs mt-1 ${
            isUser
              ? 'text-blue-100'
              : 'text-gray-400 dark:text-gray-500'
          }`}
        >
          {formatTimestamp(message.timestamp)}
        </div>
      </div>
    </div>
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
