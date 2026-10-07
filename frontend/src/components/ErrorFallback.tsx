import { useState } from 'react'
import type { FallbackProps } from 'react-error-boundary'

/**
 * Fallback для страничных ErrorBoundary (CubePage, Scatter3DPage).
 * Показывает toast с ошибкой в правом нижнем углу.
 * Sidebar (NavMenu) остаётся жив — пользователь может перейти в другой раздел.
 */
export function ToastErrorFallback({ error }: FallbackProps) {
  const [dismissed, setDismissed] = useState(false)
  const [showTrace, setShowTrace] = useState(false)
  const errorMessage = error instanceof Error ? error.message : String(error)
  const errorStack = error instanceof Error ? error.stack ?? '' : ''

  if (dismissed) {
    return <div className="error-fallback-empty" />
  }

  return (
    <div className="error-fallback-wrapper">
      <div className="error-fallback-empty">
        <span>Страница временно недоступна. Перейдите в другой раздел через меню слева.</span>
      </div>
      <div className="error-toast" role="alert">
        <div className="error-toast-content">
          <span className="error-toast-icon">⚠️</span>
          <div className="error-toast-text">
            <strong>Ошибка</strong>
            <p className="error-toast-message">{errorMessage}</p>
            <button
              className="error-toast-trace-toggle"
              onClick={() => setShowTrace(!showTrace)}
            >
              {showTrace ? '▲' : '▼'} {showTrace ? 'Скрыть' : 'Показать'} trace
            </button>
            {showTrace && (
              <pre className="error-toast-trace">{errorStack || errorMessage}</pre>
            )}
          </div>
          <div className="error-toast-actions">
            <button
              className="error-toast-copy"
              onClick={() => navigator.clipboard.writeText(errorStack || errorMessage)}
              title="Копировать trace"
              aria-label="Копировать trace"
            >
              📋
            </button>
            <button
              className="error-toast-close"
              onClick={() => setDismissed(true)}
              aria-label="Закрыть"
            >
              ✕
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

/**
 * Fallback для глобального ErrorBoundary (весь layout + роуты).
 * Полноэкранная заглушка с кнопками "Попробовать снова" и "На главную".
 */
export function FullPageErrorFallback({ error, resetErrorBoundary }: FallbackProps) {
  const errorMessage = error instanceof Error ? error.message : String(error)
  return (
    <div className="error-fallback-fullpage">
      <div className="error-card">
        <div className="error-card-emoji">💥</div>
        <h2>Что-то пошло не так</h2>
        <p className="error-card-message">{errorMessage}</p>
        <div className="error-card-actions">
          <button className="btn-primary" onClick={resetErrorBoundary}>
            ⟳ Попробовать снова
          </button>
          <button className="btn-secondary" onClick={() => window.location.href = '/'}>
            🏠 На главную
          </button>
        </div>
      </div>
    </div>
  )
}
