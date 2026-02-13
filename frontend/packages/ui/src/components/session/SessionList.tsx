import { useState, useCallback, useMemo } from 'react'
import type { SessionInfo } from '@control-claude-code/core'
import { SessionItem } from './SessionItem'
import { EmptySessionState } from './EmptySessionState'
import { CreateSessionForm } from './CreateSessionForm'
import styles from './SessionList.module.css'

export interface SessionListProps {
  /** List of available sessions */
  sessions: SessionInfo[]
  /** Callback when a session is selected */
  onSelectSession?: (session: SessionInfo) => void
  /** ID of the currently selected session */
  selectedSessionId?: string
  /** Whether the list is loading */
  isLoading?: boolean
  /** Error message if any */
  error?: string | null
  /** Callback to validate directory path */
  onValidatePath: (path: string) => Promise<{ valid: boolean; error?: string }>
  /** Callback to create a new session */
  onCreateSession: (workingDirectory: string, name?: string) => Promise<void>
  /** Callback to start a session */
  onStartSession: (sessionId: string) => void
  /** Callback to stop a session */
  onStopSession: (sessionId: string) => void
  /** Callback to delete a session */
  onDeleteSession: (sessionId: string) => void
  /** Additional CSS classes */
  className?: string
}

/**
 * SessionList displays all sessions in a compact list layout.
 *
 * Features:
 * - Sorted by creation time (newest first)
 * - Loading and error states
 * - Create Session button with inline form
 * - Empty state for no sessions
 * - Selection support
 */
export function SessionList({
  sessions,
  onSelectSession,
  selectedSessionId,
  isLoading = false,
  error,
  onValidatePath,
  onCreateSession,
  onStartSession,
  onStopSession,
  onDeleteSession,
  className,
}: SessionListProps) {
  // Internal state for inline form visibility
  const [showCreateForm, setShowCreateForm] = useState(false)

  // Sort sessions by creation time (newest first)
  const sortedSessions = useMemo(() => {
    return [...sessions].sort((a, b) => b.createdAt - a.createdAt)
  }, [sessions])

  // Handle create button click
  const handleCreateClick = useCallback(() => {
    setShowCreateForm(true)
  }, [])

  // Handle form cancel
  const handleFormCancel = useCallback(() => {
    setShowCreateForm(false)
  }, [])

  // Handle form submit
  const handleFormSubmit = useCallback(
    async (workingDirectory: string, name?: string) => {
      await onCreateSession(workingDirectory, name)
      setShowCreateForm(false)
    },
    [onCreateSession]
  )

  // Loading state
  if (isLoading) {
    return (
      <div className={`${styles.container} ${className ?? ''}`}>
        <div className={styles.loading}>Loading sessions...</div>
      </div>
    )
  }

  // Error state
  if (error) {
    return (
      <div className={`${styles.container} ${className ?? ''}`}>
        <div className={styles.error}>Error: {error}</div>
      </div>
    )
  }

  const hasSessions = sortedSessions.length > 0
  const showEmptyState = !hasSessions && !showCreateForm

  return (
    <div className={`${styles.container} ${className ?? ''}`}>
      {/* Header with create button */}
      <div className={styles.header}>
        <span className={styles.headerTitle}>
          Sessions {hasSessions && `(${sortedSessions.length})`}
        </span>
        {!showCreateForm && (
          <button
            type="button"
            className={styles.headerButton}
            onClick={handleCreateClick}
          >
            {/* Plus icon */}
            <svg
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M12 4v16m8-8H4"
              />
            </svg>
            Create Session
          </button>
        )}
      </div>

      {/* Inline create form */}
      {showCreateForm && (
        <CreateSessionForm
          onSubmit={handleFormSubmit}
          onCancel={handleFormCancel}
          onValidatePath={onValidatePath}
        />
      )}

      {/* Empty state */}
      {showEmptyState && <EmptySessionState onCreateClick={handleCreateClick} />}

      {/* Session list */}
      {hasSessions && (
        <div className={styles.list}>
          {sortedSessions.map((session, index) => (
            <SessionItem
              key={session.id}
              session={session}
              index={sessions.length - index} // Use reverse index for "Session N" naming (oldest = 1)
              onStart={onStartSession}
              onStop={onStopSession}
              onDelete={onDeleteSession}
              {...(onSelectSession && { onClick: onSelectSession })}
              isSelected={session.id === selectedSessionId}
            />
          ))}
        </div>
      )}
    </div>
  )
}
