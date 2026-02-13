import { useState, useEffect, useMemo, useCallback, useRef } from 'react'
import Fuse from 'fuse.js'
import type { SlashCommand } from '../../hooks/useSlashCommands'

export interface SlashCommandMenuProps {
  /** Available slash commands */
  commands: SlashCommand[]
  /** Current input value (used for filtering) */
  inputValue: string
  /** Whether the menu is open */
  isOpen: boolean
  /** Callback when a command is selected */
  onSelect: (command: SlashCommand) => void
  /** Callback to close the menu */
  onClose: () => void
  /** Reference to the anchor textarea for positioning */
  anchorRef: React.RefObject<HTMLTextAreaElement>
}

/**
 * Calculate the caret coordinates within a textarea.
 * Uses a hidden div to measure text position for IntelliSense-style placement.
 */
function getCaretCoordinates(
  element: HTMLTextAreaElement
): { top: number; left: number } {
  const { selectionStart } = element
  const text = element.value.substring(0, selectionStart)

  // Create a hidden div to measure text
  const div = document.createElement('div')
  const style = window.getComputedStyle(element)

  div.style.position = 'absolute'
  div.style.visibility = 'hidden'
  div.style.whiteSpace = 'pre-wrap'
  div.style.wordWrap = 'break-word'
  div.style.width = style.width
  div.style.font = style.font
  div.style.padding = style.padding
  div.style.border = style.border
  div.style.boxSizing = style.boxSizing
  div.style.lineHeight = style.lineHeight
  div.textContent = text

  document.body.appendChild(div)

  // Measure the span at cursor position
  const span = document.createElement('span')
  span.textContent = '|' // cursor position marker
  div.appendChild(span)

  const rect = element.getBoundingClientRect()
  const spanRect = span.getBoundingClientRect()

  const coordinates = {
    top: spanRect.top - rect.top,
    left: spanRect.left - rect.left,
  }

  document.body.removeChild(div)

  return coordinates
}

/**
 * SlashCommandMenu provides an autocomplete dropdown for slash commands.
 *
 * Features:
 * - Fuzzy matching using fuse.js (threshold: 0.4)
 * - Keyboard navigation (ArrowUp/Down, Tab/Enter, Escape)
 * - Click outside to close
 * - Positioned near cursor (VS Code IntelliSense style)
 * - Max 5 commands visible at once
 */
export function SlashCommandMenu({
  commands,
  inputValue,
  isOpen,
  onSelect,
  onClose,
  anchorRef,
}: SlashCommandMenuProps) {
  const [selectedIndex, setSelectedIndex] = useState(0)
  const menuRef = useRef<HTMLDivElement>(null)

  // Create fuse instance for fuzzy filtering
  const fuse = useMemo(
    () =>
      new Fuse(commands, {
        keys: ['name'],
        threshold: 0.4,
        ignoreLocation: true,
        minMatchCharLength: 1,
      }),
    [commands]
  )

  // Filter commands based on input (remove leading '/' for search)
  const filteredCommands = useMemo(() => {
    if (!inputValue || inputValue.length < 1) {
      return commands.slice(0, 5) // Show first 5 commands by default
    }

    const searchTerm = inputValue.slice(1) // Remove leading '/'
    if (!searchTerm) {
      return commands.slice(0, 5)
    }

    const results = fuse.search(searchTerm)
    return results.slice(0, 5).map((r) => r.item)
  }, [inputValue, commands, fuse])

  // Reset selected index when filtered commands change
  useEffect(() => {
    setSelectedIndex(0)
  }, [filteredCommands])

  // Handle keyboard navigation
  const handleKeyDown = useCallback(
    (e: KeyboardEvent) => {
      if (!isOpen || filteredCommands.length === 0) return

      switch (e.key) {
        case 'ArrowDown':
          e.preventDefault()
          setSelectedIndex((prev) =>
            prev < filteredCommands.length - 1 ? prev + 1 : 0
          )
          break

        case 'ArrowUp':
          e.preventDefault()
          setSelectedIndex((prev) =>
            prev > 0 ? prev - 1 : filteredCommands.length - 1
          )
          break

        case 'Tab':
        case 'Enter':
          e.preventDefault()
          if (filteredCommands[selectedIndex]) {
            onSelect(filteredCommands[selectedIndex])
          }
          break

        case 'Escape':
          e.preventDefault()
          onClose()
          break
      }
    },
    [isOpen, filteredCommands, selectedIndex, onSelect, onClose]
  )

  // Add keyboard listener when menu is open
  useEffect(() => {
    if (isOpen) {
      window.addEventListener('keydown', handleKeyDown)
      return () => window.removeEventListener('keydown', handleKeyDown)
    }
  }, [isOpen, handleKeyDown])

  // Handle click outside
  useEffect(() => {
    if (!isOpen) return

    const handleClickOutside = (e: MouseEvent) => {
      if (
        menuRef.current &&
        !menuRef.current.contains(e.target as Node) &&
        anchorRef.current &&
        !anchorRef.current.contains(e.target as Node)
      ) {
        onClose()
      }
    }

    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [isOpen, onClose, anchorRef])

  // Calculate menu position
  const menuPosition = useMemo(() => {
    if (!anchorRef.current || !isOpen) {
      return null
    }

    const textarea = anchorRef.current
    const textareaRect = textarea.getBoundingClientRect()
    const cursorCoords = getCaretCoordinates(textarea)

    return {
      position: 'absolute' as const,
      bottom: textareaRect.height - cursorCoords.top + 4, // 4px gap above cursor line
      left: cursorCoords.left,
      zIndex: 50,
    }
  }, [anchorRef, isOpen, inputValue]) // inputValue change triggers reposition

  // Don't render if closed or no commands
  if (!isOpen || !menuPosition || filteredCommands.length === 0) {
    return null
  }

  return (
    <div
      ref={menuRef}
      className="fixed z-50 min-w-[150px] max-w-[300px] bg-white dark:bg-gray-800
                 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700
                 py-1 animate-in fade-in-0 zoom-in-95 duration-150"
      style={menuPosition}
    >
      {/* Command list */}
      <ul className="max-h-[200px] overflow-y-auto">
        {filteredCommands.map((cmd, index) => (
          <li key={cmd.name}>
            <button
              type="button"
              onClick={() => onSelect(cmd)}
              className={`w-full px-3 py-1.5 text-left text-sm font-mono
                ${
                  index === selectedIndex
                    ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
                    : 'text-gray-900 dark:text-gray-100 hover:bg-gray-50 dark:hover:bg-gray-700'
                }`}
            >
              {cmd.name}
              {cmd.placeholder && (
                <span className="text-gray-400 dark:text-gray-500 ml-1">
                  {cmd.placeholder}
                </span>
              )}
            </button>
          </li>
        ))}
      </ul>

      {/* Hint text */}
      <div className="px-3 py-1 text-xs text-gray-400 dark:text-gray-500 border-t border-gray-100 dark:border-gray-700">
        <span className="mr-2">↑↓ navigate</span>
        <span className="mr-2">Tab/Enter select</span>
        <span>Esc close</span>
      </div>
    </div>
  )
}
