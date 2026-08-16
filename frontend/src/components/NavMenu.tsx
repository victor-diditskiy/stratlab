import { useLocation, NavLink } from 'react-router-dom'

const NAV_ITEMS: { to: string; label: string; className?: string }[] = [
  { to: '/', label: 'Главная' },
  { to: '/executions', label: 'Прогоны' },
  { to: '/reports', label: 'Отчеты' },
  { to: '/analytics', label: 'Аналитика' },
  { to: '/analytics/comparison', label: 'Сравнение отчетов', className: 'sub-nav' },
  { to: '/analytics/cube', label: 'Куб данных', className: 'sub-nav' },
  { to: '/analytics/cube/scatter', label: '3D Scatter Plot', className: 'sub-nav' },
  { to: '/graph_example', label: 'Графики' },
]

/**
 * Компонент навигационного меню.
 * Читает параметры фильтра из текущего URL и передаёт их в ссылки,
 * чтобы фильтр сохранялся при навигации между страницами.
 */
export function NavMenu() {
  const location = useLocation()
  const searchString = location.search

  return (
    <nav className="sidebar-nav">
      {NAV_ITEMS.map(({ to, label, className }) => (
        <NavLink
          key={to}
          to={searchString ? `${to}${searchString}` : to}
          className={className}
          end={to === '/'}
        >
          <span>{label}</span>
        </NavLink>
      ))}
    </nav>
  )
}
