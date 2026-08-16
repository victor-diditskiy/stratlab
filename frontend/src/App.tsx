import { useState, useEffect } from 'react'
import { Routes, Route } from 'react-router-dom'
import { ErrorBoundary } from 'react-error-boundary'
import { NavMenu, ToastErrorFallback, FullPageErrorFallback } from './components'
import { useHealth } from './api/hooks'
import {
  GraphExample,
  ComparisonPage,
  ExecutionsPage,
  ReportsPage,
  CubePageWithTitle,
  Scatter3DPageWithTitle,
} from './pages'
import './App.css'

function App() {
  const [dark, setDark] = useState(() => {
    const saved = localStorage.getItem('theme')
    return saved === 'dark'
  })

  const { data: healthOk } = useHealth()

  useEffect(() => {
    document.documentElement.classList.toggle('dark', dark)
    localStorage.setItem('theme', dark ? 'dark' : 'light')
  }, [dark])

  return (
    <ErrorBoundary FallbackComponent={FullPageErrorFallback}>
      <div className="layout">
        <aside className="sidebar">
          <div className="sidebar-header">
            <h1>Бекофис</h1>
          </div>
          <NavMenu />
          <div className="sidebar-footer">
            <div className="health-check">
              <span className={`health-status ${healthOk ? 'ok' : healthOk === false ? 'error' : 'loading'}`}>
                {healthOk === null ? '...' : healthOk ? '✓' : '✕'}
              </span>
              <span className="health-label">API</span>
            </div>
            <button
              className="theme-toggle"
              onClick={() => setDark(!dark)}
              aria-label="Переключить тему"
            >
              {dark ? '☀️' : '🌙'}
            </button>
          </div>
        </aside>

        <main className="content">
          <Routes>
            <Route path="/" element={<Page title="Главная" />} />
            <Route path="/executions" element={<ExecutionsPage />} />
            <Route path="/reports" element={<ReportsPage />} />
            <Route path="/analytics" element={<Page title="Аналитика" />} />
            <Route path="/analytics/comparison" element={<ComparisonPage />} />
            <Route path="/analytics/cube" element={
              <ErrorBoundary FallbackComponent={ToastErrorFallback}>
                <CubePageWithTitle />
              </ErrorBoundary>
            } />
            <Route path="/analytics/cube/scatter" element={
              <ErrorBoundary FallbackComponent={ToastErrorFallback}>
                <Scatter3DPageWithTitle />
              </ErrorBoundary>
            } />
            <Route path="/graph_example" element={<GraphExample />} />
          </Routes>
        </main>
      </div>
    </ErrorBoundary>
  )
}

function Page({ title }: { title: string }) {
  useEffect(() => {
    document.title = title
  }, [title])

  return (
    <div className="page">
      <h2>{title}</h2>
      <p>Страница {title.toLowerCase()}</p>
    </div>
  )
}

export default App