import { useCallback, useEffect, useState } from 'react'
import { useShallow } from 'zustand/react/shallow'
import { useStore } from '@control-claude-code/core'
import type { SessionInfo, SessionState, BoundStore } from '@control-claude-code/core'

/**
 * API response from GET /api/v1/sessions
 * Matches gateway sessionResponse structure
 */
interface SessionApiResponse {
  sessionId: string
  state: 'running' | 'idle' | 'stopped' | 'error' | 'starting'
  workDir: string
  permissionMode: string
  sdkSessionId: string
  createdAt: string
  isActive: boolean
  error?: string
}

/**
 * Transform API response to SessionInfo format
 */
function transformSessionResponse(apiSession: SessionApiResponse): SessionInfo {
  const result: SessionInfo = {
    id: apiSession.sessionId,
    workingDirectory: apiSession.workDir,
    state: apiSession.state as SessionState,
    createdAt: new Date(apiSession.createdAt).getTime(),
  }
  if (apiSession.error !== undefined) {
    result.error = apiSession.error
  }
  return result
}

/**
 * Result of path validation
 */
export interface PathValidationResult {
  valid: boolean
  error?: string
}

/**
 * Return type for useSessions hook
 */
export interface UseSessionsReturn {
  /** List of available sessions */
  sessions: SessionInfo[]
  /** Loading state for initial fetch */
  isLoading: boolean
  /** Error message if fetch failed */
  error: string | null
  /** Refetch sessions from API */
  refetch: () => Promise<void>
  /** Create a new session */
  createSession: (workingDirectory: string, name?: string) => Promise<SessionInfo>
  /** Delete a session */
  deleteSession: (sessionId: string) => Promise<void>
  /** Stop a running session */
  stopSession: (sessionId: string) => Promise<void>
  /** Start a stopped session */
  startSession: (sessionId: string) => Promise<void>
  /** Validate a filesystem path */
  validatePath: (path: string) => Promise<PathValidationResult>
}

/**
 * Hook for managing session list and operations.
 *
 * Features:
 * - Fetches sessions from GET /api/v1/sessions on mount
 * - Creates sessions via POST /api/v1/sessions
 * - Stops sessions via POST /api/v1/sessions/{id}/abort
 * - Deletes sessions via DELETE /api/v1/sessions/{id}
 * - Validates paths via GET /api/v1/fs/{path}
 * - Syncs with Redux store for real-time updates via WebSocket
 *
 * Usage:
 * ```tsx
 * const {
 *   sessions,
 *   isLoading,
 *   error,
 *   refetch,
 *   createSession,
 *   deleteSession,
 *   stopSession,
 *   startSession,
 *   validatePath,
 * } = useSessions()
 * ```
 */
