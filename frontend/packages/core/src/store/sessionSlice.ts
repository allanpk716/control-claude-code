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
  name?: string
  workingDirectory: string
  state: SessionState
  createdAt: number
  lastActivityAt?: number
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
  updateAvailableSessionState: (payload: {
    sessionId: string
    state: SessionState
    error?: string
    lastActivityAt?: number
  }) => void
  updateAvailableSessions: (sessions: SessionInfo[]) => void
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

  updateAvailableSessionState: (payload) =>
    set((state) => {
      const session = state.availableSessions.find((s) => s.id === payload.sessionId)
      if (!session) return state

      const updatedSession: SessionInfo = {
        ...session,
        state: payload.state,
      }
      if (payload.error !== undefined) {
        updatedSession.error = payload.error
      }
      if (payload.lastActivityAt !== undefined) {
        updatedSession.lastActivityAt = payload.lastActivityAt
      }

      return {
        ...state,
        availableSessions: state.availableSessions.map((s) =>
          s.id === payload.sessionId ? updatedSession : s
        ),
      }
    }),

  updateAvailableSessions: (sessions) =>
    set((state) => ({
      ...state,
      availableSessions: sessions,
    })),

  reset: () => set(initialSessionState),
})
