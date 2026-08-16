import { useEffect } from 'react'

interface ModalShellProps {
  title: string
  onClose: () => void
  className?: string
  children: React.ReactNode
}

/**
 * Общая обёртка для всех модальных окон.
 *
 * - overlay с закрытием по клику
 * - content с stopPropagation
 * - header с title + close-кнопкой
 * - body для children
 * - закрытие по Escape
 */
export function ModalShell({ title, onClose, className, children }: ModalShellProps) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [onClose])

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className={`modal-content${className ? ' ' + className : ''}`} onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h3>{title}</h3>
          <button className="modal-close" onClick={onClose}>×</button>
        </div>
        <div className="modal-body">
          {children}
        </div>
      </div>
    </div>
  )
}
