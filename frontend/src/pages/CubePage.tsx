import React, { useState, useEffect, useRef, useCallback, useMemo } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { config } from '../config'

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
import { MultiFilter, ConfigModal } from '../components'
import { parseIdempotencyKey, METRICS, computeHeatmap } from '../utils'
import { useLabels, useAbortController } from '../hooks'
import {
  useComparisonReportIds,
  addToComparison,
  addAndGoToComparison,
  removeFromComparison,
  openReport,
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

  const [loading, setLoading] = useState(false)
  const [abortControllerRef, , abortRequest] = useAbortController()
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
        abortRequest()
        setLoading(false)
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

  const handleOpenReport = (reportId: string) => {
    openReport(reportId)
    closeContextMenu()
  }

  // Cube state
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
  const [heatmapMode, setHeatmapMode] = useState<'layer' | 'table'>('layer')
  const [heatmapModePerTable, setHeatmapModePerTable] = useState<'layer' | 'table'>('table')
  const [cubeMetric, setCubeMetric] = useState<string>(() => {
    return localStorage.getItem('cubeMetric') || 'profit_percent'
  })

  // Save cube metric to localStorage
  useEffect(() => {
    localStorage.setItem('cubeMetric', cubeMetric)
  }, [cubeMetric])

  const [heatmapData, setHeatmapData] = useState<Record<string, Record<string, Record<string, string>>>>({})
  const [heatmapCalculating, setHeatmapCalculating] = useState(false)
  const [cachedReports, setCachedReports] = useState<GeneralReportItem[]>([])
  const [lastFetchParams, setLastFetchParams] = useState<string>('')

  // Unique values getters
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

  // Filter change handler
  const handleFilterChange = (newFilter: LabelFilterState) => {
    setLabelFilter(newFilter)
    const params = new URLSearchParams()
    cubeLabels.forEach(l => params.append('cube_labels', l))
    // Используем единый JSON формат parameters с типами, форматируем даты
    if (Object.keys(newFilter.parameters).length > 0) {
      params.set('parameters', JSON.stringify(formatDatesForBackend(newFilter.parameters)))
    }
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
  }

  const handleCubeLabelChange = (index: number, value: string) => {
    const tempLabels: [string, string, string] = [...cubeLabels] as [string, string, string]
    tempLabels[index] = value
    setCubeLabels(tempLabels)

    // Обновляем parameters: добавляем выбранную метку без значений если её нет
    const newParams = { ...labelFilter.parameters }
    if (value && !newParams[value]) {
      newParams[value] = []
    }

    const newFilter: LabelFilterState = {
      parameters: newParams,
      tsName: labelFilter.tsName,
      executionIDs: labelFilter.executionIDs,
    }
    setLabelFilter(newFilter)

    const params = new URLSearchParams()
    tempLabels.forEach(l => params.append('cube_labels', l))
    if (Object.keys(newFilter.parameters).length > 0) {
      params.set('parameters', JSON.stringify(formatDatesForBackend(newFilter.parameters)))
    }
    if (newFilter.tsName) {
      params.set('ts_name', newFilter.tsName)
    }
    setSearchParams(params, { replace: true })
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

      const metricValue = (report as any)[metric] ?? null
      if (metricValue === null) continue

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
  const recalculateCube = useCallback(() => {
    if (cachedReports.length === 0) return
    if (!cubeLabels[0] || !cubeLabels[1] || !cubeLabels[2]) return

    setCellToReportId({})

    const cube = buildCubeFromReports(cachedReports, cubeMetric, (key, id) => {
      setCellToReportId(prev => ({ ...prev, [key]: id }))
    })
    setCubeData(cube)
  }, [cachedReports, cubeLabels, cubeMetric, buildCubeFromReports])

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

  const buildCube = async () => {
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) {
      alert('Выберите ровно 3 метки для построения куба')
      return
    }

    if (loading) return

    setLoading(true)
    abortRequest()
    abortControllerRef.current = new AbortController()

    try {
      const params = new URLSearchParams()
      // Используем единый формат parameters с форматированием дат
      const formattedParams = formatDatesForBackend(labelFilter.parameters)
      if (Object.keys(formattedParams).length > 0) {
        params.set('parameters', JSON.stringify(formattedParams))
      }

      if (labelFilter.tsName) {
        params.set('ts_name', labelFilter.tsName)
      }

      const paramString = params.toString()
      const res = await fetch(`${config.apiBaseUrl}/api/v2/reports/general?${paramString}`, {
        signal: abortControllerRef.current?.signal,
      })
      const data = await res.json()
      const reports: GeneralReportItem[] = data.reports || []

      setCachedReports(reports)
      setLastFetchParams(paramString)
      setCellToReportId({})

      const cube = buildCubeFromReports(reports, cubeMetric, (key, id) => {
        setCellToReportId(prev => ({ ...prev, [key]: id }))
      })

      setCubeData(cube)
    } catch (err) {
      if ((err as Error).name === 'AbortError') {
        return
      }
      console.error('Failed to build cube:', err)
      setCubeData({})
    } finally {
      setLoading(false)
    }
  }

  // Auto-load on mount
  const [autoLoadDone, setAutoLoadDone] = useState(false)

  useEffect(() => {
    if (labelsLoading || autoLoadDone || loading) return
    const [label1, label2, label3] = cubeLabels
    if (!label1 || !label2 || !label3) return

    setAutoLoadDone(true)
    buildCube()
  }, [labelsLoading, autoLoadDone, cubeLabels])

  const isAnyLoading = loading || heatmapCalculating

  return (
    <div className="page">
      {isAnyLoading && (
        <div className="global-loader-overlay">
          <div className="global-loader">
            <div className="global-loader-spinner"></div>
            <div className="global-loader-text">
              {loading ? 'Загрузка отчетов...' : 'Расчет тепловой карты...'}
            </div>
            {loading && (
              <button onClick={abortRequest} className="search-button" style={{ padding: '4px 8px', marginLeft: '10px' }} title="Отменить запрос">✕</button>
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
        onSaveFilter={(name) => console.log('Saved filter:', name)}
        onApplyFilter={handleFilterChange}
        filterKey="cube"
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
        disabled={loading || !cubeLabels[0] || !cubeLabels[1] || !cubeLabels[2]}
      >
        {loading ? 'Загрузка...' : 'Построить куб'}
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
                                    {cubeMetric.endsWith('_percent') ? value.toFixed(2) + '%' : value.toFixed(2)}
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
            <button onClick={() => handleOpenReport(contextMenu.reportId)}>Открыть отчет</button>
          </div>
        </>
      )}
    </div>
  )
}