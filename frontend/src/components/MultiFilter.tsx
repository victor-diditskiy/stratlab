import { useState } from 'react'
import type { LabelFilterState, MultiFilterProps } from '../types'

interface LabelValuesMap {
  [label: string]: string[]
}

export function MultiFilter({
  availableLabels,
  availableTradingSystems,
  labelValuesMap,
  value,
  onChange,
}: MultiFilterProps) {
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

  // Получить значения для выбранной метки
  const labelValues = selectedLabel ? (labelValuesMap[selectedLabel] || []) : []
  const filteredLabelValues = labelValues
    .filter(v => v.toLowerCase().includes(labelValue.toLowerCase()))
    .sort((a, b) => {
      const numA = parseFloat(a)
      const numB = parseFloat(b)
      // Если оба значения числа - сортируем как числа
      if (!isNaN(numA) && !isNaN(numB) && a === String(numA) && b === String(numB)) {
        return numA - numB
      }
      // Иначе сортируем как строки
      return a.localeCompare(b)
    })

  const filteredLabels = availableLabels.filter(label =>
    label.toLowerCase().includes(labelSearch.toLowerCase())
  )

  const filteredTS = (availableTradingSystems || []).filter(ts =>
    ts.toLowerCase().includes(tsSearch.toLowerCase())
  )

  const formatDate = (dateStr: string): string => {
    // Handle ISO format like "2025-01-01T00:00:00Z" -> "2025-01-01"
    // Or "2025-01-01 00:00:00 +0000 UTC" -> "2025-01-01"
    return dateStr.replace(/T.*$/, '').replace(/ \+0000 UTC$/, '').replace(/ \d{2}:\d{2}:\d{2}.*$/, '').trim()
  }

  // Map formatted date -> original date для дат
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
      if (!newState.labels.includes(selectedLabel)) {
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
    // Для дат показываем форматированное значение
    if (getLabelFromValue(labelValueStr) === 'date_from' || getLabelFromValue(labelValueStr) === 'date_to') {
      return formatDate(rawValue)
    }
    return rawValue
  }

  return (
    <div className="label-filter">
      {/* Фильтр по названию ТС и меткам */}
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
                    <li key={ts} onClick={() => handleSelectTS(ts)}>
                      {ts}
                    </li>
                  ))}
                </ul>
              )}
            </div>
            {value.tsName && (
              <span className="label-filter-chip">
                {value.tsName}
                <button type="button" onClick={handleRemoveTS} aria-label="Удалить">
                  ×
                </button>
              </span>
            )}
          </>
        )}

        {/* Date From */}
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
                <li key={val} onClick={() => handleSelectDateFrom(val)}>
                  {val}
                </li>
              ))}
            </ul>
          )}
        </div>

        {/* Date To */}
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
                <li key={val} onClick={() => handleSelectDateTo(val)}>
                  {val}
                </li>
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
                <li key={label} onClick={() => handleSelectLabel(label)}>
                  {label}
                </li>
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
                <li key={val} onClick={() => handleSelectLabelValue(val)}>
                  {val}
                </li>
              ))}
            </ul>
          )}
        </div>

        <button
          type="button"
          onClick={handleAddFilter}
          disabled={!selectedLabel}
        >
          Добавить
        </button>
      </div>

      {value.labels.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Метки:</span>
          {value.labels.map(label => (
            <span key={label} className="label-filter-chip">
              {label}
              <button
                type="button"
                onClick={() => handleRemoveLabel(label)}
                aria-label="Удалить"
              >
                ×
              </button>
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
              <button
                type="button"
                onClick={() => handleRemoveLabelValue(lv)}
                aria-label="Удалить"
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}
    </div>
  )
}