import { StreamingMarkdownRenderer } from '../markdown'
import { CollapsibleMessage } from './CollapsibleMessage'
import { MessageActions } from './MessageActions'
import { MessageStatus, type MessageSendStatus } from './MessageStatus'
import { CommandOutput } from './CommandOutput'
import type { CommandOutputPayload } from '@control-claude-code/core'

export interface Message {
  id: string
  type: 'user' | 'ai' | 'system' | 'command'
  content: string
  timestamp: number
  isStreaming?: boolean
  messageId?: string
  // Command-specific fields
  command?: string
  commandOutputs?: CommandOutputPayload[]
  isCommandComplete?: boolean
  exitCode?: number
}

export interface MessageItemProps {
  /** Message data */
  message: Message
  /** Whether this message is currently being streamed */
  isStreaming?: boolean
  /** Send status of the message */
  status?: MessageSendStatus
  /** Retry callback for failed AI messages */
  onRetry?: () => void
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
  status = 'sent',
  onRetry,
  className,
}: MessageItemProps) {
  const isUser = message.type === 'user'
  const isSystem = message.type === 'system'
  const isCommand = message.type === 'command'

  // Command messages use CommandOutput component
  if (isCommand) {
    return (
      <div className={`my-2 ${className ?? ''}`}>
        <CommandOutput
          command={message.command ?? ''}
          outputs={message.commandOutputs ?? []}
          isComplete={message.isCommandComplete ?? true}
          exitCode={message.exitCode}
        />
      </div>
    )
  }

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
      <div className="group relative max-w-[85%] md:max-w-[75%]">
        <div
          className={`rounded-2xl px-4 py-3 ${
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

          {/* Streaming cursor */}
          {isStreaming && (
            <span className="inline-block w-2 h-4 ml-0.5 bg-current animate-pulse align-middle" />
          )}

          {/* Status indicator */}
          <div className="mt-1">
            <MessageStatus
              status={status}
              timestamp={message.timestamp}
              isUser={isUser}
            />
          </div>
        </div>

        {/* Hover actions */}
        <MessageActions
          content={message.content}
          isAi={!isUser}
          onRetry={onRetry}
        />
      </div>
    </div>
  )
}
