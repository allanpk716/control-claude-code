import * as React from 'react'
import { useCallback, useEffect, useRef, useState } from 'react'

export interface DirectoryPickerProps {
  /** Current path value */
  value: string
  /** Callback when path changes */
  onChange: (path: string) => void
  /** Async validation callback - returns valid state and optional error message */
  onValidate: (path: string) => Promise<{ valid: boolean; error?: string }>
  /** Disable the input and browse button */
  disabled?: boolean
  /** Additional CSS classes */
  className?: string
  /** Placeholder text for the input */
  placeholder?: string
}

/**
 * DirectoryPicker component with native OS file picker support and manual input fallback.
 *
 * Features:
 * - Native showDirectoryPicker API support (Chrome/Edge)
 * - Text input fallback for unsupported browsers (Firefox, Safari)
 * - Real-time path validation with loading indicator
 * - Error message display
 * - User can edit path after picker selection
 *
 * Browser support:
 * - Chrome 86+, Edge 86+: Full support with native picker
 * - Firefox, Safari: Text input only (no browse button)
 */
export function DirectoryPicker({
  value,
  onChange,
  onValidate,
  disabled = false,
  className,
  placeholder = 'Enter or select directory path...',
}: DirectoryPickerProps) {
  const [isValidating, setIsValidating] = useState(false)
  const [validationError, setValidationError] = useState<string | null>(null)
  const [isValid, setIsValid] = useState<boolean | null>(null)
  const validationTimeoutRef = useRef<NodeJS.Timeout | null>(null)

  // Check browser support for showDirectoryPicker
  const supportsDirectoryPicker =
    typeof window !== 'undefined' && 'showDirectoryPicker' in window

  // Debounced validation
  useEffect(() => {
    // Clear previous timeout
    if (validationTimeoutRef.current) {
      clearTimeout(validationTimeoutRef.current)
    }

    // Reset state if empty
    if (!value.trim()) {
      setIsValidating(false)
      setValidationError(null)
      setIsValid(null)
      return
    }

    // Start validation
    setIsValidating(true)
    setValidationError(null)

    // Debounce by 300ms
    validationTimeoutRef.current = setTimeout(async () => {
      try {
        const result = await onValidate(value)
        setIsValid(result.valid)
        setValidationError(result.error ?? null)
      } catch {
        setIsValid(false)
        setValidationError('Validation failed')
      } finally {
        setIsValidating(false)
      }
    }, 300)

    return () => {
      if (validationTimeoutRef.current) {
        clearTimeout(validationTimeoutRef.current)
      }
    }
  }, [value, onValidate])

  // Handle native directory picker
  const handleBrowse = useCallback(async () => {
    if (!supportsDirectoryPicker || disabled) return

    try {
      // TypeScript doesn't have types for showDirectoryPicker
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const handle = await (window as any).showDirectoryPicker({
        mode: 'readwrite',
      })

      // Use the directory name - user can edit full path manually if needed
      // The handle.name is just the folder name, not the full path
      // For full path, we'd need to read from handle which requires permissions
      onChange(handle.name)
    } catch (err) {
      // User cancelled or error - don't update
      if ((err as Error).name !== 'AbortError') {
        console.error('Directory picker error:', err)
      }
    }
  }, [supportsDirectoryPicker, disabled, onChange])

  // Handle text input change
  const handleInputChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      onChange(e.target.value)
    },
    [onChange]
  )

  // Determine border color based on validation state
  const getBorderColor = () => {
    if (isValidating) return 'border-blue-400 dark:border-blue-500'
    if (isValid === true) return 'border-green-500 dark:border-green-400'
    if (isValid === false) return 'border-red-500 dark:border-red-400'
    return 'border-gray-300 dark:border-gray-600'
  }

  return (
    <div className={`space-y-1 ${className ?? ''}`}>
      <div className={`flex gap-2 items-center`}>
        {/* Text input - always visible */}
        <input
          type="text"
          value={value}
          onChange={handleInputChange}
          disabled={disabled}
          placeholder={placeholder}
          className={`flex-1 px-3 py-2 text-sm rounded-md border ${getBorderColor()} bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400 disabled:opacity-50 disabled:cursor-not-allowed transition-colors`}
        />

        {/* Browse button - only if showDirectoryPicker supported */}
        {supportsDirectoryPicker && (
          <button
            type="button"
            onClick={handleBrowse}
            disabled={disabled}
            className="px-3 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-gray-100 dark:bg-gray-700 hover:bg-gray-200 dark:hover:bg-gray-600 rounded-md border border-gray-300 dark:border-gray-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
          >
            Browse
          </button>
        )}
      </div>

      {/* Validation status */}
      <div className="min-h-[1.25rem] flex items-center gap-2">
        {isValidating && (
          <div className="flex items-center gap-1.5 text-xs text-blue-500 dark:text-blue-400">
            <svg
              className="animate-spin h-3.5 w-3.5"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                className="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                strokeWidth="4"
              />
              <path
                className="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              />
            </svg>
            <span>Validating...</span>
          </div>
        )}

        {!isValidating && validationError && (
          <div className="flex items-center gap-1.5 text-xs text-red-500 dark:text-red-400">
            <svg
              className="h-3.5 w-3.5"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>
            <span>{validationError}</span>
          </div>
        )}

        {!isValidating && isValid === true && value.trim() && (
          <div className="flex items-center gap-1.5 text-xs text-green-500 dark:text-green-400">
            <svg
              className="h-3.5 w-3.5"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M5 13l4 4L19 7"
              />
            </svg>
            <span>Valid directory</span>
          </div>
        )}
      </div>
    </div>
  )
}
