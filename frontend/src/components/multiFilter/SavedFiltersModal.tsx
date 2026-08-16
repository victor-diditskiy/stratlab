import type { SavedFiltersModalProps } from './types'
import { ModalShell } from '../ModalShell'

export function SavedFiltersModal({
  show, onClose, savedFilters, expandedFilters, editingFilterId, editingFilterName, storageKey,
  onToggleFilterExpand, onApplyFilter, onDeleteFilter,
  onStartEdit, onSaveEdit, onCancelEdit, onEditingFilterNameChange,
}: SavedFiltersModalProps) {
  if (!show) return null

  const getFilterType = (id: string) => {
    const key = id.split(':')[0]
    switch (key) {
      case 'cube': return 'Куб'
      case 'executions': return 'Прогоны'
      case 'comparison': return 'Сравнение'
      case 'scatter': return '3D Scatter'
      case 'reports':
      case 'default':
        return 'Отчеты'
      default:
        return key
    }
  }

  return (
    <ModalShell title="Кастомные фильтры" onClose={onClose} className="modal-custom-filters">
      {savedFilters.length > 0 ? (
              <ul className="saved-filter-list">
                {savedFilters.map(filter => {
                  return (
                    <li key={filter.id} className="saved-filter-item">
                      <button
                        type="button"
                        className="saved-filter-expand"
                        onClick={() => onToggleFilterExpand(filter.id)}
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
                            onChange={(e) => onEditingFilterNameChange(e.target.value)}
                            onKeyDown={(e) => {
                              if (e.key === 'Enter') onSaveEdit()
                              if (e.key === 'Escape') onCancelEdit()
                            }}
                            autoFocus
                          />
                          <button
                            type="button"
                            className="saved-filter-edit-save"
                            onClick={onSaveEdit}
                          >
                            ✓
                          </button>
                          <button
                            type="button"
                            className="saved-filter-edit-cancel"
                            onClick={onCancelEdit}
                          >
                            ✕
                          </button>
                        </div>
                      ) : (
                        <>
                          <span className="saved-filter-name">
                            [{getFilterType(filter.id)}] {filter.name}
                          </span>
                          <button
                            type="button"
                            className="saved-filter-apply"
                            onClick={() => onApplyFilter(filter)}
                          >
                            Применить
                          </button>
                          <button
                            type="button"
                            className="saved-filter-edit"
                            onClick={() => onStartEdit(filter)}
                            title="Редактировать"
                          >
                            ✏️
                          </button>
                          <button
                            type="button"
                            className="saved-filter-delete"
                            onClick={() => onDeleteFilter(filter.id)}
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
    </ModalShell>
  )
}
