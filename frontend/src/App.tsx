import React, { useState, useEffect, useCallback } from 'react'
import { Routes, Route, NavLink, useSearchParams, Link } from 'react-router-dom'
import { config } from './config'
import { LabelFilter, MultiFilter, ReportModal } from './components'
import { GraphExample } from './pages/GraphExample'
import type { LabelFilterState, Report, ExecutionLabel, ComparisonSource, GeneralReportData } from './types'
import { ConfigModal } from './components'
import './App.css'

// Метрики для отображения в таблице сравнения (по порядку как в CSV)
const METRICS = [
  // Группа 1: Проценты
  { key: 'profit_percent', label: 'Чистый П/У %', format: 'percent' },
  { key: 'total_commission_percent', label: 'Комиссия %', format: 'percent' },
  { key: 'total_slippage_percent', label: 'Проскальзывание %', format: 'percent' },
  { key: 'total_mfe_percent', label: 'Общий MFE %', format: 'percent' },
  { key: 'total_mae_percent', label: 'Общий MAE %', format: 'percent' },
  // Группа 2: Абсолютные значения
  { key: 'total_profit', label: 'Чистый П/У', format: 'number' },
  { key: 'total_commission', label: 'Комиссия', format: 'number' },
  { key: 'total_slippage', label: 'Проскальзывание', format: 'number' },
  { key: 'total_mfe', label: 'Общий MFE', format: 'number' },
  { key: 'total_mae', label: 'Общий MAE', format: 'number' },
  { key: 'annual_return', label: 'Доходность в год', format: 'percent' },
  { key: 'monthly_return', label: 'Доходность в месяц', format: 'percent' },
  // Группа 3: Сделки
  { key: 'deal_count', label: 'Количество сделок', format: 'number' },
  { key: 'avg_profit', label: 'Средний П/У', format: 'number' },
  { key: 'avg_profit_percent', label: 'Средний П/У %', format: 'percent' },
  // Группа 4: Выигрыши
  { key: 'win_count', label: 'Выиграно сделок', format: 'number' },
  { key: 'win_percent', label: 'Выиграно %', format: 'percent' },
  { key: 'total_win_profit', label: 'Общая прибыль', format: 'number' },
  { key: 'avg_win_profit', label: 'Средняя прибыль', format: 'number' },
  { key: 'avg_win_percent', label: 'Средняя прибыль %', format: 'percent' },
  { key: 'max_consecutive_wins', label: 'Максимум подряд', format: 'number' },
  // Группа 5: Убытки
  { key: 'lose_count', label: 'Убыточных сделок', format: 'number' },
  { key: 'lose_percent', label: 'Убыточно %', format: 'percent' },
  { key: 'total_loss', label: 'Общий убыток', format: 'number' },
  { key: 'avg_loss', label: 'Средний убыток', format: 'number' },
  { key: 'avg_loss_percent', label: 'Средний убыток %', format: 'percent' },
  { key: 'max_consecutive_losses', label: 'Максимум подряд', format: 'number' },
  // Группа 6: Просадка
  { key: 'max_drawdown', label: 'Макс. просадка', format: 'number' },
  { key: 'max_drawdown_date', label: 'День макс. просадки', format: 'date' },
  { key: 'max_drawdown_percent', label: 'Макс. просадка %', format: 'percent' },
  { key: 'fixed_max_drawdown', label: 'Фикс. макс. просадка', format: 'number' },
  { key: 'fixed_max_drawdown_date', label: 'День фикс. макс. просадки', format: 'date' },
  // Группа 7: Коэффициенты
  { key: 'profit_factor', label: 'Профит фактор', format: 'number' },
  { key: 'recovery_factor', label: 'Фактор восстановления', format: 'number' },
  { key: 'fixed_recovery_factor', label: 'Фикс. Фактор восст.', format: 'number' },
  { key: 'win_rate', label: 'Коэф. выигрыша', format: 'number' },
  { key: 'sharpe_ratio', label: 'Коэф. Шарпа', format: 'number' },
  { key: 'sortino_ratio', label: 'Коэф. Сортино', format: 'number' },
]

// Группы метрик для разделителей
const METRIC_GROUPS = [
  ['profit_percent', 'total_commission_percent', 'total_slippage_percent', 'total_mfe_percent', 'total_mae_percent'],
  ['total_profit', 'total_commission', 'total_slippage', 'total_mfe', 'total_mae', 'annual_return', 'monthly_return'],
  ['deal_count', 'avg_profit', 'avg_profit_percent'],
  ['win_count', 'win_percent', 'total_win_profit', 'avg_win_profit', 'avg_win_percent', 'max_consecutive_wins'],
  ['lose_count', 'lose_percent', 'total_loss', 'avg_loss', 'avg_loss_percent', 'max_consecutive_losses'],
  ['max_drawdown', 'max_drawdown_date', 'max_drawdown_percent', 'fixed_max_drawdown', 'fixed_max_drawdown_date'],
  ['profit_factor', 'recovery_factor', 'fixed_recovery_factor', 'win_rate', 'sharpe_ratio', 'sortino_ratio'],
]

// Утилиты для тепловой карты
function calculatePercentile(value: number, sortedValues: number[]): number {
  if (sortedValues.length === 0) return 50
  const idx = sortedValues.findIndex(v => v >= value)
  if (idx === -1) return 100
  return (idx / sortedValues.length) * 100
}

function getHeatmapColor(value: number, sortedValues: number[]): string {
  const percentile = calculatePercentile(value, sortedValues)
  if (percentile <= 10) return '#DC3545'  // красный
  if (percentile <= 30) return '#E85D75' // розовый
  if (percentile <= 60) return '#FFFFFF' // нейтральный
  if (percentile <= 90) return '#90EE90' // светло-зелёный
  return '#28A745'                        // зелёный
}

function isHeatmapColorDark(color: string): boolean {
  // Тёмные цвета - красный и розовый
  return color === '#DC3545' || color === '#E85D75'
}

// Parse idempotencyKey в формате key=value;key2=value2
function parseIdempotencyKey(key: string): Record<string, string> {
  const result: Record<string, string> = {}
  if (!key) return result

  key.split(';').forEach(pair => {
    const idx = pair.indexOf('=')
    if (idx > 0) {
      const name = pair.substring(0, idx).trim()
      const value = pair.substring(idx + 1).trim()
      if (name && value) {
        result[name] = value
      }
    }
  })
  return result
}

