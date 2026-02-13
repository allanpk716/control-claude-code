import { useCommands } from '@control-claude-code/core'

export interface RunningCommandsListProps {
  /** Additional CSS classes */
  className?: string
  /** Callback when terminate button is clicked */
  onTerminate?: (commandId: string) => void
}

/**
 * StopCircle icon component (inline SVG to avoid external dependency)
 */
function StopCircleIcon({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <circle cx="12" cy="12" r="10" />
      <rect x="9" y="9" width="6" height="6" rx="1" />
    </svg>
  )
}

/**
 * RunningCommandsList displays a list of currently executing shell commands
 * with terminate buttons for each.
 *
 * Features:
 * - Shows running commands with command text
 * - Animated "running..." indicator
 * - Terminate button for each command
 * - Auto-hides when no commands are running
 */
export function RunningCommandsList({
  className,
  onTerminate,
}: RunningCommandsListProps) {
  const { runningCommands, terminateCommand } = useCommands()

  if (runningCommands.length === 0) {
    return null
  }

  const handleTerminate = (commandId: string) => {
    terminateCommand(commandId)
    onTerminate?.(commandId)
  }

  return (
    <div className={`flex flex-wrap gap-2 p-2 ${className ?? ''}`}>
      {runningCommands.map((cmd) => (
        <div
          key={cmd.id}
          className="flex items-center gap-2 bg-yellow-50 dark:bg-yellow-900/20
                     border border-yellow-200 dark:border-yellow-800
                     rounded-md px-2 py-1 text-sm"
        >
          <span className="font-mono text-yellow-800 dark:text-yellow-200 truncate max-w-[200px]">
            {cmd.command}
          </span>
          <span className="text-yellow-600 dark:text-yellow-400 animate-pulse">
            running...
          </span>
          <button
            type="button"
            onClick={() => handleTerminate(cmd.id)}
            className="p-1 hover:bg-yellow-100 dark:hover:bg-yellow-800 rounded transition-colors"
            title="Terminate command"
          >
            <StopCircleIcon className="w-4 h-4 text-yellow-700 dark:text-yellow-300" />
          </button>
        </div>
      ))}
    </div>
  )
}
