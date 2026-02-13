import type { SessionInfo } from '@control-claude-code/core'
import { SessionStatusBadge } from './SessionStatusBadge'
import styles from './SessionList.module.css'

export interface SessionItemProps {
  /** Session data */
  session: SessionInfo
  /** Index for default naming (1-based) */
  index: number
  /** Callback when start button clicked */
  onStart: (sessionId: string) => void
  /** Callback when stop button clicked */
  onStop: (sessionId: string) => void
  /** Callback when delete button clicked */
  onDelete: (sessionId: string) => void
  /** Callback when item is clicked (optional selection) */
  onClick?: (session: SessionInfo) => void
  /** Whether this session is currently selected */
  isSelected?: boolean
}

/**
 * SessionItem displays a single session row with status badge,
 * session name, working directory, timestamps, and hover-revealed actions.
 */
export function SessionItem({
  session,
  index,
  onStart,
  onStop,
  onDelete,
  onClick,
  isSelected = false,
}: SessionItemProps) {
  // Determine if session is in a running/idle state (can be stopped)
  const canStop = session.state === 'running' || session.state === 'idle'

  // Use session name if provided, otherwise generate sequential name
  const displayName = session.name || `Session ${index}`

  // Handle item click
  const handleClick = () => {
    onClick?.(session)
  }

  // Handle action button clicks (prevent item click propagation)
  const handleStart = (e: React.MouseEvent) => {
    e.stopPropagation()
    onStart(session.id)
  }

  const handleStop = (e: React.MouseEvent) => {
    e.stopPropagation()
    onStop(session.id)
  }

  const handleDelete = (e: React.MouseEvent) => {
    e.stopPropagation()
    onDelete(session.id)
  }

  return (
    <div
      className={`${styles.item} ${isSelected ? styles.itemSelected : ''}`}
      onClick={handleClick}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          handleClick()
        }
      }}
    >
      {/* Status badge */}
      <SessionStatusBadge status={session.state} />

      {/* Session info */}
      <div className={styles.itemInfo}>
        <div className={styles.itemName}>{displayName}</div>
        <div className={styles.itemPath} title={session.workingDirectory}>
          {session.workingDirectory}
        </div>
      </div>

      {/* Timestamps */}
      <div className={styles.timestamps}>
        <div>
          <span className={styles.timestampLabel}>Created: </span>
          {formatRelativeTime(session.createdAt)}
        </div>
        <div>
          <span className={styles.timestampLabel}>Activity: </span>
          {formatRelativeTime(session.lastActivityAt || session.createdAt)}
        </div>
      </div>

      {/* Action buttons (visible on hover) */}
      <div className={styles.itemActions}>
        {canStop ? (
          <button
            type="button"
            className={`${styles.actionButton} ${styles.stopButton}`}
            onClick={handleStop}
            title="Stop session"
          >
            Stop
          </button>
        ) : (
          <button
            type="button"
            className={`${styles.actionButton} ${styles.startButton}`}
            onClick={handleStart}
            title="Start session"
          >
            Start
          </button>
        )}
        <button
          type="button"
          className={`${styles.actionButton} ${styles.deleteButton}`}
          onClick={handleDelete}
          title="Delete session"
        >
          Delete
        </button>
      </div>
    </div>
  )
}

/**
 * Format a timestamp as relative time string.
 * Examples: "just now", "5 minutes ago", "2 hours ago", "3 days ago"
 */
export function formatRelativeTime(timestamp: number): string {
  if (!timestamp) return 'unknown'

  const now = Date.now()
  const diff = now - timestamp

  // Less than 1 minute
  if (diff < 60 * 1000) {
    return 'just now'
  }

  // Less than 1 hour
  if (diff < 60 * 60 * 1000) {
    const minutes = Math.floor(diff / (60 * 1000))
    return `${minutes} ${minutes === 1 ? 'minute' : 'minutes'} ago`
  }

  // Less than 24 hours
  if (diff < 24 * 60 * 60 * 1000) {
    const hours = Math.floor(diff / (60 * 60 * 1000))
    return `${hours} ${hours === 1 ? 'hour' : 'hours'} ago`
  }

  // Less than 7 days
  if (diff < 7 * 24 * 60 * 60 * 1000) {
    const days = Math.floor(diff / (24 * 60 * 60 * 1000))
    return `${days} ${days === 1 ? 'day' : 'days'} ago`
  }

  // Less than 30 days
  if (diff < 30 * 24 * 60 * 60 * 1000) {
    const weeks = Math.floor(diff / (7 * 24 * 60 * 60 * 1000))
    return `${weeks} ${weeks === 1 ? 'week' : 'weeks'} ago`
  }

  // Format as date
  const date = new Date(timestamp)
  return date.toLocaleDateString()
}
