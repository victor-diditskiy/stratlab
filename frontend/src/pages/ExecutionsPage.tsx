import { useState, useEffect, useMemo } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { MultiFilter, DealsModal, ConfigModal } from '../components'
import { GeneralReportModal, CapitalReportModal } from '../components/reports'
import { useLabels, useFilterState } from '../hooks'
import { useExecutions, useReportByExecution, useCapitalReport, useDeleteExecutions } from '../api/hooks'
import { buildSearchParams } from '../utils/api'
import { formatMetricValue, parseIdempotencyKey } from '../utils'

export function ExecutionsPage() {
  const queryClient = useQueryClient()

  const [labelFilter, setLabelFilter] = useFilterState('executions')

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

  const [activeParamsString, setActiveParamsString] = useState('')
  const { data: executions = [], isFetching } = useExecutions(activeParamsString)

  const [selectedExecutions, setSelectedExecutions] = useState<Set<string>>(new Set())
  const [deleteMessage, setDeleteMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [selectedDealsExecution, setSelectedDealsExecution] = useState<string | null>(null)
  const [selectedReportExecutionId, setSelectedReportExecutionId] = useState<string | null>(null)
  const [selectedCapitalReportExecId, setSelectedCapitalReportExecId] = useState<string | null>(null)
  const [selectedConfigExecution, setSelectedConfigExecution] = useState<string | null>(null)

  const { data: selectedGeneralReport, isFetching: generalReportLoading } = useReportByExecution(selectedReportExecutionId)
  const { data: capitalReportData, isFetching: capitalReportLoading } = useCapitalReport(selectedCapitalReportExecId)

  const deleteExecutions = useDeleteExecutions()

  // Set page title
  useEffect(() => {
    document.title = 'Прогоны'
  }, [])

  const [limit, setLimit] = useState(500)
  const [sortField, setSortField] = useState<'from_date' | 'total_deals' | 'profit_fraction' | 'annual_return' | 'avg_profit_percent' | 'profit_factor' | 'max_drawdown' | null>(null)
  const [sortAsc, setSortAsc] = useState(true)

  const sortedExecutions = useMemo(() => {
    if (!sortField) return executions
    return [...executions].sort((a, b) => {
      const aVal = a[sortField]
      const bVal = b[sortField]
      if (aVal == null && bVal == null) return 0
      if (aVal == null) return sortAsc ? -1 : 1
      if (bVal == null) return sortAsc ? 1 : -1

      if (sortField === 'from_date') {
        // Для дат парсим и сравниваем как даты
        const aDate = new Date(String(aVal).split(' — ')[0]).getTime()
        const bDate = new Date(String(bVal).split(' — ')[0]).getTime()
        return sortAsc ? aDate - bDate : bDate - aDate
      }

      // Числовая сортировка
      return sortAsc ? Number(aVal) - Number(bVal) : Number(bVal) - Number(aVal)
    })
  }, [executions, sortField, sortAsc])

  const handleSort = (field: typeof sortField) => {
    if (sortField === field) {
      setSortAsc(!sortAsc)
    } else {
      setSortField(field)
      setSortAsc(true)
    }
  }

  const getSortIcon = (field: typeof sortField) => {
    if (sortField !== field) return ''
    return sortAsc ? ' ▲' : ' ▼'
  }

  const buildParamsString = () => {
    return buildSearchParams(labelFilter, { limit }).toString()
  }

  const handleFetchExecutions = () => {
    setSelectedExecutions(new Set())
    setActiveParamsString(buildParamsString())
  }

  const handleSelectExecution = (id: string) => {
    const newSelected = new Set(selectedExecutions)
    if (newSelected.has(id)) {
      newSelected.delete(id)
    } else {
      newSelected.add(id)
    }
    setSelectedExecutions(newSelected)
  }

  const handleSelectAll = () => {
    if (selectedExecutions.size === executions.length) {
      setSelectedExecutions(new Set())
    } else {
      setSelectedExecutions(new Set(executions.map(e => e.id)))
    }
  }

  const handleDeleteSelected = () => {
    if (selectedExecutions.size === 0) return

    if (!confirm(`Удалить ${selectedExecutions.size} прогонов?`)) return

    deleteExecutions.mutate(Array.from(selectedExecutions), {
      onSuccess: (data) => {
        setSelectedExecutions(new Set())
        setDeleteMessage({ type: 'success', text: `Удалено ${data.deleted_count} прогонов` })
        setTimeout(() => setDeleteMessage(null), 3000)
      },
      onError: () => {
        setDeleteMessage({ type: 'error', text: 'Ошибка удаления прогонов' })
        setTimeout(() => setDeleteMessage(null), 3000)
      },
    })
  }

  const cancelSearch = () => {
    queryClient.cancelQueries({ queryKey: ['executions'] })
  }

  return (
    <div className="page">
      <h2>Прогоны</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={setLabelFilter}
        onSaveFilter={() => {}}
        onApplyFilter={setLabelFilter}
        storageKey="executions"
        availableTradingSystems={availableTradingSystems}
      />
      <button
        className="search-button"
        onClick={handleFetchExecutions}
        disabled={isFetching}
      >
        {isFetching ? 'Поиск...' : 'Найти прогоны'}
      </button>

      <div className="limit-selector">
        <label>
          Лимит:
          <select value={limit} onChange={(e) => setLimit(Number(e.target.value))}>
            <option value={50}>50</option>
            <option value={100}>100</option>
            <option value={250}>250</option>
            <option value={500}>500</option>
            <option value={1000}>1000</option>
          </select>
        </label>
      </div>

      {deleteMessage && (
        <div className={`message ${deleteMessage.type}`}>
          {deleteMessage.text}
        </div>
      )}

      {executions.length > 0 && (
        <div className="executions-controls">
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={selectedExecutions.size === executions.length && executions.length > 0}
              onChange={handleSelectAll}
            />
            Выбрать все
          </label>
          <button
            className="delete-button"
            onClick={handleDeleteSelected}
            disabled={selectedExecutions.size === 0 || deleteExecutions.isPending}
          >
            {deleteExecutions.isPending ? 'Удаление...' : `Удалить выбранные (${selectedExecutions.size})`}
          </button>
        </div>
      )}

      {executions.length > 0 ? (
        <table className="reports-table">
          <thead>
            <tr>
              <th></th>
              <th>Название ТС</th>
              <th>ID</th>
              <th onClick={() => handleSort('from_date')} style={{ cursor: 'pointer' }}>
                Период{getSortIcon('from_date')}
              </th>
              <th onClick={() => handleSort('total_deals')} style={{ cursor: 'pointer' }}>
                Сделок{getSortIcon('total_deals')}
              </th>
              <th onClick={() => handleSort('profit_fraction')} style={{ cursor: 'pointer' }}>
                Прибыль %{getSortIcon('profit_fraction')}
              </th>
              <th onClick={() => handleSort('annual_return')} style={{ cursor: 'pointer' }}>
                Годовая доходность %{getSortIcon('annual_return')}
              </th>
              <th onClick={() => handleSort('avg_profit_percent')} style={{ cursor: 'pointer' }}>
                Средняя прибыль %{getSortIcon('avg_profit_percent')}
              </th>
              <th onClick={() => handleSort('profit_factor')} style={{ cursor: 'pointer' }}>
                PF{getSortIcon('profit_factor')}
              </th>
              <th onClick={() => handleSort('max_drawdown')} style={{ cursor: 'pointer' }}>
                Max DD (₽){getSortIcon('max_drawdown')}
              </th>
              <th>Отчеты</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {sortedExecutions.map(exec => (
              <tr key={exec.id}>
                <td>
                  <input
                    type="checkbox"
                    checked={selectedExecutions.has(exec.id)}
                    onChange={() => handleSelectExecution(exec.id)}
                  />
                </td>
                <td>{exec.ts_name}</td>
                <td>
                  {exec.id.slice(0, 16)}...
                  <button
                    className="config-toggle"
                    onClick={() => navigator.clipboard.writeText(exec.id)}
                    title="Копировать ID"
                    style={{ marginLeft: '4px', padding: '2px 6px' }}
                  >
                    📋
                  </button>
                </td>
                <td>{exec.from_date} — {exec.to_date}</td>
                <td>{exec.total_deals}</td>
                <td className={exec.profit_fraction == null ? '' : exec.profit_fraction >= 0 ? 'profit-positive' : 'profit-negative'}>
                  {formatMetricValue(exec.profit_fraction, 'percent')}
                </td>
                <td>{formatMetricValue(exec.annual_return, 'percent')}</td>
                <td>{formatMetricValue(exec.avg_profit_percent, 'percent')}</td>
                <td>{formatMetricValue(exec.profit_factor, 'number')}</td>
                <td>{formatMetricValue(exec.max_drawdown, 'number')}</td>
                <td>
                  <button
                    className="search-button"
                    onClick={() => setSelectedReportExecutionId(exec.id)}
                    disabled={generalReportLoading && selectedReportExecutionId === exec.id}
                  >
                    {(generalReportLoading && selectedReportExecutionId === exec.id) ? '...' : 'Общий отчёт'}
                  </button>
                  <button
                    className="search-button"
                    style={{ marginLeft: '4px' }}
                    onClick={() => setSelectedDealsExecution(exec.id)}
                  >
                    Сделки
                  </button>
                  <button
                    className="search-button"
                    style={{ marginLeft: '4px' }}
                    onClick={() => setSelectedCapitalReportExecId(exec.id)}
                    disabled={capitalReportLoading && selectedCapitalReportExecId === exec.id}
                  >
                    {(capitalReportLoading && selectedCapitalReportExecId === exec.id) ? '...' : 'Equity'}
                  </button>
                  <button
                    className="search-button"
                    style={{ marginLeft: '4px' }}
                    onClick={() => setSelectedConfigExecution(exec.id)}
                  >
                    Конфиг
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p>Нет прогонов</p>
      )}

      {isFetching && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">Загрузка прогонов...</div>
            <button onClick={cancelSearch} className="search-button" style={{ padding: '4px 8px', marginLeft: '10px' }} title="Отменить запрос">✕</button>
          </div>
        </div>
      )}

      {selectedDealsExecution && (
        <DealsModal
          executionId={selectedDealsExecution}
          onClose={() => setSelectedDealsExecution(null)}
        />
      )}

      {selectedGeneralReport && (
        <GeneralReportModal
          report={selectedGeneralReport}
          onClose={() => setSelectedReportExecutionId(null)}
        />
      )}

      {selectedCapitalReportExecId && capitalReportData && (
        <CapitalReportModal
          data={capitalReportData}
          onClose={() => setSelectedCapitalReportExecId(null)}
        />
      )}

      {selectedConfigExecution && (() => {
        const execution = executions.find(e => e.id === selectedConfigExecution)
        if (!execution) return null
        const config = parseIdempotencyKey(execution.idempotency_key || '')
        return (
          <ConfigModal
            config={config}
            tsName={execution.ts_name}
            onClose={() => setSelectedConfigExecution(null)}
          />
        )
      })()}
    </div>
  )
}
