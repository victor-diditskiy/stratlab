import type { LabelAutocompleteProps } from './types'

export function LabelAutocomplete({
  availableLabels, labelSearch, selectedLabel, showLabelDropdown, showLabelValueDropdown,
  labelValue, filteredLabelValues, selectedValues,
  onLabelSearchChange, onShowLabelDropdown, onShowLabelValueDropdown,
  onSelectLabel, onLabelValueChange, onToggleLabelValue, onAddFilter,
  isAddButtonDisabled, onSaveFilter, onShowSaveModal,
}: LabelAutocompleteProps) {
  const filteredLabels = availableLabels.filter(label =>
    label.toLowerCase().includes(labelSearch.toLowerCase())
  )

  return (
    <>
      <div className="label-filter-autocomplete">
        <input
          type="text"
          placeholder="Выберите параметр..."
          value={labelSearch}
          onChange={(e) => {
            onLabelSearchChange(e.target.value)
            onShowLabelDropdown(true)
            onShowLabelValueDropdown(true)
          }}
          onFocus={() => {
            onShowLabelDropdown(true)
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              e.stopPropagation()
              onAddFilter()
            }
          }}
          onBlur={() => setTimeout(() => onShowLabelDropdown(false), 150)}
        />
        {showLabelDropdown && filteredLabels.length > 0 && (
          <ul className="label-filter-dropdown">
            {filteredLabels.map(label => (
              <li key={label} onClick={() => onSelectLabel(label)}>{label}</li>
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
            onLabelValueChange(e.target.value)
            onShowLabelValueDropdown(true)
          }}
          onFocus={() => onShowLabelValueDropdown(true)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              e.stopPropagation()
              onAddFilter()
            }
          }}
          onBlur={() => setTimeout(() => onShowLabelValueDropdown(false), 150)}
          disabled={!selectedLabel}
        />
        {showLabelValueDropdown && filteredLabelValues.length > 0 && (
          <ul className="label-filter-dropdown label-filter-checkbox-dropdown">
            {filteredLabelValues.map(val => (
              <li key={val} onClick={() => onToggleLabelValue(val)}>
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
        onClick={onAddFilter}
        disabled={isAddButtonDisabled}
      >
        Добавить
      </button>

      {onSaveFilter && (
        <button type="button" className="saved-filter-btn" onClick={() => onShowSaveModal(true)}>
          Сохранить
        </button>
      )}
    </>
  )
}
