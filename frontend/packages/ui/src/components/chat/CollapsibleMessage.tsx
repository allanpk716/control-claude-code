import { useState, useRef, useEffect, type ReactNode } from 'react'

const MAX_HEIGHT = 400 // Maximum collapsed height in pixels

export interface CollapsibleMessageProps {
  /** Content to render (can be any React node) */
  children: ReactNode
  /** Whether to initially show expanded (default: false) */
  initialExpanded?: boolean
  /** Additional CSS classes */
  className?: string
}

/**
 * Collapsible wrapper for long messages.
 *
 * Shows a "Show more" button when content exceeds MAX_HEIGHT.
 * Uses gradient fade effect at the bottom of collapsed content.
 */
export function CollapsibleMessage({
  children,
  initialExpanded = false,
  className,
}: CollapsibleMessageProps) {
  const [isExpanded, setIsExpanded] = useState(initialExpanded)
  const [needsCollapse, setNeedsCollapse] = useState(false)
  const contentRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (contentRef.current) {
      // Check if content exceeds max height
      setNeedsCollapse(contentRef.current.scrollHeight > MAX_HEIGHT)
    }
  }, [children]) // Re-measure when content changes (during streaming)

  return (
    <div className={`relative ${className ?? ''}`}>
      <div
        ref={contentRef}
        className={`overflow-hidden transition-all duration-200 ${
          !isExpanded && needsCollapse ? 'max-h-[400px]' : ''
        }`}
      >
        {children}
      </div>

      {/* Gradient fade + expand button */}
      {needsCollapse && !isExpanded && (
        <div className="absolute bottom-0 left-0 right-0 h-24 flex flex-col items-center justify-end pb-2 bg-gradient-to-t from-white dark:from-gray-900 to-transparent">
          <button
            onClick={() => setIsExpanded(true)}
            className="text-blue-500 hover:text-blue-600 dark:text-blue-400 dark:hover:text-blue-300 text-sm font-medium px-3 py-1 bg-white dark:bg-gray-800 rounded-full shadow-sm border border-gray-200 dark:border-gray-700"
          >
            Show more
          </button>
        </div>
      )}

      {/* Collapse button when expanded */}
      {isExpanded && needsCollapse && (
        <button
          onClick={() => setIsExpanded(false)}
          className="text-blue-500 hover:text-blue-600 dark:text-blue-400 dark:hover:text-blue-300 text-sm font-medium mt-2"
        >
          Show less
        </button>
      )}
    </div>
  )
}