export function useSessions(): UseSessionsReturn {
  // Get availableSessions from Redux store for real-time updates
  const availableSessions = useStore(
    useShallow((state: BoundStore) => state.availableSessions)
  )
  const addSession = useStore((state: BoundStore) => state.addSession)
  const removeSession = useStore((state: BoundStore) => state.removeSession)
  const setAvailableSessions = useStore((state: BoundStore) => state.setAvailableSessions)
  const updateAvailableSessionState = useStore((state: BoundStore) => state.updateAvailableSessionState)

  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  /**
   * Fetch sessions from API
   */
  const fetchSessions = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const response = await fetch('/api/v1/sessions')

      if (!response.ok) {
        throw new Error(`Failed to fetch sessions: ${response.statusText}`)
      }

      const data = await response.json()

      // Handle both array response and {sessions: [...]} wrapper
      const sessionsArray = Array.isArray(data) ? data : (data.sessions ?? [])

      // Transform API response to SessionInfo format
      const transformedSessions = sessionsArray.map(transformSessionResponse)

      // Update Redux store
      setAvailableSessions(transformedSessions)
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to fetch sessions'
      setError(msg)
      console.error('useSessions: Failed to fetch sessions:', msg)
    } finally {
      setIsLoading(false)
    }
  }, [setAvailableSessions])

  /**
   * Create a new session
   */
  const createSession = useCallback(async (
    workingDirectory: string,
    name?: string
  ): Promise<SessionInfo> => {
    const response = await fetch('/api/v1/sessions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        workingDirectory,
        // Name is optional - backend may not support it yet
        ...(name && { name }),
      }),
    })

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}))
      throw new Error(errorData.message ?? `Failed to create session: ${response.statusText}`)
    }

    const data = await response.json()

    // Handle both direct session response and wrapped response
    const apiSession = data.session ?? data
    const newSession = transformSessionResponse(apiSession)

    // Add to Redux store
    addSession(newSession)

    return newSession
  }, [addSession])

  /**
   * Delete a session
   */
  const deleteSession = useCallback(async (sessionId: string): Promise<void> => {
    const response = await fetch(`/api/v1/sessions/${sessionId}`, {
      method: 'DELETE',
    })

    if (!response.ok) {
      throw new Error(`Failed to delete session: ${response.statusText}`)
    }

    // Remove from Redux store
    removeSession(sessionId)
  }, [removeSession])

  /**
   * Stop a running session
   */
  const stopSession = useCallback(async (sessionId: string): Promise<void> => {
    const response = await fetch(`/api/v1/sessions/${sessionId}/abort`, {
      method: 'POST',
    })

    if (!response.ok) {
      throw new Error(`Failed to stop session: ${response.statusText}`)
    }

    // Update local state optimistically
    // WebSocket will confirm the state change
    updateAvailableSessionState({
      sessionId,
      state: 'stopped',
    })
  }, [updateAvailableSessionState])

  /**
   * Start a stopped session
   * Calls backend restart API to restart the session
   */
  const startSession = useCallback(async (sessionId: string): Promise<void> => {
    // Optimistic update - mark as starting
    updateAvailableSessionState({
      sessionId,
      state: 'starting',
    })

    try {
      const response = await fetch(`/api/v1/sessions/${sessionId}/restart`, {
        method: 'POST',
      })

      if (!response.ok) {
        // Rollback on error
        const errorData = await response.json().catch(() => ({}))
        const errorMessage = errorData.message ?? `Failed to restart: ${response.statusText}`

        updateAvailableSessionState({
          sessionId,
          state: 'error',
          error: errorMessage,
        })
        throw new Error(errorMessage)
      }

      // WebSocket will confirm the state change to 'running'
      // No need to update state here - it will come via WebSocket
      // Note: Backend clears command queue and history during restart
    } catch (err) {
      // Rollback on network error
      const errorMessage = err instanceof Error ? err.message : 'Failed to restart session'
      updateAvailableSessionState({
        sessionId,
        state: 'error',
        error: errorMessage,
      })
      throw err
    }
  }, [updateAvailableSessionState])

  /**
   * Validate a filesystem path
   */
  const validatePath = useCallback(async (path: string): Promise<PathValidationResult> => {
    try {
      // Encode path for URL
      const encodedPath = encodeURIComponent(path)
      const response = await fetch(`/api/v1/fs/${encodedPath}`)

      if (!response.ok) {
        if (response.status === 404) {
          return { valid: false, error: 'Path does not exist' }
        }
        return { valid: false, error: `Failed to validate path: ${response.statusText}` }
      }

      const data = await response.json()

      if (data.type !== 'directory') {
        return { valid: false, error: 'Path is not a directory' }
      }

      return { valid: true }
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to validate path'
      return { valid: false, error: msg }
    }
  }, [])

  // Fetch sessions on mount
  useEffect(() => {
    fetchSessions()
  }, [fetchSessions])

  return {
    sessions: availableSessions,
    isLoading,
    error,
    refetch: fetchSessions,
    createSession,
    deleteSession,
    stopSession,
    startSession,
    validatePath,
  }
}
