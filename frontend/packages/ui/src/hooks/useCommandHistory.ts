import { useState, useCallback, useMemo } from 'react'
import useLocalStorageState from 'use-local-storage-state'

/**
 * A single command history entry.
 */
export interface CommandHistoryItem {
  /** The command string that was executed */
  command: string
  /** Unix timestamp when the command was executed */
  timestamp: number
}

/**
 * Return type for useCommandHistory hook.
 */
export interface UseCommandHistoryReturn {
  /** Add a new command to history */
  addCommand: (command: string) => void
  /** Get the full command history */
  getHistory: () => CommandHistoryItem[]
  /** Clear all command history for current directory */
  clearHistory: () => void
  /** Navigate to older command (up arrow). Returns command string or null */
  navigateUp: () => string | null
  /** Navigate to newer command (down arrow). Returns command string or null */
  navigateDown: () => string | null
  /** Reset navigation index to start fresh navigation */
  resetNavigation: () => void
  /** Current number of commands in history */
  historyCount: number
}

/**
 * Maximum number of commands to keep in history per directory.
 */
const MAX_HISTORY_SIZE = 50

/**
 * Simple string hash function to create unique storage key from directory path.
 * Uses FNV-1a hash algorithm for good distribution.
 */
function hashString(str: string): string {
  let hash = 2166136261 // FNV offset basis
  for (let i = 0; i < str.length; i++) {
    hash ^= str.charCodeAt(i)
    hash = (hash * 16777619) >>> 0 // FNV prime, keep as unsigned 32-bit
  }
  return hash.toString(16)
}

/**
 * Hook for managing command history with localStorage persistence.
 *
 * Features:
 * - Persists history to localStorage per working directory
 * - Keeps last 50 commands per directory
 * - Supports up/down arrow navigation
 * - History is isolated by working directory hash
 *
 * @param workDir - The current working directory path
 * @returns Command history management functions and state
 *
 * @example
 * ```tsx
 * const { addCommand, navigateUp, navigateDown, historyCount } = useCommandHistory('/home/user/project')
 *
 * // Add command to history
 * addCommand('npm run build')
 *
 * // Handle keyboard navigation
 * const handleKeyDown = (e: KeyboardEvent) => {
 *   if (e.key === 'ArrowUp') {
 *     const olderCmd = navigateUp()
 *     if (olderCmd) setInput(olderCmd)
 *   } else if (e.key === 'ArrowDown') {
 *     const newerCmd = navigateDown()
 *     setInput(newerCmd ?? '')
 *   }
 * }
 * ```
 */
export function useCommandHistory(workDir: string): UseCommandHistoryReturn {
  // Create unique storage key based on working directory hash
  const storageKey = useMemo(() => {
    const hash = hashString(workDir)
    return `cmd-history-${hash}`
  }, [workDir])

  // Persist history to localStorage
  const [history, setHistory, { removeItem }] = useLocalStorageState<CommandHistoryItem[]>(
    storageKey,
    {
      defaultValue: [],
    }
  )

  // Navigation index: -1 means not navigating, 0+ is position from end of history
  const [navIndex, setNavIndex] = useState(-1)

  /**
   * Add a command to history.
   * Skips empty commands and duplicates of the most recent command.
   */
  const addCommand = useCallback(
    (command: string) => {
      const trimmed = command.trim()
      if (!trimmed) return

      // Skip if same as last command (avoid duplicates)
      if (history.length > 0 && history[history.length - 1].command === trimmed) {
        return
      }

      setHistory((prev) => {
        const newHistory = [
          ...prev,
          {
            command: trimmed,
            timestamp: Date.now(),
          },
        ]
        // Keep only last MAX_HISTORY_SIZE commands
        if (newHistory.length > MAX_HISTORY_SIZE) {
          return newHistory.slice(-MAX_HISTORY_SIZE)
        }
        return newHistory
      })

      // Reset navigation when adding new command
      setNavIndex(-1)
    },
    [history, setHistory]
  )

  /**
   * Get the current history array.
   */
  const getHistory = useCallback(() => {
    return history ?? []
  }, [history])

  /**
   * Clear all history for current directory.
   */
  const clearHistory = useCallback(() => {
    removeItem()
    setNavIndex(-1)
  }, [removeItem])

  /**
   * Navigate to older command (pressing up arrow).
   * Returns the older command string, or null if at the beginning.
   */
  const navigateUp = useCallback(() => {
    const currentHistory = history ?? []
    if (currentHistory.length === 0) return null

    // Calculate new index (from end of array)
    const newIndex = Math.min(navIndex + 1, currentHistory.length - 1)
    setNavIndex(newIndex)

    // Get command from end of array minus index
    const cmdIndex = currentHistory.length - 1 - newIndex
    return currentHistory[cmdIndex]?.command ?? null
  }, [history, navIndex])

  /**
   * Navigate to newer command (pressing down arrow).
   * Returns the newer command string, or null if at the end.
   */
  const navigateDown = useCallback(() => {
    const currentHistory = history ?? []
    if (navIndex <= 0) {
      // At or past the newest command
      setNavIndex(-1)
      return null
    }

    const newIndex = navIndex - 1
    setNavIndex(newIndex)

    if (newIndex === 0) {
      // At the newest command
      return currentHistory[currentHistory.length - 1]?.command ?? null
    }

    const cmdIndex = currentHistory.length - 1 - newIndex
    return currentHistory[cmdIndex]?.command ?? null
  }, [history, navIndex])

  /**
   * Reset navigation state.
   * Call this when user starts typing or submits a command.
   */
  const resetNavigation = useCallback(() => {
    setNavIndex(-1)
  }, [])

  return {
    addCommand,
    getHistory,
    clearHistory,
    navigateUp,
    navigateDown,
    resetNavigation,
    historyCount: (history ?? []).length,
  }
}
