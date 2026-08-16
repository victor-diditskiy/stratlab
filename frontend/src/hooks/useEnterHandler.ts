import { useEffect } from 'react'

/**
 * Хук для глобального обработчика Enter.
 * Добавляет фильтр при нажатии Enter, игнорируя нажатия внутри модалок.
 */
export function useEnterHandler(handler: () => void) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement
      if (target.closest('.modal-overlay') || target.closest('.saved-filter-dropdown-container')) {
        return
      }
      if (e.key === 'Enter') {
        e.preventDefault()
        handler()
      }
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [handler])
}
