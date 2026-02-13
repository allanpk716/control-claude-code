import { useRef, useEffect, useMemo, useState } from 'react'
import { ansiToHtml } from '../../utils/ansiToHtml'
import type { CommandOutputPayload } from '@control-claude-code/core'

export interface CommandOutputProps {
  /** The command that was executed */
  command: string
  /** Array of output payloads from command execution */
  outputs: CommandOutputPayload[]
  /** Whether the command has finished executing */
  isComplete: boolean
  /** Exit code of the command (available when isComplete is true) */
  exitCode?: number
  /** Additional CSS classes */
  className?: string
}

/**
 * Terminal icon component.
 */
function TerminalIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <polyline points="4 17 10 11 4 5" />
      <line x1="12" y1="19" x2="20" y2="19" />
    </svg>
  )
}

/**
 * Chevron icon for collapse indicator.
 */
function ChevronIcon({ expanded }: { expanded: boolean }) {
  return (
    <svg
      className={`w-4 h-4 transition-transform duration-200 ${
        expanded ? 'rotate-180' : ''
      }`}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <polyline points="6 9 12 15 18 9" />
    </svg>
  )
}

/**
 * CommandOutput component displays shell command output with ANSI formatting.
 *
 * Features:
 * - Fixed height container (h-48 = 192px) with scroll
 * - Collapsible header showing command and status
 * - Real-time auto-scroll when user is at bottom
 * - Exit code display with color (green=0, red=non-zero)
 * - "Running..." indicator with pulse animation when command is active
 * - Dark terminal-style background (bg-gray-900)
 */
export function CommandOutput({
  command,
  outputs,
  isComplete,
  exitCode,
  className,
}: CommandOutputProps) {
  const [isCollapsed, setIsCollapsed] = useState(false)
  const outputContainerRef = useRef<HTMLDivElement>(null)
  const [shouldAutoScroll, setShouldAutoScroll] = useState(true)

  // Merge all outputs and convert to HTML
  const htmlContent = useMemo(() => {
    const rawOutput = outputs.map((o) => o.output).join('')
    return ansiToHtml(rawOutput)
  }, [outputs])

  // Check if user is at bottom of scroll (within 10px threshold)
  const checkScrollPosition = () => {
    if (outputContainerRef.current) {
      const { scrollTop, scrollHeight, clientHeight } = outputContainerRef.current
      const isAtBottom = scrollHeight - scrollTop - clientHeight < 10
      setShouldAutoScroll(isAtBottom)
    }
  }

  // Auto-scroll to bottom when new output arrives and user is at bottom
  useEffect(() => {
    if (shouldAutoScroll && outputContainerRef.current && !isCollapsed) {
      outputContainerRef.current.scrollTop = outputContainerRef.current.scrollHeight
    }
  }, [htmlContent, shouldAutoScroll, isCollapsed])

  // Determine status display
  const renderStatus = () => {
    if (!isComplete) {
      return (
        <span className="flex items-center gap-1.5 text-yellow-400">
          <span className="w-2 h-2 bg-yellow-400 rounded-full animate-pulse" />
          Running...
        </span>
      )
    }

    if (exitCode === undefined) {
      return null
    }

    return exitCode === 0 ? (
      <span className="text-green-400">Exit: 0</span>
    ) : (
      <span className="text-red-400">Exit: {exitCode}</span>
    )
  }

  return (
    <div className={`rounded-lg overflow-hidden border border-gray-700 ${className ?? ''}`}>
      {/* Header - clickable to toggle collapse */}
      <button
        type="button"
        onClick={() => setIsCollapsed(!isCollapsed)}
        className="w-full flex items-center justify-between px-3 py-2 bg-gray-800 hover:bg-gray-750 transition-colors"
      >
        <div className="flex items-center gap-2 text-gray-300">
          <TerminalIcon className="w-4 h-4" />
          <code className="text-sm font-mono">{command}</code>
        </div>
        <div className="flex items-center gap-2">
          {renderStatus()}
          <ChevronIcon expanded={!isCollapsed} />
        </div>
      </button>

      {/* Output container - fixed height with scroll */}
      {!isCollapsed && (
        <div
          ref={outputContainerRef}
          onScroll={checkScrollPosition}
          className="h-48 overflow-y-auto bg-gray-900 p-3 font-mono text-sm"
        >
          <pre className="text-gray-100 whitespace-pre-wrap break-words">
            <span dangerouslySetInnerHTML={{ __html: htmlContent }} />
          </pre>
        </div>
      )}
    </div>
  )
}
