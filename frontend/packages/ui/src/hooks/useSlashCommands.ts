import { useCallback, useEffect, useState } from 'react'

/**
 * Slash command returned by the gateway API.
 */
export interface SlashCommand {
  name: string
  description?: string
  placeholder?: string
}

export interface UseSlashCommandsReturn {
  commands: SlashCommand[]
  isLoading: boolean
  error: string | null
  refetch: () => void
}

/**
 * Built-in fallback commands used when fetch fails.
 * These match the gateway's built-in command list.
 */
const BUILTIN_COMMANDS: SlashCommand[] = [
  { name: '/help', description: 'Show available commands' },
  { name: '/clear', description: 'Clear chat history' },
  { name: '/commit', description: 'Create a git commit', placeholder: '<message>' },
  { name: '/review-pr', description: 'Review a pull request', placeholder: '<pr-number>' },
  { name: '/plan', description: 'Enter plan mode' },
  { name: '/fast', description: 'Toggle fast mode' },
  { name: '/compact', description: 'Compact conversation history' },
  { name: '/memory', description: 'Manage memory' },
  { name: '/permissions', description: 'Manage permissions' },
  { name: '/init', description: 'Initialize project' },
  { name: '/mcp', description: 'Manage MCP servers' },
  { name: '/vim', description: 'Toggle vim mode' },
  { name: '/doctor', description: 'Run diagnostics' },
  { name: '/config', description: 'Configure settings' },
  { name: '/terminal-setup', description: 'Setup terminal integration' },
  { name: '/sketch', description: 'Create UI sketch' },
]

/**
 * Hook for fetching and caching slash commands from the gateway.
 *
 * Features:
 * - Fetches from gateway when sessionId is available
 * - Caches commands in state (memory only)
 * - Provides built-in fallback if fetch fails
 * - Supports manual refetch via refetch()
 *
 * Usage:
 * ```tsx
 * const { commands, isLoading, error, refetch } = useSlashCommands(sessionId)
 * ```
 */
export function useSlashCommands(sessionId: string | null): UseSlashCommandsReturn {
  const [commands, setCommands] = useState<SlashCommand[]>(BUILTIN_COMMANDS)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const fetchCommands = useCallback(async () => {
    if (!sessionId) {
      // No session, use built-in commands
      setCommands(BUILTIN_COMMANDS)
      return
    }

    setIsLoading(true)
    setError(null)

    try {
      const response = await fetch(`/api/v1/sessions/${sessionId}/slash-commands`)

      if (!response.ok) {
        throw new Error(`Failed to fetch slash commands: ${response.statusText}`)
      }

      const data = await response.json()

      if (data.commands && Array.isArray(data.commands) && data.commands.length > 0) {
        setCommands(data.commands)
      } else {
        // Empty response, use built-in
        setCommands(BUILTIN_COMMANDS)
      }
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to fetch slash commands'
      console.warn('useSlashCommands: Failed to fetch, using built-in commands:', msg)
      setError(msg)
      // Use built-in commands as fallback
      setCommands(BUILTIN_COMMANDS)
    } finally {
      setIsLoading(false)
    }
  }, [sessionId])

  // Fetch commands when sessionId changes
  useEffect(() => {
    fetchCommands()
  }, [fetchCommands])

  return {
    commands,
    isLoading,
    error,
    refetch: fetchCommands,
  }
}
