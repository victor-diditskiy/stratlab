import { useState } from 'react'
import type { LabelFilterState, LabelFilterProps } from '../types'

export function LabelFilter({ availableLabels, availableTradingSystems, value, onChange }: LabelFilterProps) {
  const [selectedLabel, setSelectedLabel] = useState<string>('')
  const [labelValue, setLabelValue] = useState<string>('')
  const [showLabelDropdown, setShowLabelDropdown] = useState(false)
  const [showTsDropdown, setShowTsDropdown] = useState(false)
  const [tsSearch, setTsSearch] = useState(value.tsName || '')
  const [labelSearch, setLabelSearch] = useState('')

  const filteredLabels = availableLabels.filter(label =>
    label.toLowerCase().includes(labelSearch.toLowerCase())
  )

  const filteredTS = (availableTradingSystems || []).filter(ts =>
    ts.toLowerCase().includes(tsSearch.toLowerCase())
  )

  const handleSelectLabel = (label: string) => {
    setSelectedLabel(label)
    setLabelSearch(label)
    setShowLabelDropdown(false)
    setLabelValue('')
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
    return labelValueStr.split('=')[0]
  }

  const getValueFromValue = (labelValueStr: string): string => {
    return labelValueStr.split('=').slice(1).join('=')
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

        <input
          type="text"
          placeholder="Значение (опционально)"
          value={labelValue}
          onChange={(e) => setLabelValue(e.target.value)}
          disabled={!selectedLabel}
        />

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