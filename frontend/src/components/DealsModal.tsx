import { useMemo, useState } from 'react'
import type { DealItem } from '../types'
import { useDeals } from '../api/hooks'
import { ModalShell } from './ModalShell'
import { formatMetricValue } from '../utils/formatting'

interface DealsModalProps {
  executionId: string
  onClose: () => void
}

export function DealsModal({ executionId, onClose }: DealsModalProps) {
  const { data: deals = [], isFetching, isError } = useDeals(executionId)

  return (
    <ModalShell title="Сделки" onClose={onClose} className="modal-wide">
      {isFetching && <div className="spinner"></div>}
      {isError && <p className="error">Не удалось загрузить сделки</p>}
      {!isFetching && !isError && <DealsTable deals={deals} />}
    </ModalShell>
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
        if (a.profit_rel == null && b.profit_rel == null) return 0
        if (a.profit_rel == null) return 1
        if (b.profit_rel == null) return -1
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
              <td>{deal.type === 'long' ? 'L' : 'S'}</td>
              <td>{new Date(deal.in_date).toLocaleDateString('ru-RU')}</td>
              <td>{formatMetricValue(deal.in_price, 'number')}</td>
              <td>{deal.out_date ? new Date(deal.out_date).toLocaleDateString('ru-RU') : '-'}</td>
              <td>{formatMetricValue(deal.out_price, 'number')}</td>
              <td>{formatMetricValue(deal.size, 'number')}</td>
              <td>{formatMetricValue(deal.commission, 'number')}</td>
              <td className={deal.profit == null ? '' : deal.profit >= 0 ? 'profit' : 'loss'}>{formatMetricValue(deal.profit, 'number')}</td>
              <td className={deal.profit_rel == null ? '' : deal.profit_rel >= 0 ? 'profit' : 'loss'}>{formatMetricValue(deal.profit_rel, 'percent')}</td>
              <td>{formatMetricValue(deal.mfe, 'number')}</td>
              <td className={deal.mfe_rel == null ? '' : deal.mfe_rel >= 0 ? 'profit' : 'loss'}>{formatMetricValue(deal.mfe_rel, 'percent')}</td>
              <td className={deal.mae == null ? '' : deal.mae < 0 ? 'loss' : ''}>{formatMetricValue(deal.mae, 'number')}</td>
              <td className={deal.mae_rel == null ? '' : deal.mae_rel < 0 ? 'loss' : ''}>{formatMetricValue(deal.mae_rel, 'percent')}</td>
              <td>{formatMetricValue(deal.slippage, 'number')}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
