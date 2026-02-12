import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import { usePermissionMode } from '../../hooks/usePermissionMode'
import type { PermissionMode } from '@control-claude-code/core'

export interface PermissionModeSelectorProps {
  sessionId?: string
}

// Mode configuration with descriptions
const modes: Array<{
  value: PermissionMode
  label: string
  description: string
}> = [
  {
    value: 'bypassPermissions',
    label: 'bypassPermissions',
    description: 'Auto-approve all requests (recommended)',
  },
  {
    value: 'ask',
    label: 'ask',
    description: 'Ask for every permission request',
  },
]

// Mode color mapping
const modeColors: Record<PermissionMode, string> = {
  bypassPermissions: 'text-green-600 dark:text-green-400',
  ask: 'text-yellow-600 dark:text-yellow-400',
  'auto-approve': 'text-blue-600 dark:text-blue-400',
}

// Inline ChevronDown icon
function ChevronDownIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
    </svg>
  )
}

// Inline Check icon
function CheckIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
    </svg>
  )
}

/**
 * Permission mode selector dropdown.
 *
 * Features:
 * - Dropdown menu with RadioGroup
 * - Shows current mode with color indicator
 * - Each option has label and description
 * - Keyboard navigation (arrow keys, Enter, Escape)
 * - Click outside to close
 * - No confirmation on mode change (per CONTEXT.md)
 *
 * Per CONTEXT.md:
 * - Located in chat toolbar
 * - Direct switch without confirmation
 * - No toast feedback on success
 * - Ctrl+P shortcut handled by parent component
 */
export function PermissionModeSelector({
  sessionId = 'default-session',
}: PermissionModeSelectorProps) {
  const { mode, setMode, isLoading } = usePermissionMode(sessionId)

  // Find current mode config
  const currentMode = modes.find((m) => m.value === mode) ?? modes[0]

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          className="flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium
                     rounded-lg border border-gray-200 dark:border-gray-700
                     bg-white dark:bg-gray-800
                     hover:bg-gray-50 dark:hover:bg-gray-700
                     transition-colors focus:outline-none focus:ring-2
                     focus:ring-blue-500 focus:ring-offset-2
                     disabled:opacity-50 disabled:cursor-not-allowed"
          disabled={isLoading}
        >
          <span className={modeColors[mode]}>Permission:</span>
          <span className="text-gray-900 dark:text-gray-100">{currentMode.label}</span>
          <ChevronDownIcon className="w-4 h-4 text-gray-500" />
        </button>
      </DropdownMenu.Trigger>

      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className="min-w-[280px] bg-white dark:bg-gray-800 rounded-lg
                     shadow-lg border border-gray-200 dark:border-gray-700
                     p-1 z-50
                     animate-in fade-in-0 zoom-in-95 duration-200"
          sideOffset={5}
          align="end"
        >
          <DropdownMenu.RadioGroup
            value={mode}
            onValueChange={(value) => setMode(value as PermissionMode)}
          >
            {modes.map((m) => (
              <DropdownMenu.RadioItem
                key={m.value}
                value={m.value}
                className="flex items-start gap-3 px-3 py-2.5 rounded-md
                           cursor-pointer outline-none select-none
                           hover:bg-gray-100 dark:hover:bg-gray-700
                           focus:bg-gray-100 dark:focus:bg-gray-700
                           data-[state=checked]:bg-blue-50 dark:data-[state=checked]:bg-blue-900/20"
              >
                <DropdownMenu.ItemIndicator className="mt-0.5">
                  <CheckIcon className="w-4 h-4 text-blue-600 dark:text-blue-400" />
                </DropdownMenu.ItemIndicator>
                <div className="flex-1 pl-1">
                  <div className="font-medium text-gray-900 dark:text-gray-100">
                    {m.label}
                  </div>
                  <div className="text-xs text-gray-500 dark:text-gray-400">
                    {m.description}
                  </div>
                </div>
              </DropdownMenu.RadioItem>
            ))}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}
