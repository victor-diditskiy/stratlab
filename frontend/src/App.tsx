import React, { useState, useEffect } from 'react'
import { Routes, Route, NavLink } from 'react-router-dom'
import { config } from './config'
import { GraphExample } from './pages/GraphExample'
import { ComparisonPage } from './pages/ComparisonPage'
import { ExecutionsPage } from './pages/ExecutionsPage'
import { ReportsPage } from './pages/ReportsPage'
import { CubePageWithTitle } from './pages/CubePage'
import { Scatter3DPageWithTitle } from './pages/Scatter3DPage'
import './App.css'

function App() {
  const [dark, setDark] = useState(() => {
    const saved = localStorage.getItem('theme')
    return saved === 'dark'
  })

  const [healthOk, setHealthOk] = useState<boolean | null>(null)

  useEffect(() => {
    document.documentElement.classList.toggle('dark', dark)
    localStorage.setItem('theme', dark ? 'dark' : 'light')
  }, [dark])

  useEffect(() => {
    const checkHealth = async () => {
      try {
        const res = await fetch(`${config.apiBaseUrl}/api/v1/health`)
        setHealthOk(res.ok)
      } catch {
        setHealthOk(false)
      }
    }

    checkHealth()
    const interval = setInterval(checkHealth, 5000)
    return () => clearInterval(interval)
  }, [])

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="sidebar-header">
          <h1>Бекофис</h1>
        </div>
        <nav className="sidebar-nav">
          <NavLink to="/"><span>Главная</span></NavLink>
          <NavLink to="/executions"><span>Прогоны</span></NavLink>
          <NavLink to="/reports"><span>Отчеты</span></NavLink>
          <NavLink to="/analytics"><span>Аналитика</span></NavLink>
          <NavLink to="/analytics/comparison" className="sub-nav"><span>Сравнение отчетов</span></NavLink>
          <NavLink to="/analytics/cube" className="sub-nav"><span>Куб данных</span></NavLink>
          <NavLink to="/analytics/cube/scatter" className="sub-nav"><span>3D Scatter Plot</span></NavLink>
          <NavLink to="/graph_example"><span>Графики</span></NavLink>
        </nav>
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
          <Route path="/analytics/cube" element={<CubePageWithTitle />} />
          <Route path="/analytics/cube/scatter" element={<Scatter3DPageWithTitle />} />
          <Route path="/graph_example" element={<GraphExample />} />
        </Routes>
      </main>
    </div>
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