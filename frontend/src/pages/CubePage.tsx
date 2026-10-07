import React, { useState, useEffect, useCallback, useMemo } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { MultiFilter } from '../components'
import { parseIdempotencyKey, METRICS, formatMetricValue, computeHeatmap } from '../utils'
import { useLabels, useFilterState } from '../hooks'
import { useGeneralReports } from '../api/hooks'
import { buildSearchParams } from '../utils/api'
import { getSavedMetricPreference } from '../utils/savedFilters'
import {
  useComparisonReportIds,
  addToComparison,
  addAndGoToComparison,
  removeFromComparison,
  openExecution,
  isInComparison,
} from '../modules/ReportComparisonModule'
import type { LabelFilterState, GeneralReportItem } from '../types'

export function CubePageWithTitle() {
  return (
    <div className="page-with-title">
      <h2 className="page-title">Куб данных</h2>
      <CubePage />
    </div>
  )
}

export function CubePage() {
  const [labelFilter, setLabelFilter] = useFilterState('cube')

  // cubeLabels читается из фильтра (useFilterState восстанавливает из URL)
  const cubeLabels = labelFilter.cubeLabels ?? ['', '', ''] as [string, string, string]

  const { availableLabels, availableTradingSystems, labelValuesMap, loading: labelsLoading } = useLabels()
  const queryClient = useQueryClient()

  const [comparisonReportIds, setComparisonReportIds] = useComparisonReportIds()

  // Context menu state
  const [contextMenu, setContextMenu] = useState<{ x: number; y: number; reportId: string } | null>(null)
  const [cellToReportId, setCellToReportId] = useState<Record<string, string>>({})

  // Close context menu
  const closeContextMenu = () => setContextMenu(null)

  // Close on ESC
  useEffect(() => {
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        queryClient.cancelQueries({ queryKey: ['reports'] })
        closeContextMenu()
      }
    }
    window.addEventListener('keydown', handleEsc)
    return () => window.removeEventListener('keydown', handleEsc)
  }, [])

  // Cell click handler
  const handleCellClick = (e: React.MouseEvent, z: string, y: string, x: string) => {
    e.preventDefault()
    const key = `${z}_${x}_${y}`
    const reportId = cellToReportId[key]
    if (reportId) {
      setContextMenu({ x: e.clientX, y: e.clientY, reportId })
    }
  }

  const handleAddToComparison = (reportId: string) => {
    addToComparison(comparisonReportIds, setComparisonReportIds, reportId)
    closeContextMenu()
  }

  const handleAddAndGoToComparison = (reportId: string) => {
    addAndGoToComparison(comparisonReportIds, setComparisonReportIds, reportId)
    closeContextMenu()
  }

  const handleRemoveFromComparison = (reportId: string) => {
    removeFromComparison(comparisonReportIds, setComparisonReportIds, reportId)
    closeContextMenu()
  }

  const handleOpenExecution = (reportId: string) => {
    const report = fetchedReports.find(r => r.id === reportId)
    if (report?.execution_id) {
      openExecution(report.execution_id)
    }
    closeContextMenu()
  }

  // Cube state
  const [cubeData, setCubeData] = useState<Record<string, Record<string, Record<string, number>>>>({})
  const [viewMode, setViewMode] = useState<'all' | 'selectX' | 'selectY'>('all')
  const [heatmapMode, setHeatmapMode] = useState<'layer' | 'table'>('layer')
  const [heatmapModePerTable, setHeatmapModePerTable] = useState<'layer' | 'table'>('table')
  const [cubeMetric, setCubeMetric] = useState<string>(() => {
    return getSavedMetricPreference('cubeMetric', 'profit_percent')
  })

  // Save cube metric to localStorage
  useEffect(() => {
    localStorage.setItem('cubeMetric', cubeMetric)
  }, [cubeMetric])

  const [heatmapData, setHeatmapData] = useState<Record<string, Record<string, Record<string, string>>>>({})
  const [heatmapCalculating, setHeatmapCalculating] = useState(false)

  const [activeParamsString, setActiveParamsString] = useState('')
  const { data: fetchedReports = [], isFetching } = useGeneralReports(activeParamsString)

  // Unique values getters

  // Filter change handler — useFilterState сам пишет в URL (включая cubeLabels)
  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter({ ...newFilter, cubeLabels })
  }

  const handleCubeLabelChange = (index: number, value: string) => {
    const tempLabels: [string, string, string] = [...cubeLabels] as [string, string, string]
    tempLabels[index] = value

    // Обновляем parameters: добавляем выбранную метку без значений если её нет
    const newParams = { ...labelFilter.parameters }
    if (value && !newParams[value]) {
      newParams[value] = []
    }

    setLabelFilter({
      parameters: newParams,
      tsName: labelFilter.tsName,
      executionIDs: labelFilter.executionIDs,
      cubeLabels: tempLabels,
    })
  }

  // Build cube from reports
  const buildCubeFromReports = useCallback((reports: GeneralReportItem[], metric: string, onCellMap?: (key: string, id: string) => void) => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return {}

    const cube: Record<string, Record<string, Record<string, number>>> = {}

    for (const report of reports) {
      const parsedKey = parseIdempotencyKey(report.idempotency_key)
      const value1 = parsedKey[label1]
      const value2 = parsedKey[label2]
      const value3 = parsedKey[label3]

      if (!value1 || !value2 || !value3) continue

      const metricValue = (report as unknown as Record<string, unknown>)[metric]
      if (typeof metricValue !== 'number' || !Number.isFinite(metricValue)) continue

      if (!cube[value1]) cube[value1] = {}
      if (!cube[value1][value2]) cube[value1][value2] = {}
      cube[value1][value2][value3] = metricValue

      if (onCellMap) {
        onCellMap(`${value1}_${value2}_${value3}`, report.id)
      }
    }

    return cube
  }, [cubeLabels])

  // Recalculate cube

  // Regroup cube data for selected view mode
  const displayData = useMemo<Record<string, Record<string, Record<string, number>>>>(() => {
    if (Object.keys(cubeData).length === 0) return {}

    if (viewMode === 'all') return cubeData

    if (viewMode === 'selectX') {
      // Группируем по label2 (X), внутри label1 (Z) → columns, label3 (Y) → rows
      const regrouped: Record<string, Record<string, Record<string, number>>> = {}
      for (const [zValue, xyData] of Object.entries(cubeData)) {
        for (const [xValue, yData] of Object.entries(xyData)) {
          if (!regrouped[xValue]) regrouped[xValue] = {}
          regrouped[xValue][zValue] = { ...yData }
        }
      }
      return regrouped
    }

    if (viewMode === 'selectY') {
      // Группируем по label3 (Y), внутри label1 (Z) → columns, label2 (X) → rows
      const regrouped: Record<string, Record<string, Record<string, number>>> = {}
      for (const [zValue, xyData] of Object.entries(cubeData)) {
        for (const [xValue, yData] of Object.entries(xyData)) {
          for (const [yValue, metric] of Object.entries(yData)) {
            if (!regrouped[yValue]) regrouped[yValue] = {}
            if (!regrouped[yValue][zValue]) regrouped[yValue][zValue] = {}
            regrouped[yValue][zValue][xValue] = metric
          }
        }
      }
      return regrouped
    }

    return cubeData
  }, [cubeData, viewMode])

  // Labels for display based on view mode
  const displayLabels = useMemo(() => {
    if (viewMode === 'all') {
      return { layer: cubeLabels[0], col: cubeLabels[1], row: cubeLabels[2] }
    }
    if (viewMode === 'selectX') {
      return { layer: cubeLabels[1], col: cubeLabels[0], row: cubeLabels[2] }
    }
    if (viewMode === 'selectY') {
      return { layer: cubeLabels[2], col: cubeLabels[0], row: cubeLabels[1] }
    }
    return { layer: cubeLabels[0], col: cubeLabels[1], row: cubeLabels[2] }
  }, [viewMode, cubeLabels])

  // Calculate heatmap
  const calculateHeatmapAsync = useCallback(async (mode: 'layer' | 'table', dataOverride?: Record<string, Record<string, Record<string, number>>>) => {
    const data = dataOverride || displayData
    if (Object.keys(data).length === 0) return

    setHeatmapCalculating(true)
    setHeatmapData({})

    await new Promise(resolve => setTimeout(resolve, 50))

    const newHeatmapData = computeHeatmap(data, mode)

    setHeatmapData(newHeatmapData)
    setHeatmapCalculating(false)
  }, [displayData])

  // Recalculate heatmap when view/data/mode changes
  useEffect(() => {
    if (Object.keys(displayData).length === 0) return
    calculateHeatmapAsync(viewMode === 'all' ? heatmapMode : heatmapModePerTable)
  }, [displayData, viewMode, heatmapMode, heatmapModePerTable])

  // Build params and trigger fetch when reports arrive
  const buildCube = () => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) {
      alert('Выберите ровно 3 метки для построения куба')
      return
    }

    setActiveParamsString(buildSearchParams(labelFilter, { limit: 5000 }).toString())
  }

  // When fetchedReports arrive, build cube
  useEffect(() => {
    if (fetchedReports.length === 0 || activeParamsString === '') return

    setCellToReportId({})

    const cube = buildCubeFromReports(fetchedReports, cubeMetric, (key, id) => {
      setCellToReportId(prev => ({ ...prev, [key]: id }))
    })

    setCubeData(cube)
  }, [fetchedReports, cubeMetric])

  // Auto-load on mount
  const [autoLoadDone, setAutoLoadDone] = useState(false)

  useEffect(() => {
    if (labelsLoading || autoLoadDone || isFetching) return
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return

    setAutoLoadDone(true)
    buildCube()
  }, [labelsLoading, autoLoadDone, cubeLabels])

  const isAnyLoading = isFetching || heatmapCalculating

  return (
    <div className="page">
      {isAnyLoading && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">
              {isFetching ? 'Загрузка отчетов...' : 'Расчет тепловой карты...'}
            </div>
            {isFetching && (
              <button onClick={() => queryClient.cancelQueries({ queryKey: ['reports'] })} className="search-button" style={{ padding: '4px 8px' }} title="Отменить запрос">✕</button>
            )}
          </div>
        </div>
      )}
      <MultiFilter
        availableLabels={labelsLoading ? [] : availableLabels}
        availableTradingSystems={availableTradingSystems}
        labelValuesMap={labelValuesMap}
        value={labelFilter}
        onChange={handleFilterChange}
        onSaveFilter={() => {}}
        onApplyFilter={handleFilterChange}
        onApplySavedFilter={(filter, savedCubeLabels) => {
          setLabelFilter(savedCubeLabels ? { ...filter, cubeLabels: savedCubeLabels } : { ...filter, cubeLabels })
        }}
        storageKey="cube"
        maxLabels={3}
        onMaxLabelsError={(msg) => alert(msg)}
        cubeLabels={cubeLabels}
      />

      <div className="cube-labels-selector">
        <h3>Выберите 3 метки для осей куба</h3>
        <div className="cube-labels-row">
          {cubeLabels.map((label, idx) => (
            <div key={idx} className="cube-label-select">
              <label>Ось {['Z', 'Y', 'X'][idx]} (слои):</label>
              <select value={label} onChange={(e) => handleCubeLabelChange(idx, e.target.value)}>
                <option value="">Выберите метку</option>
                {availableLabels.map(l => (
                  <option key={l} value={l}>{l}</option>
                ))}
              </select>
            </div>
          ))}
        </div>
      </div>

      <button
        className="search-button"
        onClick={buildCube}
        disabled={isFetching || !cubeLabels[0] || !cubeLabels[1] || !cubeLabels[2]}
      >
        {isFetching ? 'Загрузка...' : 'Построить куб'}
      </button>

      {Object.keys(cubeData).length > 0 && (
        <div className="cube-controls-row">
          <div className="cube-metric-selector">
            <label>Метрика:</label>
            <select value={cubeMetric} onChange={(e) => setCubeMetric(e.target.value)}>
              <optgroup label="Проценты">
                {METRICS.filter(m => m.format === 'percent').map(m => (
                  <option key={m.key} value={m.key}>{m.label}</option>
                ))}
              </optgroup>
              <optgroup label="Числа">
                {METRICS.filter(m => m.format === 'number' || m.format === 'date').map(m => (
                  <option key={m.key} value={m.key}>{m.label}</option>
                ))}
              </optgroup>
            </select>
          </div>

          <div className="view-mode-selector">
            <label>Слой:</label>
            <select value={viewMode} onChange={(e) => setViewMode(e.target.value as 'all' | 'selectX' | 'selectY')}>
              <option value="all">Все слои Z</option>
              <option value="selectX">Выбрать X</option>
              <option value="selectY">Выбрать Y</option>
            </select>
          </div>

          <div className="heatmap-mode-selector">
            <label>Тепловая карта:</label>
            <select value={viewMode === 'all' ? heatmapMode : heatmapModePerTable} onChange={(e) => {
              const value = e.target.value as 'layer' | 'table'
              if (viewMode === 'all') {
                setHeatmapMode(value)
              } else {
                setHeatmapModePerTable(value)
              }
            }}>
              <option value="layer">По всему слою</option>
              <option value="table">По отдельной таблице</option>
            </select>
          </div>
        </div>
      )}

      {/* Cube rendering */}
      {Object.keys(displayData).length > 0 && (
        <div className="cube-container">
          {Object.entries(displayData)
            .sort(([a], [b]) => Number(a) - Number(b))
            .map(([layerValue, colData]) => (
              <div key={layerValue} className="cube-layer">
                <h3>{displayLabels.layer} = {layerValue}</h3>
                <table className="cube-table">
                  <thead>
                    <tr>
                      <th></th>
                      <th colSpan={Object.keys(colData).length}>{displayLabels.col} (колонки)</th>
                    </tr>
                    <tr>
                      <th className="row-header">{displayLabels.row} (строки)</th>
                      {Object.keys(colData).sort((a, b) => Number(a) - Number(b)).map(colValue => (
                        <th key={colValue}>{colValue}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {(() => {
                      const rowValues = new Set<string>()
                      Object.values(colData).forEach(rowData => Object.keys(rowData).forEach(r => rowValues.add(r)))
                      const sortedRowValues = Array.from(rowValues).sort((a, b) => Number(a) - Number(b))
                      return sortedRowValues.map(rowValue => (
                        <tr key={rowValue}>
                          <td className="row-header">{rowValue}</td>
                          {Object.keys(colData).sort((a, b) => Number(a) - Number(b)).map(colValue => {
                            const value = colData[colValue]?.[rowValue]
                            const cellKey = `${layerValue}_${colValue}_${rowValue}`
                            const cellReportId = cellToReportId[cellKey]
                            const inComparison = cellReportId ? isInComparison(comparisonReportIds, cellReportId) : false
                            const bgColor = heatmapData[layerValue]?.[colValue]?.[rowValue]
                            return (
                              <td
                                key={colValue}
                                className={value !== undefined ? 'heatmap-cell' : 'empty'}
                                style={bgColor ? { backgroundColor: bgColor } : undefined}
                                onClick={(e) => handleCellClick(e, layerValue, rowValue, colValue)}
                                onContextMenu={(e) => handleCellClick(e, layerValue, rowValue, colValue)}
                              >
                                {value !== undefined ? (
                                  <>
                                    {inComparison && <span className="comparison-star">*</span>}
                                    {formatMetricValue(value, METRICS.find(m => m.key === cubeMetric)?.format ?? 'number')}
                                  </>
                                ) : '-'}
                              </td>
                            )
                          })}
                        </tr>
                      ))
                    })()}
                  </tbody>
                </table>
              </div>
            ))}
        </div>
      )}

      {contextMenu && (
        <>
          <div className="context-menu-overlay" onClick={closeContextMenu} />
          <div className="context-menu" style={{ left: contextMenu.x, top: contextMenu.y }} onClick={e => e.stopPropagation()}>
            <button onClick={() => handleAddToComparison(contextMenu.reportId)}>Добавить в сравнение</button>
            <button onClick={() => handleAddAndGoToComparison(contextMenu.reportId)}>Добавить и перейти к сравнению</button>
            <button onClick={() => handleRemoveFromComparison(contextMenu.reportId)}>Убрать из сравнения</button>
            <button onClick={() => handleOpenExecution(contextMenu.reportId)}>Открыть прогон</button>
          </div>
        </>
      )}
    </div>
  )
}
