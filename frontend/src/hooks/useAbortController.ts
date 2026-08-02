import { useRef, useCallback } from 'react'

/**
 * Хук для управления отменой запросов через AbortController
 */
export function useAbortController(): [
  React.MutableRefObject<AbortController | null>,
  () => void,
  () => void
] {
  const abortControllerRef = useRef<AbortController | null>(null)

  const createNewController = useCallback(() => {
    abortControllerRef.current = new AbortController()
  }, [])

  const abortRequest = useCallback(() => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort()
      abortControllerRef.current = null
    }
  }, [])

  return [abortControllerRef, createNewController, abortRequest]
}