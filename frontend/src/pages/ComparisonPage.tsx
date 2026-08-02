import React, { useState, useEffect, useMemo } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { config } from '../config'
import { MultiFilter, ConfigModal } from '../components'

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
import { parseIdempotencyKey, formatMetricValue, getNumericClass, METRICS, METRIC_GROUPS } from '../utils'
import { useLabels, useAbortController } from '../hooks'
import {
  useComparisonReportIds,
  removeFromComparison,
} from '../modules/ReportComparisonModule'
import type { LabelFilterState, ComparisonSource, GeneralReportItem } from '../types'

export function ComparisonPage() {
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

  const [reports, setReports] = useState<GeneralReportItem[]>([])
  const [loading, setLoading] = useState(false)
  const [abortControllerRef, , abortRequest] = useAbortController()
  const [source, setSource] = useState<ComparisonSource>('all')
  const [limit, setLimit] = useState(500)
  const [tableScale, setTableScale] = useState<number>(() => {
    const saved = localStorage.getItem('comparisonTableScale')
    return saved ? Number(saved) : 100
  })
  const [selectedConfigReport, setSelectedConfigReport] = useState<GeneralReportItem | null>(null)
  const [showSelectedOnly, setShowSelectedOnly] = useState(false)
  const [comparisonReportIds, setComparisonReportIds] = useComparisonReportIds()

  // IDs from URL for direct report search
  const idsParam = searchParams.get('ids')
  let reportIdsFromUrl: string[] = []
  if (idsParam) {
    try {
      const parsed = JSON.parse(idsParam)
      if (Array.isArray(parsed)) {
        reportIdsFromUrl = parsed
      } else {
        reportIdsFromUrl = [idsParam]
      }
    } catch {
      reportIdsFromUrl = [idsParam]
    }
  }
  const [reportIds, setReportIds] = useState<string[]>(reportIdsFromUrl)

  // Get filtered reports by source (long/short)
  const filteredReports = useMemo(() => {
    if (source === 'all') return reports
    return reports.filter(r => {
      if (source === 'long') return r.ts_name.includes('long')
      if (source === 'short') return r.ts_name.includes('short')
      return true
    })
  }, [reports, source])

  // Get column labels from idempotencyKey
  function getColumnLabelsFromParameters(report: GeneralReportItem, parameters: Record<string, (string | number | boolean)[]>): string[] {
    const config = parseIdempotencyKey(report.idempotency_key)
    const result: string[] = []
    const excludedLabels = ['date_from', 'date_to']

    for (const [label, values] of Object.entries(parameters)) {
      if (excludedLabels.includes(label)) continue
      if (values.length === 0) {
        // Label without value
        if (config[label]) {
          result.push(`${label}=${config[label]}`)
        }
      } else {
        // Label with values
        for (const value of values) {
          if (config[label] && String(config[label]) === String(value)) {
            result.push(`${label}=${value}`)
          }
        }
      }
    }

    return result
  }

  // Get metric value from report (direct field access, no data parsing needed for v2 endpoint)
  function getMetricValue(report: GeneralReportItem, metricKey: string): unknown {
    return (report as unknown as Record<string, unknown>)[metricKey] ?? null
  }

  // Update URL when filter changes
  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    if (Object.keys(newFilter.parameters).length > 0) {
      params.set('parameters', JSON.stringify(formatDatesForBackend(newFilter.parameters)))
    }
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
  }

  // Auto-fetch reports when IDs are in URL
  useEffect(() => {
    if (reportIds.length > 0 && !labelsLoading) {
      fetchReports()
    }
  }, [reportIds, labelsLoading])

  const fetchReports = async (overrideIds?: string[]) => {
    setLoading(true)
    abortRequest()
    abortControllerRef.current = new AbortController()

    try {
      const params = new URLSearchParams()
      const idsToUse = overrideIds ?? reportIds
      if (idsToUse.length > 0) {
        idsToUse.forEach(id => params.append('ids', id))
      } else {
        // Используем parameters напрямую
        if (Object.keys(labelFilter.parameters).length > 0) {
          params.set('parameters', JSON.stringify(formatDatesForBackend(labelFilter.parameters)))
        }
        if (labelFilter.tsName) {
          params.set('ts_name', labelFilter.tsName)
        }
        if (labelFilter.executionIDs && labelFilter.executionIDs.length > 0) {
          labelFilter.executionIDs.forEach(id => params.append('execution_id', id))
        }
      }

      params.set('limit', String(limit))

      // Update URL
      const urlParams = new URLSearchParams()
      if (Object.keys(labelFilter.parameters).length > 0) {
        urlParams.set('parameters', JSON.stringify(formatDatesForBackend(labelFilter.parameters)))
      }
      if (labelFilter.tsName) {
        urlParams.set('ts_name', labelFilter.tsName)
      }
      if (labelFilter.executionIDs && labelFilter.executionIDs.length > 0) {
        labelFilter.executionIDs.forEach(id => urlParams.append('execution_id', id))
      }
      setSearchParams(urlParams, { replace: true })

      const res = await fetch(`${config.apiBaseUrl}/api/v2/reports/general?${params}`, {
        signal: abortControllerRef.current.signal
      })
      if (!res.ok) {
        setReports([])
        setLoading(false)
        return
      }
      const data = JSON.parse(await res.text())
      setReports(data.reports || [])
    } catch (err: unknown) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return
      }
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
      {comparisonReportIds.length > 0 && (
        <button
          className="search-button"
          onClick={() => {
            setShowSelectedOnly(true)
            setReportIds(comparisonReportIds)
            fetchReports(comparisonReportIds)
          }}
          disabled={loading}
        >
          Выбрано для сравнения ({comparisonReportIds.length})
        </button>
      )}
      <button
        className="search-button"
        style={{ marginLeft: '10px' }}
        onClick={() => {
          setShowSelectedOnly(false)
          setReportIds([])
          fetchReports()
        }}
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
              search: reportIds.length > 0
                ? `ids=${encodeURIComponent(JSON.stringify(reportIds))}`
                : `parameters=${encodeURIComponent(JSON.stringify(formatDatesForBackend(labelFilter.parameters)))}`
            }}
          >
            Найдено отчетов: {reports.length}
          </Link>

          <div className="comparison-result">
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
                          const labels = getColumnLabelsFromParameters(report, labelFilter.parameters)
                          return (
                            <th key={report.id}>
                              <div className="column-header">
                                <div className="ts-name-row">
                                  <span className="ts-name">{report.ts_name}</span>
                                  <button
                                    className="remove-from-comparison"
                                    onClick={(e) => {
                                      e.stopPropagation()
                                      removeFromComparison(comparisonReportIds, setComparisonReportIds, report.id)
                                      if (showSelectedOnly) {
                                        fetchReports()
                                      }
                                    }}
                                    title="Убрать из сравнения"
                                  >
                                    ✕
                                  </button>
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
          </div>
        {loading && (
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            <div className="spinner"></div>
            <button onClick={abortRequest} className="search-button" style={{ padding: '4px 8px' }} title="Отменить запрос">✕</button>
          </div>
        )}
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
