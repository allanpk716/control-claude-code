import { useState, useCallback, useRef } from 'react'

export interface UseAutoScrollOptions {
  /** Threshold for considering "at bottom" (default: 100px) */
  threshold?: number
  /** Whether auto-scroll is enabled (default: true) */
  enabled?: boolean
  /** Callback when user scrolls up (escapes from auto-scroll) */
  onUserScrollUp?: () => void
  /** Callback when user scrolls to bottom */
  onScrollToBottom?: () => void
}

export interface AutoScrollState {
  /** Whether the scroll position is at or near the bottom */
  isAtBottom: boolean
  /** Whether the user has scrolled up (escaped from auto-scroll) */
  hasEscaped: boolean
  /** Programmatically scroll to bottom */
  scrollToBottom: (behavior?: 'smooth' | 'instant') => void
  /** Reset escape state (re-enable auto-scroll) */
  resetEscape: () => void
  /** Handler to attach to scroll events */
  handleScroll: (scrollTop: number, scrollHeight: number, clientHeight: number) => void
  /** Set container ref for direct scroll manipulation */
  setContainerRef: (element: HTMLElement | null) => void
}

/**
 * Hook for managing auto-scroll state in a chat interface.
 *
 * Tracks whether user is at bottom, detects scroll-up gestures,
 * and provides programmatic scroll-to-bottom capability.
 */
export function useAutoScroll(options: UseAutoScrollOptions = {}): AutoScrollState {
  const {
    threshold = 100,
    enabled = true,
    onUserScrollUp,
    onScrollToBottom,
  } = options

  const [isAtBottom, setIsAtBottom] = useState(true)
  const [hasEscaped, setHasEscaped] = useState(false)
  const lastScrollTopRef = useRef(0)
  const containerRef = useRef<HTMLElement | null>(null)

  // Handle scroll events
  const handleScroll = useCallback(
    (scrollTop: number, scrollHeight: number, clientHeight: number) => {
      if (!enabled) return

      // Check if at bottom (within threshold)
      const distanceFromBottom = scrollHeight - scrollTop - clientHeight
      const atBottom = distanceFromBottom <= threshold

      // Detect scroll up (user trying to escape)
      const scrolledUp = scrollTop < lastScrollTopRef.current

      // Update escape state if user scrolled up while at bottom
      if (scrolledUp && isAtBottom && !atBottom) {
        setHasEscaped(true)
        onUserScrollUp?.()
      }

      // Update at-bottom state
      if (atBottom !== isAtBottom) {
        setIsAtBottom(atBottom)
        if (atBottom) {
          onScrollToBottom?.()
        }
      }

      lastScrollTopRef.current = scrollTop
    },
    [enabled, threshold, isAtBottom, onUserScrollUp, onScrollToBottom]
  )

  // Scroll to bottom programmatically
  const scrollToBottom = useCallback(
    (behavior: 'smooth' | 'instant' = 'smooth') => {
      if (containerRef.current) {
        containerRef.current.scrollTo({
          top: containerRef.current.scrollHeight,
          behavior,
        })
      }
      setHasEscaped(false)
      setIsAtBottom(true)
    },
    []
  )

  // Reset escape state
  const resetEscape = useCallback(() => {
    setHasEscaped(false)
  }, [])

  // Sync with container ref
  const setContainerRef = useCallback((element: HTMLElement | null) => {
    containerRef.current = element
  }, [])

  return {
    isAtBottom,
    hasEscaped,
    scrollToBottom,
    resetEscape,
    handleScroll,
    setContainerRef,
  }
}
