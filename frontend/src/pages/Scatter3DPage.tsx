import { useState, useEffect } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { MultiFilter } from '../components'
import { useLabels, useFilterState } from '../hooks'
import { useGeneralReports } from '../api/hooks'
import { buildSearchParams } from '../utils/api'
import type { GeneralReportItem } from '../types'
import { parseIdempotencyKey } from '../utils'
import { formatMetricValue } from '../utils/formatting'
import ScatterChart3D from '../components/charts/ScatterChart3D'

export function Scatter3DPage() {
  const queryClient = useQueryClient()

  const [labelFilter, setLabelFilter] = useFilterState('scatter')

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()

  const [activeParamsString, setActiveParamsString] = useState('')
  const { data: reports = [], isFetching } = useGeneralReports(activeParamsString)

  const [selectedReport, setSelectedReport] = useState<GeneralReportItem | null>(null)

  useEffect(() => {
    document.title = '3D Scatter Plot'
  }, [])

  const buildScatterPlot = () => {
    setActiveParamsString(buildSearchParams(labelFilter, { limit: 10000 }).toString())
  }

  const cancelSearch = () => {
    queryClient.cancelQueries({ queryKey: ['reports'] })
  }

  return (
    <div className="page">
      {isFetching && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">Загрузка отчетов...</div>
            {isFetching && (
              <button onClick={cancelSearch} className="search-button" style={{ padding: '4px 8px', marginLeft: '10px' }} title="Отменить запрос">✕</button>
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
        onChange={setLabelFilter}
        onSaveFilter={() => {}}
        onApplyFilter={setLabelFilter}
        storageKey="scatter"
      />

      <button
        className="search-button"
        onClick={buildScatterPlot}
        disabled={isFetching}
      >
        {isFetching ? 'Загрузка...' : 'Построить куб'}
      </button>

      {reports.length > 0 && (
          <div style={{ marginTop: '10px', color: '#888' }}>
            Загружено точек: {reports.length}
          </div>
      )}

      <ScatterChart3D
        reports={reports}
        onPointSelect={(report) => setSelectedReport(report || null)}
        xLabel="Profit Factor"
        yLabel="Recovery Factor"
        zLabel="Max Drawdown %"
      />

      {selectedReport && (
        <div className="selected-point-panel">
          <h3>Выбранная точка</h3>
          <div className="metrics">
            <div><span>Profit Factor:</span> <strong>{formatMetricValue(selectedReport.profit_factor, 'number')}</strong></div>
            <div><span>Recovery Factor:</span> <strong>{formatMetricValue(selectedReport.recovery_factor, 'number')}</strong></div>
            <div><span>Max Drawdown %:</span> <strong>{formatMetricValue(selectedReport.max_drawdown_percent, 'percent')}</strong></div>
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
