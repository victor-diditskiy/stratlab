import { useState, useEffect } from 'react'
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
import { useLabels, useAbortController } from '../hooks'
import type { LabelFilterState, GeneralReportItem } from '../types'
import { parseIdempotencyKey } from '../utils'
import ScatterChart3D from '../components/charts/ScatterChart3D'

export function Scatter3DPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const [labelFilter, setLabelFilter] = useState<LabelFilterState>(() => {
    const paramsJson = searchParams.get('parameters')
    let parameters: Record<string, (string | number | boolean)[]> = {}
    if (paramsJson) {
      try { parameters = JSON.parse(paramsJson) } catch {}
    }
    const tsName = searchParams.get('ts_name') || undefined
    return { parameters, tsName, executionIDs: [] }
  })

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

  const [loading, setLoading] = useState(false)
  const [abortControllerRef, , abortRequest] = useAbortController()
  const [cachedReports, setCachedReports] = useState<GeneralReportItem[]>([])
  const [selectedReport, setSelectedReport] = useState<GeneralReportItem | null>(null)

  useEffect(() => {
    document.title = '3D Scatter Plot'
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
    setSearchParams(params, { replace: true })
  }

  const buildScatterPlot = async () => {
    if (loading) return

    setLoading(true)
    abortRequest()
    abortControllerRef.current = new AbortController()

    try {
      const params = new URLSearchParams()

      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
      }

      // Используем parameters напрямую
      if (Object.keys(labelFilter.parameters).length > 0) {
        params.set('parameters', JSON.stringify(formatDatesForBackend(labelFilter.parameters)))
      }

      const res = await fetch(`${config.apiBaseUrl}/api/v2/reports/general?limit=10000&${params.toString()}`, {
        signal: abortControllerRef.current?.signal,
      })
      const data = await res.json()
      const reports: GeneralReportItem[] = data.reports || []

      console.log(data.reports)
      setCachedReports(reports)
    } catch (err) {
      if ((err as Error).name === 'AbortError') {
        return
      }
      console.error('Failed to load reports:', err)
      setCachedReports([])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page">
      {loading && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">Загрузка отчетов...</div>
            {loading && (
              <button onClick={abortRequest} className="search-button" style={{ padding: '4px 8px', marginLeft: '10px' }} title="Отменить запрос">✕</button>
            )}
          </div>
        </div>
      )}
      <h2>3D Scatter Plot</h2>
      <p>Интерактивный 3D график рассеивания с вращением и зумом</p>

      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        availableTradingSystems={availableTradingSystems}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onSaveFilter={(name) => console.log('Saved filter:', name)}
        onApplyFilter={handleFilterChange}
        filterKey="reports"
        onMaxLabelsError={(msg) => alert(msg)}
      />

      <button
        className="search-button"
        onClick={buildScatterPlot}
        disabled={loading}
      >
        {loading ? 'Загрузка...' : 'Построить куб'}
      </button>

      {cachedReports.length > 0 && (
          <div style={{ marginTop: '10px', color: '#888' }}>
            Загружено точек: {cachedReports.length}
          </div>
      )}

      <ScatterChart3D
        reports={cachedReports}
        onPointSelect={(report) => setSelectedReport(report || null)}
        xLabel="Profit Factor"
        yLabel="Recovery Factor"
        zLabel="Max Drawdown %"
      />

      {selectedReport && (
        <div className="selected-point-panel">
          <h3>Выбранная точка</h3>
          <div className="metrics">
            <div><span>Profit Factor:</span> <strong>{selectedReport.profit_factor?.toFixed(2)}</strong></div>
            <div><span>Recovery Factor:</span> <strong>{selectedReport.recovery_factor?.toFixed(2)}</strong></div>
            <div><span>Max Drawdown %:</span> <strong>{selectedReport.max_drawdown_percent?.toFixed(2)}%</strong></div>
          </div>
          <div className="params">
            <h4>Параметры стратегии</h4>
            {Object.entries(parseIdempotencyKey(selectedReport.idempotency_key)).map(([key, value]) => (
              <div key={key}><span>{key}:</span> {value}</div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

export const Scatter3DPageWithTitle = () => <Scatter3DPage />