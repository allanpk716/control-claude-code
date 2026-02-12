import { create } from 'zustand'
import { devtools } from 'zustand/middleware'
import { useShallow } from 'zustand/react/shallow'
import type { ConnectionSlice } from './connectionSlice'
import type { SessionSlice, SessionState } from './sessionSlice'
import type { MessagesSlice, Message } from './messagesSlice'
import type { PermissionsSlice } from './permissionsSlice'
import { createConnectionSlice } from './connectionSlice'
import { createSessionSlice } from './sessionSlice'
import { createMessagesSlice, wsMessageToStoreMessage } from './messagesSlice'
import {
  createPermissionsSlice,
  wsMessageToPermissionRequest,
} from './permissionsSlice'
import type { ConnectionManager, ConnectionEvent } from '../connection'
import type { WSMessage } from '../types/messages'

// Initial states for reset
import { initialConnectionState } from './connectionSlice'
import { initialSessionState } from './sessionSlice'
import { initialMessagesState } from './messagesSlice'
import { initialPermissionsState } from './permissionsSlice'

// Combined store type
export type BoundStore = ConnectionSlice & SessionSlice & MessagesSlice & PermissionsSlice

// Combined initial state for reset
const initialState = {
  ...initialConnectionState,
  ...initialSessionState,
  ...initialMessagesState,
  ...initialPermissionsState,
}

// Create combined store with devtools
export const useStore = create<BoundStore>()(
  devtools(
    (...args) => ({
      ...createConnectionSlice(...args),
      ...createSessionSlice(...args),
      ...createMessagesSlice(...args),
      ...createPermissionsSlice(...args),
      // Override reset to reset all slices
      reset: () => args[0](initialState),
    }),
    {
      name: 'ControlClaudeCode',
      enabled: import.meta.env.DEV,
    }
  )
)

// Export slice types
export type { ConnectionState, ConnectionActions, ConnectionSlice } from './connectionSlice'
export type { SessionState, SessionInfo, SessionStateData, SessionActions, SessionSlice } from './sessionSlice'
export type { Message, MessagesStateData, MessagesActions, MessagesSlice } from './messagesSlice'
export type { PermissionMode, PermissionRequest, PermissionsStateData, PermissionsActions, PermissionsSlice } from './permissionsSlice'

// Export helpers
export { wsMessageToStoreMessage, wsMessageToPermissionRequest }

/**
 * Hook to get connection state
 */
export function useConnection() {
  return useStore(
    useShallow((state) => ({
      status: state.status,
      reconnectAttempts: state.reconnectAttempts,
      lastConnectedAt: state.lastConnectedAt,
      error: state.error,
      setStatus: state.setStatus,
      setReconnectAttempts: state.setReconnectAttempts,
    }))
  )
}

/**
 * Hook to get current session
 */
export function useSession() {
  return useStore(
    useShallow((state) => ({
      currentSession: state.currentSession,
      availableSessions: state.availableSessions,
      setCurrentSession: state.setCurrentSession,
      updateSessionState: state.updateSessionState,
    }))
  )
}

/**
 * Hook to get messages
 */
export function useMessages() {
  return useStore(
    useShallow((state) => ({
      items: state.items,
      streamingMessageId: state.streamingMessageId,
      addMessage: state.addMessage,
      clearMessages: state.clearMessages,
    }))
  )
}

/**
 * Hook to get permissions state
 */
export function usePermissions() {
  return useStore(
    useShallow((state) => ({
      mode: state.mode,
      pendingRequests: state.pendingRequests,
      setMode: state.setMode,
      addPermissionRequest: state.addPermissionRequest,
      removePermissionRequest: state.removePermissionRequest,
    }))
  )
}

/**
 * Connect store to ConnectionManager events
 * Call this once when the app initializes
 */
export function connectStoreToManager(manager: ConnectionManager): () => void {
  const handleEvent = (event: ConnectionEvent) => {
    switch (event.type) {
      case 'connected':
        useStore.getState().setConnected()
        break

      case 'disconnected':
        useStore.getState().setDisconnected(event.reason)
        break

      case 'reconnecting':
        useStore.getState().setStatus('reconnecting')
        useStore.getState().setReconnectAttempts(event.attempt)
        break

      case 'message':
        handleMessage(event.data)
        break

      case 'error':
        useStore.getState().setError(event.error.message)
        break
    }
  }

  // Process incoming WebSocket messages
  function handleMessage(message: WSMessage) {
    const store = useStore.getState()

    switch (message.type) {
      case 'ai_response': {
        const storeMessage = wsMessageToStoreMessage(message)
        if (storeMessage) {
          if (storeMessage.isStreaming) {
            // Update streaming message
            const payload = message.payload as { messageId: string; content: string }
            store.updateStreamingMessage(
              payload.messageId,
              payload.content,
              false
            )
          } else {
            store.addMessage(storeMessage)
          }
        }
        break
      }

      case 'user_message_broadcast': {
        const storeMessage = wsMessageToStoreMessage(message)
        if (storeMessage) {
          store.addMessage(storeMessage)
        }
        break
      }

      case 'permission_request': {
        const request = wsMessageToPermissionRequest(message)
        if (request) {
          store.addPermissionRequest(request)
        }
        break
      }

      case 'state_change': {
        const payload = message.payload as { state: string; error?: string }
        store.updateSessionState(payload.state as SessionState, payload.error)
        break
      }

      case 'sync_messages': {
        const payload = message.payload as { messages: WSMessage[] }
        const storeMessages = payload.messages
          .map(wsMessageToStoreMessage)
          .filter((m): m is Message => m !== null)
        store.setMessages(storeMessages)
        break
      }

      case 'error': {
        const payload = message.payload as { message: string }
        store.setError(payload.message)
        break
      }

      // Ignore other message types for now
      default:
        break
    }
  }

  // Subscribe to manager events
  return manager.subscribe(handleEvent)
}
