import { useCallback, useEffect, useRef, useState } from 'react'
import TextareaAutosize from 'react-textarea-autosize'
import { Resizable, type ResizeCallback } from 're-resizable'
import useLocalStorageState from 'use-local-storage-state'
import { FormatToolbar } from './FormatToolbar'
import { SlashCommandMenu } from './SlashCommandMenu'
import { useSlashCommands } from '../../hooks/useSlashCommands'
import { useCommandHistory } from '../../hooks/useCommandHistory'
import type { SlashCommand } from '../../hooks/useSlashCommands'

export interface ChatInputProps {
  /** Callback when message is sent */
  onSend: (message: string) => void
  /** Callback when stop button is clicked */
  onStop?: () => void
  /** Whether AI is currently streaming a response */
  isStreaming?: boolean
  /** Disable the input */
  disabled?: boolean
  /** Placeholder text for the textarea */
  placeholder?: string
  /** Additional CSS classes */
  className?: string
  /** Callback to execute a shell command (! prefix) */
  sendExecuteCommand?: (commandId: string, command: string) => void
  /** Session ID for slash commands */
  sessionId?: string | null
  /** Working directory for command history */
  workDir?: string
}

const MIN_HEIGHT = 80
const MAX_HEIGHT = 400
const DEFAULT_HEIGHT = 120
const DRAFT_KEY = 'chat-draft'
const HEIGHT_KEY = 'chat-input-height'
const ENTER_MODE_KEY = 'enter-mode'

/**
 * ChatInput component with auto-expanding textarea, draggable resize,
 * formatting toolbar, slash command autocomplete, and draft persistence.
 *
 * Features:
 * - Auto-expanding textarea (react-textarea-autosize)
 * - Draggable height resize (re-resizable)
 * - FormatToolbar for markdown formatting
 * - Slash command autocomplete with fuzzy matching
 * - Command history navigation (up/down arrows)
 * - Enter sends (default), Shift+Enter newline, mode toggleable
 * - Ctrl+Enter always sends
 * - ESC stops generation (if streaming) or closes slash menu
 * - Auto-focus on mount
 * - Draft persistence in localStorage
 * - Input height persistence
 * - Character count display
 */
