import React, { useState, useEffect, useMemo, useCallback } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { MultiFilter, ConfigModal } from '../components'
import { parseIdempotencyKey, formatMetricValue, getNumericClass, METRICS, METRIC_GROUPS } from '../utils'
import { useLabels, useFilterState } from '../hooks'
import { useGeneralReports } from '../api/hooks'
import { formatDatesForBackend, buildSearchParams } from '../utils/api'
import {
  useComparisonReportIds,
  removeFromComparison,
} from '../modules/ReportComparisonModule'
import type { GeneralReportItem } from '../types'

type ComparisonSource = 'all' | 'long' | 'short'

export function ComparisonPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useFilterState('comparison')

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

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
  const queryClient = useQueryClient()
  const cancelSearch = useCallback(() => {
    queryClient.cancelQueries({ queryKey: ['reports'] })
  }, [queryClient])

  const [reportIds, setReportIds] = useState<string[]>(reportIdsFromUrl)

  // Параметры запроса: собираем из фильтра или ID отчётов
  const [activeParamsString, setActiveParamsString] = useState(() => {
    if (reportIdsFromUrl.length > 0) {
      const p = new URLSearchParams()
      reportIdsFromUrl.forEach(id => p.append('ids', id))
      p.set('limit', String(limit))
      return p.toString()
    }
    return ''
  })

  const { data: reports = [], isFetching } = useGeneralReports(activeParamsString)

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
        if (config[label]) {
          result.push(`${label}=${config[label]}`)
        }
      } else {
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

  // Auto-fetch reports when IDs are in URL
  useEffect(() => {
    if (reportIds.length > 0 && !labelsLoading && activeParamsString === '') {
      const p = new URLSearchParams()
      reportIds.forEach(id => p.append('ids', id))
      p.set('limit', String(limit))
      setActiveParamsString(p.toString())
    }
  }, [reportIds, labelsLoading])

  // Поиск отчётов
  const buildParamsString = (overrideIds?: string[]) => {
    const params = new URLSearchParams()
    const idsToUse = overrideIds ?? reportIds
    if (idsToUse.length > 0) {
      idsToUse.forEach(id => params.append('ids', id))
    } else {
      const sp = buildSearchParams(labelFilter)
      sp.forEach((value, key) => params.append(key, value))
    }

    params.set('limit', String(limit))

    // Update URL
    const urlParams = buildSearchParams(labelFilter)
    setSearchParams(urlParams, { replace: true })

    return params.toString()
  }

  return (
    <div className="page">
      <h2>Сравнение отчетов</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        availableTradingSystems={availableTradingSystems}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={setLabelFilter}
        onSaveFilter={() => {}}
        onApplyFilter={setLabelFilter}
        storageKey="comparison"
      />
      {comparisonReportIds.length > 0 && (
        <button
          className="search-button"
          onClick={() => {
            setShowSelectedOnly(true)
            setReportIds(comparisonReportIds)
            setActiveParamsString(buildParamsString(comparisonReportIds))
          }}
          disabled={isFetching}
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
          setActiveParamsString(buildParamsString())
        }}
        disabled={isFetching}
      >
        {isFetching ? 'Поиск...' : 'Найти отчеты'}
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
                                        setActiveParamsString(buildParamsString())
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
        </div>
      )}

      {isFetching && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">Загрузка отчетов...</div>
            <button onClick={cancelSearch} className="search-button" style={{ padding: '4px 8px' }} title="Отменить запрос">✕</button>
          </div>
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
