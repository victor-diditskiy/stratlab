import type { DateMultiselectProps } from './types'

export function DateMultiselect({
  direction, searchValue, showDropdown, selectedDates, filteredDates,
  onSearchChange, onShowDropdown, onSelectDate, onApply,
}: DateMultiselectProps) {
  return (
    <div className="label-filter-autocomplete label-filter-date">
      <input
        type="text"
        placeholder={`date_${direction}...`}
        value={searchValue}
        onChange={(e) => {
          onSearchChange(e.target.value)
          onShowDropdown(true)
        }}
        onFocus={() => onShowDropdown(true)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault()
            onApply()
          }
        }}
        onBlur={() => setTimeout(() => onShowDropdown(false), 150)}
      />
      {showDropdown && filteredDates.length > 0 && (
        <ul className="label-filter-dropdown label-filter-checkbox-dropdown">
          {filteredDates.map(val => {
            const normalized = val.split('T')[0].split(' ')[0]
            return (
              <li key={val} onClick={() => onSelectDate(val)}>
                <input
                  type="checkbox"
                  checked={selectedDates.has(normalized)}
                  onChange={() => {}}
                />
                {val}
              </li>
            )
          })}
          <li className="label-filter-apply-row">
            <button type="button" onClick={onApply}>Применить</button>
          </li>
        </ul>
      )}
    </div>
  )
}
