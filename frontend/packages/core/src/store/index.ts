import { create } from 'zustand'
import { devtools } from 'zustand/middleware'
import { useShallow } from 'zustand/react/shallow'
import type { ConnectionSlice } from './connectionSlice'
import type { SessionSlice, SessionState } from './sessionSlice'
import type { MessagesSlice, Message } from './messagesSlice'
import type { PermissionsSlice } from './permissionsSlice'
import type { CommandsSlice } from './commandsSlice'
import { createConnectionSlice } from './connectionSlice'
import { createSessionSlice } from './sessionSlice'
import { createMessagesSlice, wsMessageToStoreMessage } from './messagesSlice'
import {
  createPermissionsSlice,
  wsMessageToPermissionRequest,
} from './permissionsSlice'
import {
  createCommandsSlice,
  wsMessageToCommandStart,
  wsMessageToCommandOutput,
} from './commandsSlice'
import type { ConnectionManager, ConnectionEvent } from '../connection'
import type { WSMessage, CommandOutputPayload, CommandStartPayload, SessionListUpdatePayload } from '../types/messages'
import type { QueuedCommand } from './commandsSlice'

// Initial states for reset
import { initialConnectionState } from './connectionSlice'
import { initialSessionState } from './sessionSlice'
import { initialMessagesState } from './messagesSlice'
import { initialPermissionsState } from './permissionsSlice'
import { initialCommandsState } from './commandsSlice'

// Combined store type
export type BoundStore = ConnectionSlice & SessionSlice & MessagesSlice & PermissionsSlice & CommandsSlice

// Combined initial state for reset
const initialState = {
  ...initialConnectionState,
  ...initialSessionState,
  ...initialMessagesState,
  ...initialPermissionsState,
  ...initialCommandsState,
}

// Create combined store with devtools
export const useStore = create<BoundStore>()(
  devtools(
    (...args) => ({
      ...createConnectionSlice(...args),
      ...createSessionSlice(...args),
      ...createMessagesSlice(...args),
      ...createPermissionsSlice(...args),
      ...createCommandsSlice(...args),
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
export type { RunningCommand, CompletedCommand, QueuedCommand, CommandsStateData, CommandsActions, CommandsSlice } from './commandsSlice'

// Export helpers
export { wsMessageToStoreMessage, wsMessageToPermissionRequest, wsMessageToCommandStart, wsMessageToCommandOutput }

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
 * Hook to get commands state
 */
export function useCommands() {
  return useStore(
    useShallow((state) => ({
      runningCommands: state.runningCommands,
      completedCommands: state.completedCommands,
      queuedCommands: state.queuedCommands,
      startCommand: state.startCommand,
      appendCommandOutput: state.appendCommandOutput,
      completeCommand: state.completeCommand,
      terminateCommand: state.terminateCommand,
      clearCommands: state.clearCommands,
      setQueuedCommands: state.setQueuedCommands,
      clearQueuedCommands: state.clearQueuedCommands,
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

      case 'session_list_update': {
        // Handle real-time session list updates from gateway
        // This allows users to see status changes for all sessions, not just current
        const payload = message.payload as SessionListUpdatePayload
        store.updateAvailableSessionState({
          sessionId: payload.sessionId,
          state: payload.state,
          ...(payload.error !== undefined && { error: payload.error }),
          ...(payload.lastActivityAt !== undefined && { lastActivityAt: payload.lastActivityAt }),
        })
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

      case 'command_start': {
        const payload = message.payload as CommandStartPayload
        store.startCommand(payload.commandId, payload.command)

        // Create command message in chat list
        store.addMessage({
          id: `cmd-${payload.commandId}`,
          type: 'command',
          content: '',  // Command messages don't use content field
          timestamp: message.timestamp,
          commandId: payload.commandId,
          command: payload.command,
          commandOutputs: [],
          isCommandComplete: false,
        })
        break
      }

      case 'command_output': {
        const payload = message.payload as CommandOutputPayload
        if (payload.isComplete) {
          store.completeCommand(payload.commandId, payload.exitCode ?? 0)
          // Update message to mark complete with exit code
          store.updateCommandMessage(
            payload.commandId,
            payload,
            true,
            payload.exitCode
          )
        } else {
          store.appendCommandOutput(payload.commandId, payload)
          // Update message with new output chunk
          store.updateCommandMessage(payload.commandId, payload, false)
        }
        break
      }

      case 'command_queue': {
        // Handle command queue updates from gateway
        // Payload: { commands: [{ commandId: string, command: string }] }
        const payload = message.payload as { commands: QueuedCommand[] }
        store.setQueuedCommands(payload.commands ?? [])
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
