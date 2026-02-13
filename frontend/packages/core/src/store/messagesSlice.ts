import type { StateCreator } from 'zustand'
import type { WSMessage, AIResponsePayload, UserMessageBroadcastPayload, CommandOutputPayload } from '../types/messages'

export interface Message {
  id: string
  type: 'user' | 'ai' | 'system' | 'command'
  content: string
  timestamp: number
  isStreaming?: boolean
  messageId?: string  // AI response message ID for streaming updates
  // Command-specific fields
  commandId?: string       // ID for looking up in runningCommands
  command?: string         // The shell command being executed
  commandOutputs?: CommandOutputPayload[]  // Array of output chunks
  isCommandComplete?: boolean
  exitCode?: number
}

export interface MessagesStateData {
  items: Message[]
  lastMessageId: string | null
  streamingMessageId: string | null
}

export interface MessagesActions {
  addMessage: (message: Message) => void
  updateStreamingMessage: (messageId: string, content: string, isComplete: boolean) => void
  updateCommandMessage: (commandId: string, output: CommandOutputPayload, isComplete: boolean, exitCode?: number) => void
  setMessages: (messages: Message[]) => void
  clearMessages: () => void
  reset: () => void
}

export type MessagesSlice = MessagesStateData & MessagesActions

export const initialMessagesState: MessagesStateData = {
  items: [],
  lastMessageId: null,
  streamingMessageId: null,
}

export const createMessagesSlice: StateCreator<
  MessagesSlice,
  [],
  [],
  MessagesSlice
> = (set) => ({
  ...initialMessagesState,

  addMessage: (message) =>
    set((state) => ({
      ...state,
      items: [...state.items, message],
      lastMessageId: message.id,
    })),

  updateStreamingMessage: (messageId, content, isComplete) =>
    set((state) => {
      const existingIndex = state.items.findIndex((m) => m.messageId === messageId)

      if (existingIndex >= 0) {
        // Update existing streaming message
        const items = [...state.items]
        items[existingIndex] = {
          ...items[existingIndex]!,
          content,
          isStreaming: !isComplete,
        }
        return {
          ...state,
          items,
          streamingMessageId: isComplete ? null : messageId,
        }
      }

      // Create new streaming message
      const newMessage: Message = {
        id: `ai-${messageId}`,
        type: 'ai',
        content,
        timestamp: Date.now(),
        isStreaming: !isComplete,
        messageId,
      }
      return {
        ...state,
        items: [...state.items, newMessage],
        lastMessageId: newMessage.id,
        streamingMessageId: isComplete ? null : messageId,
      }
    }),

  updateCommandMessage: (commandId, output, isComplete, exitCode) =>
    set((state) => {
      const existingIndex = state.items.findIndex((m) => m.commandId === commandId)

      if (existingIndex >= 0) {
        // Update existing command message
        const items = [...state.items]
        const existingMessage = items[existingIndex]!
        const existingOutputs = existingMessage.commandOutputs ?? []
        const updatedMessage: Message = {
          ...existingMessage,
          commandOutputs: [...existingOutputs, output],
          isCommandComplete: isComplete,
        }
        if (exitCode !== undefined) {
          updatedMessage.exitCode = exitCode
        }
        items[existingIndex] = updatedMessage
        return {
          ...state,
          items,
        }
      }

      // Create new command message (fallback, should not happen normally)
      const newMessage: Message = {
        id: `cmd-${commandId}`,
        type: 'command',
        content: '',
        timestamp: Date.now(),
        commandId,
        command: output.output, // Use first output as command (not ideal but fallback)
        commandOutputs: [output],
        isCommandComplete: isComplete,
      }
      if (exitCode !== undefined) {
        newMessage.exitCode = exitCode
      }
      return {
        ...state,
        items: [...state.items, newMessage],
        lastMessageId: newMessage.id,
      }
    }),

  setMessages: (messages) =>
    set((state) => ({
      ...state,
      items: messages,
      lastMessageId: messages.length > 0 ? messages[messages.length - 1]!.id : null,
    })),

  clearMessages: () => set(initialMessagesState),

  reset: () => set(initialMessagesState),
})

/**
 * Helper to convert WSMessage to store Message
 */
export function wsMessageToStoreMessage(wsMessage: WSMessage): Message | null {
  switch (wsMessage.type) {
    case 'ai_response': {
      const payload = wsMessage.payload as AIResponsePayload
      return {
        id: `ai-${payload.messageId}`,
        type: 'ai',
        content: payload.content,
        timestamp: wsMessage.timestamp,
        isStreaming: payload.isStreaming,
        messageId: payload.messageId,
      }
    }
    case 'user_message_broadcast': {
      const payload = wsMessage.payload as UserMessageBroadcastPayload
      return {
        id: wsMessage.id,
        type: 'user',
        content: payload.message,
        timestamp: wsMessage.timestamp,
      }
    }
    default:
      return null
  }
}
