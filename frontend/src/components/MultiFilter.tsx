import { useState, useEffect, useMemo } from 'react'
import type { LabelFilterState, MultiFilterProps, SavedFilter } from '../types'
import {
  getSavedFilters,
  getSavedFiltersForKey,
  saveFilter as saveFilterToStorage,
  updateFilterName,
  deleteFilter as deleteFilterFromStorage,
} from '../utils/savedFilters'
import {config} from "../config.ts";

interface LabelValuesMap {
  [label: string]: string[]
}

export function MultiFilter({
  availableLabels,
  availableTradingSystems,
  labelValuesMap,
  value,
  onChange,
  onSaveFilter,
  onApplyFilter,
  onApplySavedFilter,
  onDeleteFilter,
  filterKey = 'default',
  maxLabels,
  onMaxLabelsError,
  cubeLabels,
  disableLabelsOnly,
  hideButtons,
}: MultiFilterProps) {
  const [savedFilters, setSavedFilters] = useState<SavedFilter[]>([])
  const [saveName, setSaveName] = useState('')
  const [editingFilterId, setEditingFilterId] = useState<string | null>(null)
  const [editingFilterName, setEditingFilterName] = useState('')
  const [showSaveModal, setShowSaveModal] = useState(false)
  const [showStandardFilters, setShowStandardFilters] = useState(false)
  const [showSavedDropdown, setShowSavedDropdown] = useState(false)
  const [filtersTrigger, setFiltersTrigger] = useState(0)
  const [standardFilters, setStandardFilters] = useState<{name: string, trading_system: string, parameters: {name: string, type: string, values?: string[]}[]}[]>([])
  const [standardFiltersLoading, setStandardFiltersLoading] = useState(false)
  const [expandedFilters, setExpandedFilters] = useState<Set<string>>(new Set())

  const toggleFilterExpand = (filterId: string) => {
    setExpandedFilters(prev => {
      const next = new Set(prev)
      if (next.has(filterId)) {
        next.delete(filterId)
      } else {
        next.add(filterId)
      }
      return next
    })
  }

  // Кастомные фильтры стандартных фильтров с API
  useEffect(() => {
    console.log('showStandardFilters:', showStandardFilters, 'standardFilters.length:', standardFilters.length)
    if (!showStandardFilters || standardFilters.length > 0) return

    setStandardFiltersLoading(true)
    fetch(`${config.apiBaseUrl}/api/v1/scenario-filters`)
      .then(res => res.json())
      .then(data => {
        console.log('Scenario filters response:', data)
        if (data.scenarios) {
          setStandardFilters(data.scenarios)
        }
      })
      .catch(err => console.error('Failed to load standard filters:', err))
      .finally(() => setStandardFiltersLoading(false))
  }, [showStandardFilters])

  // Показываем все фильтры (cube и reports) для cube и reports страниц
  // Порядок: для cube - cube->reports, для reports - reports->cube
  const allSavedFilters = useMemo(() => {
    const all = getSavedFilters()
    const reports = all.filter(f => f.id.startsWith('reports:'))
    const cubes = all.filter(f => f.id.startsWith('cube:'))

    if (filterKey === 'cube') {
      return [...cubes, ...reports]
    }
    if (filterKey === 'reports') {
      return [...reports, ...cubes]
    }
    return getSavedFiltersForKey(filterKey)
  }, [filterKey, filtersTrigger])

  // Проверяем применимость фильтра: только для куба нужно labels <= 3
  const isFilterApplicable = (filter: SavedFilter): boolean => {
    return filter.labels.length <= 3
  }

  useEffect(() => {
    setSavedFilters(allSavedFilters)
  }, [filterKey, allSavedFilters, filtersTrigger])

  // Обновляем при изменении filterKey или при монтировании
  useEffect(() => {
    setSavedFilters(allSavedFilters)
  }, [])

  // Закрытие окна загрузки при клике вне
  useEffect(() => {
    if (!showSavedDropdown) return

    const handleClickOutside = () => {
      setShowSavedDropdown(false)
    }

    document.addEventListener('click', handleClickOutside)
    return () => document.removeEventListener('click', handleClickOutside)
  }, [showSavedDropdown])

  const [selectedLabel, setSelectedLabel] = useState<string>('')
  const [labelValue, setLabelValue] = useState<string>('')
  const [showLabelDropdown, setShowLabelDropdown] = useState(false)
  const [showTsDropdown, setShowTsDropdown] = useState(false)
  const [showDateFromDropdown, setShowDateFromDropdown] = useState(false)
  const [showDateToDropdown, setShowDateToDropdown] = useState(false)
  const [showLabelValueDropdown, setShowLabelValueDropdown] = useState(false)
  const [showExecutionIDDropdown, setShowExecutionIDDropdown] = useState(false)
  const [executionIDSearch, setExecutionIDSearch] = useState('')
  const [tsSearch, setTsSearch] = useState(value.tsName || '')

  const [labelSearch, setLabelSearch] = useState('')
  const [dateFromSearch, setDateFromSearch] = useState('')
  const [dateToSearch, setDateToSearch] = useState('')

  const labelValues = selectedLabel ? (labelValuesMap[selectedLabel] || []) : []
  const filteredLabelValues = labelValues
    .filter(v => v.toLowerCase().includes(labelValue.toLowerCase()))
    .sort((a, b) => {
      const numA = parseFloat(a)
      const numB = parseFloat(b)
      if (!isNaN(numA) && !isNaN(numB) && a === String(numA) && b === String(numB)) {
        return numA - numB
      }
      return a.localeCompare(b)
    })

  const filteredLabels = availableLabels.filter(label =>
    label.toLowerCase().includes(labelSearch.toLowerCase())
  )

  const filteredTS = (availableTradingSystems || []).filter(ts =>
    ts.toLowerCase().includes(tsSearch.toLowerCase())
  )

  const formatDate = (dateStr: string): string => {
    return dateStr.replace(/T.*$/, '').replace(/ \+0000 UTC$/, '').replace(/ \d{2}:\d{2}:\d{2}.*$/, '').trim()
  }

  const dateFromMap: Record<string, string> = {}
  const dateToMap: Record<string, string> = {}

  const sortDatesDesc = (dates: string[]): string[] => {
    return [...dates]
      .map(d => ({ original: d, formatted: formatDate(d) }))
      .sort((a, b) => b.formatted.localeCompare(a.formatted))
      .map(d => {
        dateFromMap[d.formatted] = d.original
        dateToMap[d.formatted] = d.original
        return d.formatted
      })
  }

  const dateFromValues = sortDatesDesc(labelValuesMap['date_from'] || [])
  const dateToValues = sortDatesDesc(labelValuesMap['date_to'] || [])

  const filteredDateFrom = dateFromValues.filter(v =>
    v.includes(dateFromSearch)
  )

  const filteredDateTo = dateToValues.filter(v =>
    v.includes(dateToSearch)
  )

  const handleSelectLabel = (label: string) => {
    setSelectedLabel(label)
    setLabelSearch(label)
    setShowLabelDropdown(false)
    setLabelValue('')
    setShowLabelValueDropdown(true)
  }

  const handleSelectLabelValue = (val: string) => {
    setLabelValue(val)
    setShowLabelValueDropdown(false)
  }

  const handleSelectTS = (tsName: string) => {
    onChange({ ...value, tsName })
    setTsSearch(tsName)
    setShowTsDropdown(false)
  }

  const handleRemoveTS = () => {
    onChange({ ...value, tsName: undefined })
    setTsSearch('')
  }

  const handleSelectExecutionID = (execID: string) => {
    onChange({ ...value, executionID: execID })
    setExecutionIDSearch(execID)
    setShowExecutionIDDropdown(false)
  }

  const handleRemoveExecutionID = () => {
    onChange({ ...value, executionID: undefined })
    setExecutionIDSearch('')
  }

  const handleSelectDateFrom = (val: string) => {
    const originalDate = dateFromMap[val] || val
    const labelValueStr = `date_from:${originalDate}`
    if (!value.labelValues.includes(labelValueStr)) {
      onChange({ ...value, labelValues: [...value.labelValues, labelValueStr] })
    }
    setDateFromSearch('')
    setShowDateFromDropdown(false)
  }

  const handleSelectDateTo = (val: string) => {
    const originalDate = dateToMap[val] || val
    const labelValueStr = `date_to:${originalDate}`
    if (!value.labelValues.includes(labelValueStr)) {
      onChange({ ...value, labelValues: [...value.labelValues, labelValueStr] })
    }
    setDateToSearch('')
    setShowDateToDropdown(false)
  }

  const handleAddFilter = () => {
    // Обработка названия ТС
    if (tsSearch.trim() && onApplyFilter) {
      onApplyFilter({ ...value, tsName: tsSearch.trim() })
      setTsSearch('')
      return
    }

    // Обработка executionID
    if (executionIDSearch.trim() && onApplyFilter) {
      onApplyFilter({ ...value, executionID: executionIDSearch.trim() })
      setExecutionIDSearch('')
      return
    }

    if (!selectedLabel) return
    const newState = { ...value }
    if (labelValue.trim()) {
      const labelValueStr = `${selectedLabel}:${labelValue.trim()}`
      if (!newState.labelValues.includes(labelValueStr)) {
        newState.labelValues = [...newState.labelValues, labelValueStr]
      }
    } else {
      // Если отключены метки без значений - не добавляем
      if (disableLabelsOnly) {
        return
      }
      if (!newState.labels.includes(selectedLabel)) {
        // Проверяем ограничение на количество меток
        if (maxLabels !== undefined && newState.labels.length >= maxLabels) {
          onMaxLabelsError?.(`Максимальное количество меток: ${maxLabels}`)
          return
        }
        newState.labels = [...newState.labels, selectedLabel]
      }
    }
    onChange(newState)
    setSelectedLabel('')
    setLabelValue('')
    setLabelSearch('')
  }

  const handleRemoveLabel = (label: string) => {
    onChange({
      ...value,
      labels: value.labels.filter(l => l !== label),
    })
  }

  const handleRemoveLabelValue = (labelValueStr: string) => {
    onChange({
      ...value,
      labelValues: value.labelValues.filter(lv => lv !== labelValueStr),
    })
  }

  const getLabelFromValue = (labelValueStr: string): string => {
    return labelValueStr.split(':')[0]
  }

  const getValueFromValue = (labelValueStr: string): string => {
    const parts = labelValueStr.split(':')
    if (parts.length < 2) return ''
    const rawValue = parts.slice(1).join(':')
    if (getLabelFromValue(labelValueStr) === 'date_from' || getLabelFromValue(labelValueStr) === 'date_to') {
      return formatDate(rawValue)
    }
    return rawValue
  }

  const handleApplySavedFilter = (filter: SavedFilter) => {
    const filterState: LabelFilterState = {
      labels: filter.labels,
      labelValues: filter.labelValues,
      tsName: filter.tsName,
      executionID: filter.executionID,
    }
    // Используем onApplySavedFilter если есть (для куба), иначе обычный onApplyFilter
    if (onApplySavedFilter) {
      onApplySavedFilter(filterState, filter.cubeLabels)
    } else if (onApplyFilter) {
      onApplyFilter(filterState)
    }
    setShowSavedDropdown(false)
  }

  const handleDeleteFilter = (filterId: string) => {
    deleteFilterFromStorage(filterId)
    onDeleteFilter?.(filterId)
    setFiltersTrigger(t => t + 1)
  }

  const handleStartEdit = (filter: SavedFilter) => {
    setEditingFilterId(filter.id)
    setEditingFilterName(filter.name)
  }

  const handleSaveEdit = () => {
    if (editingFilterId && editingFilterName.trim()) {
      updateFilterName(editingFilterId, editingFilterName.trim())
      setFiltersTrigger(t => t + 1)
      setEditingFilterId(null)
      setEditingFilterName('')
    }
  }

  const handleCancelEdit = () => {
    setEditingFilterId(null)
    setEditingFilterName('')
  }

  const handleSaveNewFilter = () => {
    if (saveName.trim()) {
      saveFilterToStorage(filterKey, saveName.trim(), value, cubeLabels)
      onSaveFilter?.(saveName.trim())
      setShowSaveModal(false)
      setSaveName('')
      setFiltersTrigger(t => t + 1)
    }
  }

  return (
    <div className="label-filter">
      {!hideButtons && (
        <div className="filter-buttons-inline">
          <button
            type="button"
            className="filter-btn"
            onClick={() => setShowStandardFilters(true)}
          >
            Стандартные фильтры
          </button>
          {onApplyFilter && (
            <div className="saved-filter-dropdown-container" onClick={(e) => e.stopPropagation()}>
              <button type="button" className="saved-filter-btn" onClick={(e) => {
                e.stopPropagation()
                setShowSavedDropdown(true)
              }}>
                Кастомные фильтры
              </button>

              {showSavedDropdown && (
                <div className="modal-overlay" onClick={() => setShowSavedDropdown(false)}>
                  <div className="modal-content modal-custom-filters" onClick={(e) => e.stopPropagation()}>
                    <div className="modal-header">
                      <h3>Кастомные фильтры</h3>
                      <button className="modal-close" onClick={() => setShowSavedDropdown(false)}>×</button>
                    </div>
                    <div className="modal-body">
                      {savedFilters.length > 0 ? (
                        <ul className="saved-filter-list">
                          {savedFilters.map(filter => {
                            const applicable = isFilterApplicable(filter)
                            const filterType = filter.id.startsWith('cube:') ? 'Куб' : 'Отчеты'
                            return (
                              <li key={filter.id} className={`saved-filter-item ${!applicable ? 'saved-filter-disabled' : ''}`}>
                                <button
                                  type="button"
                                  className="saved-filter-expand"
                                  onClick={() => toggleFilterExpand(filter.id)}
                                  aria-label={expandedFilters.has(filter.id) ? 'Свернуть' : 'Развернуть'}
                                >
                                  {expandedFilters.has(filter.id) ? '▼' : '▶'}
                                </button>
                                {editingFilterId === filter.id ? (
                                  <div className="saved-filter-edit-row">
                                    <input
                                      type="text"
                                      className="saved-filter-edit-input"
                                      value={editingFilterName}
                                      onChange={(e) => setEditingFilterName(e.target.value)}
                                      onKeyDown={(e) => {
                                        if (e.key === 'Enter') handleSaveEdit()
                                        if (e.key === 'Escape') handleCancelEdit()
                                      }}
                                      autoFocus
                                    />
                                    <button
                                      type="button"
                                      className="saved-filter-edit-save"
                                      onClick={handleSaveEdit}
                                    >
                                      ✓
                                    </button>
                                    <button
                                      type="button"
                                      className="saved-filter-edit-cancel"
                                      onClick={handleCancelEdit}
                                    >
                                      ✕
                                    </button>
                                  </div>
                                ) : (
                                  <>
                                    <span className="saved-filter-name" title={!applicable ? 'Фильтр неприменим: более 3 меток' : ''}>
                                      [{filterType}] {filter.name}
                                    </span>
                                    <button
                                      type="button"
                                      className="saved-filter-apply"
                                      onClick={() => handleApplySavedFilter(filter)}
                                      disabled={!applicable}
                                    >
                                      Применить
                                    </button>
                                    <button
                                      type="button"
                                      className="saved-filter-edit"
                                      onClick={() => handleStartEdit(filter)}
                                      title="Редактировать"
                                    >
                                      ✏️
                                    </button>
                                    <button
                                      type="button"
                                      className="saved-filter-delete"
                                      onClick={() => handleDeleteFilter(filter.id)}
                                      title="Удалить"
                                    >
                                      🗑️
                                    </button>
                                  </>
                                )}
                                {expandedFilters.has(filter.id) && (
                                  <div className="saved-filter-params">
                                    {filter.tsName && <div>ТС: {filter.tsName}</div>}
                                    {filter.executionID && <div>Execution ID: {filter.executionID.slice(0, 8)}...</div>}
                                    {filter.labels.length > 0 && <div>Метки: {filter.labels.join(', ')}</div>}
                                    {filter.labelValues.length > 0 && (
                                      <div>
                                        Значения:
                                        {filter.labelValues.map((lv, i) => (
                                          <div key={i} style={{ marginLeft: '12px' }}>{lv}</div>
                                        ))}
                                      </div>
                                    )}
                                    {filter.cubeLabels && filter.cubeLabels.length > 0 && <div>Куб: [{filter.cubeLabels.join(', ')}]</div>}
                                  </div>
                                )}
                              </li>
                            )
                          })}
                        </ul>
                      ) : (
                        <p>Нет сохранённых фильтров</p>
                      )}
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* Модальное окно стандартных фильтров */}
      {showStandardFilters && (
        <div className="modal-overlay" onClick={() => setShowStandardFilters(false)}>
          <div className="modal-content modal-custom-filters" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3>Стандартные фильтры</h3>
              <button className="modal-close" onClick={() => setShowStandardFilters(false)}>×</button>
            </div>
            <div className="modal-body">
              {standardFiltersLoading ? (
                <p>Загрузка...</p>
              ) : standardFilters.length > 0 ? (
                <ul className="saved-filter-list">
                  {standardFilters.map((sf, idx) => (
                    <li key={idx} className="saved-filter-item">
                      <button
                        type="button"
                        className="saved-filter-expand"
                        onClick={() => toggleFilterExpand(`standard-${idx}`)}
                        aria-label={expandedFilters.has(`standard-${idx}`) ? 'Свернуть' : 'Развернуть'}
                      >
                        {expandedFilters.has(`standard-${idx}`) ? '▼' : '▶'}
                      </button>
                      <span className="saved-filter-name">
                        [{sf.trading_system}] {sf.name}
                      </span>
                      <button
                        type="button"
                        className="saved-filter-apply"
                        onClick={() => {
                          // Собираем метки и значения из параметров
                          const labels: string[] = []
                          const labelValues: string[] = []
                          sf.parameters.forEach(p => {
                            if (p.type === 'label') {
                              labels.push(p.name)
                            } else if (p.type === 'label_value' && p.values) {
                              if (p.values.length === 1) {
                                // Одно значение - добавляем метку и значение в формате label:value
                                labelValues.push(`${p.name}:${p.values[0]}`)
                              } else {
                                // Более 1 значения - добавляем только метку
                                labels.push(p.name)
                              }
                            }
                          })
                          onChange({
                            labels,
                            labelValues,
                            tsName: sf.trading_system,
                          })
                          setShowStandardFilters(false)
                        }}
                      >
                        Применить
                      </button>
                      {expandedFilters.has(`standard-${idx}`) && (
                        <div className="saved-filter-params">
                          <div>ТС: {sf.trading_system}</div>
                          {sf.parameters.filter(p => p.type === 'label').length > 0 && (
                            <div>Метки: {sf.parameters.filter(p => p.type === 'label').map(p => p.name).join(', ')}</div>
                          )}
                          {sf.parameters.filter(p => p.type === 'label_value').length > 0 && (
                            <div>
                              Значения:
                              {sf.parameters.filter(p => p.type === 'label_value').map(p => (
                                <div key={p.name} style={{ marginLeft: '12px' }}>
                                  {p.name}: {p.values?.join(', ')}
                                </div>
                              ))}
                            </div>
                          )}
                        </div>
                      )}
                    </li>
                  ))}
                </ul>
              ) : (
                <p>Нет стандартных фильтров</p>
              )}
            </div>
          </div>
        </div>
      )}


      <div className="label-filter-inputs">
        {(availableTradingSystems && availableTradingSystems.length > 0) && (
          <>
            <div className="label-filter-autocomplete label-filter-ts">
              <input
                type="text"
                placeholder="Название ТС..."
                value={tsSearch}
                onChange={(e) => {
                  setTsSearch(e.target.value)
                  setShowTsDropdown(true)
                }}
                onFocus={() => setShowTsDropdown(true)}
                onBlur={() => setTimeout(() => setShowTsDropdown(false), 150)}
              />
              {showTsDropdown && filteredTS.length > 0 && (
                <ul className="label-filter-dropdown">
                  {filteredTS.map(ts => (
                    <li key={ts} onClick={() => handleSelectTS(ts)}>{ts}</li>
                  ))}
                </ul>
              )}
            </div>
            {value.tsName && (
              <span className="label-filter-chip">
                {value.tsName}
                <button type="button" onClick={handleRemoveTS} aria-label="Удалить">×</button>
              </span>
            )}
          </>
        )}

        <div className="label-filter-autocomplete label-filter-date">
          <input
            type="text"
            placeholder="Execution ID..."
            value={executionIDSearch}
            onChange={(e) => {
              setExecutionIDSearch(e.target.value)
              setShowExecutionIDDropdown(true)
            }}
            onBlur={() => setTimeout(() => setShowExecutionIDDropdown(false), 150)}
          />
        </div>

        <div className="label-filter-autocomplete label-filter-date">
          <input
            type="text"
            placeholder="date_from..."
            value={dateFromSearch}
            onChange={(e) => {
              setDateFromSearch(e.target.value)
              setShowDateFromDropdown(true)
            }}
            onFocus={() => setShowDateFromDropdown(true)}
            onBlur={() => setTimeout(() => setShowDateFromDropdown(false), 150)}
          />
          {showDateFromDropdown && filteredDateFrom.length > 0 && (
            <ul className="label-filter-dropdown">
              {filteredDateFrom.map(val => (
                <li key={val} onClick={() => handleSelectDateFrom(val)}>{val}</li>
              ))}
            </ul>
          )}
        </div>

        <div className="label-filter-autocomplete label-filter-date">
          <input
            type="text"
            placeholder="date_to..."
            value={dateToSearch}
            onChange={(e) => {
              setDateToSearch(e.target.value)
              setShowDateToDropdown(true)
            }}
            onFocus={() => setShowDateToDropdown(true)}
            onBlur={() => setTimeout(() => setShowDateToDropdown(false), 150)}
          />
          {showDateToDropdown && filteredDateTo.length > 0 && (
            <ul className="label-filter-dropdown">
              {filteredDateTo.map(val => (
                <li key={val} onClick={() => handleSelectDateTo(val)}>{val}</li>
              ))}
            </ul>
          )}
        </div>

        <div className="label-filter-autocomplete">
          <input
            type="text"
            placeholder="Выберите метку..."
            value={labelSearch}
            onChange={(e) => {
              setLabelSearch(e.target.value)
              setSelectedLabel(e.target.value)
              setShowLabelDropdown(true)
            }}
            onFocus={() => setShowLabelDropdown(true)}
            onBlur={() => setTimeout(() => setShowLabelDropdown(false), 150)}
          />
          {showLabelDropdown && filteredLabels.length > 0 && (
            <ul className="label-filter-dropdown">
              {filteredLabels.map(label => (
                <li key={label} onClick={() => handleSelectLabel(label)}>{label}</li>
              ))}
            </ul>
          )}
        </div>

        <div className="label-filter-autocomplete">
          <input
            type="text"
            placeholder="Значение (опционально)"
            value={labelValue}
            onChange={(e) => {
              setLabelValue(e.target.value)
              setShowLabelValueDropdown(true)
            }}
            onFocus={() => setShowLabelValueDropdown(true)}
            onBlur={() => setTimeout(() => setShowLabelValueDropdown(false), 150)}
            disabled={!selectedLabel}
          />
          {showLabelValueDropdown && filteredLabelValues.length > 0 && (
            <ul className="label-filter-dropdown">
              {filteredLabelValues.map(val => (
                <li key={val} onClick={() => handleSelectLabelValue(val)}>{val}</li>
              ))}
            </ul>
          )}
        </div>

        <button
          type="button"
          onClick={handleAddFilter}
          disabled={(!selectedLabel && !executionIDSearch.trim() && !tsSearch.trim()) || (selectedLabel && labelValue.trim() === '' && !executionIDSearch.trim() && !tsSearch.trim() && maxLabels !== undefined && value.labels.length >= maxLabels)}
        >
          Добавить
        </button>

        {onSaveFilter && (
          <button type="button" className="saved-filter-btn" onClick={() => setShowSaveModal(true)}>
            Сохранить
          </button>
        )}
      </div>

      {showSaveModal && (
        <div className="modal-overlay" onClick={() => setShowSaveModal(false)}>
          <div className="modal-content modal-small" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3>Сохранить фильтр</h3>
              <button className="modal-close" onClick={() => setShowSaveModal(false)}>×</button>
            </div>
            <div className="modal-body">
              <input
                type="text"
                placeholder="Название фильтра"
                value={saveName}
                onChange={(e) => setSaveName(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') handleSaveNewFilter()
                }}
                autoFocus
              />
              <div className="modal-buttons">
                <button type="button" className="search-button" onClick={handleSaveNewFilter} disabled={!saveName.trim()}>
                  Сохранить
                </button>
                <button type="button" className="search-button" onClick={() => setShowSaveModal(false)}>
                  Отмена
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {value.labels.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Метки:</span>
          {value.labels.map(label => (
            <span key={label} className="label-filter-chip">
              {label}
              <button type="button" onClick={() => handleRemoveLabel(label)} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}

      {value.labelValues.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">С параметрами:</span>
          {value.labelValues.map(lv => (
            <span key={lv} className="label-filter-chip">
              {getLabelFromValue(lv)}:{getValueFromValue(lv)}
              <button type="button" onClick={() => handleRemoveLabelValue(lv)} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}

      {value.executionID && (
        <div className="label-filter-list">
          <span className="label-filter-label">Execution ID:</span>
          <span className="label-filter-chip">
            {value.executionID.slice(0, 8)}...
            <button type="button" onClick={handleRemoveExecutionID} aria-label="Удалить">×</button>
          </span>
        </div>
      )}
    </div>
  )
}