import { useEffect, useState, useMemo } from 'react'
import type { GeneralReportData, CapitalReportData, DealListReportData, DealReportItem, CapitalPoint, Report } from '../types'
import { CapitalChart } from './charts/CapitalChart'

interface ReportModalProps {
  report: Report
  onClose: () => void
}

export function ReportModal({ report, onClose }: ReportModalProps) {
  const [data, setData] = useState<GeneralReportData | CapitalReportData | DealListReportData | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    try {
      // data может быть строкой или объектом
      const parsed = typeof report.data === 'string' ? JSON.parse(report.data) : report.data
      setData(parsed as GeneralReportData | CapitalReportData | DealListReportData)
      setError(null)
    } catch (err) {
      console.error('ReportModal - Failed to parse report data:', err)
      console.error('ReportModal - report.data:', report.data)
      console.error('ReportModal - typeof report.data:', typeof report.data)
      setError('Ошибка парсинга данных отчёта')
    }
  }, [report])

  // Close on escape key
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [onClose])

  const modalClass = `modal-content ${report.report_type === 'deal_list' ? 'modal-wide' : ''}`

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className={modalClass} onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h3>{getReportTitle(report.report_type)}</h3>
          <button className="modal-close" onClick={onClose}>×</button>
        </div>
        <div className="modal-body">
          {error && <p className="error">{error}</p>}
          {data && renderReport(report.report_type, data)}
        </div>
      </div>
    </div>
  )
}

function getReportTitle(type: string): string {
  switch (type) {
    case 'general': return 'Общий отчёт'
    case 'capital': return 'Капитал'
    case 'deal_list': return 'Список сделок'
    default: return 'Отчёт'
  }
}

function renderReport(type: string, data: GeneralReportData | CapitalReportData | DealListReportData) {
  switch (type) {
    case 'general':
      return <GeneralReportView data={data as GeneralReportData} />
    case 'capital':
      return <CapitalReportView data={data as CapitalReportData} />
    case 'deal_list':
      return <DealListReportView data={data as DealListReportData} />
    default:
      return <pre>{JSON.stringify(data, null, 2)}</pre>
  }
}

function GeneralReportView({ data }: { data: GeneralReportData }) {
  const formatNum = (n: number) => n.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
  const formatPercent = (n: number) => `${n.toFixed(2)}%`

  return (
    <div className="report-grid">
      <div className="report-section">
        <h4>Базовые метрики</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Прибыль</td><td>{formatNum(data.total_profit)}</td></tr>
            <tr><td>Прибыль %</td><td>{formatPercent(data.profit_percent)}</td></tr>
            <tr><td>Комиссия</td><td>{formatNum(data.total_commission)}</td></tr>
            <tr><td>Комиссия %</td><td>{formatPercent(data.total_commission_percent)}</td></tr>
            <tr><td>Проскальзывание</td><td>{formatNum(data.total_slippage)}</td></tr>
            <tr><td>Проскальзывание %</td><td>{formatPercent(data.total_slippage_percent)}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="report-section">
        <h4>Доходность</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Годовая доходность</td><td>{formatPercent(data.annual_return)}</td></tr>
            <tr><td>Месячная доходность</td><td>{formatPercent(data.monthly_return)}</td></tr>
            <tr><td>MFE</td><td>{formatNum(data.total_mfe)}</td></tr>
            <tr><td>MFE %</td><td>{formatPercent(data.total_mfe_percent)}</td></tr>
            <tr><td>MAE</td><td>{formatNum(data.total_mae)}</td></tr>
            <tr><td>MAE %</td><td>{formatPercent(data.total_mae_percent)}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="report-section">
        <h4>Выигрышные сделки</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Количество</td><td>{data.win_count} ({formatPercent(data.win_percent)})</td></tr>
            <tr><td>Общая прибыль</td><td>{formatNum(data.total_win_profit)}</td></tr>
            <tr><td>Средняя прибыль</td><td>{formatNum(data.avg_win_profit)}</td></tr>
            <tr><td>Средняя прибыль %</td><td>{formatPercent(data.avg_win_percent)}</td></tr>
            <tr><td>Max побед подряд</td><td>{data.max_consecutive_wins}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="report-section">
        <h4>Убыточные сделки</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Количество</td><td>{data.lose_count} ({formatPercent(data.lose_percent)})</td></tr>
            <tr><td>Общий убыток</td><td>{formatNum(data.total_loss)}</td></tr>
            <tr><td>Средний убыток</td><td>{formatNum(data.avg_loss)}</td></tr>
            <tr><td>Средний убыток %</td><td>{formatPercent(data.avg_loss_percent)}</td></tr>
            <tr><td>Max поражений подряд</td><td>{data.max_consecutive_losses}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="report-section">
        <h4>Сделки</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Количество сделок</td><td>{data.deal_count}</td></tr>
            <tr><td>Средняя прибыль</td><td>{formatNum(data.avg_profit)}</td></tr>
            <tr><td>Средняя прибыль %</td><td>{formatPercent(data.avg_profit_percent)}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="report-section">
        <h4>Риск-метрики</h4>
        <table className="report-table">
          <tbody>
            <tr><td>Max просадка</td><td>{formatNum(data.max_drawdown)}</td></tr>
            <tr><td>Max просадка %</td><td>{formatPercent(data.max_drawdown_percent)}</td></tr>
            <tr><td>Фикс. макс. просадка</td><td>{formatNum(data.fixed_max_drawdown)}</td></tr>
            <tr><td>Фикс. макс. просадка %</td><td>{formatPercent(data.fixed_max_drawdown_percent || 0)}</td></tr>
            <tr><td>Profit Factor</td><td>{formatNum(data.profit_factor)}</td></tr>
            <tr><td>Recovery Factor</td><td>{formatNum(data.recovery_factor)}</td></tr>
            <tr><td>Sharpe Ratio</td><td>{formatNum(data.sharpe_ratio)}</td></tr>
            <tr><td>Sortino Ratio</td><td>{formatNum(data.sortino_ratio)}</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  )
}