// Placeholder for ComparisonPage
function ComparisonPage() {
  const [expandedConfig, setExpandedConfig] = useState<Set<string>>(new Set())
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const labels = searchParams.getAll('labels')
    const labelValues = searchParams.getAll('label_values')
    const tsName = searchParams.get('ts_name') || undefined
    return { labels, labelValues, tsName }
  })

  const [availableLabels, setAvailableLabels] = useState<string[]>([])
  const [availableTradingSystems, setAvailableTradingSystems] = useState<string[]>([])
  const [labelValuesMap, setLabelValuesMap] = useState<Record<string, string[]>>({})
  const [reports, setReports] = useState<Report[]>([])
  const [loading, setLoading] = useState(false)
  const [labelsLoading, setLabelsLoading] = useState(true)
  const [selectedReportType, setSelectedReportType] = useState<string>('')
  const [source, setSource] = useState<ComparisonSource>('all')
  const [limit, setLimit] = useState(500)
  const [tableScale, setTableScale] = useState<number>(() => {
    const saved = localStorage.getItem('comparisonTableScale')
    return saved ? Number(saved) : 100
  })
  const [expandedColumnConfig, setExpandedColumnConfig] = useState<Set<string>>(new Set())
  const [selectedConfigReport, setSelectedConfigReport] = useState<Report | null>(null)

  // Получить отфильтрованные отчеты по типу и source
  const filteredReports = selectedReportType
    ? reports.filter(r => {
        if (r.report_type !== selectedReportType) return false
        if (source === 'all') return true
        if (source === 'long') return r.ts_name.includes('long')
        if (source === 'short') return r.ts_name.includes('short')
        return true
      })
    : []

  // Получить название ТС из отчёта
  function getColumnTsName(report: Report): string {
    return report.ts_name
  }

  // Получить метки колонки из idempotencyKey — параметры, соответствующие меткам из поиска
  function getColumnLabels(report: Report, labels: string[], labelValues: string[]): string[] {
    const config = parseIdempotencyKey(report.idempotency_key)
    const result: string[] = []

    // Исключаем date_from и date_to из заголовков
    const excludedLabels = ['date_from', 'date_to']

    // labels — метки без значения: показываем значение из отчёта
    for (const label of labels) {
      if (excludedLabels.includes(label)) continue
      if (config[label]) {
        result.push(`${label}=${config[label]}`)
      }
    }

    // labelValues — метки со значением формата "label:value"
    for (const labelValue of labelValues) {
      const idx = labelValue.indexOf(':')
      if (idx === -1) continue
      const label = labelValue.substring(0, idx)
      if (excludedLabels.includes(label)) continue
      if (config[label]) {
        result.push(`${label}=${config[label]}`)
      }
    }

    return result
  }

  // Форматировать значение метрики
  function formatMetricValue(value: unknown, format: string): string {
    if (value === null || value === undefined || value === '') {
      return '—'
    }
    const num = Number(value)
    if (isNaN(num)) {
      return String(value)
    }
    if (format === 'date') {
      if (typeof value === 'string') {
        // Проверяем, содержит ли строка дату (YYYY-MM-DD или полная ISO)
        const dateMatch = value.match(/^(\d{4}-\d{2}-\d{2})/)
        if (dateMatch) {
          return dateMatch[1]
        }
        // Если полная ISO дата - извлекаем только дату
        const fullDateMatch = value.match(/^(\d{4}-\d{2}-\d{2})T/)
        if (fullDateMatch) {
          return fullDateMatch[1]
        }
      }
      return String(value)
    }
    if (format === 'string') {
      return String(value)
    }
    if (format === 'percent') {
      return `${num.toFixed(2)}%`
    }
    if (format === 'number') {
      return num.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
    }
    return String(value)
  }

  // Получить значение метрики из отчёта по источнику
  function getMetricValue(report: Report, metricKey: string): unknown {
    try {
      const parsed = typeof report.data === 'string' ? JSON.parse(report.data) : report.data as GeneralReportData
      return (parsed as Record<string, unknown>)[metricKey]
    } catch {
      return null
    }
  }

  // Определить класс для значения метрики (положительное/отрицательное)
  function getNumericClass(value: unknown): string {
    if (value === null || value === undefined || value === '') {
      return ''
    }
    const num = Number(value)
    if (isNaN(num)) {
      return ''
    }
    if (num > 0) {
      return 'positive'
    }
    if (num < 0) {
      return 'negative'
    }
    return ''
  }

  // Get unique report types from found reports
  const reportTypes = Array.from(new Set(reports.map(r => r.report_type)))

  // Auto-select 'general' report type when reports are loaded
  useEffect(() => {
    console.log('ComparisonPage: reports:', reports.length, 'reportTypes:', reportTypes, 'selectedReportType:', selectedReportType)
    if (reports.length > 0 && !selectedReportType && reportTypes.includes('general')) {
      setSelectedReportType('general')
    }
  }, [reports, reportTypes, selectedReportType])

  // Update URL when filter changes
  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    newFilter.labels.forEach(l => params.append('labels', l))
    newFilter.labelValues.forEach(lv => params.append('label_values', lv))
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
  }

  useEffect(() => {
    const fetchLabels = async () => {
      setLabelsLoading(true)
      try {
        const [labelsRes, tsRes, labelValuesRes] = await Promise.all([
          fetch(`${config.apiBaseUrl}/api/v1/execution_labels`),
          fetch(`${config.apiBaseUrl}/api/v1/available-trading-systems`),
          fetch(`${config.apiBaseUrl}/api/v1/label_values`),
        ])
        const labelsData = await labelsRes.json()
        const tsData = await tsRes.json()
        const labelValuesData = await labelValuesRes.json()

        setAvailableLabels(labelsData.labels?.map((l: ExecutionLabel) => l.name) || [])
        setAvailableTradingSystems(tsData.trading_systems || [])

        // Build label values map
        const map: Record<string, string[]> = {}
        labelValuesData.labels?.forEach((item: { label: string; values: string[] }) => {
          map[item.label] = item.values || []
        })
        setLabelValuesMap(map)
      } catch (err) {
        console.error('Failed to fetch labels:', err)
        setAvailableLabels([])
        setAvailableTradingSystems([])
        setLabelValuesMap({})
      } finally {
        setLabelsLoading(false)
      }
    }
    fetchLabels()
  }, [])

  const fetchReports = async () => {
    setLoading(true)
    try {
      const params = new URLSearchParams()
      labelFilter.labels.forEach(l => params.append('labels', l))
      labelFilter.labelValues.forEach(lv => params.append('label_values', lv))
      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
      }
      params.set('limit', String(limit))

      const res = await fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`)
      const data = await res.json()
      setReports(data.reports || [])
    } catch (err) {
      console.error('Failed to fetch reports:', err)
      setReports([])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page">
      <h2>Сравнение отчетов</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        availableTradingSystems={availableTradingSystems}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onSaveFilter={() => {}}
        onApplyFilter={handleFilterChange}
        filterKey="reports"
      />
      <button
        className="search-button"
        onClick={fetchReports}
        disabled={loading}
      >
        {loading ? 'Поиск...' : 'Найти отчеты'}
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
      {reports.length > 0 && (
        <div className="comparison-controls">
          <Link
            to={{
              pathname: '/reports',
              search: `?${labelFilter.labels.map(l => `labels=${l}`).join('&')}&${labelFilter.labelValues.map(lv => `label_values=${lv}`).join('&')}`
            }}
          >
            Найдено отчетов: {reports.length}
          </Link>

          <label>
            Тип отчета:
            <select
              value={selectedReportType}
              onChange={e => setSelectedReportType(e.target.value)}
            >
              <option value="">Выберите тип</option>
              {reportTypes.map(rt => (
                <option key={rt} value={rt}>{rt}</option>
              ))}
            </select>
          </label>

          {selectedReportType && (
            <div className="comparison-result">
              {selectedReportType === 'general' ? (
                <>
                  <div className="source-selector">
                    <span>Источник:</span>
                    <label>
                      <input
                        type="radio"
                        name="source"
                        value="all"
                        checked={source === 'all'}
                        onChange={() => setSource('all')}
                      />
                      Все
                    </label>
                    <label>
                      <input
                        type="radio"
                        name="source"
                        value="long"
                        checked={source === 'long'}
                        onChange={() => setSource('long')}
                      />
                      Long
                    </label>
                    <label>
                      <input
                        type="radio"
                        name="source"
                        value="short"
                        checked={source === 'short'}
                        onChange={() => setSource('short')}
                      />
                      Short
                    </label>
                    <span className="source-scale-divider"></span>
                    <span className="scale-control">
                      Масштаб:
                      <input
                        type="number"
                        min="10"
                        max="200"
                        value={tableScale}
                        onChange={(e) => {
                          let newScale = Number(e.target.value)
                          if (newScale < 10) newScale = 10
                          if (newScale > 200) newScale = 200
                          setTableScale(newScale)
                          localStorage.setItem('comparisonTableScale', String(newScale))
                        }}
                        className="scale-input"
                      />
                      <input
                        type="range"
                        min="10"
                        max="200"
                        value={tableScale}
                        onChange={(e) => {
                          const newScale = Number(e.target.value)
                          setTableScale(newScale)
                          localStorage.setItem('comparisonTableScale', String(newScale))
                        }}
                        className="scale-slider"
                      />
                      <span className="scale-value">{tableScale}%</span>
                    </span>
                  </div>
                  {filteredReports.length > 0 && (
                    <div className="comparison-table-wrapper" style={{ transform: `scale(${tableScale / 100})`, transformOrigin: 'top left' }}>
                      <table className="comparison-table">
                        <thead>
                          <tr>
                            <th>Метрика</th>
                            {filteredReports.map(report => {
                              const labels = getColumnLabels(report, labelFilter.labels, labelFilter.labelValues)
                              return (
                                <th key={report.id}>
                                  <div className="column-header">
                                    <div className="ts-name-row">
                                      <span className="ts-name">{getColumnTsName(report)}</span>
                                      {report.idempotency_key && (
                                        <button
                                          className="config-toggle"
                                          onClick={() => setSelectedConfigReport(report)}
                                          title="Показать конфиг"
                                        >
                                          ⚙️
                                        </button>
                                      )}
                                    </div>
                                    {labels.length > 0 && (
                                      <span className="column-labels">
                                        {labels.map((label, idx) => (
                                          <span key={idx} className="column-label">{label}</span>
                                        ))}
                                      </span>
                                    )}
                                  </div>
                                </th>
                              )
                            })}
                          </tr>
                        </thead>
                        <tbody>
                          {METRIC_GROUPS.map((group, groupIndex) => (
                            <React.Fragment key={groupIndex}>
                              {group.map(metricKey => {
                                const metric = METRICS.find(m => m.key === metricKey)
                                if (!metric) return null
                                return (
                                  <tr key={metric.key}>
                                    <td className="metric-name">{metric.label}</td>
                                    {filteredReports.map(report => (
                                      <td
                                        key={report.id}
                                        className={
                                          metric.format === 'percent'
                                            ? getNumericClass(getMetricValue(report, metric.key))
                                            : ''
                                        }
                                      >
                                        {formatMetricValue(getMetricValue(report, metric.key), metric.format)}
                                      </td>
                                    ))}
                                  </tr>
                                )
                              })}
                              {/* Пустая строка-разделитель между группами */}
                              {groupIndex < METRIC_GROUPS.length - 1 && (
                                <tr className="group-separator">
                                  <td colSpan={filteredReports.length + 1}></td>
                                </tr>
                              )}
                            </React.Fragment>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </>
              ) : (
                <p>Не реализовано для типа: {selectedReportType}</p>
              )}
            </div>
          )}
        {loading && <div className="spinner"></div>}
      </div>
      )}
      {selectedConfigReport && (
        <ConfigModal
          config={parseIdempotencyKey(selectedConfigReport.idempotency_key)}
          tsName={selectedConfigReport.ts_name}
          onClose={() => setSelectedConfigReport(null)}
        />
      )}
    </div>
  )
}

interface ExecutionLabel {
  id: string
  name: string
}

function ExecutionsPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const labels = searchParams.getAll('labels')
    const labelValues = searchParams.getAll('label_values')
    const tsName = searchParams.get('ts_name') || undefined
    return { labels, labelValues, tsName }
  })

  const [availableLabels, setAvailableLabels] = useState<string[]>([])
  const [labelValuesMap, setLabelValuesMap] = useState<Record<string, string[]>>({})
  const [executions, setExecutions] = useState<Execution[]>([])
  const [loading, setLoading] = useState(false)
  const [labelsLoading, setLabelsLoading] = useState(true)
  const [selectedExecutions, setSelectedExecutions] = useState<Set<string>>(new Set())
  const [deleteMessage, setDeleteMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [limit, setLimit] = useState(500)

  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    newFilter.labels.forEach(l => params.append('labels', l))
    newFilter.labelValues.forEach(lv => params.append('label_values', lv))
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
  }

  useEffect(() => {
    const fetchLabels = async () => {
      setLabelsLoading(true)
      try {
        const [labelsRes, labelValuesRes] = await Promise.all([
          fetch(`${config.apiBaseUrl}/api/v1/execution_labels`),
          fetch(`${config.apiBaseUrl}/api/v1/label_values`),
        ])
        const labelsData = await labelsRes.json()
        const labelValuesData = await labelValuesRes.json()

        setAvailableLabels(labelsData.labels?.map((l: ExecutionLabel) => l.name) || [])

        const map: Record<string, string[]> = {}
        labelValuesData.labels?.forEach((item: { label: string; values: string[] }) => {
          map[item.label] = item.values || []
        })
        setLabelValuesMap(map)
      } catch (err) {
        console.error('Failed to fetch labels:', err)
      } finally {
        setLabelsLoading(false)
      }
    }
    fetchLabels()
  }, [])

  const fetchExecutions = async () => {
    setLoading(true)
    setSelectedExecutions(new Set())
    try {
      const params = new URLSearchParams()
      labelFilter.labels.forEach(l => params.append('labels', l))
      labelFilter.labelValues.forEach(lv => params.append('label_values', lv))
      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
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
              <th>Период</th>
              <th>Сделок</th>
              <th>Прибыль %</th>
              <th>Создан</th>
            </tr>
          </thead>
          <tbody>
            {executions.map(exec => (
              <tr key={exec.id}>
                <td>
                  <input
                    type="checkbox"
                    checked={selectedExecutions.has(exec.id)}
                    onChange={() => handleSelectExecution(exec.id)}
                  />
                </td>
                <td>{exec.ts_name}</td>
                <td>{exec.id}</td>
                <td>{exec.from_date} — {exec.to_date}</td>
                <td>{exec.total_deals}</td>
                <td className={exec.profit_rel >= 0 ? 'profit-positive' : 'profit-negative'}>
                  {exec.profit_rel.toFixed(2)}%
                </td>
                <td>{exec.created_at}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p>Нет прогонов</p>
      )}

      {loading && <div className="spinner"></div>}
    </div>
  )
}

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
          <NavLink to="/analytics/cube" className="sub-nav"><span>3D куб</span></NavLink>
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
          <Route path="/reports" element={<Page title="Отчеты" />} />
          <Route path="/analytics" element={<Page title="Аналитика" />} />
          <Route path="/analytics/comparison" element={<ComparisonPage />} />
          <Route path="/analytics/cube" element={<CubePage />} />
          <Route path="/graph_example" element={<GraphExample />} />
        </Routes>
      </main>
    </div>
  )
}

function CubePage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const labels = searchParams.getAll('labels')
    const labelValues = searchParams.getAll('label_values')
    const tsName = searchParams.get('ts_name') || undefined
    return { labels, labelValues, tsName }
  })

  const [availableLabels, setAvailableLabels] = useState<string[]>([])
  const [availableTradingSystems, setAvailableTradingSystems] = useState<string[]>([])
  const [labelValuesMap, setLabelValuesMap] = useState<Record<string, string[]>>({})
  const [loading, setLoading] = useState(false)
  const [labelsLoading, setLabelsLoading] = useState(true)

  // State для 3D куба - загружаем из URL
  const [cubeLabels, setCubeLabels] = useState<[string, string, string]>(() => {
    const cubeLabelParams = searchParams.getAll('cube_labels')
    return [
      cubeLabelParams[0] || '',
      cubeLabelParams[1] || '',
      cubeLabelParams[2] || '',
    ] as [string, string, string]
  })
  const [cubeData, setCubeData] = useState<Record<string, Record<string, Record<string, number>>>>({})
  const [viewMode, setViewMode] = useState<'all' | 'selectX' | 'selectY'>('all')
  const [heatmapMode, setHeatmapMode] = useState<'layer' | 'table'>('layer') // 'layer' - по всему слою, 'table' - по отдельной таблице
  const [cubeMetric, setCubeMetric] = useState<string>(() => {
    return localStorage.getItem('cubeMetric') || 'profit_percent'
  })

  // Сохраняем метрику куба в localStorage
  useEffect(() => {
    localStorage.setItem('cubeMetric', cubeMetric)
  }, [cubeMetric])

  const [heatmapData, setHeatmapData] = useState<Record<string, Record<string, Record<string, string>>>>({}) // zValue -> xValue -> yValue -> color
  const [heatmapCalculating, setHeatmapCalculating] = useState(false)
  const [selectedXValue, setSelectedXValue] = useState<string>('')
  const [selectedYValue, setSelectedYValue] = useState<string>('')

  // Сбор уникальных значений X и Y из cubeData
  const getUniqueXValues = useCallback(() => {
    const xValues = new Set<string>()
    Object.values(cubeData).forEach(xyData => {
      Object.keys(xyData).forEach(x => xValues.add(x))
    })
    return Array.from(xValues).sort((a, b) => Number(a) - Number(b))
  }, [cubeData])

  const getUniqueYValues = useCallback(() => {
    const yValues = new Set<string>()
    Object.values(cubeData).forEach(xyData => {
      Object.values(xyData).forEach(yData => {
        Object.keys(yData).forEach(y => yValues.add(y))
      })
    })
    return Array.from(yValues).sort((a, b) => Number(a) - Number(b))
  }, [cubeData])

  // Асинхронный расчёт тепловой карты
  const calculateHeatmapAsync = useCallback(async (mode: 'layer' | 'table', cube?: Record<string, Record<string, Record<string, number>>>) => {
    const data = cube || cubeData
    console.log('calculateHeatmapAsync called', { mode, cubeDataLength: Object.keys(data).length })
    if (Object.keys(data).length === 0) {
      console.log('cubeData is empty, returning')
      return
    }

    setHeatmapCalculating(true)
    setHeatmapData({})

    // Даём UI обновиться перед тяжёлым расчётом
    await new Promise(resolve => setTimeout(resolve, 50))

    const newHeatmapData: Record<string, Record<string, Record<string, string>>> = {}

    // Вычисляем sortedValues в зависимости от режима
    const sortedValues = mode === 'layer'
      ? (() => {
          const layerValues: number[] = []
          Object.values(data).forEach(xyData => {
            Object.values(xyData).forEach(yData => {
              Object.values(yData).forEach(v => layerValues.push(v))
            })
          })
          return layerValues.sort((a, b) => a - b)
        })()
      : null

    for (const [zValue, xyData] of Object.entries(data)) {
      newHeatmapData[zValue] = {}
      const tableValues = mode === 'table'
        ? (() => {
            const tv: number[] = []
            Object.values(xyData).forEach(yData => {
              Object.values(yData).forEach(v => tv.push(v))
            })
            return tv.sort((a, b) => a - b)
          })()
        : sortedValues

      for (const [xValue, yData] of Object.entries(xyData)) {
        newHeatmapData[zValue][xValue] = {}
        for (const [yValue, value] of Object.entries(yData)) {
          const values = mode === 'table' ? tableValues : sortedValues!
          newHeatmapData[zValue][xValue][yValue] = getHeatmapColor(value, values)
        }
      }
    }

    setHeatmapData(newHeatmapData)
    setHeatmapCalculating(false)
  }, [cubeData])

  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)

    // Синхронизируем cubeLabels с labelFilter.labels
    const newCubeLabels: [string, string, string] = [...newFilter.labels, '', '', ''].slice(0, 3) as [string, string, string]
    setCubeLabels(newCubeLabels)

    const params = new URLSearchParams()
    newCubeLabels.forEach(l => params.append('cube_labels', l))
    newFilter.labels.forEach(l => params.append('labels', l))
    newFilter.labelValues.forEach(lv => params.append('label_values', lv))
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
  }

  const handleCubeLabelChange = (index: number, value: string) => {
    // Создаем новые метки с учетом изменения
    const tempLabels: [string, string, string] = [...cubeLabels] as [string, string, string]
    tempLabels[index] = value

    // Сбрасываем выбранные значения при изменении меток осей
    setSelectedXValue('')
    setSelectedYValue('')

    // Обновляем labelFilter - заменяем метку на соответствующей позиции
    // Убедимся что массив имеет 3 элемента
    let newLabels = [...labelFilter.labels]
    while (newLabels.length < 3) {
      newLabels.push('')
    }

    // Удаляем старую метку с этой позиции если она была
    const oldLabel = cubeLabels[index]
    if (oldLabel) {
      const idx = newLabels.indexOf(oldLabel)
      if (idx >= 0) newLabels.splice(idx, 1)
    }
    // Добавляем новую метку на нужную позицию
    if (value) {
      newLabels[index] = value
    }
    const newFilter: LabelFilterState = {
      ...labelFilter,
      labels: newLabels.filter(l => l), // убираем пустые
    }
    setLabelFilter(newFilter)

    // Обновляем URL
    const params = new URLSearchParams()
    newFilter.labels.forEach(l => params.append('labels', l))
    newFilter.labelValues.forEach(lv => params.append('label_values', lv))
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    tempLabels.forEach(l => params.append('cube_labels', l))

    setCubeLabels(tempLabels)
    setSearchParams(params, { replace: true })
  }

  const buildCube = async () => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) {
      alert('Выберите ровно 3 метки для построения куба')
      return
    }

    setLoading(true)
    try {
      // Загружаем отчеты с фильтром
      const params = new URLSearchParams()
      labelFilter.labels.forEach(l => params.append('labels', l))
      labelFilter.labelValues.forEach(lv => params.append('label_values', lv))
      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
      }
      params.set('report_type', 'general')
      params.set('limit', '1000')

      const res = await fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`)
      const data = await res.json()
      const reports: Report[] = data.reports || []

      // Формируем куб
      const cube: Record<string, Record<string, Record<string, number>>> = {}

      for (const report of reports) {
        const parsedKey = parseIdempotencyKey(report.idempotency_key)
        const value1 = parsedKey[label1]
        const value2 = parsedKey[label2]
        const value3 = parsedKey[label3]

        if (!value1 || !value2 || !value3) continue

        // Извлекаем метрику из data
        let metricValue: number | null = null
        try {
          const parsedData = typeof report.data === 'string' ? JSON.parse(report.data) : report.data as GeneralReportData
          metricValue = (parsedData as any)[cubeMetric] ?? null
        } catch {
          continue
        }

        if (metricValue === null) continue

        // Структура: cube[label1_value][label2_value][label3_value] = metricValue
        if (!cube[value1]) cube[value1] = {}
        if (!cube[value1][value2]) cube[value1][value2] = {}
        cube[value1][value2][value3] = metricValue
      }

      setCubeData(cube)
      // Запускаем асинхронный расчёт тепловой карты
      calculateHeatmapAsync(heatmapMode, cube)
    } catch (err) {
      console.error('Failed to build cube:', err)
      setCubeData({})
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const fetchLabels = async () => {
      setLabelsLoading(true)
      try {
        const [labelsRes, tsRes, labelValuesRes] = await Promise.all([
          fetch(`${config.apiBaseUrl}/api/v1/execution_labels`),
          fetch(`${config.apiBaseUrl}/api/v1/available-trading-systems`),
          fetch(`${config.apiBaseUrl}/api/v1/label_values`),
        ])
        const labelsData = await labelsRes.json()
        const tsData = await tsRes.json()
        const labelValuesData = await labelValuesRes.json()

        setAvailableLabels(labelsData.labels?.map((l: ExecutionLabel) => l.name) || [])
        setAvailableTradingSystems(tsData.trading_systems || [])

        const map: Record<string, string[]> = {}
        labelValuesData.labels?.forEach((item: { label: string; values: string[] }) => {
          map[item.label] = item.values || []
        })
        setLabelValuesMap(map)
      } catch (err) {
        console.error('Failed to fetch labels:', err)
        setAvailableLabels([])
        setAvailableTradingSystems([])
        setLabelValuesMap({})
      } finally {
        setLabelsLoading(false)
      }
    }
    fetchLabels()
  }, [])

  // Автоматически строим куб при загрузке, если cube_labels уже указаны в URL
  const [autoLoadDone, setAutoLoadDone] = useState(false)

  useEffect(() => {
    if (labelsLoading || autoLoadDone) return
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return

    setAutoLoadDone(true)
    buildCube()
  }, [labelsLoading, autoLoadDone, cubeLabels])

  // Перестраиваем куб при изменении фильтра
  useEffect(() => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return

    // Не перестраиваем при initial load
    if (!autoLoadDone) return

    buildCube()
  }, [labelFilter.labels, labelFilter.labelValues, labelFilter.tsName])

  // Перестраиваем куб при изменении метрики
  useEffect(() => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return

    if (!autoLoadDone) return

    buildCube()
  }, [cubeMetric])

  return (
    <div className="page">
      <h2>3D куб</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        availableTradingSystems={availableTradingSystems}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onSaveFilter={() => {}}
        onApplyFilter={handleFilterChange}
        onApplySavedFilter={(filter, savedCubeLabels) => {
          handleFilterChange(filter)
          if (savedCubeLabels) {
            setCubeLabels(savedCubeLabels)
          }
        }}
        filterKey="cube"
        maxLabels={3}
        onMaxLabelsError={(msg) => alert(msg)}
        cubeLabels={cubeLabels}
        disableLabelsOnly={true}
      />
      {/* Селекторы для осей куба */}
      <div className="cube-labels-selector">
        <h3>Выберите 3 метки для осей куба</h3>
        <div className="cube-labels-row">
          <div className="cube-label-select">
            <label>Ось Z (слои):</label>
            <select
              value={cubeLabels[0]}
              onChange={(e) => handleCubeLabelChange(0, e.target.value)}
            >
              <option value="">Выберите метку</option>
              {availableLabels.map(label => (
                <option key={label} value={label}>{label}</option>
              ))}
            </select>
          </div>
          <div className="cube-label-select">
            <label>Ось Y (колонки):</label>
            <select
              value={cubeLabels[1]}
              onChange={(e) => handleCubeLabelChange(1, e.target.value)}
            >
              <option value="">Выберите метку</option>
              {availableLabels.filter(l =>
                l !== cubeLabels[0] &&
                l !== (cubeLabels[1] === '' ? '' : cubeLabels[2])
              ).map(label => (
                <option key={label} value={label}>{label}</option>
              ))}
            </select>
          </div>
          <div className="cube-label-select">
            <label>Ось X (строки):</label>
            <select
              value={cubeLabels[2]}
              onChange={(e) => handleCubeLabelChange(2, e.target.value)}
            >
              <option value="">Выберите метку</option>
              {availableLabels.filter(l =>
                l !== cubeLabels[0] &&
                l !== cubeLabels[1]
              ).map(label => (
                <option key={label} value={label}>{label}</option>
              ))}
            </select>
          </div>
        </div>
      </div>

      <button
        className="search-button"
        onClick={buildCube}
        disabled={loading || !cubeLabels[0] || !cubeLabels[1] || !cubeLabels[2]}
      >
        {loading ? 'Загрузка...' : 'Построить куб'}
      </button>

      {/* Переключатель режимов отображения */}
      {Object.keys(cubeData).length > 0 && (
        <div className="view-mode-selector">
          <label>
            <input
              type="radio"
              name="viewMode"
              value="all"
              checked={viewMode === 'all'}
              onChange={() => {
                setViewMode('all')
                setSelectedXValue('')
                setSelectedYValue('')
              }}
            />
            Все слои Z
          </label>
          <label>
            <input
              type="radio"
              name="viewMode"
              value="selectX"
              checked={viewMode === 'selectX'}
              onChange={() => setViewMode('selectX')}
            />
            Выбрать {cubeLabels[1]} (X)
          </label>
          <label>
            <input
              type="radio"
              name="viewMode"
              value="selectY"
              checked={viewMode === 'selectY'}
              onChange={() => setViewMode('selectY')}
            />
            Выбрать {cubeLabels[2]} (Y)
          </label>
        </div>
      )}

      {/* Переключатель режима тепловой карты для Z слоя */}
      {viewMode === 'all' && Object.keys(cubeData).length > 0 && (
        <div className="heatmap-mode-selector">
          <label>
            <input
              type="radio"
              name="heatmapMode"
              value="layer"
              checked={heatmapMode === 'layer'}
              onChange={() => {
                setHeatmapMode('layer')
                calculateHeatmapAsync('layer')
              }}
            />
            По всему слою
          </label>
          <label>
            <input
              type="radio"
              name="heatmapMode"
              value="table"
              checked={heatmapMode === 'table'}
              onChange={() => {
                setHeatmapMode('table')
                calculateHeatmapAsync('table')
              }}
            />
            По отдельной таблице
          </label>
        </div>
      )}

      {/* Селектор значения X */}
      {viewMode === 'selectX' && Object.keys(cubeData).length > 0 && (
        <div className="value-selector">
          <label>Выберите значение {cubeLabels[1]}: </label>
          <select
            value={selectedXValue}
            onChange={(e) => setSelectedXValue(e.target.value)}
          >
            <option value="">-- Выберите --</option>
            {getUniqueXValues().map(x => (
              <option key={x} value={x}>{x}</option>
            ))}
          </select>
        </div>
      )}

      {/* Селектор значения Y */}
      {viewMode === 'selectY' && Object.keys(cubeData).length > 0 && (
        <div className="value-selector">
          <label>Выберите значение {cubeLabels[2]}: </label>
          <select
            value={selectedYValue}
            onChange={(e) => setSelectedYValue(e.target.value)}
          >
            <option value="">-- Выберите --</option>
            {getUniqueYValues().map(y => (
              <option key={y} value={y}>{y}</option>
            ))}
          </select>
        </div>
      )}

      {/* Срез по X: строки = Z, колонки = Y для выбранного X */}
      {viewMode === 'selectX' && selectedXValue && Object.keys(cubeData).length > 0 && (
        <div className="cube-container">
          <div className="cube-layer">
            <h3>Срез по {cubeLabels[1]} = {selectedXValue}</h3>
            {(() => {
              // Собираем все значения для тепловой карты
              const allValues: number[] = []
              Object.entries(cubeData).forEach(([, xyData]) => {
                getUniqueYValues().forEach(yValue => {
                  const value = xyData[selectedXValue]?.[yValue]
                  if (value !== undefined) allValues.push(value)
                })
              })
              const sortedValues = [...allValues].sort((a, b) => a - b)

              return (
                <table className="cube-table">
                  <thead>
                    <tr>
                      <th></th>
                      <th colSpan={getUniqueYValues().length}>{cubeLabels[2]} (Y)</th>
                    </tr>
                    <tr>
                      <th className="row-header" title={cubeLabels[0]}>{cubeLabels[0]} (Z)</th>
                      {getUniqueYValues().map(yValue => (
                        <th key={yValue}>{yValue}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {Object.entries(cubeData)
                      .sort(([a], [b]) => Number(a) - Number(b))
                      .map(([zValue, xyData]) => (
                        <tr key={zValue}>
                          <td className="row-header" title={zValue}>{zValue}</td>
                          {getUniqueYValues().map(yValue => {
                            const value = xyData[selectedXValue]?.[yValue]
                            const bgColor = value !== undefined ? getHeatmapColor(value, sortedValues) : undefined
                            const isDark = value !== undefined && isHeatmapColorDark(bgColor || '')
                            return (
                              <td
                                key={yValue}
                                className={value !== undefined ? 'heatmap-cell' : 'empty'}
                                style={bgColor ? { backgroundColor: bgColor } : undefined}
                              >
                                {value !== undefined ? value.toFixed(2) + '%' : '-'}
                              </td>
                            )
                          })}
                        </tr>
                      ))}
                  </tbody>
                </table>
              )
            })()}
          </div>
        </div>
      )}

      {/* Срез по Y: строки = Z, колонки = X для выбранного Y */}
      {viewMode === 'selectY' && selectedYValue && Object.keys(cubeData).length > 0 && (
        <div className="cube-container">
          <div className="cube-layer">
            <h3>Срез по {cubeLabels[2]} = {selectedYValue}</h3>
            {(() => {
              // Собираем все значения для тепловой карты
              const allValues: number[] = []
              Object.entries(cubeData).forEach(([, xyData]) => {
                getUniqueXValues().forEach(xValue => {
                  const value = xyData[xValue]?.[selectedYValue]
                  if (value !== undefined) allValues.push(value)
                })
              })
              const sortedValues = [...allValues].sort((a, b) => a - b)

              return (
                <table className="cube-table">
                  <thead>
                    <tr>
                      <th></th>
                      <th colSpan={getUniqueXValues().length}>{cubeLabels[1]} (X)</th>
                    </tr>
                    <tr>
                      <th className="row-header" title={cubeLabels[0]}>{cubeLabels[0]} (Z)</th>
                      {getUniqueXValues().map(xValue => (
                        <th key={xValue}>{xValue}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {Object.entries(cubeData)
                      .sort(([a], [b]) => Number(a) - Number(b))
                      .map(([zValue, xyData]) => (
                        <tr key={zValue}>
                          <td className="row-header" title={zValue}>{zValue}</td>
                          {getUniqueXValues().map(xValue => {
                            const value = xyData[xValue]?.[selectedYValue]
                            const bgColor = value !== undefined ? getHeatmapColor(value, sortedValues) : undefined
                            const isDark = value !== undefined && isHeatmapColorDark(bgColor || '')
                            return (
                              <td
                                key={xValue}
                                className={value !== undefined ? 'heatmap-cell' : 'empty'}
                                style={bgColor ? { backgroundColor: bgColor } : undefined}
                              >
                                {value !== undefined ? value.toFixed(2) + '%' : '-'}
                              </td>
                            )
                          })}
                        </tr>
                      ))}
                  </tbody>
                </table>
              )
            })()}
          </div>
        </div>
      )}

      {/* Режим "Все слои Z" - оригинальное отображение */}
      {viewMode === 'all' && Object.keys(cubeData).length > 0 && (
        <div className="cube-container">
          {Object.entries(cubeData)
            .sort(([a], [b]) => Number(a) - Number(b))
            .map(([zValue, xyData]) => {
              return (
                <div key={zValue} className="cube-layer">
                  <h3>
                    <Link
                      to={`/analytics/comparison?${(() => {
                        const layerParams = new URLSearchParams()
                        labelFilter.labels.forEach(l => layerParams.append('labels', l))
                        // Добавляем вторую и третью метки куба как labels (без значений)
                        layerParams.append('labels', cubeLabels[1])
                        layerParams.append('labels', cubeLabels[2])
                        labelFilter.labelValues.forEach(lv => layerParams.append('label_values', lv))
                        // Добавляем метку со значением в формате key:value
                        layerParams.append('label_values', `${cubeLabels[0]}:${zValue}`)
                        if (labelFilter.tsName) {
                          layerParams.set('ts_name', labelFilter.tsName)
                        }
                        return layerParams.toString()
                      })()}`}
                    >
                      {cubeLabels[0]} = {zValue}
                    </Link>
                  </h3>
                  <table className="cube-table">
                    <thead>
                      <tr>
                        <th></th>
                        <th colSpan={Object.keys(xyData).length}>{cubeLabels[1]} (X)</th>
                      </tr>
                      <tr>
                        <th className="row-header" title={cubeLabels[2]}>{cubeLabels[2]} (Y)</th>
                        {Object.keys(xyData).sort((a, b) => Number(a) - Number(b)).map(xValue => (
                          <th key={xValue}>{xValue}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {(() => {
                        // Собираем все уникальные значения Y
                        const yValues = new Set<string>()
                        Object.values(xyData).forEach(yData => {
                          Object.keys(yData).forEach(y => yValues.add(y))
                        })
                        const sortedYValues = Array.from(yValues).sort((a, b) => Number(a) - Number(b))

                        return sortedYValues.map(yValue => (
                          <tr key={yValue}>
                            <td className="row-header" title={yValue}>{yValue}</td>
                            {Object.keys(xyData).sort((a, b) => Number(a) - Number(b)).map(xValue => {
                              const value = xyData[xValue]?.[yValue]
                              const bgColor = heatmapData[zValue]?.[xValue]?.[yValue]
                              return (
                                <td
                                  key={xValue}
                                  className={value !== undefined ? 'heatmap-cell' : 'empty'}
                                  style={bgColor ? { backgroundColor: bgColor } : undefined}
                                >
                                  {value !== undefined ? value.toFixed(2) + '%' : '-'}
                                </td>
                              )
                            })}
                          </tr>
                        ))
                      })()}
                    </tbody>
                  </table>
                </div>
              )
            })}
        </div>
      )}
    </div>
  )
}

function Page({ title }: { title: string }) {
  const [expandedConfig, setExpandedConfig] = useState<Set<string>>(new Set())

  // Установить заголовок страницы
  useEffect(() => {
    document.title = title
  }, [title])
  const [searchParams, setSearchParams] = useSearchParams()

  // Initialize filter from URL
  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const labels = searchParams.getAll('labels')
    const labelValues = searchParams.getAll('label_values')
    return { labels, labelValues }
  })

  const [availableLabels, setAvailableLabels] = useState<string[]>([])
  const [labelValuesMap, setLabelValuesMap] = useState<Record<string, string[]>>({})
  const [reports, setReports] = useState<Report[]>([])
  const [loading, setLoading] = useState(false)
  const [labelsLoading, setLabelsLoading] = useState(true)
  const [selectedReport, setSelectedReport] = useState<Report | null>(null)
  const [limit, setLimit] = useState(500)

  const showLabelFilter = title === 'Отчеты'

  // Update URL when filter changes
  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    newFilter.labels.forEach(l => params.append('labels', l))
    newFilter.labelValues.forEach(lv => params.append('label_values', lv))
    setSearchParams(params, { replace: true })
  }

  useEffect(() => {
    if (!showLabelFilter) return

    const fetchLabels = async () => {
      setLabelsLoading(true)
      try {
        const [labelsRes, labelValuesRes] = await Promise.all([
          fetch(`${config.apiBaseUrl}/api/v1/execution_labels`),
          fetch(`${config.apiBaseUrl}/api/v1/label_values`),
        ])
        const labelsData = await labelsRes.json()
        const labelValuesData = await labelValuesRes.json()

        setAvailableLabels(labelsData.labels?.map((l: ExecutionLabel) => l.name) || [])

        // Build label values map
        const map: Record<string, string[]> = {}
        labelValuesData.labels?.forEach((item: { label: string; values: string[] }) => {
          map[item.label] = item.values || []
        })
        setLabelValuesMap(map)
      } catch (err) {
        console.error('Failed to fetch labels:', err)
        setAvailableLabels([])
        setLabelValuesMap({})
      } finally {
        setLabelsLoading(false)
      }
    }

    fetchLabels()
  }, [showLabelFilter])

  // Auto-fetch reports when filter is loaded from URL
  const [initialLoadDone, setInitialLoadDone] = useState(false)

  useEffect(() => {
    if (!showLabelFilter || labelsLoading) return
    // Skip if no filters set or already loaded
    if (labelFilter.labels.length === 0 && labelFilter.labelValues.length === 0) {
      setInitialLoadDone(false)
      return
    }
    if (initialLoadDone) return

    const params = new URLSearchParams()
    labelFilter.labels.forEach(l => params.append('labels', l))
    labelFilter.labelValues.forEach(lv => params.append('label_values', lv))
    params.set('limit', String(limit))

    setLoading(true)
    fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`)
      .then(res => res.json())
      .then(data => {
        setReports(data.reports || [])
        setInitialLoadDone(true)
      })
      .catch(err => {
        console.error('Failed to fetch reports:', err)
        setReports([])
      })
      .finally(() => setLoading(false))
  }, [showLabelFilter, labelsLoading, labelFilter.labels.length, labelFilter.labelValues.length, initialLoadDone, limit])

  const fetchReports = async () => {
    setLoading(true)
    try {
      const params = new URLSearchParams()
      labelFilter.labels.forEach(l => params.append('labels', l))
      labelFilter.labelValues.forEach(lv => params.append('label_values', lv))
      params.set('limit', String(limit))

      const res = await fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`)
      const data = await res.json()
      setReports(data.reports || [])
    } catch (err) {
      console.error('Failed to fetch reports:', err)
      setReports([])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page">
      <h2>{title}</h2>
      {showLabelFilter && (
        <>
          <MultiFilter
            availableLabels={labelsLoading ? [] : availableLabels}
            labelValuesMap={labelValuesMap}
            value={labelFilter}
            onChange={handleFilterChange}
          />
          <button
            className="search-button"
            onClick={fetchReports}
            disabled={loading}
          >
            {loading ? 'Поиск...' : 'Найти отчеты'}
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
          {loading ? (
            <div className="spinner"></div>
          ) : reports.length > 0 ? (
            <>
              <table className="reports-table">
                <thead>
                  <tr>
                    <th>Название ТС</th>
                    <th>Название отчета</th>
                    <th>Execution ID</th>
                    <th>IdempotencyKey</th>
                  </tr>
                </thead>
                <tbody>
                  {reports.map(report => {
                    const config = parseIdempotencyKey(report.idempotency_key)
                    const isExpanded = expandedConfig.has(report.id)
                    return (
                      <React.Fragment key={report.id}>
                        <tr
                          key={report.id}
                          onClick={() => setSelectedReport(report)}
                          className="clickable-row"
                        >
                          <td>{report.ts_name}</td>
                          <td>{report.report_type}</td>
                          <td>{report.execution_id}</td>
                          <td className="idempotency-cell">
                            <span className="idempotency-key" title={report.idempotency_key || ''}>
                              {report.idempotency_key ? report.idempotency_key.slice(0, 20) + '...' : '—'}
                            </span>
                            {report.idempotency_key && (
                              <button
                                className="config-toggle"
                                onClick={e => {
                                  e.stopPropagation()
                                  setExpandedConfig(prev => {
                                    const next = new Set(prev)
                                    if (next.has(report.id)) {
                                      next.delete(report.id)
                                    } else {
                                      next.add(report.id)
                                    }
                                    return next
                                  })
                                }}
                                title={isExpanded ? 'Скрыть конфиг' : 'Показать конфиг'}
                              >
                                {isExpanded ? '▼' : '▶'}
                              </button>
                            )}
                          </td>
                        </tr>
                        {isExpanded && report.idempotency_key && (
                          <tr key={`${report.id}-config`} className="config-row">
                            <td colSpan={4}>
                              <pre className="config-display">
                                {JSON.stringify(config, null, 2)}
                              </pre>
                            </td>
                          </tr>
                        )}
                      </React.Fragment>
                    )
                  })}
                </tbody>
              </table>
              {selectedReport && (
                <ReportModal
                  report={selectedReport}
                  onClose={() => setSelectedReport(null)}
                />
              )}
            </>
          ) : (
            <p>Нет отчетов</p>
          )}

          {loading && <div className="spinner"></div>}

        {/* Плашка расчёта тепловой карты */}
        {heatmapCalculating && (
          <div className="heatmap-calculating-banner">
            <span className="spinner-small"></span>
            Расчёт тепловой карты...
          </div>
        )}
        </>
      )}
      {!showLabelFilter && <p>Страница {title.toLowerCase()}</p>}
    </div>
  )
}

export default App