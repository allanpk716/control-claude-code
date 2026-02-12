import { useState, useEffect, useCallback } from 'react'
import toast from 'react-hot-toast'
import {
  useStore,
  ConnectionManager,
  connectStoreToManager,
  useConnection,
} from '@control-claude-code/core'
import { ChatContainer } from './ChatContainer'
import { ChatInput } from './ChatInput'
import { MessageActions } from './MessageActions'
import { NetworkStatus } from '../feedback'
import { useStopGeneration } from '../../hooks/useStopGeneration'

export interface ChatInterfaceProps {
  /** WebSocket base URL */
  baseUrl?: string
  /** Session ID to connect to */
  sessionId?: string
  /** Auth token for WebSocket connection */
  token?: string
  /** Additional CSS classes */
  className?: string
}

/**
 * Main chat interface component that integrates all chat components.
 *
 * Features:
 * - Connects to Zustand store for messages
 * - Manages ConnectionManager lifecycle
 * - Handles message sending
 * - Integrates stop generation
 * - Shows toast notifications
 * - Displays network status
 *
 * This is the main integration component that brings together:
 * - ChatContainer (message list with auto-scroll)
 * - ChatInput (message input with formatting toolbar)
 * - NetworkStatus (connection status indicator)
 * - Stop generation with confirmation dialog
 */
export function ChatInterface({
  baseUrl = 'ws://127.0.0.1:8080',
  sessionId = 'default-session',
  token,
  className,
}: ChatInterfaceProps) {
  const [manager, setManager] = useState<ConnectionManager | null>(null)

  // Store hooks
  const messages = useStore((s) => s.items)
  const streamingMessageId = useStore((s) => s.streamingMessageId)
  const addMessage = useStore((s) => s.addMessage)

  // Connection hook
  const { status } = useConnection()

  // Stop generation hook (requires manager, use null-safe handling)
  const { requestStop, confirmDialog } = useStopGeneration(
    manager ?? { send: () => false }
  )

  // Initialize connection
  useEffect(() => {
    const m = new ConnectionManager({
      baseUrl,
      sessionId,
      token,
    })
    connectStoreToManager(m)
    m.connect()
    setManager(m)

    return () => m.disconnect()
  }, [baseUrl, sessionId, token])

  // Message sender
  const handleSend = useCallback(
    (message: string) => {
      if (status !== 'connected') {
        toast.error('Not connected to server')
        return
      }

      // Add user message to store
      addMessage({
        id: `user-${Date.now()}`,
        type: 'user',
        content: message,
        timestamp: Date.now(),
      })

      // Send to server
      manager?.send({
        type: 'user_message',
        payload: { message },
      })
    },
    [status, addMessage, manager]
  )

  // Handle retry (regenerate AI response)
  const handleRetry = useCallback(
    (messageId: string) => {
      // Find original user message that triggered this response
      // For now, just send a regenerate request
      manager?.send({
        type: 'regenerate',
        payload: { messageId },
      })
    },
    [manager]
  )

  const isStreaming = streamingMessageId !== null

  return (
    <div className={`h-full flex flex-col bg-white dark:bg-gray-900 ${className ?? ''}`}>
      {/* Network status indicator */}
      <div className="flex justify-end p-2">
        <NetworkStatus />
      </div>

      {/* Chat container with messages and input */}
      <div className="flex-1 overflow-hidden">
        <ChatContainer
          messages={messages}
          streamingMessageId={streamingMessageId}
          inputSlot={
            <ChatInput
              onSend={handleSend}
              onStop={() => requestStop()}
              isStreaming={isStreaming}
              placeholder="Type a message to Claude..."
            />
          }
        />
      </div>

      {/* Stop confirmation dialog */}
      {confirmDialog}
    </div>
  )
}
