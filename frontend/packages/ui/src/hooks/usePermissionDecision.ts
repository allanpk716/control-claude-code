import { useCallback } from 'react'
import toast from 'react-hot-toast'
import { useStore, ConnectionManager } from '@control-claude-code/core'
import type { PermissionRequest } from '@control-claude-code/core'

export interface UsePermissionDecisionReturn {
  pendingRequests: PermissionRequest[]
  currentRequest: PermissionRequest | null
  queueCount: number
  approve: (toolUseId: string) => void
  reject: (toolUseId: string) => void
}

/**
 * Hook for handling permission request decisions.
 */
export function usePermissionDecision(
  manager: ConnectionManager | null
): UsePermissionDecisionReturn {
  const pendingRequests = useStore((s) => s.pendingRequests)
  const removeRequest = useStore((s) => s.removePermissionRequest)

  const approve = useCallback(
    (toolUseId: string) => {
      if (!manager) {
        toast.error('Not connected to server')
        return
      }

      manager.send({
        type: 'approve_request',
        payload: {
          toolUseId,
          approved: true,
        },
      })

      removeRequest(toolUseId)
    },
    [manager, removeRequest]
  )

  const reject = useCallback(
    (toolUseId: string) => {
      if (!manager) {
        toast.error('Not connected to server')
        return
      }

      manager.send({
        type: 'approve_request',
        payload: {
          toolUseId,
          approved: false,
        },
      })

      removeRequest(toolUseId)
    },
    [manager, removeRequest]
  )

  return {
    pendingRequests,
    currentRequest: pendingRequests[0] ?? null,
    queueCount: Math.max(0, pendingRequests.length - 1),
    approve,
    reject,
  }
}
