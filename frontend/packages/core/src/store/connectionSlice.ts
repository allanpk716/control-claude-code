import type { StateCreator } from 'zustand'
import type { ConnectionStatus } from '../connection/types'

export interface ConnectionState {
  status: ConnectionStatus
  reconnectAttempts: number
  lastConnectedAt: number | null
  error: string | null
}

export interface ConnectionActions {
  setStatus: (status: ConnectionStatus) => void
  setReconnectAttempts: (attempts: number) => void
  setConnected: () => void
  setDisconnected: (reason?: string) => void
  setError: (error: string | null) => void
  reset: () => void
}

export type ConnectionSlice = ConnectionState & ConnectionActions

export const initialConnectionState: ConnectionState = {
  status: 'disconnected',
  reconnectAttempts: 0,
  lastConnectedAt: null,
  error: null,
}

export const createConnectionSlice: StateCreator<
  ConnectionSlice,
  [],
  [],
  ConnectionSlice
> = (set) => ({
  ...initialConnectionState,

  setStatus: (status) =>
    set((state) => ({
      ...state,
      status,
      // Clear error when connecting
      error: status === 'connecting' ? null : state.error,
    })),

  setReconnectAttempts: (attempts) =>
    set((state) => ({
      ...state,
      reconnectAttempts: attempts,
    })),

  setConnected: () =>
    set((state) => ({
      ...state,
      status: 'connected',
      lastConnectedAt: Date.now(),
      reconnectAttempts: 0,
      error: null,
    })),

  setDisconnected: (reason) =>
    set((state) => ({
      ...state,
      status: 'disconnected',
      error: reason ?? null,
    })),

  setError: (error) =>
    set((state) => ({
      ...state,
      error,
    })),

  reset: () => set(initialConnectionState),
})
