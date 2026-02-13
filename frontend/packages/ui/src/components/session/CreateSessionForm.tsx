import * as React from 'react'
import { useCallback, useState } from 'react'
import { DirectoryPicker } from './DirectoryPicker'

export interface CreateSessionFormProps {
  /** Callback when form is submitted with valid data */
  onSubmit: (workingDirectory: string, name?: string) => Promise<void>
  /** Callback when cancel button is clicked */
  onCancel: () => void
  /** Async path validation callback */
  onValidatePath: (path: string) => Promise<{ valid: boolean; error?: string }>
  /** Default session name prefix (default: "Session") */
  defaultNamePrefix?: string
  /** Additional CSS classes */
  className?: string
}

/**
 * CreateSessionForm component for creating new sessions.
 *
 * Features:
 * - Inline form that expands at top of session list
 * - DirectoryPicker for working directory selection
 * - Optional session name input (defaults to "Session 1", "Session 2", etc.)
 * - Real-time path validation
 * - Create button disabled until valid path entered
 * - Loading state during submission
 * - Error message display on submission failure
 */
export function CreateSessionForm({
  onSubmit,
  onCancel,
  onValidatePath,
  defaultNamePrefix = 'Session',
  className,
}: CreateSessionFormProps) {
  const [workingDirectory, setWorkingDirectory] = useState('')
  const [sessionName, setSessionName] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [isValidPath, setIsValidPath] = useState<boolean | null>(null)
  const [submitError, setSubmitError] = useState<string | null>(null)

  // Handle path validation result
  const handleValidate = useCallback(
    async (path: string) => {
      const result = await onValidatePath(path)
      setIsValidPath(result.valid)
      return result
    },
    [onValidatePath]
  )

  // Handle form submission
  const handleSubmit = useCallback(async () => {
    if (!workingDirectory.trim() || !isValidPath || isSubmitting) return

    setIsSubmitting(true)
    setSubmitError(null)

    try {
      // Use provided name or undefined (parent will generate default)
      const name = sessionName.trim() || undefined
      await onSubmit(workingDirectory.trim(), name)

      // Reset form on success
      setWorkingDirectory('')
      setSessionName('')
      setIsValidPath(null)
    } catch (err) {
      setSubmitError(
        err instanceof Error ? err.message : 'Failed to create session'
      )
    } finally {
      setIsSubmitting(false)
    }
  }, [workingDirectory, isValidPath, isSubmitting, sessionName, onSubmit])

  // Handle cancel click
  const handleCancel = useCallback(() => {
    if (isSubmitting) return
    setWorkingDirectory('')
    setSessionName('')
    setIsValidPath(null)
    setSubmitError(null)
    onCancel()
  }, [isSubmitting, onCancel])

  // Can submit if we have a valid path and not currently submitting
  const canSubmit = isValidPath === true && !isSubmitting && workingDirectory.trim()

  return (
    <div
      className={`bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 space-y-4 ${className ?? ''}`}
    >
      {/* Header */}
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-medium text-gray-900 dark:text-gray-100">
          Create New Session
        </h3>
        <button
          type="button"
          onClick={handleCancel}
          disabled={isSubmitting}
          className="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-50 transition-colors"
          aria-label="Cancel"
        >
          <svg
            className="h-5 w-5"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M6 18L18 6M6 6l12 12"
            />
          </svg>
        </button>
      </div>

      {/* Working Directory */}
      <div className="space-y-1">
        <label
          htmlFor="working-directory"
          className="block text-sm font-medium text-gray-700 dark:text-gray-300"
        >
          Working Directory <span className="text-red-500">*</span>
        </label>
        <DirectoryPicker
          value={workingDirectory}
          onChange={setWorkingDirectory}
          onValidate={handleValidate}
          disabled={isSubmitting}
          placeholder="Enter or select directory path..."
        />
      </div>

      {/* Session Name (Optional) */}
      <div className="space-y-1">
        <label
          htmlFor="session-name"
          className="block text-sm font-medium text-gray-700 dark:text-gray-300"
        >
          Session Name{' '}
          <span className="text-xs text-gray-400 dark:text-gray-500">
            (optional, defaults to "{defaultNamePrefix} N")
          </span>
        </label>
        <input
          id="session-name"
          type="text"
          value={sessionName}
          onChange={(e) => setSessionName(e.target.value)}
          disabled={isSubmitting}
          placeholder={`e.g., My Project`}
          className="w-full px-3 py-2 text-sm rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        />
      </div>

      {/* Submission Error */}
      {submitError && (
        <div className="flex items-start gap-2 p-3 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-md">
          <svg
            className="h-5 w-5 text-red-500 dark:text-red-400 flex-shrink-0 mt-0.5"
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
          <span className="text-sm text-red-600 dark:text-red-400">
            {submitError}
          </span>
        </div>
      )}

      {/* Action Buttons */}
      <div className="flex items-center justify-end gap-3 pt-2">
        <button
          type="button"
          onClick={handleCancel}
          disabled={isSubmitting}
          className="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-gray-100 dark:bg-gray-700 hover:bg-gray-200 dark:hover:bg-gray-600 rounded-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-gray-500"
        >
          Cancel
        </button>
        <button
          type="button"
          onClick={handleSubmit}
          disabled={!canSubmit}
          className="px-4 py-2 text-sm font-medium text-white bg-blue-500 hover:bg-blue-600 rounded-md transition-colors disabled:bg-gray-300 dark:disabled:bg-gray-600 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          {isSubmitting ? (
            <span className="flex items-center gap-2">
              <svg
                className="animate-spin h-4 w-4"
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
              Creating...
            </span>
          ) : (
            'Create'
          )}
        </button>
      </div>
    </div>
  )
}
