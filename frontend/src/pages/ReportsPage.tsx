import React, { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { MultiFilter } from '../components'
import { GeneralReportModal, CapitalReportModal, DealsReportModal } from '../components/reports'
import type { GeneralReportItem, CapitalReportData, DealListReportData } from '../types'
import { parseIdempotencyKey } from '../utils'
import { useLabels, useFilterState } from '../hooks'
import { useReports } from '../api/hooks'
import { buildSearchParams, parseReportData } from '../utils/api'
import type { Report } from '../types'

export function ReportsPage() {
  const title = 'Отчеты'
  const [searchParams] = useSearchParams()
  const queryClient = useQueryClient()

  const [expandedConfig, setExpandedConfig] = useState<Set<string>>(new Set())
  const [labelFilter, setLabelFilter] = useFilterState('reports')

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

  const [selectedReport, setSelectedReport] = useState<Report | null>(null)
  const [parsedReportData, setParsedReportData] = useState<GeneralReportItem | CapitalReportData | DealListReportData | null>(null)
  const [limit, setLimit] = useState(500)

  // Инициализация из URL: если есть ids (например, openReport), используем их
  const [activeParamsString, setActiveParamsString] = useState(() => {
    const idsFromUrl = searchParams.get('ids')
    if (idsFromUrl) {
      return `ids=${idsFromUrl}`
    }
    return ''
  })
  const { data: reports = [], isFetching } = useReports(activeParamsString)

  // Parse report data when selected report changes
  useEffect(() => {
    if (!selectedReport) {
      setParsedReportData(null)
      return
    }
    const parsed = parseReportData<GeneralReportItem | CapitalReportData | DealListReportData>(selectedReport.data)
    if (parsed) {
      setParsedReportData(parsed)
    } else {
      setParsedReportData(null)
    }
  }, [selectedReport])

  // Close on ESC
  useEffect(() => {
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        queryClient.cancelQueries({ queryKey: ['reports'] })
        setSelectedReport(null)
      }
    }
    window.addEventListener('keydown', handleEsc)
    return () => window.removeEventListener('keydown', handleEsc)
  }, [])

  const handleSearch = () => {
    const params = buildSearchParams(labelFilter, { limit })
    setActiveParamsString(params.toString())
  }

  return (
    <div className="page">
      <h2>{title}</h2>
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={setLabelFilter}
        onApplyFilter={setLabelFilter}
        availableTradingSystems={availableTradingSystems}
        storageKey="reports"
      />
      <button
        className="search-button"
        onClick={handleSearch}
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

      {isFetching ? (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">Загрузка отчетов...</div>
            <button onClick={() => queryClient.cancelQueries({ queryKey: ['reports'] })} className="search-button" style={{ padding: '4px 8px' }} title="Отменить запрос">✕</button>
          </div>
        </div>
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
    </div>
  )
}
