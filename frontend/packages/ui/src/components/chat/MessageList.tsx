import { useCallback, useMemo } from 'react'
import { Virtuoso } from 'react-virtuoso'
import { MessageItem, type Message } from './MessageItem'

export interface MessageListProps {
  /** Array of messages to display */
  messages: Message[]
  /** ID of the message currently being streamed (if any) */
  streamingMessageId?: string | null
  /** Additional CSS classes for the container */
  className?: string
  /** Callback when user scrolls (for scroll position tracking) */
  onScroll?: () => void
  /** Callback when user scrolls to top (for loading more history) */
  onScrollToTop?: () => void
  /** Whether to auto-follow new messages (when at bottom) */
  followOutput?: boolean | 'smooth' | 'auto'
}

/**
 * Virtualized message list using React Virtuoso.
 *
 * Features:
 * - Dynamic height measurement for each message
 * - 60fps scrolling with 500+ messages
 * - Overscan (10 items) for smooth scrolling
 * - Auto-follow new messages when at bottom
 * - Stable message IDs as keys
 */
export function MessageList({
  messages,
  streamingMessageId,
  className,
  onScroll,
  onScrollToTop,
  followOutput = 'smooth',
}: MessageListProps) {
  // Memoize streaming check
  const isStreaming = useCallback(
    (messageId: string | undefined) => {
      return messageId !== undefined && messageId === streamingMessageId
    },
    [streamingMessageId]
  )

  // Render individual message
  const itemContent = useCallback(
    (_index: number, message: Message) => (
      <MessageItem
        message={message}
        isStreaming={isStreaming(message.messageId)}
        className="px-4 py-2"
      />
    ),
    [isStreaming]
  )

  // Components for Virtuoso
  const components = useMemo(
    () => ({
      // Empty state
      EmptyPlaceholder: () => (
        <div className="flex items-center justify-center h-full text-gray-400">
          No messages yet
        </div>
      ),
    }),
    []
  )

  return (
    <Virtuoso<Message, unknown>
      className={className}
      data={messages}
      components={components}
      // Height estimation for initial layout (improves first-render performance)
      defaultItemHeight={100}
      // Overscan for smooth scrolling (render 10 items outside viewport)
      overscan={10}
      // Auto-scroll to bottom when new messages arrive
      followOutput={followOutput}
      // Start at the bottom (newest messages)
      initialTopMostItemIndex={Math.max(0, messages.length - 1)}
      // Item renderer
      itemContent={itemContent}
      // Scroll events
      onScroll={onScroll}
      // Load more when reaching top (future: pagination)
      startReached={onScrollToTop}
      // Use message ID as stable key (not array index)
      computeItemKey={(_index, message) => message.id}
    />
  )
}
