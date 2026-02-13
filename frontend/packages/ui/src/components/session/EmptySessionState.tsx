import styles from './SessionList.module.css'

export interface EmptySessionStateProps {
  /** Callback when create button is clicked */
  onCreateClick: () => void
}

/**
 * EmptySessionState displays a friendly empty state with
 * folder icon, explanatory text, and a "Create Session" button.
 */
export function EmptySessionState({ onCreateClick }: EmptySessionStateProps) {
  return (
    <div className={styles.emptyState}>
      {/* Folder icon (inline SVG) */}
      <svg
        className={styles.emptyIcon}
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
        xmlns="http://www.w3.org/2000/svg"
      >
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth={1.5}
          d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z"
        />
      </svg>

      <h3 className={styles.emptyTitle}>No sessions yet</h3>
      <p className={styles.emptyDescription}>
        Create your first session to start working with Claude Code in a project
        directory.
      </p>

      <button
        type="button"
        className={styles.createButton}
        onClick={onCreateClick}
      >
        {/* Plus icon */}
        <svg
          width="16"
          height="16"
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
    </div>
  )
}
