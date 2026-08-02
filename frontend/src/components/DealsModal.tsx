import { useEffect, useState, useMemo } from 'react'
import type { DealItem } from '../types'
import { config } from '../config'

interface DealsModalProps {
  executionId: string
  onClose: () => void
}

export function DealsModal({ executionId, onClose }: DealsModalProps) {
  const [deals, setDeals] = useState<DealItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const fetchDeals = async () => {
      try {
        setLoading(true)
        const res = await fetch(`${config.apiBaseUrl}/api/v1/deals?execution_id=${executionId}`)
        if (!res.ok) {
          throw new Error(`Ошибка ${res.status}`)
        }
        const data = await res.json()
        setDeals(data.deals)
        setError(null)
      } catch (err) {
        console.error('DealsModal - Failed to fetch deals:', err)
        setError('Не удалось загрузить сделки')
      } finally {
        setLoading(false)
      }
    }

    fetchDeals()
  }, [executionId])

  // Close on escape key
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [onClose])

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content modal-wide" onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h3>Сделки</h3>
          <button className="modal-close" onClick={onClose}>×</button>
        </div>
        <div className="modal-body">
          {loading && <div className="spinner"></div>}
          {error && <p className="error">{error}</p>}
          {!loading && !error && <DealsTable deals={deals} />}
        </div>
      </div>
    </div>
  )
}

function DealsTable({ deals }: { deals: DealItem[] }) {
  const [sortField, setSortField] = useState<'in_date' | 'profit_rel' | null>(null)
  const [sortAsc, setSortAsc] = useState(true)

  if (deals.length === 0) {
    return <p>Нет сделок</p>
  }

  const sortedDeals = useMemo(() => {
    if (!sortField) return deals
    return [...deals].sort((a, b) => {
      if (sortField === 'in_date') {
        return sortAsc
          ? new Date(a.in_date).getTime() - new Date(b.in_date).getTime()
          : new Date(b.in_date).getTime() - new Date(a.in_date).getTime()
      }
      if (sortField === 'profit_rel') {
        return sortAsc ? a.profit_rel - b.profit_rel : b.profit_rel - a.profit_rel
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
            <th>Цена входа</th>
            <th>Выход</th>
            <th>Цена выхода</th>
            <th>Размер</th>
            <th>Ком.</th>
            <th>Прибыль</th>
            <th onClick={() => handleSort('profit_rel')} style={{ cursor: 'pointer' }}>
              Прибыль %{getSortIcon('profit_rel')}
            </th>
            <th>MFE</th>
            <th>MFE %</th>
            <th>MAE</th>
            <th>MAE %</th>
            <th>Проскальз.</th>
          </tr>
        </thead>
        <tbody>
          {sortedDeals.map((deal, idx) => (
            <tr key={deal.id}>
              <td>{idx + 1}</td>
              <td>{deal.ticker}</td>
              <td>{deal.deal_type === 'long' ? 'L' : 'S'}</td>
              <td>{new Date(deal.in_date).toLocaleDateString('ru-RU')}</td>
              <td>{deal.in_price?.toFixed(2) ?? '-'}</td>
              <td>{deal.out_date ? new Date(deal.out_date).toLocaleDateString('ru-RU') : '-'}</td>
              <td>{deal.out_price > 0 ? deal.out_price.toFixed(2) : '-'}</td>
              <td>{deal.size}</td>
              <td>{deal.commission?.toFixed(2) ?? '-'}</td>
              <td className={deal.profit >= 0 ? 'profit' : 'loss'}>{deal.profit?.toFixed(2) ?? '-'}</td>
              <td className={deal.profit_rel >= 0 ? 'profit' : 'loss'}>{deal.profit_rel?.toFixed(2) ?? '-'}%</td>
              <td>{deal.mfe?.toFixed(2) ?? '-'}</td>
              <td className={deal.mfe_rel >= 0 ? 'profit' : 'loss'}>{deal.mfe_rel?.toFixed(2) ?? '-'}%</td>
              <td className={deal.mae < 0 ? 'loss' : ''}>{deal.mae?.toFixed(2) ?? '-'}</td>
              <td className={deal.mae_rel < 0 ? 'loss' : ''}>{deal.mae_rel?.toFixed(2) ?? '-'}%</td>
              <td>{deal.slippage?.toFixed(2) ?? '-'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}