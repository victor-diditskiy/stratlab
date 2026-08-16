import type { ExecutionIdInputProps } from './types'

export function ExecutionIdInput({ executionIDSearch, onSearchChange, onShowDropdown }: ExecutionIdInputProps) {
  return (
    <div className="label-filter-autocomplete label-filter-date">
      <input
        type="text"
        placeholder="Execution ID..."
        value={executionIDSearch}
        onChange={(e) => {
          onSearchChange(e.target.value)
          onShowDropdown(true)
        }}
        onBlur={() => setTimeout(() => onShowDropdown(false), 150)}
      />
    </div>
  )
}
