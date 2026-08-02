import { useState } from 'react'
import type { LabelFilterState, LabelFilterProps } from '../types'

export function LabelFilter({ availableLabels, availableTradingSystems, value, onChange }: LabelFilterProps) {
  const [selectedLabel, setSelectedLabel] = useState<string>('')
  const [labelValue, setLabelValue] = useState<string>('')
  const [showLabelDropdown, setShowLabelDropdown] = useState(false)
  const [showTsDropdown, setShowTsDropdown] = useState(false)
  const [tsSearch, setTsSearch] = useState(value.tsName || '')
  const [labelSearch, setLabelSearch] = useState('')

  // Защита от undefined
  const parameters = value.parameters || {}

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

    const currentValues = parameters[selectedLabel] || []
    const newValue = labelValue.trim()

    // Если значение уже есть - не добавляем
    if (newValue && currentValues.includes(newValue)) {
      setSelectedLabel('')
      setLabelValue('')
      setLabelSearch('')
      return
    }

    const newState = {
      ...value,
      parameters: {
        ...parameters,
        [selectedLabel]: newValue ? [...currentValues, newValue] : []
      }
    }

    onChange(newState)
    setSelectedLabel('')
    setLabelValue('')
    setLabelSearch('')
  }

  const handleRemoveParameter = (paramName: string) => {
    const newParams = { ...parameters }
    delete newParams[paramName]
    onChange({
      ...value,
      parameters: newParams,
    })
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
            placeholder="Выберите параметр..."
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

      {Object.keys(parameters).length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Параметры:</span>
          {Object.entries(parameters).map(([name, values]) => (
            <span key={name} className="label-filter-chip">
              {name}{values.length > 0 ? `:${(values as (string | number | boolean)[]).join(',')}` : ''}
              <button
                type="button"
                onClick={() => handleRemoveParameter(name)}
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