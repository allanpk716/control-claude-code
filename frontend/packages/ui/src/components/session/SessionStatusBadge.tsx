import type { SessionState } from '@control-claude-code/core'
import styles from './SessionList.module.css'

export interface SessionStatusBadgeProps {
  /** Session status/state */
  status: SessionState
  /** Whether to show status label next to badge */
  showLabel?: boolean
}

/**
 * SessionStatusBadge displays a colored dot indicator for session status.
 *
 * Status colors:
 * - running/idle: green (#22c55e)
 * - stopped: gray (#9ca3af)
 * - error: red (#ef4444)
 * - starting/restarting: yellow (#eab308) with pulse animation
 */
export function SessionStatusBadge({
  status,
  showLabel = false,
}: SessionStatusBadgeProps) {
  const statusConfig = getStatusConfig(status)

  return (
    <div className={styles.statusBadge}>
      <span
        className={`${styles.statusDot} ${statusConfig.dotClass}`}
        title={statusConfig.label}
      />
      {showLabel && (
        <span className={styles.statusLabel}>{statusConfig.label}</span>
      )}
    </div>
  )
}

interface StatusConfig {
  dotClass: string
  label: string
}

function getStatusConfig(status: SessionState): StatusConfig {
  switch (status) {
    case 'running':
      return { dotClass: styles.statusRunning ?? '', label: 'Running' }
    case 'idle':
      return { dotClass: styles.statusRunning ?? '', label: 'Idle' }
    case 'stopped':
      return { dotClass: styles.statusStopped ?? '', label: 'Stopped' }
    case 'error':
      return { dotClass: styles.statusError ?? '', label: 'Error' }
    case 'starting':
      return { dotClass: styles.statusRestarting ?? '', label: 'Starting' }
    case 'stopping':
      return { dotClass: styles.statusRestarting ?? '', label: 'Stopping' }
    default:
      return { dotClass: styles.statusStopped ?? '', label: 'Unknown' }
  }
}