function CapitalReportView({ data }: { data: CapitalReportData }) {
  if (!data.capital_curve || data.capital_curve.length === 0) {
    return <p>Нет данных</p>
  }

  const points = data.capital_curve as CapitalPoint[]
  const maxCapital = Math.max(...points.map(p => p.capital))
  const minCapital = Math.min(...points.map(p => p.capital))
  const startCapital = points[0].capital
  const endCapital = points[points.length - 1].capital

  return (
    <div className="capital-report">
      <div className="capital-summary">
        <div>Начальный: <strong>{formatNum(startCapital)}</strong></div>
        <div>Конечный: <strong>{formatNum(endCapital)}</strong></div>
        <div>Max: <strong>{formatNum(maxCapital)}</strong></div>
        <div>Min: <strong>{formatNum(minCapital)}</strong></div>
      </div>
      <CapitalChart data={points} />
    </div>
  )
}

function DealListReportView({ data }: { data: DealListReportData }) {
  const [sortField, setSortField] = useState<'in_date' | 'profit_rel' | null>(null)
  const [sortAsc, setSortAsc] = useState(true)

  if (!data.deals || data.deals.length === 0) {
    return <p>Нет сделок</p>
  }

  const deals = data.deals as DealReportItem[]

  const sortedDeals = useMemo(() => {
    if (!sortField) return deals
    return [...deals].sort((a, b) => {
      const aCalc = a.profit_rel === 0 || Math.abs(a.profit) >= 100
        ? a.size > 0 && a.in_price > 0 ? a.profit / (a.size * a.in_price) : a.profit_rel
        : a.profit_rel
      const bCalc = b.profit_rel === 0 || Math.abs(b.profit) >= 100
        ? b.size > 0 && b.in_price > 0 ? b.profit / (b.size * b.in_price) : b.profit_rel
        : b.profit_rel
      if (sortField === 'in_date') {
        return sortAsc
          ? new Date(a.in_date).getTime() - new Date(b.in_date).getTime()
          : new Date(b.in_date).getTime() - new Date(a.in_date).getTime()
      }
      if (sortField === 'profit_rel') {
        return sortAsc ? aCalc - bCalc : bCalc - aCalc
      }
      return 0
    })
  }, [deals, sortField, sortAsc])

  const handleSort = (field: 'in_date' | 'profit_rel') => {
    if (sortField === field) {
      setSortAsc(!sortAsc)
    } else {
      setSortField(field)
      setSortAsc(true)
    }
  }

  const getSortIcon = (field: 'in_date' | 'profit_rel') => {
    if (sortField !== field) return ''
    return sortAsc ? ' ▲' : ' ▼'
  }

  return (
    <div className="deals-report">
      <p>Всего сделок: {deals.length}</p>
      <table className="report-table deals-table">
        <thead>
          <tr>
            <th>#</th>
            <th>Тикер</th>
            <th>Тип</th>
            <th onClick={() => handleSort('in_date')} style={{ cursor: 'pointer' }}>
              Вход{getSortIcon('in_date')}
            </th>
            <th>Выход</th>
            <th>Цена вх.</th>
            <th>Цена вых.</th>
            <th>Размер</th>
            <th>Ком.</th>
            <th>Прибыль</th>
            <th onClick={() => handleSort('profit_rel')} style={{ cursor: 'pointer' }}>
              Прибыль %{getSortIcon('profit_rel')}
            </th>
          </tr>
        </thead>
        <tbody>
          {sortedDeals.map(deal => {
            // Расчёт profit_rel если он равен 0 или |прибыль| >= 100%
            const isCalculated = deal.profit_rel === 0 || Math.abs(deal.profit) >= 100
            const profitRel = isCalculated && deal.size > 0 && deal.in_price > 0
              ? deal.profit / (deal.size * deal.in_price)
              : deal.profit_rel
            return (
              <tr key={deal.num}>
                <td>{deal.num}</td>
                <td>{deal.ticker}</td>
                <td>{deal.type}</td>
                <td>{new Date(deal.in_date).toLocaleDateString('ru-RU')}</td>
                <td>{new Date(deal.out_date).toLocaleDateString('ru-RU')}</td>
                <td>{deal.in_price.toFixed(2)}</td>
                <td>{deal.out_price.toFixed(2)}</td>
                <td>{deal.size}</td>
                <td>{deal.commission.toFixed(2)}</td>
                <td className={deal.profit >= 0 ? 'profit' : 'loss'}>{deal.profit.toFixed(2)}</td>
                <td className={profitRel >= 0 ? 'profit' : 'loss'}>{(profitRel * 100).toFixed(2)}%{isCalculated && deal.size > 0 && deal.in_price > 0 ? ' *' : ''}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function formatNum(n: number): string {
  return n.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
}