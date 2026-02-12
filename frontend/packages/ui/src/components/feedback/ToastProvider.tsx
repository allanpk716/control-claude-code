import toast, { Toaster } from 'react-hot-toast'
import { useConnection } from '@control-claude-code/core'

/**
 * Toast notification provider with dark theme styling
 *
 * Features:
 * - Position: bottom-center (per RESEARCH.md pattern)
 * - Duration: 4 seconds default
 * - Dark theme styling
 * - Success and error icon theming
 */
export function ToastProvider() {
  return (
    <Toaster
      position="bottom-center"
      toastOptions={{
        duration: 4000,
        style: {
          background: '#1f2937',
          color: '#f3f4f6',
          borderRadius: '8px',
        },
        success: {
          iconTheme: {
            primary: '#10b981',
            secondary: '#f3f4f6',
          },
        },
        error: {
          iconTheme: {
            primary: '#ef4444',
            secondary: '#f3f4f6',
          },
        },
      }}
    />
  )
}

/**
 * Hook to send messages with toast feedback
 *
 * Shows:
 * - Error toast if not connected
 * - Loading toast while sending
 * - Success toast on completion
 * - Error toast on failure
 */
export function useMessageSender(
  sendMessage: (msg: string) => Promise<void>
) {
  const { status } = useConnection()

  return async (message: string) => {
    if (status !== 'connected') {
      toast.error('Not connected to server')
      return
    }

    toast.promise(sendMessage(message), {
      loading: 'Sending message...',
      success: 'Message sent',
      error: (err: Error) => `Failed to send: ${err.message}`,
    })
  }
}

export { toast }
