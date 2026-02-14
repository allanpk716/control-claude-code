import type { WSMessage } from '../types/messages'
import {
  type ConnectionStatus,
  type ConnectionEvent,
  type ConnectionConfig,
  type OutgoingMessage,
  CONNECTION_CONSTANTS,
} from './types'

/**
 * Manages WebSocket connection to the gateway with automatic reconnection
 * and heartbeat handling.
 *
 * Reconnection strategy: Exponential backoff with jitter
 * - Initial delay: 1s
 * - Doubles each attempt: 2s, 4s, 8s, 16s, 30s (max)
 * - Jitter: ±10% to prevent thundering herd
 *
 * Heartbeat: Server-initiated ping, client responds with pong
 * - Server sends ping every 30s
 * - Client must respond with pong within 10s
 * - 3 consecutive failures = disconnect
 */
export class ConnectionManager {
  private ws: WebSocket | null = null
  private reconnectAttempts = 0
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private connectionTimer: ReturnType<typeof setTimeout> | null = null
  private listeners: Set<(event: ConnectionEvent) => void> = new Set()
  private _status: ConnectionStatus = 'disconnected'
  private sessionId: string
  private baseUrl: string
  private token: string | undefined
  private onMessage: ((message: WSMessage) => void) | undefined
  private onStatusChange: ((status: ConnectionStatus) => void) | undefined
  private connectionTimeout: number

  constructor(config: ConnectionConfig) {
    this.baseUrl = config.baseUrl
    this.sessionId = config.sessionId
    this.token = config.token
    this.onMessage = config.onMessage
    this.onStatusChange = config.onStatusChange
    this.connectionTimeout = config.connectionTimeout ?? CONNECTION_CONSTANTS.CONNECTION_TIMEOUT
  }

  /**
   * Current connection status
   */
  get status(): ConnectionStatus {
    return this._status
  }

  /**
   * Subscribe to connection events
   * @returns Unsubscribe function
   */
  subscribe(listener: (event: ConnectionEvent) => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /**
   * Establish WebSocket connection to the gateway
   */
  connect(): void {
    if (this.ws?.readyState === WebSocket.OPEN || this.ws?.readyState === WebSocket.CONNECTING) {
      return
    }

    this.clearTimers()
    this.setStatus('connecting')

    // Build WebSocket URL with session path and optional token
    const wsUrl = this.buildWsUrl()

    try {
      this.ws = new WebSocket(wsUrl)
      this.setupConnectionTimeout()
      this.setupWebSocketHandlers()
    } catch (error) {
      this.handleError(error as Error)
      this.scheduleReconnect()
    }
  }

  /**
   * Disconnect from the gateway
   */
  disconnect(): void {
    this.clearTimers()
    if (this.ws) {
      // Remove handlers before closing to avoid triggering reconnect
      this.ws.onopen = null
      this.ws.onclose = null
      this.ws.onmessage = null
      this.ws.onerror = null
      this.ws.close(1000, 'Client disconnect')
      this.ws = null
    }
    this.reconnectAttempts = 0
    this.setStatus('disconnected')
  }

  /**
   * Send a message to the gateway
   */
  send(message: OutgoingMessage): boolean {
    if (this.ws?.readyState !== WebSocket.OPEN) {
      return false
    }

    try {
      const wsMessage = {
        id: crypto.randomUUID(),
        type: message.type,
        timestamp: Date.now(),
        payload: message.payload,
      }
      this.ws.send(JSON.stringify(wsMessage))
      return true
    } catch {
      return false
    }
  }

  /**
   * Check if connection is ready to send messages
   */
  isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN
  }

  // Private methods

  private buildWsUrl(): string {
    // WebSocket endpoint matches backend route: /api/v1/sessions/{sessionId}/ws
    let url = `${this.baseUrl}/api/v1/sessions/${this.sessionId}/ws`

    // Add token as query parameter if provided (browser WebSocket limitation)
    if (this.token) {
      url += `?token=${encodeURIComponent(this.token)}`
    }

    return url
  }

  private setupConnectionTimeout(): void {
    this.connectionTimer = setTimeout(() => {
      if (this._status === 'connecting') {
        this.ws?.close()
        this.handleError(new Error('Connection timeout'))
        this.scheduleReconnect()
      }
    }, this.connectionTimeout)
  }

  private setupWebSocketHandlers(): void {
    if (!this.ws) return

    this.ws.onopen = () => {
      this.clearConnectionTimer()
      this.reconnectAttempts = 0
      this.setStatus('connected')
      this.emit({ type: 'connected', sessionId: this.sessionId })
    }

    this.ws.onclose = (event) => {
      this.clearConnectionTimer()
      const reason = event.reason || `Code: ${event.code}`
      this.setStatus('disconnected')
      this.emit({ type: 'disconnected', reason })

      // Don't reconnect if we intentionally disconnected (1000 = normal closure)
      if (event.code !== 1000) {
        this.scheduleReconnect()
      }
    }

    this.ws.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data) as WSMessage
        this.handleMessage(message)
      } catch {
        // Ignore malformed messages
      }
    }

    this.ws.onerror = () => {
      this.clearConnectionTimer()
      // Error will be followed by onclose, which handles reconnection
    }
  }

  private handleMessage(message: WSMessage): void {
    // Handle server ping - respond with pong (application-level heartbeat)
    if (message.type === 'ping') {
      this.send({ type: 'pong', payload: {} })
      return
    }

    // Forward all other messages to callback and listeners
    this.onMessage?.(message)
    this.emit({ type: 'message', data: message })
  }

  private handleError(error: Error): void {
    this.emit({ type: 'error', error })
  }

  private scheduleReconnect(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
    }

    const delay = this.getBackoffDelay()
    this.setStatus('reconnecting')
    this.emit({ type: 'reconnecting', attempt: this.reconnectAttempts + 1, delay })

    this.reconnectTimer = setTimeout(() => {
      this.reconnectAttempts++
      this.connect()
    }, delay)
  }

  /**
   * Calculate exponential backoff delay with jitter
   * Sequence: 1s, 2s, 4s, 8s, 16s, 30s (capped)
   */
  private getBackoffDelay(): number {
    const baseDelay = CONNECTION_CONSTANTS.INITIAL_RECONNECT_DELAY * Math.pow(2, this.reconnectAttempts)
    // Add jitter: ±10%
    const jitter = baseDelay * CONNECTION_CONSTANTS.JITTER_FACTOR * (Math.random() * 2 - 1)
    // Cap at maximum delay
    return Math.min(baseDelay + jitter, CONNECTION_CONSTANTS.MAX_RECONNECT_DELAY)
  }

  private setStatus(status: ConnectionStatus): void {
    this._status = status
    this.onStatusChange?.(status)
  }

  private emit(event: ConnectionEvent): void {
    this.listeners.forEach(listener => {
      try {
        listener(event)
      } catch {
        // Ignore listener errors
      }
    })
  }

  private clearTimers(): void {
    this.clearConnectionTimer()
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
  }

  private clearConnectionTimer(): void {
    if (this.connectionTimer) {
      clearTimeout(this.connectionTimer)
      this.connectionTimer = null
    }
  }
}
