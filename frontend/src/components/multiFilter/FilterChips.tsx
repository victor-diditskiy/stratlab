import type { FilterChipsProps } from './types'

export function FilterChips({
  groupedParameters, executionIDs,
  onRemoveParameter, onRemoveExecutionID, onEditParameter,
}: FilterChipsProps) {
  return (
    <>
      {groupedParameters.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Параметры:</span>
          {groupedParameters.map(group => (
            <span key={group.label} className="label-filter-chip" onClick={() => onEditParameter?.(group.label)}>
              {group.label}{group.values ? `:${group.values}` : ''}
              <button type="button" onClick={(e) => { e.stopPropagation(); onRemoveParameter(group.label) }} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}

      {executionIDs.length > 0 && (
        <div className="label-filter-list">
          <span className="label-filter-label">Execution IDs:</span>
          {executionIDs.map(execID => (
            <span key={execID} className="label-filter-chip">
              {execID.slice(0, 8)}...
              <button type="button" onClick={() => onRemoveExecutionID(execID)} aria-label="Удалить">×</button>
            </span>
          ))}
        </div>
      )}
    </>
  )
}
