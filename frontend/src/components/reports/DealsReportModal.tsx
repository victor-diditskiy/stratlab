import { useState, useMemo } from 'react'
import type { DealListReportData, DealItem } from '../../types'
import { ModalShell } from '../ModalShell'
import { formatMetricValue } from '../../utils/formatting'

interface DealsReportModalProps {
  data: DealListReportData
  onClose: () => void
}

export function DealsReportModal({ data, onClose }: DealsReportModalProps) {
  const [sortField, setSortField] = useState<'in_date' | 'profit_rel' | null>(null)
  const [sortAsc, setSortAsc] = useState(true)

  if (!data.deals || data.deals.length === 0) {
    return (
      <ModalShell title="Список сделок" onClose={onClose} className="modal-wide">
        <p>Нет сделок</p>
      </ModalShell>
    )
  }

  const deals = data.deals as DealItem[]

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
        const aCalc = a.profit_rel
        const bCalc = b.profit_rel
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
    <ModalShell title="Список сделок" onClose={onClose} className="modal-wide">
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
              return (
                <tr key={deal.num}>
                  <td>{deal.num}</td>
                  <td>{deal.ticker}</td>
                  <td>{deal.type}</td>
                  <td>{deal.in_date ? new Date(deal.in_date).toLocaleDateString('ru-RU') : '—'}</td>
                  <td>{deal.out_date ? new Date(deal.out_date).toLocaleDateString('ru-RU') : '—'}</td>
                  <td>{formatMetricValue(deal.in_price, 'number')}</td>
                  <td>{formatMetricValue(deal.out_price, 'number')}</td>
                  <td>{formatMetricValue(deal.size, 'number')}</td>
                  <td>{formatMetricValue(deal.commission, 'number')}</td>
                  <td className={deal.profit == null ? '' : deal.profit >= 0 ? 'profit' : 'loss'}>{formatMetricValue(deal.profit, 'number')}</td>
                  <td className={deal.profit_rel == null ? '' : deal.profit_rel >= 0 ? 'profit' : 'loss'}>{formatMetricValue(deal.profit_rel, 'percent')}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </ModalShell>
  )
}
