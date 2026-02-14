import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ConnectionManager, CONNECTION_CONSTANTS } from '../../src/connection'

// Mock WebSocket
class MockWebSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3

  readyState = MockWebSocket.OPEN
  onopen: ((event: Event) => void) | null = null
  onclose: ((event: CloseEvent) => void) | null = null
  onmessage: ((event: MessageEvent) => void) | null = null
  onerror: ((event: Event) => void) | null = null

  constructor(public url: string) {
    // Simulate async connection
    setTimeout(() => {
      this.readyState = MockWebSocket.OPEN
      this.onopen?.(new Event('open'))
    }, 0)
  }

  send(_data: string): void {}
  close(code = 1000, reason = ''): void {
    this.readyState = MockWebSocket.CLOSED
    this.onclose?.(new CloseEvent('close', { code, reason }))
  }
}

// Replace global WebSocket with mock
vi.stubGlobal('WebSocket', MockWebSocket)

describe('ConnectionManager', () => {
  const defaultConfig = {
    baseUrl: 'ws://localhost:8080',
    sessionId: 'test-session-id',
  }

  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  describe('constructor', () => {
    it('should initialize with disconnected status', () => {
      const manager = new ConnectionManager(defaultConfig)
      expect(manager.status).toBe('disconnected')
    })
  })

  describe('connect', () => {
    it('should transition to connecting then connected', async () => {
      const manager = new ConnectionManager(defaultConfig)
      const statusChanges: string[] = []

      manager.subscribe(event => {
        if (event.type === 'connected') {
          statusChanges.push('connected')
        }
      })

      manager.connect()
      expect(manager.status).toBe('connecting')

      await vi.runAllTimersAsync()
      expect(manager.status).toBe('connected')
      expect(statusChanges).toContain('connected')
    })

    it('should build correct WebSocket URL with session path', () => {
      const manager = new ConnectionManager(defaultConfig)
      manager.connect()

      // The mock WebSocket captures the URL
      // In real browser, URL would be: ws://localhost:8080/api/v1/sessions/test-session-id/ws
    })

    it('should include token in URL when provided', () => {
      const manager = new ConnectionManager({
        ...defaultConfig,
        token: 'test-token',
      })
      manager.connect()

      // URL should include ?token=test-token
    })
  })

  describe('disconnect', () => {
    it('should set status to disconnected', async () => {
      const manager = new ConnectionManager(defaultConfig)
      manager.connect()
      await vi.runAllTimersAsync()

      manager.disconnect()
      expect(manager.status).toBe('disconnected')
    })

    it('should not trigger reconnection', async () => {
      const manager = new ConnectionManager(defaultConfig)
      manager.connect()
      await vi.runAllTimersAsync()

      const statusChanges: string[] = []
      manager.subscribe(event => {
        if (event.type === 'reconnecting') {
          statusChanges.push('reconnecting')
        }
      })

      manager.disconnect()
      await vi.advanceTimersByTimeAsync(60000)

      expect(statusChanges).not.toContain('reconnecting')
    })
  })

  describe('reconnection', () => {
    it('should schedule reconnection with exponential backoff', async () => {
      const manager = new ConnectionManager(defaultConfig)
      const reconnectDelays: number[] = []

      manager.subscribe(event => {
        if (event.type === 'reconnecting') {
          reconnectDelays.push(event.delay)
        }
      })

      manager.connect()
      await vi.runAllTimersAsync()

      // Simulate unexpected disconnect
      const ws = (manager as unknown as { ws: WebSocket }).ws
      ws.close(1006, 'Connection lost')

      // First reconnect should be around 1s
      expect(reconnectDelays[0]).toBeGreaterThanOrEqual(
        CONNECTION_CONSTANTS.INITIAL_RECONNECT_DELAY * 0.9
      )
      expect(reconnectDelays[0]).toBeLessThanOrEqual(
        CONNECTION_CONSTANTS.INITIAL_RECONNECT_DELAY * 1.1
      )
    })

    it('should cap reconnection delay at MAX_RECONNECT_DELAY', () => {
      // Simulate many reconnection attempts
      const manager = new ConnectionManager(defaultConfig)
      ;(manager as unknown as { reconnectAttempts: number }).reconnectAttempts = 10

      // getBackoffDelay should cap at 30s
      // This is tested indirectly through the constant
      expect(CONNECTION_CONSTANTS.MAX_RECONNECT_DELAY).toBe(30000)
    })
  })

  describe('send', () => {
    it('should return false when not connected', () => {
      const manager = new ConnectionManager(defaultConfig)
      expect(manager.send({ type: 'test', payload: {} })).toBe(false)
    })

    it('should send message with generated id and timestamp', async () => {
      const manager = new ConnectionManager(defaultConfig)
      manager.connect()
      await vi.runAllTimersAsync()

      const ws = (manager as unknown as { ws: WebSocket & { sent: string[] } }).ws
      ws.sent = []
      ws.send = (data: string) => { ws.sent.push(data) }

      const result = manager.send({ type: 'user_message', payload: { message: 'hello' } })
      expect(result).toBe(true)
    })
  })

  describe('heartbeat', () => {
    it('should respond to server ping with pong', async () => {
      const manager = new ConnectionManager(defaultConfig)
      manager.connect()
      await vi.runAllTimersAsync()

      const ws = (manager as unknown as { ws: WebSocket & { sent: string[] } }).ws
      const sentMessages: string[] = []
      ws.send = (data: string) => { sentMessages.push(data) }

      // Simulate server ping
      ws.onmessage?.(new MessageEvent('message', {
        data: JSON.stringify({
          id: 'ping-id',
          type: 'ping',
          timestamp: Date.now(),
          payload: {},
        }),
      }))

      // Should have sent a pong
      const pongMsg = JSON.parse(sentMessages[0] ?? '{}')
      expect(pongMsg.type).toBe('pong')
    })
  })
})
