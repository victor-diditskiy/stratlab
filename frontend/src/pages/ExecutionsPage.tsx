import React, { useState, useEffect, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'
import { config } from '../config'
import { MultiFilter, DealsModal, ConfigModal } from '../components'

// Форматирует даты в полный формат для отправки на бэк
const formatDatesForBackend = (params: Record<string, (string | number | boolean)[]>): Record<string, (string | number | boolean)[]> => {
  const formatted: Record<string, (string | number | boolean)[]> = {}
  for (const [key, values] of Object.entries(params)) {
    if (key === 'date_from' || key === 'date_to') {
      formatted[key] = (values as string[]).map(d => `${d} 00:00:00 +0000 UTC`)
    } else {
      formatted[key] = values
    }
  }
  return formatted
}
import { GeneralReportModal, CapitalReportModal } from '../components/reports'
import { useLabels, useFilterState } from '../hooks'
import type { LabelFilterState, Report, GeneralReportItem, Execution, CapitalReportData } from '../types'
import { parseIdempotencyKey } from '../utils'

export function ExecutionsPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const paramsJson = searchParams.get('parameters')
    let parameters: Record<string, (string | number | boolean)[]> = {}
    if (paramsJson) {
      try { parameters = JSON.parse(paramsJson) } catch {}
    }
    const tsName = searchParams.get('ts_name') || undefined
    const executionIDs = searchParams.getAll('execution_id')
    return { parameters, tsName, executionIDs }
  })

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

  const [executions, setExecutions] = useState<Execution[]>([])
  const [loading, setLoading] = useState(false)
  const [selectedExecutions, setSelectedExecutions] = useState<Set<string>>(new Set())
  const [deleteMessage, setDeleteMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [selectedDealsExecution, setSelectedDealsExecution] = useState<string | null>(null)
  const [selectedGeneralReport, setSelectedGeneralReport] = useState<GeneralReportItem | null>(null)
  const [generalReportLoading, setGeneralReportLoading] = useState(false)
  const [selectedCapitalReport, setSelectedCapitalReport] = useState<Report | null>(null)
  const [capitalReportData, setCapitalReportData] = useState<CapitalReportData | null>(null)
  const [capitalReportLoading, setCapitalReportLoading] = useState(false)
  const [selectedConfigExecution, setSelectedConfigExecution] = useState<string | null>(null)

  // Parse capital report data when selected report changes
  useEffect(() => {
    if (!selectedCapitalReport) {
      setCapitalReportData(null)
      return
    }
    try {
      const data = typeof selectedCapitalReport.data === 'string' ? JSON.parse(selectedCapitalReport.data) : selectedCapitalReport.data
      setCapitalReportData(data as CapitalReportData)
    } catch (err) {
      console.error('Failed to parse capital report data:', err)
      setCapitalReportData(null)
    }
  }, [selectedCapitalReport])

  // Set page title
  useEffect(() => {
    document.title = 'Прогоны'
  }, [])

  const [limit, setLimit] = useState(500)
  const [sortField, setSortField] = useState<'from_date' | 'total_deals' | 'profit_rel' | 'annual_return' | 'avg_profit_percent' | 'profit_factor' | 'max_drawdown' | null>(null)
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

  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    // Используем единый JSON формат parameters с типами
    if (Object.keys(newFilter.parameters).length > 0) {
      params.set('parameters', JSON.stringify(formatDatesForBackend(newFilter.parameters)))
    }
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    if (newFilter.executionIDs && newFilter.executionIDs.length > 0) {
      newFilter.executionIDs.forEach(id => params.append('execution_id', id))
    }
    setSearchParams(params, { replace: true })
  }

  const fetchExecutions = async () => {
    setLoading(true)
    setSelectedExecutions(new Set())
    try {
      const params = new URLSearchParams()
      if (labelFilter.executionIDs && labelFilter.executionIDs.length > 0) {
        labelFilter.executionIDs.forEach(id => params.append('execution_id', id))
      }
      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
      }
      // Используем parameters напрямую
      if (Object.keys(labelFilter.parameters).length > 0) {
        params.set('parameters', JSON.stringify(formatDatesForBackend(labelFilter.parameters)))
      }
      params.set('limit', String(limit))

      const res = await fetch(`${config.apiBaseUrl}/api/v1/executions?${params}`)
      const data = await res.json()
      setExecutions(data.executions || [])
    } catch (err) {
      console.error('Failed to fetch executions:', err)
      setExecutions([])
    } finally {
      setLoading(false)
    }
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

  const handleDeleteSelected = async () => {
    if (selectedExecutions.size === 0) return

    if (!confirm(`Удалить ${selectedExecutions.size} прогонов?`)) return

    try {
      const res = await fetch(`${config.apiBaseUrl}/api/v1/executions`, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ids: Array.from(selectedExecutions) }),
      })
      if (res.ok) {
        const data = await res.json()
        setExecutions(executions.filter(e => !selectedExecutions.has(e.id)))
        setSelectedExecutions(new Set())
        setDeleteMessage({ type: 'success', text: `Удалено ${data.deleted_count} прогонов` })
        setTimeout(() => setDeleteMessage(null), 3000)
      } else {
        setDeleteMessage({ type: 'error', text: 'Ошибка удаления прогонов' })
        setTimeout(() => setDeleteMessage(null), 3000)
      }
    } catch (err) {
      console.error('Failed to delete executions:', err)
      setDeleteMessage({ type: 'error', text: 'Ошибка удаления прогонов' })
      setTimeout(() => setDeleteMessage(null), 3000)
    }
  }

  return (
    <div className="page">
      <h2>Прогоны</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onSaveFilter={() => {}}
        onApplyFilter={handleFilterChange}
        filterKey="executions"
        availableTradingSystems={availableTradingSystems}
      />
      <button
        className="search-button"
        onClick={fetchExecutions}
        disabled={loading}
      >
        {loading ? 'Поиск...' : 'Найти прогоны'}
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
            disabled={selectedExecutions.size === 0}
          >
            Удалить выбранные ({selectedExecutions.size})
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
              <th onClick={() => handleSort('profit_rel')} style={{ cursor: 'pointer' }}>
                Прибыль %{getSortIcon('profit_rel')}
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
                Max DD %{getSortIcon('max_drawdown')}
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
                <td className={exec.profit_rel >= 0 ? 'profit-positive' : 'profit-negative'}>
                  {exec.profit_rel.toFixed(2)}%
                </td>
                <td>{exec.annual_return ? exec.annual_return.toFixed(2) + '%' : '-'}</td>
                <td>{exec.avg_profit_percent ? exec.avg_profit_percent.toFixed(2) + '%' : '-'}</td>
                <td>{exec.profit_factor ? exec.profit_factor.toFixed(2) : '-'}</td>
                <td>{exec.max_drawdown ? exec.max_drawdown.toFixed(2) + '%' : '-'}</td>
                <td>
                  <button
                    className="search-button"
                    onClick={async () => {
                      setGeneralReportLoading(true)
                      try {
                        const params = new URLSearchParams()
                        params.set('execution_id', exec.id)
                        const res = await fetch(`${config.apiBaseUrl}/api/v2/reports/general?${params}`)
                        const data = await res.json()
                        if (data.reports && data.reports.length > 0) {
                          setSelectedGeneralReport(data.reports[0])
                        } else {
                          alert('Общий отчёт не найден')
                        }
                      } catch (err) {
                        console.error('Failed to fetch general report:', err)
                        alert('Ошибка загрузки отчёта')
                      } finally {
                        setGeneralReportLoading(false)
                      }
                    }}
                    disabled={generalReportLoading}
                  >
                    {generalReportLoading ? '...' : 'Общий отчёт'}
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
                    onClick={async () => {
                      setCapitalReportLoading(true)
                      try {
                        const params = new URLSearchParams()
                        params.set('execution_id', exec.id)
                        const res = await fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`)
                        const data = await res.json()
                        if (data.reports && data.reports.length > 0) {
                          const capitalReport = data.reports.find((r: Report) => r.report_type === 'capital')
                          if (capitalReport) {
                            setSelectedCapitalReport(capitalReport)
                          } else {
                            alert('Отчёт Capital не найден')
                          }
                        } else {
                          alert('Отчёт не найден')
                        }
                      } catch (err) {
                        console.error('Failed to fetch capital report:', err)
                        alert('Ошибка загрузки отчёта')
                      } finally {
                        setCapitalReportLoading(false)
                      }
                    }}
                    disabled={capitalReportLoading}
                  >
                    {capitalReportLoading ? '...' : 'Equity'}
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

      {loading && <div className="spinner"></div>}

      {selectedDealsExecution && (
        <DealsModal
          executionId={selectedDealsExecution}
          onClose={() => setSelectedDealsExecution(null)}
        />
      )}

      {selectedGeneralReport && (
        <GeneralReportModal
          report={selectedGeneralReport}
          onClose={() => setSelectedGeneralReport(null)}
        />
      )}

      {selectedCapitalReport && capitalReportData && (
        <CapitalReportModal
          data={capitalReportData}
          onClose={() => setSelectedCapitalReport(null)}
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
