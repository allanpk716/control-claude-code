export interface FormatToolbarProps {
  onFormat: (format: 'bold' | 'italic' | 'code' | 'link') => void
  enterMode: 'send' | 'newline'
  onEnterModeChange: (mode: 'send' | 'newline') => void
}

/**
 * FormatToolbar provides formatting buttons for markdown text.
 *
 * Features:
 * - Bold (**), Italic (_), Code (`), Link ([text](url)) buttons
 * - Enter mode toggle (Enter sends vs Ctrl+Enter sends)
 * - Dark mode support
 * - Tooltip hints for keyboard shortcuts
 */
export function FormatToolbar({
  onFormat,
  enterMode,
  onEnterModeChange,
}: FormatToolbarProps) {
  return (
    <div className="flex items-center gap-1 px-2 py-1.5 border-b border-gray-200 dark:border-gray-700">
      {/* Bold button */}
      <button
        type="button"
        onClick={() => onFormat('bold')}
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-600 dark:text-gray-400"
        title="Bold (Ctrl+B)"
      >
        <svg
          className="w-4 h-4"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          strokeWidth={2.5}
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M6.75 4.5h6.75c1.657 0 3 1.119 3 2.5s-1.343 2.5-3 2.5H6.75m0-5v5m0 0h7.5c1.657 0 3 1.119 3 2.5s-1.343 2.5-3 2.5H6.75m0-5v5m0 0h7.5c1.657 0 3 1.119 3 2.5s-1.343 2.5-3 2.5H6.75m0-5v5"
          />
        </svg>
      </button>

      {/* Italic button */}
      <button
        type="button"
        onClick={() => onFormat('italic')}
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-600 dark:text-gray-400"
        title="Italic (Ctrl+I)"
      >
        <svg
          className="w-4 h-4"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          strokeWidth={2}
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M10 4.5h4m-2 0l-4 15m0 0h4"
          />
        </svg>
      </button>

      {/* Code button */}
      <button
        type="button"
        onClick={() => onFormat('code')}
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-600 dark:text-gray-400"
        title="Code (Ctrl+E)"
      >
        <svg
          className="w-4 h-4"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          strokeWidth={2}
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M17.25 6.75L22.5 12l-5.25 5.25m-10.5 0L1.5 12l5.25-5.25m7.5-3l-4.5 16.5"
          />
        </svg>
      </button>

      {/* Link button */}
      <button
        type="button"
        onClick={() => onFormat('link')}
        className="p-1.5 rounded hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-600 dark:text-gray-400"
        title="Link (Ctrl+K)"
      >
        <svg
          className="w-4 h-4"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          strokeWidth={2}
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M13.19 8.688a4.5 4.5 0 011.242 7.244l-4.5 4.5a4.5 4.5 0 01-6.364-6.364l1.757-1.757m13.35-.622l1.757-1.757a4.5 4.5 0 00-6.364-6.364l-4.5 4.5a4.5 4.5 0 001.242 7.244"
          />
        </svg>
      </button>

      {/* Separator */}
      <div className="w-px h-5 bg-gray-200 dark:bg-gray-700 mx-1" />

      {/* Enter mode toggle */}
      <button
        type="button"
        onClick={() => onEnterModeChange(enterMode === 'send' ? 'newline' : 'send')}
        className={`px-2 py-1 rounded text-xs font-medium transition-colors ${
          enterMode === 'send'
            ? 'bg-blue-100 dark:bg-blue-900 text-blue-700 dark:text-blue-300'
            : 'bg-gray-100 dark:bg-gray-800 text-gray-600 dark:text-gray-400'
        }`}
        title={enterMode === 'send' ? 'Enter sends message' : 'Ctrl+Enter sends message'}
      >
        {enterMode === 'send' ? 'Enter' : 'Ctrl+Enter'}
      </button>
    </div>
  )
}
