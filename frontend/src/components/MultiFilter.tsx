import { useState, useEffect, useMemo } from 'react'
import type { LabelFilterState, MultiFilterProps, SavedFilter } from '../types'
import {
  getSavedFilters,
  getSavedFiltersForKey,
  saveFilter as saveFilterToStorage,
  updateFilterName,
  deleteFilter as deleteFilterFromStorage,
} from '../utils/savedFilters'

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
}: MultiFilterProps) {
  const [savedFilters, setSavedFilters] = useState<SavedFilter[]>([])
  const [showSavedDropdown, setShowSavedDropdown] = useState(false)
  const [saveName, setSaveName] = useState('')
  const [showSaveModal, setShowSaveModal] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editingName, setEditingName] = useState('')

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
  }, [filterKey])

  // Проверяем применимость фильтра: только для куба нужно labels <= 3
  const isFilterApplicable = (filter: SavedFilter): boolean => {
    return filter.labels.length <= 3
  }

  useEffect(() => {
    setSavedFilters(allSavedFilters)
  }, [filterKey, allSavedFilters])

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
    }
    // Используем onApplySavedFilter если есть (для куба), иначе обычный onApplyFilter
    if (onApplySavedFilter) {
      onApplySavedFilter(filterState, filter.cubeLabels)
    } else if (onApplyFilter) {
      onApplyFilter(filterState)
    }
    setShowSavedDropdown(false)
  }

  const handleEditFilter = (filter: SavedFilter) => {
    setEditingId(filter.id)
    setEditingName(filter.name)
  }

  const handleDeleteFilter = (filterId: string) => {
    deleteFilterFromStorage(filterId)
    onDeleteFilter?.(filterId)
    setSavedFilters(getSavedFiltersForKey(filterKey))
  }

  const handleSaveFilterName = () => {
    if (editingId && editingName.trim()) {
      updateFilterName(editingId, editingName.trim())
      setEditingId(null)
      setEditingName('')
      setSavedFilters(getSavedFiltersForKey(filterKey))
    }
  }

  const handleCancelEdit = () => {
    setEditingId(null)
    setEditingName('')
  }

  const handleSaveNewFilter = () => {
    if (saveName.trim()) {
      saveFilterToStorage(filterKey, saveName.trim(), value, cubeLabels)
      onSaveFilter?.(saveName.trim())
      setShowSaveModal(false)
      setSaveName('')
      setSavedFilters(getSavedFiltersForKey(filterKey))
    }
  }

  return (
    <div className="label-filter">
      <div className="label-filter-inputs">
        {availableTradingSystems && (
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
          disabled={!selectedLabel || (maxLabels !== undefined && value.labels.length >= maxLabels)}
        >
          Добавить
        </button>

        {onSaveFilter && (
          <button type="button" className="saved-filter-btn" onClick={() => setShowSaveModal(true)}>
            Сохранить
          </button>
        )}

        {onApplyFilter && (
          <div className="saved-filter-dropdown-container" onClick={(e) => e.stopPropagation()}>
            <button type="button" className="saved-filter-btn" onClick={(e) => {
              e.stopPropagation()
              setShowSavedDropdown(!showSavedDropdown)
            }}>
              Загрузить
            </button>
            {showSavedDropdown && savedFilters.length > 0 && (
              <ul className="saved-filter-dropdown">
                {savedFilters.map(filter => {
                  const applicable = isFilterApplicable(filter)
                  const filterType = filter.id.startsWith('cube:') ? 'Куб' : 'Отчеты'
                  return (
                    <li key={filter.id} className={`saved-filter-item ${!applicable ? 'saved-filter-disabled' : ''}`}>
                      {editingId === filter.id ? (
                        <div className="saved-filter-edit-row">
                          <input
                            type="text"
                            className="saved-filter-edit-input"
                            value={editingName}
                            onChange={(e) => setEditingName(e.target.value)}
                            onKeyDown={(e) => {
                              if (e.key === 'Enter') handleSaveFilterName()
                            }}
                            autoFocus
                          />
                          <button
                            type="button"
                            className="saved-filter-edit-save"
                            onClick={handleSaveFilterName}
                          >
                            Сохранить
                          </button>
                          <button
                            type="button"
                            className="saved-filter-edit-cancel"
                            onClick={handleCancelEdit}
                            aria-label="Отмена"
                          >
                            ×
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
                          <button type="button" className="saved-filter-edit" onClick={() => handleEditFilter(filter)} aria-label="Редактировать">✎</button>
                          <button type="button" className="saved-filter-delete" onClick={() => handleDeleteFilter(filter.id)} aria-label="Удалить">×</button>
                        </>
                      )}
                    </li>
                  )
                })}
              </ul>
            )}
          </div>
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
    </div>
  )
}