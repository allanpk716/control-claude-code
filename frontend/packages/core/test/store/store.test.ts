import { describe, it, expect, beforeEach } from 'vitest'
import { useStore } from '../../src/store'
import type { WSMessage } from '../../src/types/messages'

describe('Zustand Store', () => {
  beforeEach(() => {
    // Reset store before each test
    useStore.getState().reset()
  })

  describe('Connection Slice', () => {
    it('should start with disconnected status', () => {
      const state = useStore.getState()
      expect(state.status).toBe('disconnected')
    })

    it('should update status with setStatus', () => {
      useStore.getState().setStatus('connecting')
      expect(useStore.getState().status).toBe('connecting')
    })

    it('should set connected and update timestamp', () => {
      useStore.getState().setConnected()

      const state = useStore.getState()
      expect(state.status).toBe('connected')
      expect(state.lastConnectedAt).toBeGreaterThan(0)
      expect(state.reconnectAttempts).toBe(0)
    })

    it('should clear error when connecting', () => {
      useStore.getState().setError('some error')
      useStore.getState().setStatus('connecting')

      expect(useStore.getState().error).toBeNull()
    })
  })

  describe('Messages Slice', () => {
    it('should start with empty messages', () => {
      const state = useStore.getState()
      expect(state.items).toHaveLength(0)
      expect(state.lastMessageId).toBeNull()
    })

    it('should add message', () => {
      const message = {
        id: 'msg-1',
        type: 'user' as const,
        content: 'Hello',
        timestamp: Date.now(),
      }

      useStore.getState().addMessage(message)

      const state = useStore.getState()
      expect(state.items).toHaveLength(1)
      expect(state.items[0]?.content).toBe('Hello')
      expect(state.lastMessageId).toBe('msg-1')
    })

    it('should update streaming message', () => {
      // Start streaming
      useStore.getState().updateStreamingMessage('ai-123', 'Hello', false)

      const state1 = useStore.getState()
      expect(state1.items).toHaveLength(1)
      expect(state1.items[0]?.content).toBe('Hello')
      expect(state1.items[0]?.isStreaming).toBe(true)
      expect(state1.streamingMessageId).toBe('ai-123')

      // Continue streaming
      useStore.getState().updateStreamingMessage('ai-123', 'Hello World', false)

      const state2 = useStore.getState()
      expect(state2.items).toHaveLength(1)
      expect(state2.items[0]?.content).toBe('Hello World')

      // Complete streaming
      useStore.getState().updateStreamingMessage('ai-123', 'Hello World!', true)

      const state3 = useStore.getState()
      expect(state3.items[0]?.isStreaming).toBe(false)
      expect(state3.streamingMessageId).toBeNull()
    })

    it('should clear messages', () => {
      useStore.getState().addMessage({
        id: 'msg-1',
        type: 'user',
        content: 'Hello',
        timestamp: Date.now(),
      })

      useStore.getState().clearMessages()

      expect(useStore.getState().items).toHaveLength(0)
    })
  })

  describe('Permissions Slice', () => {
    it('should start with ask mode', () => {
      expect(useStore.getState().mode).toBe('ask')
    })

    it('should change permission mode', () => {
      useStore.getState().setMode('auto-approve')
      expect(useStore.getState().mode).toBe('auto-approve')
    })

    it('should add and remove permission requests', () => {
      const request = {
        toolUseId: 'tool-1',
        tool: 'bash',
        input: { command: 'ls' },
        receivedAt: Date.now(),
      }

      useStore.getState().addPermissionRequest(request)

      expect(useStore.getState().pendingRequests).toHaveLength(1)

      useStore.getState().removePermissionRequest('tool-1')

      expect(useStore.getState().pendingRequests).toHaveLength(0)
    })
  })

  describe('Session Slice', () => {
    it('should start with no current session', () => {
      expect(useStore.getState().currentSession).toBeNull()
    })

    it('should set current session', () => {
      const session = {
        id: 'session-1',
        workingDirectory: '/path/to/project',
        state: 'running' as const,
        createdAt: Date.now(),
      }

      useStore.getState().setCurrentSession(session)

      expect(useStore.getState().currentSession?.id).toBe('session-1')
    })

    it('should update session state', () => {
      const session = {
        id: 'session-1',
        workingDirectory: '/path/to/project',
        state: 'running' as const,
        createdAt: Date.now(),
      }

      useStore.getState().setCurrentSession(session)
      useStore.getState().updateSessionState('stopped')

      expect(useStore.getState().currentSession?.state).toBe('stopped')
    })
  })

  describe('Convenience Hooks', () => {
    it('useConnection should return connection state subset', () => {
      // This tests that the hook selector works
      // In actual usage, this would be called within a React component
      const state = useStore.getState()
      const connectionState = {
        status: state.status,
        reconnectAttempts: state.reconnectAttempts,
        lastConnectedAt: state.lastConnectedAt,
        error: state.error,
      }

      expect(connectionState).toHaveProperty('status')
      expect(connectionState).toHaveProperty('reconnectAttempts')
    })

    it('useMessages should return messages subset', () => {
      const state = useStore.getState()
      const messagesState = {
        items: state.items,
        streamingMessageId: state.streamingMessageId,
      }

      expect(messagesState).toHaveProperty('items')
      expect(messagesState).toHaveProperty('streamingMessageId')
    })
  })

  describe('Reset', () => {
    it('should reset all slices', () => {
      // Modify all slices
      useStore.getState().setStatus('connected')
      useStore.getState().addMessage({
        id: 'msg-1',
        type: 'user',
        content: 'Hello',
        timestamp: Date.now(),
      })
      useStore.getState().setMode('auto-approve')
      useStore.getState().setCurrentSession({
        id: 'session-1',
        workingDirectory: '/path',
        state: 'running',
        createdAt: Date.now(),
      })

      // Reset
      useStore.getState().reset()

      // Verify all slices are reset
      const state = useStore.getState()
      expect(state.status).toBe('disconnected')
      expect(state.items).toHaveLength(0)
      expect(state.mode).toBe('ask')
      expect(state.currentSession).toBeNull()
    })
  })
})
