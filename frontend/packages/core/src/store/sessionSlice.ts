import type { StateCreator } from 'zustand'

export type SessionState =
  | 'idle'
  | 'starting'
  | 'running'
  | 'stopping'
  | 'stopped'
  | 'error'

export interface SessionInfo {
  id: string
  workingDirectory: string
  state: SessionState
  createdAt: number
  error?: string
}

export interface SessionStateData {
  currentSession: SessionInfo | null
  availableSessions: SessionInfo[]
}

export interface SessionActions {
  setCurrentSession: (session: SessionInfo | null) => void
  updateSessionState: (state: SessionState, error?: string) => void
  setAvailableSessions: (sessions: SessionInfo[]) => void
  addSession: (session: SessionInfo) => void
  removeSession: (sessionId: string) => void
  reset: () => void
}

export type SessionSlice = SessionStateData & SessionActions

export const initialSessionState: SessionStateData = {
  currentSession: null,
  availableSessions: [],
}

export const createSessionSlice: StateCreator<
  SessionSlice,
  [],
  [],
  SessionSlice
> = (set) => ({
  ...initialSessionState,

  setCurrentSession: (session) =>
    set((state) => ({
      ...state,
      currentSession: session,
    })),

  updateSessionState: (sessionState, error) =>
    set((state) => {
      if (!state.currentSession) return state
      const updatedSession: SessionInfo = {
        ...state.currentSession,
        state: sessionState,
      }
      if (error !== undefined) {
        updatedSession.error = error
      } else {
        delete updatedSession.error
      }
      return {
        ...state,
        currentSession: updatedSession,
      }
    }),

  setAvailableSessions: (sessions) =>
    set((state) => ({
      ...state,
      availableSessions: sessions,
    })),

  addSession: (session) =>
    set((state) => ({
      ...state,
      availableSessions: [...state.availableSessions, session],
    })),

  removeSession: (sessionId) =>
    set((state) => ({
      ...state,
      availableSessions: state.availableSessions.filter((s) => s.id !== sessionId),
      currentSession:
        state.currentSession?.id === sessionId ? null : state.currentSession,
    })),

  reset: () => set(initialSessionState),
})