export function ChatInput({
  onSend,
  onStop,
  isStreaming = false,
  disabled = false,
  placeholder = 'Type a message...',
  className,
  sendExecuteCommand,
  sessionId = null,
  workDir = '',
}: ChatInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const [draft, setDraft] = useLocalStorageState<string>(DRAFT_KEY, { defaultValue: '' })
  const [height, setHeight] = useLocalStorageState<number>(HEIGHT_KEY, { defaultValue: DEFAULT_HEIGHT })
  const [enterMode, setEnterMode] = useLocalStorageState<'send' | 'newline'>(ENTER_MODE_KEY, { defaultValue: 'send' })

  // Slash command menu state
  const [showSlashMenu, setShowSlashMenu] = useState(false)

  // Hooks for slash commands and history
  const { commands } = useSlashCommands(sessionId)
  const { addCommand, navigateUp, navigateDown, resetNavigation } = useCommandHistory(workDir)

  // Track character count
  const charCount = draft.length

  // Auto-focus on mount
  useEffect(() => {
    textareaRef.current?.focus()
  }, [])

  // Handle draft change and slash menu trigger
  const handleDraftChange = useCallback(
    (e: React.ChangeEvent<HTMLTextAreaElement>) => {
      const value = e.target.value
      setDraft(value)
      // Show menu only when input starts with '/' and no space yet
      setShowSlashMenu(value.startsWith('/') && !value.includes(' '))
    },
    [setDraft]
  )

  // Handle slash command selection
  const handleSlashCommandSelect = useCallback(
    (cmd: SlashCommand) => {
      setDraft(cmd.name + ' ') // Add space for parameters
      setShowSlashMenu(false)
      setTimeout(() => textareaRef.current?.focus(), 0)
    },
    [setDraft]
  )

  // Handle send
  const handleSend = useCallback(() => {
    const trimmed = draft.trim()
    if (trimmed && !disabled) {
      // Add to command history
      addCommand(trimmed)

      // Check if it's a shell command (starts with !)
      if (trimmed.startsWith('!') && sendExecuteCommand) {
        const shellCommand = trimmed.slice(1).trim()
        if (shellCommand) {
          const commandId = crypto.randomUUID()
          sendExecuteCommand(commandId, shellCommand)
          setDraft('')
          resetNavigation()
          setShowSlashMenu(false)
          setTimeout(() => textareaRef.current?.focus(), 0)
        }
      } else {
        // Regular message
        onSend(trimmed)
        setDraft('')
        resetNavigation()
        setShowSlashMenu(false)
        setTimeout(() => textareaRef.current?.focus(), 0)
      }
    }
  }, [draft, disabled, onSend, sendExecuteCommand, setDraft, addCommand, resetNavigation])

  // Handle keyboard shortcuts
  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
      // If slash menu is open, let it handle keyboard events (via window listener)
      // Just skip our custom handling here
      if (showSlashMenu) {
        // Tab/Enter/Escape/ArrowUp/ArrowDown are handled by SlashCommandMenu
        return
      }

      // ESC stops generation
      if (e.key === 'Escape' && isStreaming && onStop) {
        e.preventDefault()
        onStop()
        return
      }

      // History navigation when not in slash mode
      if (e.key === 'ArrowUp' && !e.shiftKey && !e.ctrlKey && !e.metaKey && !draft.startsWith('/')) {
        e.preventDefault()
        const cmd = navigateUp()
        if (cmd !== null) setDraft(cmd)
        return
      }
      if (e.key === 'ArrowDown' && !e.shiftKey && !e.ctrlKey && !e.metaKey && !draft.startsWith('/')) {
        e.preventDefault()
        const cmd = navigateDown()
        if (cmd !== null) setDraft(cmd)
        return
      }

      // Ctrl/Cmd + Enter always sends
      if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
        e.preventDefault()
        handleSend()
        return
      }

      // Enter key behavior based on mode
      if (e.key === 'Enter' && !e.shiftKey && !e.ctrlKey && !e.metaKey) {
        if (enterMode === 'send') {
          e.preventDefault()
          handleSend()
        }
        // If enterMode === 'newline', default behavior (Shift+Enter always adds newline)
      }

      // Format shortcuts
      if (e.ctrlKey || e.metaKey) {
        if (e.key === 'b' || e.key === 'B') {
          e.preventDefault()
          applyFormat('bold')
        } else if (e.key === 'i' || e.key === 'I') {
          e.preventDefault()
          applyFormat('italic')
        } else if (e.key === 'e' || e.key === 'E') {
          e.preventDefault()
          applyFormat('code')
        } else if (e.key === 'k' || e.key === 'K') {
          e.preventDefault()
          applyFormat('link')
        }
      }
    },
    [draft, enterMode, handleSend, isStreaming, onStop, showSlashMenu, navigateUp, navigateDown, setDraft]
  )

  // Apply markdown formatting
  const applyFormat = useCallback(
    (format: 'bold' | 'italic' | 'code' | 'link') => {
      const textarea = textareaRef.current
      if (!textarea) return

      const start = textarea.selectionStart
      const end = textarea.selectionEnd
      const selectedText = draft.substring(start, end)

      let formattedText: string
      let cursorOffset: number

      switch (format) {
        case 'bold':
          formattedText = `**${selectedText || 'bold text'}**`
          cursorOffset = selectedText ? formattedText.length : 2
          break
        case 'italic':
          formattedText = `_${selectedText || 'italic text'}_`
          cursorOffset = selectedText ? formattedText.length : 1
          break
        case 'code':
          formattedText = `\`${selectedText || 'code'}\``
          cursorOffset = selectedText ? formattedText.length : 1
          break
        case 'link':
          formattedText = `[${selectedText || 'link text'}](url)`
          cursorOffset = selectedText ? formattedText.length : 1
          break
      }

      const newText = draft.substring(0, start) + formattedText + draft.substring(end)
      setDraft(newText)

      // Restore cursor position
      requestAnimationFrame(() => {
        textarea.focus()
        const newCursorPos = start + cursorOffset
        textarea.setSelectionRange(newCursorPos, newCursorPos)
      })
    },
    [draft, setDraft]
  )

  // Handle resize
  const handleResize: ResizeCallback = useCallback(
    (_e, _direction, _ref, d) => {
      setHeight((prev) => Math.min(MAX_HEIGHT, Math.max(MIN_HEIGHT, (prev ?? DEFAULT_HEIGHT) + d.height)))
    },
    [setHeight]
  )

  const isEmpty = draft.trim().length === 0

  return (
    <div className={`relative bg-white dark:bg-gray-900 ${className ?? ''}`}>
      {/* Slash command menu - rendered above input */}
      {showSlashMenu && (
        <SlashCommandMenu
          commands={commands}
          inputValue={draft}
          isOpen={showSlashMenu}
          onSelect={handleSlashCommandSelect}
          onClose={() => setShowSlashMenu(false)}
          anchorRef={textareaRef}
        />
      )}

      <Resizable
        defaultSize={{ height: height ?? DEFAULT_HEIGHT, width: '100%' }}
        minHeight={MIN_HEIGHT}
        maxHeight={MAX_HEIGHT}
        enable={{ top: false, right: false, bottom: true, left: false }}
        onResizeStop={handleResize}
        className="w-full"
      >
        <div className="flex flex-col h-full border border-gray-300 dark:border-gray-600 rounded-lg overflow-hidden">
          {/* Format toolbar */}
          <FormatToolbar
            onFormat={applyFormat}
            enterMode={enterMode ?? 'send'}
            onEnterModeChange={setEnterMode}
          />

          {/* Textarea area */}
          <div className="flex-1 relative overflow-hidden">
            <TextareaAutosize
              ref={textareaRef}
              value={draft}
              onChange={handleDraftChange}
              onKeyDown={handleKeyDown}
              placeholder={placeholder ?? 'Message Claude... (type !command for shell)'}
              disabled={disabled}
              className="w-full h-full p-3 resize-none border-0 outline-none bg-transparent text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500"
              minRows={2}
              maxRows={15}
            />

            {/* Character count */}
            <div className="absolute bottom-2 left-3 text-xs text-gray-400 dark:text-gray-500">
              {charCount} chars
            </div>
          </div>

          {/* Bottom bar */}
          <div className="flex items-center justify-between px-3 py-2 border-t border-gray-200 dark:border-gray-700">
            {/* Shortcut hints */}
            <div className="text-xs text-gray-400 dark:text-gray-500">
              {enterMode === 'send' ? (
                <span>Enter to send, Shift+Enter for newline</span>
              ) : (
                <span>Ctrl+Enter to send, Enter for newline</span>
              )}
              {isStreaming && <span className="ml-2 text-gray-500">ESC to stop</span>}
            </div>

            {/* Send/Stop button */}
            {isStreaming ? (
              <button
                type="button"
                onClick={onStop}
                disabled={!onStop}
                className="px-4 py-1.5 text-sm font-medium text-white bg-red-500 rounded-md hover:bg-red-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                Stop
              </button>
            ) : (
              <button
                type="button"
                onClick={handleSend}
                disabled={isEmpty || disabled}
                className="px-4 py-1.5 text-sm font-medium text-white bg-blue-500 rounded-md hover:bg-blue-600 disabled:bg-gray-300 dark:disabled:bg-gray-600 disabled:cursor-not-allowed transition-colors"
              >
                Send
              </button>
            )}
          </div>
        </div>
      </Resizable>
    </div>
  )
}
