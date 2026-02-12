import { useConnection } from '@control-claude-code/core'

/**
 * Network status indicator component
 *
 * Features:
 * - Shows connection status indicator
 * - Hidden when connected
 * - Shows reconnecting with attempt count (yellow badge)
 * - Shows disconnected state (red badge)
 * - Pulsing animation when reconnecting
 */
export function NetworkStatus() {
  const { status, reconnectAttempts } = useConnection()

  // Hide when connected - no need to show status
  if (status === 'connected') {
    return null
  }

  return (
    <div
      className={`px-3 py-1.5 text-sm rounded-full flex items-center gap-2 ${
        status === 'reconnecting'
          ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200'
          : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
      }`}
    >
      <span
        className={`w-2 h-2 rounded-full ${
          status === 'reconnecting' ? 'bg-yellow-500 animate-pulse' : 'bg-red-500'
        }`}
      />
      {status === 'reconnecting'
        ? `Reconnecting (${reconnectAttempts})...`
        : 'Disconnected'}
    </div>
  )
}
