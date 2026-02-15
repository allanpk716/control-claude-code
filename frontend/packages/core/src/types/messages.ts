/**
 * WebSocket message types matching the backend protocol (gateway/internal/ws/message.go)
 * All fields use camelCase to match the JSON serialization on the backend.
 */

// ============================================================================
// Message Type Constants
// ============================================================================

/**
 * WebSocket message type constants.
 * Client -> Server types are sent by the frontend to the gateway.
 * Server -> Client types are received by the frontend from the gateway.
 */
export const WSMessageType = {
  // Client -> Server
  UserMessage: 'user_message',
  SlashCommand: 'slash_command',
  ApproveRequest: 'approve_request',
  Pong: 'pong',
  SyncRequest: 'sync_request',
  ExecuteCommand: 'execute_command',
  TerminateCommand: 'terminate_command',
  CancelQueuedCommand: 'cancel_queued_command',

  // Server -> Client
  AIResponse: 'ai_response',
  PermissionRequest: 'permission_request',
  StateChange: 'state_change',
  CommandOutput: 'command_output',
  CommandStart: 'command_start',
  CommandQueue: 'command_queue',
  Ping: 'ping',
  SyncMessages: 'sync_messages',
  Error: 'error',
  UserMessageBroadcast: 'user_message_broadcast',
  SessionListUpdate: 'session_list_update',
} as const

export type WSMessageTypeValue = (typeof WSMessageType)[keyof typeof WSMessageType]

// ============================================================================
// WebSocket Message Envelope
// ============================================================================

/**
 * Standard WebSocket message envelope.
 * All messages between client and server follow this structure.
 */
export interface WSMessage<T = unknown> {
  /** Unique message identifier (UUID v4 format) */
  id: string
  /** Message type */
  type: WSMessageTypeValue
  /** Unix timestamp in milliseconds */
  timestamp: number
  /** Message-specific payload data */
  payload: T
}

/**
 * Raw WebSocket message with unparsed payload.
 * Used when the payload type is not yet known.
 */
export interface WSMessageRaw {
  id: string
  type: WSMessageTypeValue
  timestamp: number
  payload: unknown
}

// ============================================================================
// Client -> Server Payload Types
// ============================================================================

/**
 * Payload for sending a user message to Claude.
 */
export interface UserMessagePayload {
  /** User's text message */
  message: string
  /** Optional array of base64-encoded images */
  images?: string[]
}

/**
 * Payload for executing a slash command.
 */
export interface SlashCommandPayload {
  /** The slash command (e.g., "/clear", "/help") */
  command: string
}

/**
 * Payload for responding to a permission request.
 */
export interface ApproveRequestPayload {
  /** ID of the tool use request being responded to */
  toolUseId: string
  /** Whether the request was approved */
  approved: boolean
}

/**
 * Payload for requesting message sync after reconnection.
 */
export interface SyncRequestPayload {
  /** ID of the last message received by client */
  lastMessageId: string
}

/**
 * Payload for responding to server ping.
 */
export type PongPayload = Record<string, never>

// ============================================================================
// Server -> Client Payload Types
// ============================================================================

/**
 * Payload for AI response (streaming).
 */
export interface AIResponsePayload {
  /** Text content of the response */
  content: string
  /** Whether more content will follow */
  isStreaming: boolean
  /** Unique identifier for this AI response */
  messageId: string
}

/**
 * Payload for permission request from Claude.
 */
export interface PermissionRequestPayload {
  /** Unique identifier for this permission request */
  toolUseId: string
  /** Name of the tool requesting permission */
  tool: string
  /** Tool input parameters (structure varies by tool) */
  input: unknown
}

/**
 * Payload for session state change notification.
 */
export interface StateChangePayload {
  /** New session state */
  state: string
  /** Error message if state is "error" */
  error?: string
}

/**
 * Payload for command execution output.
 */
export interface CommandOutputPayload {
  /** ID of the command producing this output */
  commandId: string
  /** Command output text */
  output: string
  /** Whether the command has finished */
  isComplete: boolean
  /** Exit code (only when isComplete is true) */
  exitCode?: number
}

/**
 * Payload for executing a shell command.
 */
export interface ExecuteCommandPayload {
  /** Unique identifier for this command execution */
  commandId: string
  /** Shell command to execute */
  command: string
}

/**
 * Payload for terminating a running command.
 */
export interface TerminateCommandPayload {
  /** ID of the command to terminate */
  commandId: string
}

/**
 * Payload for canceling a queued command.
 */
export interface CancelQueuedCommandPayload {
  /** ID of the queued command to cancel */
  commandId: string
}

/**
 * Payload for command queue update notification.
 */
export interface CommandQueuePayload {
  /** List of queued commands */
  commands: QueuedCommandInfo[]
}

/**
 * Information about a queued command.
 */
export interface QueuedCommandInfo {
  /** Unique identifier for this queued command */
  commandId: string
  /** The command string */
  command: string
}

/**
 * Payload for command start notification.
 */
export interface CommandStartPayload {
  /** Unique identifier for this command */
  commandId: string
  /** Command being executed */
  command: string
}

/**
 * Payload for message sync response.
 */
export interface SyncMessagesPayload {
  /** Messages to sync */
  messages: WSMessageRaw[]
}

/**
 * Payload for error notification.
 */
export interface ErrorPayload {
  /** Error code */
  code: string
  /** Human-readable error message */
  message: string
}

/**
 * Payload for user message broadcast (sent to all clients).
 */
export interface UserMessageBroadcastPayload {
  /** ID of the client that sent the message */
  clientId: string
  /** User's message content */
  message: string
  /** Timestamp when message was sent */
  timestamp: number
}

/**
 * Payload for session list update notification.
 * Sent by gateway when any session's state changes.
 */
export interface SessionListUpdatePayload {
  /** ID of the session that changed */
  sessionId: string
  /** New session state */
  state: SessionState
  /** Error message if state is "error" */
  error?: string
  /** Timestamp of last activity */
  lastActivityAt?: number
}

/**
 * Payload for server ping (requires pong response).
 */
export type PingPayload = Record<string, never>

// ============================================================================
// WebSocket Connection Constants
// ============================================================================

/**
 * WebSocket connection constants matching backend configuration.
 */
export const WSConstants = {
  /** Interval between ping messages (30 seconds) */
  PingInterval: 30000,
  /** Timeout waiting for pong response (10 seconds) */
  PongTimeout: 10000,
  /** Number of missed pongs before disconnect (3) */
  MaxConsecutivePongFailures: 3,
  /** Maximum message size in bytes (512KB) */
  MaxMessageSize: 512 * 1024,
} as const

// ============================================================================
// Session State Types
// ============================================================================

/**
 * Session state values.
 */
export type SessionState =
  | 'idle'
  | 'starting'
  | 'running'
  | 'stopping'
  | 'stopped'
  | 'error'

// ============================================================================
// Connection State Types
// ============================================================================

/**
 * Connection state values exposed to UI.
 */
export type ConnectionState = 'connected' | 'disconnected' | 'reconnecting'

/**
 * Connection status information.
 */
export interface ConnectionStatus {
  /** Current connection state */
  state: ConnectionState
  /** Number of reconnection attempts (0 when connected) */
  reconnectAttempts: number
  /** Error message if connection failed */
  error?: string
}
