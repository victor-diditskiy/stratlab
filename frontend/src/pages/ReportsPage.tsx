import React, { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { config } from '../config'
import { MultiFilter } from '../components'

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
import { GeneralReportModal, CapitalReportModal, DealsReportModal } from '../components/reports'
import type { GeneralReportItem, CapitalReportData, DealListReportData } from '../types'
import { parseIdempotencyKey } from '../utils'
import { useLabels, useAbortController } from '../hooks'
import type { LabelFilterState, Report } from '../types'

interface PageProps {
  title: string
  showLabelFilter?: boolean
}

export function ReportsPage() {
  const title = 'Отчеты'
  const showLabelFilter = true

  const [expandedConfig, setExpandedConfig] = useState<Set<string>>(new Set())
  const [searchParams, setSearchParams] = useSearchParams()

  // Set page title
  useEffect(() => {
    document.title = title
  }, [title])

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

  const [reports, setReports] = useState<Report[]>([])
  const [loading, setLoading] = useState(false)
  const [selectedReport, setSelectedReport] = useState<Report | null>(null)
  const [parsedReportData, setParsedReportData] = useState<GeneralReportItem | CapitalReportData | DealListReportData | null>(null)
  const [limit, setLimit] = useState(500)
  const [abortControllerRef, , abortRequest] = useAbortController()

  // Parse report data when selected report changes
  useEffect(() => {
    if (!selectedReport) {
      setParsedReportData(null)
      return
    }
    try {
      const data = typeof selectedReport.data === 'string' ? JSON.parse(selectedReport.data) : selectedReport.data
      setParsedReportData(data as GeneralReportItem | CapitalReportData | DealListReportData)
    } catch (err) {
      console.error('Failed to parse report data:', err)
      setParsedReportData(null)
    }
  }, [selectedReport])

  // Close on ESC
  useEffect(() => {
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        abortRequest()
        setLoading(false)
        setSelectedReport(null)
      }
    }
    window.addEventListener('keydown', handleEsc)
    return () => window.removeEventListener('keydown', handleEsc)
  }, [])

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

  const fetchReports = async () => {
    setLoading(true)
    abortRequest()
    abortControllerRef.current = new AbortController()

    try {
      const params = new URLSearchParams()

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

      params.set('limit', String(limit))

      // Update URL
      const urlParams = new URLSearchParams()
      if (Object.keys(labelFilter.parameters).length > 0) {
        urlParams.set('parameters', JSON.stringify(labelFilter.parameters))
      }
      if (labelFilter.tsName) {
        urlParams.set('ts_name', labelFilter.tsName)
      }
      if (labelFilter.executionIDs && labelFilter.executionIDs.length > 0) {
        labelFilter.executionIDs.forEach(id => urlParams.append('execution_id', id))
      }
      setSearchParams(urlParams, { replace: true })

      const res = await fetch(`${config.apiBaseUrl}/api/v1/reports?${params}`, {
        signal: abortControllerRef.current.signal
      })
      if (!res.ok) {
        setReports([])
        setLoading(false)
        return
      }
      const data = await res.json()
      setReports(data.reports || [])
    } catch (err: unknown) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return
      }
      console.error('Failed to fetch reports:', err)
      setReports([])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page">
      <h2>{title}</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onApplyFilter={handleFilterChange}
        availableTradingSystems={availableTradingSystems}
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
                <th>ID</th>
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
                      onClick={() => setSelectedReport(report)}
                      className="clickable-row"
                    >
                      <td>{report.ts_name}</td>
                      <td>{report.report_type}</td>
                      <td>
                        <span title={report.id}>
                          {report.id.slice(0, 8)}...
                        </span>
                        <button
                          className="config-toggle"
                          onClick={e => {
                            e.stopPropagation()
                            navigator.clipboard.writeText(report.id)
                          }}
                          title="Копировать ID"
                          style={{ marginLeft: '4px', padding: '2px 6px' }}
                        >
                          📋
                        </button>
                      </td>
                      <td>
                        <span title={report.execution_id}>
                          {report.execution_id?.slice(0, 8)}...
                        </span>
                        {report.execution_id && (
                          <button
                            className="config-toggle"
                            onClick={e => {
                              e.stopPropagation()
                              navigator.clipboard.writeText(report.execution_id)
                            }}
                            title="Копировать Execution ID"
                            style={{ marginLeft: '4px', padding: '2px 6px' }}
                          >
                            📋
                          </button>
                        )}
                      </td>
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
                      <tr className="config-row">
                        <td colSpan={5}>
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
          {selectedReport && parsedReportData && (
            selectedReport.report_type === 'general' ? (
              <GeneralReportModal
                report={parsedReportData as GeneralReportItem}
                onClose={() => setSelectedReport(null)}
              />
            ) : selectedReport.report_type === 'capital' ? (
              <CapitalReportModal
                data={parsedReportData as CapitalReportData}
                onClose={() => setSelectedReport(null)}
              />
            ) : selectedReport.report_type === 'deal_list' ? (
              <DealsReportModal
                data={parsedReportData as DealListReportData}
                onClose={() => setSelectedReport(null)}
              />
            ) : null
          )}
        </>
      ) : (
        <p>Нет отчетов</p>
      )}

      {loading && (
        <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
          <div className="spinner"></div>
          <button
            onClick={abortRequest}
            className="search-button"
            style={{ padding: '4px 8px' }}
            title="Отменить запрос"
          >✕</button>
        </div>
      )}
    </div>
  )
}