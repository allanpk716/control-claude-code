import { useCallback, useState, useRef } from 'react'
import { useStore } from '@control-claude-code/core'
import { ConfirmDialog } from '../components/dialogs'

interface StopGenerationResult {
  isStopping: boolean
  requestStop: (onConfirm?: () => void) => void
  confirmDialog: React.ReactNode
}

/**
 * Hook to stop AI generation with confirmation dialog
 *
 * Features:
 * - Shows confirmation dialog before stopping
 * - Sends stop_generation message to backend
 * - Preserves partial response (marks streaming as complete)
 * - Returns JSX for ConfirmDialog rendering
 *
 * Usage:
 * ```tsx
 * const { isStopping, requestStop, confirmDialog } = useStopGeneration(manager)
 *
 * // Trigger stop request (shows dialog)
 * requestStop(() => console.log('Stopped!'))
 *
 * // Render the confirmation dialog
 * return (
 *   <>
 *     {confirmDialog}
 *     <button onClick={requestStop}>Stop</button>
 *   </>
 * )
 * ```
 */
export function useStopGeneration(
  manager: { send: (msg: { type: string; payload: unknown }) => boolean }
): StopGenerationResult {
  const [isStopping, setIsStopping] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const pendingActionRef = useRef<(() => void) | null>(null)

  const streamingMessageId = useStore((s) => s.streamingMessageId)
  const updateStreamingMessage = useStore((s) => s.updateStreamingMessage)

  const requestStop = useCallback((onConfirm?: () => void) => {
    pendingActionRef.current = onConfirm ?? null
    setShowConfirm(true)
  }, [])

  const confirmStop = useCallback(() => {
    setShowConfirm(false)
    setIsStopping(true)

    // 1. Send stop command to backend
    manager.send({
      type: 'stop_generation',
      payload: { messageId: streamingMessageId },
    })

    // 2. Mark streaming as complete (preserve partial content)
    if (streamingMessageId) {
      const messages = useStore.getState().items
      const streamingMsg = messages.find((m) => m.messageId === streamingMessageId)
      if (streamingMsg) {
        updateStreamingMessage(streamingMessageId, streamingMsg.content, true)
      }
    }

    // 3. Execute callback
    pendingActionRef.current?.()
    pendingActionRef.current = null

    setIsStopping(false)
  }, [manager, streamingMessageId, updateStreamingMessage])

  const cancelStop = useCallback(() => {
    setShowConfirm(false)
    pendingActionRef.current = null
  }, [])

  // Render dialog only when confirmation is needed
  const confirmDialog = showConfirm ? (
    <ConfirmDialog
      title="Stop Generation?"
      message="This will stop the AI from continuing. The partial response will be saved."
      confirmLabel="Stop"
      cancelLabel="Continue"
      onConfirm={confirmStop}
      onCancel={cancelStop}
      variant="warning"
    />
  ) : null

  return { isStopping, requestStop, confirmDialog }
}
