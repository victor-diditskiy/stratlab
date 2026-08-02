import { useState, useEffect, useMemo, useCallback } from 'react'
import type { LabelFilterState, MultiFilterProps, SavedFilter } from '../types'
import {
  getSavedFilters,
  saveFilter as saveFilterToStorage,
  updateFilterName,
  deleteFilter as deleteFilterFromStorage,
} from '../utils/savedFilters'
import {config} from "../config.ts";

interface LabelValuesMap {
  [label: string]: string[]
}

// Утилитные функции
const formatDate = (dateStr: string): string => {
  return dateStr.replace(/T.*$/, '').replace(/ \+0000 UTC$/, '').replace(/ \d{2}:\d{2}:\d{2}.*$/, '').trim()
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
  // Защита от undefined полей в value
  const filterValue = useMemo(() => ({
    parameters: value.parameters || {},
    tsName: value.tsName,
    executionIDs: value.executionIDs || [],
  }), [value])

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

  // Показываем все фильтры, фильтры текущей страницы — первыми
  const allSavedFilters = useMemo(() => {
    const all = getSavedFilters()
    const currentKey = filterKey
    return [...all].sort((a, b) => {
      const aIsCurrent = a.id.startsWith(currentKey + ':')
      const bIsCurrent = b.id.startsWith(currentKey + ':')
      if (aIsCurrent && !bIsCurrent) return -1
      if (!aIsCurrent && bIsCurrent) return 1
      return 0
    })
  }, [filterKey, filtersTrigger])

  // Фильтры применимы всегда — убираем блок на применение с других страниц
  const isFilterApplicable = (_filter: SavedFilter): boolean => {
    return true
  }

  // Группируем parameters по имени параметра
  const groupedParameters = useMemo(() => {
    return Object.entries(filterValue.parameters).map(([label, values]) => ({
      label,
      values: (values as (string | number | boolean)[]).join(','),
      original: values as string[],
    }))
  }, [filterValue.parameters])

  useEffect(() => {
    setSavedFilters(allSavedFilters)
  }, [filterKey, allSavedFilters, filtersTrigger])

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
  const [tsSearch, setTsSearch] = useState(filterValue.tsName || '')

  const [labelSearch, setLabelSearch] = useState('')
  const [dateFromSearch, setDateFromSearch] = useState('')
  const [dateToSearch, setDateToSearch] = useState('')
  const [selectedValues, setSelectedValues] = useState<Set<string>>(new Set())
  const [selectedDateFrom, setSelectedDateFrom] = useState<Set<string>>(new Set())
  const [selectedDateTo, setSelectedDateTo] = useState<Set<string>>(new Set())

  // Синхронизация selectedValues с filterValue.parameters при изменении
  useEffect(() => {
    if (selectedLabel && filterValue.parameters[selectedLabel]) {
      // Преобразуем все значения в строки для корректного сравнения с labelValuesMap
      const currentValues = filterValue.parameters[selectedLabel].map(v => String(v))
      setSelectedValues(new Set(currentValues))
    }
  }, [filterValue.parameters, selectedLabel])

  // Синхронизация date_from с filterValue.parameters
  useEffect(() => {
    const dateFromValues = filterValue.parameters['date_from']
    if (dateFromValues) {
      setSelectedDateFrom(new Set(dateFromValues.map(v => String(v).split('T')[0].split(' ')[0])))
    }
  }, [filterValue.parameters])

  // Синхронизация date_to с filterValue.parameters
  useEffect(() => {
    const dateToValues = filterValue.parameters['date_to']
    if (dateToValues) {
      setSelectedDateTo(new Set(dateToValues.map(v => String(v).split('T')[0].split(' ')[0])))
    }
  }, [filterValue.parameters])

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
    // Если параметр уже добавлен в фильтр — инициализировать selectedValues его значениями
    // Иначе — начинаем с пустого набора (新 метка требует выбора значения)
    const existingValues = filterValue.parameters[label]
    if (existingValues && existingValues.length > 0) {
      setSelectedValues(new Set(existingValues))
    } else {
      setSelectedValues(new Set())
    }
    setShowLabelValueDropdown(true)
  }

  const handleToggleLabelValue = (val: string) => {
    // Для существующего параметра — только добавляем, не убираем
    const existingValues = filterValue.parameters[selectedLabel] || []
    if (existingValues.includes(val)) {
      return  // не даём убрать уже выбранное значение
    }

    setSelectedValues(prev => {
      const next = new Set(prev)
      if (next.has(val)) {
        next.delete(val)
      } else {
        next.add(val)
      }
      return next
    })
  }

  const handleSelectLabelValue = (val: string) => {
    setLabelValue(val)
    setShowLabelValueDropdown(false)
  }

  const handleSelectTS = (tsName: string) => {
    onChange({ ...filterValue, tsName })
    setTsSearch(tsName)
    setShowTsDropdown(false)
  }

  const handleRemoveTS = () => {
    onChange({ ...filterValue, tsName: undefined })
    setTsSearch('')
  }

  const handleSelectExecutionID = (execID: string) => {
    if (!filterValue.executionIDs.includes(execID)) {
      onChange({ ...filterValue, executionIDs: [...filterValue.executionIDs, execID] })
    }
    setExecutionIDSearch('')
    setShowExecutionIDDropdown(false)
  }

  const handleRemoveExecutionID = (execID: string) => {
    onChange({ ...filterValue, executionIDs: filterValue.executionIDs.filter(id => id !== execID) })
  }

  const handleSelectDateFrom = (val: string) => {
    // Переключаем дату в selectedDateFrom
    const normalizedDate = val.split('T')[0].split(' ')[0]
    setSelectedDateFrom(prev => {
      const next = new Set(prev)
      if (next.has(normalizedDate)) {
        next.delete(normalizedDate)
      } else {
        next.add(normalizedDate)
      }
      return next
    })
  }

  const handleApplyDateFrom = () => {
    onChange({
      ...filterValue,
      parameters: {
        ...filterValue.parameters,
        'date_from': [...selectedDateFrom]
      }
    })
    setDateFromSearch('')
    setShowDateFromDropdown(false)
  }

  const handleSelectDateTo = (val: string) => {
    // Переключаем дату в selectedDateTo
    const normalizedDate = val.split('T')[0].split(' ')[0]
    setSelectedDateTo(prev => {
      const next = new Set(prev)
      if (next.has(normalizedDate)) {
        next.delete(normalizedDate)
      } else {
        next.add(normalizedDate)
      }
      return next
    })
  }

  const handleApplyDateTo = () => {
    onChange({
      ...filterValue,
      parameters: {
        ...filterValue.parameters,
        'date_to': [...selectedDateTo]
      }
    })
    setDateToSearch('')
    setShowDateToDropdown(false)
  }

  const handleAddFilter = useCallback(() => {
    console.log('handleAddFilter called:', { selectedLabel, labelValue, tsSearch, executionIDSearch, disableLabelsOnly, maxLabels, valueParams: Object.keys(filterValue.parameters), selectedValues: [...selectedValues] })
    // Определяем значения для добавления:
    // - если введено значение вручную (labelValue) — используем его
    // - если есть выбранные из списка (selectedValues) — используем их
    const manualValue = labelValue.trim()
    const newValues = manualValue ? [manualValue] : [...selectedValues]

    // Обработка названия ТС
    if (tsSearch.trim() && onApplyFilter) {
      onApplyFilter({ ...filterValue, tsName: tsSearch.trim() })
      setTsSearch('')
      return
    }

    // Обработка executionID
    if (executionIDSearch.trim() && onApplyFilter) {
      if (!filterValue.executionIDs.includes(executionIDSearch.trim())) {
        onApplyFilter({ ...filterValue, executionIDs: [...filterValue.executionIDs, executionIDSearch.trim()] })
      }
      setExecutionIDSearch('')
      return
    }

    if (!selectedLabel) return

    // Проверяем ограничение на количество параметров (только для новых параметров)
    //const isNewParam = !filterValue.parameters[selectedLabel]
    //if (maxLabels !== undefined && isNewParam && Object.keys(filterValue.parameters).length >= maxLabels) {
    //  onMaxLabelsError?.(`Максимальное количество параметров: ${maxLabels}`)
    //  return
    //}

    // Если отключены метки без значений - не добавляем (кроме date_from и date_to)
    const allowsEmpty = selectedLabel === 'date_from' || selectedLabel === 'date_to'
    if (disableLabelsOnly && newValues.length === 0 && !allowsEmpty) {
      return
    }

    // Если разрешены пустые значения и нет выбранных - создаём пустой массив
    let finalValues = (newValues.length === 0 && allowsEmpty) ? [] : newValues

    
    // Фильтруем: убираем пустые значения и преобразуем в правильные типы
    const validNewValues = finalValues
      .filter(v => v !== null && v !== undefined && String(v).trim() !== '')
      .map(v => {
        // null / undefined
        if (v === null || v === undefined) return v
        // Boolean
        if (v === 'true') return true
        if (v === 'false') return false
        // Number (int или float)
        const num = parseFloat(v)
        if (!isNaN(num) && String(num) === v) {
          return num
        }
        // String (по умолчанию)
        return v
      })

    if (validNewValues.length === 0 && finalValues.length === 0) {
      if (!allowsEmpty) {
        // Добавляем параметр без значений
        finalValues = []
      }
    }

    // ПЕРЕЗАПИСЫВАЕМ значения (не добавляем к существующим!) используя validNewValues с корректными типами
    const newValuesForLabel = validNewValues.length > 0 ? validNewValues : finalValues
    const existingValues = filterValue.parameters[selectedLabel]

    // Если значения не изменились — не вызываем onChange (защита от дубликатов)
    if (existingValues !== undefined && newValuesForLabel.length === existingValues.length &&
        newValuesForLabel.every((v, i) => v === existingValues[i])) {
      setSelectedLabel('')
      setLabelValue('')
      setLabelSearch('')
      setSelectedValues(new Set())
      return
    }

    const newState = {
      ...filterValue,
      parameters: {
        ...filterValue.parameters,
        [selectedLabel]: newValuesForLabel
      }
    }
    onChange(newState)
    setSelectedLabel('')
    setLabelValue('')
    setLabelSearch('')
    setSelectedValues(new Set())
  }, [selectedLabel, labelValue, selectedValues, tsSearch, executionIDSearch, filterValue.parameters, disableLabelsOnly, maxLabels, onApplyFilter, onChange, onMaxLabelsError])

  // Глобальный обработчик Enter для добавления параметра
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Игнорируем Enter если фокус в input внутри dropdown или модального окна
      const target = e.target as HTMLElement
      if (target.closest('.modal-overlay') || target.closest('.saved-filter-dropdown-container')) {
        return
      }
      if (e.key === 'Enter') {
        e.preventDefault()
        handleAddFilter()
      }
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [handleAddFilter])

  const handleRemoveParameter = (paramName: string) => {
    const newParams = { ...filterValue.parameters }
    delete newParams[paramName]
    onChange({
      ...filterValue,
      parameters: newParams,
    })
  }

  
  const handleApplySavedFilter = (filter: SavedFilter) => {
    const filterState: LabelFilterState = {
      parameters: filter.parameters,
      tsName: filter.tsName,
      executionIDs: filter.executionIDs,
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
      saveFilterToStorage(filterKey, saveName.trim(), filterValue, cubeLabels)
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
                            const filterType = (() => {
                              const key = filter.id.split(':')[0]
                              switch (key) {
                                case 'cube': return 'Куб'
                                case 'executions': return 'Прогоны'
                                case 'reports':
                                case 'default':
                                  return 'Отчеты'
                                default:
                                  return key
                              }
                            })()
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
                                    {filter.executionIDs.length > 0 && <div>Execution IDs: {filter.executionIDs.map(id => id.slice(0, 8) + '...').join(', ')}</div>}
                                    {Object.keys(filter.parameters).length > 0 && (
                                      <div>
                                        Параметры:
                                        {Object.entries(filter.parameters).map(([name, values], i) => (
                                          <div key={i} style={{ marginLeft: '12px' }}>
                                            {name}{values.length > 0 ? `:${values.join(',')}` : ''}
                                          </div>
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
                          // Собираем параметры в единый формат
                          const parameters: Record<string, (string | number | boolean)[]> = {}
                          sf.parameters.forEach(p => {
                            if (p.type === 'label') {
                              // Метка без значения -> пустой массив
                              parameters[p.name] = []
                            } else if (p.type === 'label_value' && p.values) {
                              // Все значения
                              parameters[p.name] = p.values
                            }
                          })
                          onChange({
                            parameters,
                            tsName: sf.trading_system,
                            executionIDs: [],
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
            {filterValue.tsName && (
              <span className="label-filter-chip">
                {filterValue.tsName}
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
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                handleApplyDateFrom()
              }
            }}
            onBlur={() => setTimeout(() => setShowDateFromDropdown(false), 150)}
          />
          {showDateFromDropdown && filteredDateFrom.length > 0 && (
            <ul className="label-filter-dropdown label-filter-checkbox-dropdown">
              {filteredDateFrom.map(val => {
                const normalized = val.split('T')[0].split(' ')[0]
                return (
                  <li key={val} onClick={() => handleSelectDateFrom(val)}>
                    <input
                      type="checkbox"
                      checked={selectedDateFrom.has(normalized)}
                      onChange={() => {}}
                    />
                    {val}
                  </li>
                )
              })}
              <li className="label-filter-apply-row">
                <button type="button" onClick={handleApplyDateFrom}>Применить</button>
              </li>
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
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                handleApplyDateTo()
              }
            }}
            onBlur={() => setTimeout(() => setShowDateToDropdown(false), 150)}
          />
          {showDateToDropdown && filteredDateTo.length > 0 && (
            <ul className="label-filter-dropdown label-filter-checkbox-dropdown">
              {filteredDateTo.map(val => {
                const normalized = val.split('T')[0].split(' ')[0]
                return (
                  <li key={val} onClick={() => handleSelectDateTo(val)}>
                    <input
                      type="checkbox"
                      checked={selectedDateTo.has(normalized)}
                      onChange={() => {}}
                    />
                    {val}
                  </li>
                )
              })}
              <li className="label-filter-apply-row">
                <button type="button" onClick={handleApplyDateTo}>Применить</button>
              </li>
            </ul>
          )}
        </div>

        <div className="label-filter-autocomplete">
          <input
            type="text"
            placeholder="Выберите параметр..."
            value={labelSearch}
            onChange={(e) => {
              setLabelSearch(e.target.value)
              // Ищем точное совпадение с доступными labels
              const matchedLabel = availableLabels.find(l => l.toLowerCase() === e.target.value.toLowerCase())
              const labelToUse = matchedLabel || e.target.value
              setSelectedLabel(labelToUse)
              // Инициализировать selectedValues если параметр уже добавлен в filterValue
              const existingValues = filterValue.parameters[labelToUse]
              if (existingValues && existingValues.length > 0) {
                setSelectedValues(new Set(existingValues))
              } else {
                setSelectedValues(new Set())
              }
              setShowLabelDropdown(true)
              setShowLabelValueDropdown(true)  // открыть dropdown значений
            }}
            onFocus={() => {
              setShowLabelDropdown(true)
              // Не подставляем выбранный параметр - только показываем dropdown
            }}
            onKeyDown={(e) => {
              console.log('keydown:', e.key)
              if (e.key === 'Enter') {
                e.preventDefault()
                e.stopPropagation()
                handleAddFilter()
              }
            }}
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
            onKeyDown={(e) => {
              console.log('keydown:', e.key)
              if (e.key === 'Enter') {
                e.preventDefault()
                e.stopPropagation()
                handleAddFilter()
              }
            }}
            onBlur={() => setTimeout(() => setShowLabelValueDropdown(false), 150)}
            disabled={!selectedLabel}
          />
          {showLabelValueDropdown && filteredLabelValues.length > 0 && (
            <ul className="label-filter-dropdown label-filter-checkbox-dropdown">
              {filteredLabelValues.map(val => (
                <li key={val} onClick={() => handleToggleLabelValue(val)}>
                  <input
                    type="checkbox"
                    checked={selectedValues.has(val)}
                    onChange={() => {}}
                  />
                  {val}
                </li>
              ))}
            </ul>
          )}
        </div>

        <button
          type="button"
          onClick={handleAddFilter}
          disabled={
            (!selectedLabel && !executionIDSearch.trim() && !tsSearch.trim()) ||
            (selectedLabel && labelValue.trim() === '' && selectedValues.size === 0 && !filterValue.parameters[selectedLabel] && (
              disableLabelsOnly ||
              (maxLabels !== undefined && Object.keys(filterValue.parameters).length >= maxLabels)
            ))
          }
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

      {Object.keys(filterValue.parameters).length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Параметры:</span>
          {groupedParameters.map(group => (
            <span key={group.label} className="label-filter-chip">
              {group.label}{group.values ? `:${group.values}` : ''}
              <button type="button" onClick={() => handleRemoveParameter(group.label)} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}

      {filterValue.executionIDs.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Execution IDs:</span>
          {filterValue.executionIDs.map(execID => (
            <span key={execID} className="label-filter-chip">
              {execID.slice(0, 8)}...
              <button type="button" onClick={() => handleRemoveExecutionID(execID)} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}
    </div>
  )
}