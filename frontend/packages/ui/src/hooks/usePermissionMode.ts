import { useCallback, useState } from 'react'
import toast from 'react-hot-toast'
import { useStore, useConnection } from '@control-claude-code/core'
import type { PermissionMode } from '@control-claude-code/core'

export interface UsePermissionModeReturn {
  mode: PermissionMode
  setMode: (mode: PermissionMode) => Promise<void>
  isLoading: boolean
  error: string | null
}

/**
 * Hook for managing permission mode with backend persistence.
 *
 * Features:
 * - Reads current mode from Zustand store
 * - Sends mode change to REST API
 * - Updates local state on success
 * - Shows error toast on failure
 * - Blocks UI during API call (isLoading)
 *
 * Per CONTEXT.md:
 * - No toast on successful mode change
 * - Block until response received
 * - Persist to gateway SQLite
 */
export function usePermissionMode(
  sessionId: string = 'default-session'
): UsePermissionModeReturn {
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const mode = useStore((s) => s.mode)
  const setModeLocal = useStore((s) => s.setMode)
  const { status } = useConnection()

  const setMode = useCallback(
    async (newMode: PermissionMode) => {
      if (status !== 'connected') {
        toast.error('Not connected to server')
        return
      }

      // Skip if same mode
      if (newMode === mode) {
        return
      }

      setIsLoading(true)
      setError(null)

      try {
        // Send to REST API for persistence
        const response = await fetch(`/api/v1/sessions/${sessionId}/permission-mode`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ mode: newMode }),
        })

        if (!response.ok) {
          const data = await response.json().catch(() => ({}))
          throw new Error(data.message || `Failed to set permission mode: ${response.statusText}`)
        }

        // Update local state on success
        setModeLocal(newMode)
        // No toast on success per CONTEXT.md
      } catch (err) {
        const msg = err instanceof Error ? err.message : 'Failed to set permission mode'
        setError(msg)
        toast.error(msg)
      } finally {
        setIsLoading(false)
      }
    },
    [status, mode, sessionId, setModeLocal]
  )

  return {
    mode,
    setMode,
    isLoading,
    error,
  }
}
