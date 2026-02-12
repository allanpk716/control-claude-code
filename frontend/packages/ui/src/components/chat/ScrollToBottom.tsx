export interface ScrollToBottomProps {
  /** Whether the button should be visible */
  visible: boolean
  /** Callback when button is clicked */
  onClick: () => void
  /** Number of new messages (optional, for badge) */
  newMessageCount?: number
  /** Additional CSS classes */
  className?: string
}

/**
 * Floating scroll-to-bottom button.
 *
 * Appears when user scrolls up from bottom.
 * Shows new message count badge if provided.
 */
export function ScrollToBottom({
  visible,
  onClick,
  newMessageCount,
  className,
}: ScrollToBottomProps) {
  if (!visible) return null

  return (
    <button
      onClick={onClick}
      className={`
        fixed bottom-24 right-6 z-10
        flex items-center gap-2
        bg-blue-500 hover:bg-blue-600
        dark:bg-blue-600 dark:hover:bg-blue-700
        text-white px-4 py-2
        rounded-full shadow-lg
        transition-all duration-200
        hover:scale-105
        ${className ?? ''}
      `}
      title="Scroll to bottom"
    >
      {/* Arrow down icon */}
      <svg
        className="w-4 h-4"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth={2}
          d="M19 14l-7 7m0 0l-7-7m7 7V3"
        />
      </svg>

      {/* Label */}
      <span className="text-sm font-medium">
        {newMessageCount && newMessageCount > 0
          ? `${newMessageCount} new message${newMessageCount > 1 ? 's' : ''}`
          : 'Scroll to bottom'}
      </span>
    </button>
  )
}
