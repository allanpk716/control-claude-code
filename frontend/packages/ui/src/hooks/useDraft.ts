import useLocalStorageState from 'use-local-storage-state'

const DRAFT_KEY = 'chat-draft'

/**
 * Hook for persisting chat draft in localStorage.
 *
 * Features:
 * - Persists draft across page refresh
 * - SSR safe (handles undefined gracefully)
 * - Simple API: draft, setDraft, clearDraft
 */
export function useDraft() {
  const [draft, setDraft] = useLocalStorageState<string>(DRAFT_KEY, {
    defaultValue: '',
  })

  const clearDraft = () => setDraft('')

  return {
    draft: draft ?? '',
    setDraft,
    clearDraft,
  }
}
