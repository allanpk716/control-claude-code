import { useCommands, type QueuedCommand } from '@control-claude-code/core'

export interface CommandQueueProps {
  /** Additional CSS classes */
  className?: string
  /** Callback when cancel button is clicked */
  onCancel?: (commandId: string) => void
}

/**
 * XCircle icon component (inline SVG to avoid external dependency)
 */
function XCircleIcon({ className }: { className?: string }) {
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
      <path d="m15 9-6 6" />
      <path d="m9 9 6 6" />
    </svg>
  )
}

/**
 * CommandQueue displays a list of queued commands waiting to be executed.
 *
 * Features:
 * - Shows queued commands with their position in queue
 * - Cancel button for each command
 * - Auto-hides when no commands are queued
 * - Real-time updates via WebSocket
 */
export function CommandQueue({
  className,
  onCancel,
}: CommandQueueProps) {
  const { queuedCommands } = useCommands()

  if (queuedCommands.length === 0) {
    return null
  }

  const handleCancel = (commandId: string) => {
    onCancel?.(commandId)
  }

  return (
    <div className={`flex flex-wrap gap-2 p-2 ${className ?? ''}`}>
      <div className="w-full text-xs text-gray-500 dark:text-gray-400 mb-1 flex items-center gap-1">
        <span className="font-medium">
          {queuedCommands.length} command{queuedCommands.length !== 1 ? 's' : ''} waiting
        </span>
      </div>
      {queuedCommands.map((cmd, index) => (
        <QueuedCommandItem
          key={cmd.commandId}
          command={cmd}
          position={index + 1}
          onCancel={handleCancel}
        />
      ))}
    </div>
  )
}

interface QueuedCommandItemProps {
  command: QueuedCommand
  position: number
  onCancel: (commandId: string) => void
}

function QueuedCommandItem({ command, position, onCancel }: QueuedCommandItemProps) {
  const truncatedCommand = command.command.length > 40
    ? command.command.slice(0, 40) + '...'
    : command.command

  return (
    <div
      className="flex items-center gap-2 bg-blue-50 dark:bg-blue-900/20
                 border border-blue-200 dark:border-blue-800
                 rounded-md px-2 py-1 text-sm"
    >
      <span className="text-blue-600 dark:text-blue-400 font-medium text-xs">
        #{position}
      </span>
      <span
        className="font-mono text-blue-800 dark:text-blue-200 truncate max-w-[200px]"
        title={command.command}
      >
        {truncatedCommand}
      </span>
      <span className="text-blue-500 dark:text-blue-400 text-xs">
        queued
      </span>
      <button
        type="button"
        onClick={() => onCancel(command.commandId)}
        className="p-1 hover:bg-blue-100 dark:hover:bg-blue-800 rounded transition-colors"
        title="Cancel command"
      >
        <XCircleIcon className="w-4 h-4 text-blue-600 dark:text-blue-300" />
      </button>
    </div>
  )
}
