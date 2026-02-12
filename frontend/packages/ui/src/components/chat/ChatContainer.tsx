import { useCallback, useEffect, useState } from 'react'
import { StickToBottom, useStickToBottomContext } from 'use-stick-to-bottom'
import { MessageList, type Message } from './MessageList'
import { ScrollToBottom } from './ScrollToBottom'

export interface ChatContainerProps {
  /** Array of messages to display */
  messages: Message[]
  /** ID of the message currently being streamed */
  streamingMessageId?: string | null
  /** Additional CSS classes for the container */
  className?: string
  /** Content to render below the message list (e.g., input) */
  inputSlot?: React.ReactNode
  /** Content to render between message list and input (e.g., permission request) */
  footerSlot?: React.ReactNode
  /** Callback when user scrolls to top (for loading more history) */
  onLoadMore?: () => void
}

/**
 * Main chat container with intelligent auto-scroll behavior.
 *
 * Features:
 * - Auto-scroll to bottom when user is at bottom
 * - Stop auto-scroll when user scrolls up
 * - Show scroll-to-bottom button when scrolled away
 * - Smooth scroll animation (~300ms)
 * - Integrates with Zustand store for streaming messages
 */
export function ChatContainer({
  messages,
  streamingMessageId,
  className,
  inputSlot,
  footerSlot,
  onLoadMore,
}: ChatContainerProps) {
  return (
    <StickToBottom
      className={`flex flex-col h-full ${className ?? ''}`}
      resize="smooth"
      initial="smooth"
    >
      <MessageListContent
        messages={messages}
        streamingMessageId={streamingMessageId}
        onLoadMore={onLoadMore}
      />

      {/* Footer slot (permission request card) */}
      {footerSlot && (
        <div className="flex-shrink-0 border-t border-gray-200 dark:border-gray-700 max-h-[300px] overflow-auto">
          {footerSlot}
        </div>
      )}

      {/* Input slot (message input) */}
      {inputSlot && (
        <div className="flex-shrink-0 border-t border-gray-200 dark:border-gray-700">
          {inputSlot}
        </div>
      )}

      <ScrollToBottomButton />
    </StickToBottom>
  )
}

/**
 * Internal component for message list content.
 * Separated to access StickToBottom context.
 */
function MessageListContent({
  messages,
  streamingMessageId,
  onLoadMore,
}: {
  messages: Message[]
  streamingMessageId?: string | null
  onLoadMore?: () => void
}) {
  const { isAtBottom, scrollToBottom } = useStickToBottomContext()
  const [prevMessageCount, setPrevMessageCount] = useState(messages.length)

  // Track new messages and auto-scroll if at bottom
  useEffect(() => {
    const newCount = messages.length - prevMessageCount

    if (newCount > 0 && isAtBottom) {
      // Scroll to bottom when new messages arrive and user is at bottom
      scrollToBottom({ animation: 'smooth' })
    }

    setPrevMessageCount(messages.length)
  }, [messages.length, isAtBottom, scrollToBottom, prevMessageCount])

  // Handle streaming updates - follow output
  useEffect(() => {
    if (streamingMessageId && isAtBottom) {
      // During streaming, keep scrolling to bottom
      scrollToBottom({ animation: 'smooth' })
    }
  }, [streamingMessageId, isAtBottom, scrollToBottom])

  return (
    <StickToBottom.Content className="flex-1 overflow-hidden">
      <MessageList
        messages={messages}
        streamingMessageId={streamingMessageId}
        className="h-full"
        onScrollToTop={onLoadMore}
        followOutput={isAtBottom ? 'smooth' : false}
      />
    </StickToBottom.Content>
  )
}

/**
 * Scroll to bottom button that appears when user scrolls up.
 */
function ScrollToBottomButton() {
  const { isAtBottom, scrollToBottom, escapedFromLock } = useStickToBottomContext()
  const [missedMessages, setMissedMessages] = useState(0)

  // Show button when not at bottom (either escaped or scrolled away)
  const showButton = !isAtBottom || escapedFromLock

  // Handle click to scroll to bottom
  const handleClick = useCallback(() => {
    scrollToBottom({ animation: 'smooth' })
    setMissedMessages(0)
  }, [scrollToBottom])

  return (
    <ScrollToBottom
      visible={showButton}
      onClick={handleClick}
      newMessageCount={missedMessages > 0 ? missedMessages : undefined}
    />
  )
}
