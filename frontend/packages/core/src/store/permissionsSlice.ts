import type { StateCreator } from 'zustand'
import type { PermissionRequestPayload, WSMessage } from '../types/messages'

/**
 * Permission mode determines how Claude Code handles tool permission requests.
 * - 'ask': Prompt user for every permission request
 * - 'auto-approve': Automatically approve all requests (not recommended)
 * - 'bypassPermissions': Skip permission prompts entirely, SDK auto-approves
 */
export type PermissionMode = 'ask' | 'auto-approve' | 'bypassPermissions'

export interface PermissionRequest {
  toolUseId: string
  tool: string
  input: unknown
  receivedAt: number
}

export interface PermissionsStateData {
  mode: PermissionMode
  pendingRequests: PermissionRequest[]
}

export interface PermissionsActions {
  setMode: (mode: PermissionMode) => void
  setModeWithSync: (mode: PermissionMode) => Promise<void>
  addPermissionRequest: (request: PermissionRequest) => void
  removePermissionRequest: (toolUseId: string) => void
  clearPendingRequests: () => void
  reset: () => void
}

export type PermissionsSlice = PermissionsStateData & PermissionsActions

export const initialPermissionsState: PermissionsStateData = {
  mode: 'bypassPermissions',  // Changed from 'ask' per CONTEXT.md decision
  pendingRequests: [],
}

export const createPermissionsSlice: StateCreator<
  PermissionsSlice,
  [],
  [],
  PermissionsSlice
> = (set) => ({
  ...initialPermissionsState,

  setMode: (mode) =>
    set((state) => ({
      ...state,
      mode,
    })),

  setModeWithSync: async (mode) => {
    // Update local state immediately
    set((state) => ({
      ...state,
      mode,
    }))
    // Note: Remote sync will be implemented in Plan 08-03 via usePermissionMode hook
  },

  addPermissionRequest: (request) =>
    set((state) => ({
      ...state,
      pendingRequests: [...state.pendingRequests, request],
    })),

  removePermissionRequest: (toolUseId) =>
    set((state) => ({
      ...state,
      pendingRequests: state.pendingRequests.filter((r) => r.toolUseId !== toolUseId),
    })),

  clearPendingRequests: () =>
    set((state) => ({
      ...state,
      pendingRequests: [],
    })),

  reset: () => set(initialPermissionsState),
})

/**
 * Helper to convert WSMessage permission_request to PermissionRequest
 */
export function wsMessageToPermissionRequest(wsMessage: WSMessage): PermissionRequest | null {
  if (wsMessage.type !== 'permission_request') return null

  const payload = wsMessage.payload as PermissionRequestPayload
  return {
    toolUseId: payload.toolUseId,
    tool: payload.tool,
    input: payload.input,
    receivedAt: wsMessage.timestamp,
  }
}
