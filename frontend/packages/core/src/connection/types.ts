import type { WSMessage } from '../types/messages'

/**
 * Connection status exposed to UI (per CONTEXT.md - simple states only)
 */
export type ConnectionStatus = 'connecting' | 'connected' | 'disconnected' | 'reconnecting'

/**
 * Connection event emitted by ConnectionManager
 */
export type ConnectionEvent =
  | { type: 'connected'; sessionId: string }
  | { type: 'disconnected'; reason?: string }
  | { type: 'message'; data: WSMessage }
  | { type: 'reconnecting'; attempt: number; delay: number }
  | { type: 'error'; error: Error }

/**
 * Configuration for ConnectionManager
 */
export interface ConnectionConfig {
  /** Base WebSocket URL (e.g., 'ws://127.0.0.1:8080') */
  baseUrl: string
  /** Session ID to connect to */
  sessionId: string
  /** JWT token for authentication (optional, required if gateway requires auth) */
  token?: string
  /** Callback when a message is received */
  onMessage?: (message: WSMessage) => void
  /** Callback when connection status changes */
  onStatusChange?: (status: ConnectionStatus) => void
  /** Initial connection timeout in milliseconds (default: 10000) */
  connectionTimeout?: number
}

/**
 * Constants matching backend gateway configuration
 * @see gateway/internal/ws/message.go
 */
export const CONNECTION_CONSTANTS = {
  /** Heartbeat interval: 30 seconds (server sends ping) */
  HEARTBEAT_INTERVAL: 30000,
  /** Time to wait for pong response: 10 seconds */
  PONG_TIMEOUT: 10000,
  /** Max consecutive pong failures before disconnect: 3 */
  MAX_PONG_FAILURES: 3,
  /** Initial reconnection delay: 1 second */
  INITIAL_RECONNECT_DELAY: 1000,
  /** Maximum reconnection delay: 30 seconds */
  MAX_RECONNECT_DELAY: 30000,
  /** Connection timeout: 10 seconds */
  CONNECTION_TIMEOUT: 10000,
  /** Jitter factor for reconnection delay (±10%) */
  JITTER_FACTOR: 0.1,
} as const

/**
 * Message to send via WebSocket
 */
export interface OutgoingMessage {
  type: string
  payload: unknown
}
