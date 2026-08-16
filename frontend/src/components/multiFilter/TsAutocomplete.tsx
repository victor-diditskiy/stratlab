import type { TsAutocompleteProps } from './types'

export function TsAutocomplete({
  availableTradingSystems, tsSearch, showTsDropdown, filterValue,
  onSelect, onRemove, onSearchChange, onShowDropdown,
}: TsAutocompleteProps) {
  const filteredTS = availableTradingSystems.filter(ts =>
    ts.toLowerCase().includes(tsSearch.toLowerCase())
  )

  return (
    <>
      <div className="label-filter-autocomplete label-filter-ts">
        <input
          type="text"
          placeholder="Название ТС..."
          value={tsSearch}
          onChange={(e) => {
            onSearchChange(e.target.value)
            onShowDropdown(true)
          }}
          onFocus={() => onShowDropdown(true)}
          onBlur={() => setTimeout(() => onShowDropdown(false), 150)}
        />
        {showTsDropdown && filteredTS.length > 0 && (
          <ul className="label-filter-dropdown">
            {filteredTS.map(ts => (
              <li key={ts} onClick={() => onSelect(ts)}>{ts}</li>
            ))}
          </ul>
        )}
      </div>
      {filterValue.tsName && (
        <span className="label-filter-chip">
          {filterValue.tsName}
          <button type="button" onClick={onRemove} aria-label="Удалить">×</button>
        </span>
      )}
    </>
  )
}
