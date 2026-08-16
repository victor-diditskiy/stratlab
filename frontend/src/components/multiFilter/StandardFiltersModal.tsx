import type { StandardFiltersModalProps } from './types'
import { ModalShell } from '../ModalShell'

export function StandardFiltersModal({
  show, onClose, standardFilters, loading, expandedFilters,
  onToggleFilterExpand, onApplyStandardFilter,
}: StandardFiltersModalProps) {
  if (!show) return null

  return (
    <ModalShell title="Стандартные фильтры" onClose={onClose} className="modal-custom-filters">
          {loading ? (
            <p>Загрузка...</p>
          ) : standardFilters.length > 0 ? (
            <ul className="saved-filter-list">
              {standardFilters.map((sf, idx) => (
                <li key={idx} className="saved-filter-item">
                  <button
                    type="button"
                    className="saved-filter-expand"
                    onClick={() => onToggleFilterExpand(`standard-${idx}`)}
                    aria-label={expandedFilters.has(`standard-${idx}`) ? 'Свернуть' : 'Развернуть'}
                  >
                    {expandedFilters.has(`standard-${idx}`) ? '▼' : '▶'}
                  </button>
                  <span className="saved-filter-name">
                    [{sf.trading_system}] {sf.name}
                  </span>
                  <button
                    type="button"
                    className="saved-filter-apply"
                    onClick={() => onApplyStandardFilter(sf)}
                  >
                    Применить
                  </button>
                  {expandedFilters.has(`standard-${idx}`) && (
                    <div className="saved-filter-params">
                      <div>ТС: {sf.trading_system}</div>
                      {sf.parameters.filter(p => p.type === 'label').length > 0 && (
                        <div>Метки: {sf.parameters.filter(p => p.type === 'label').map(p => p.name).join(', ')}</div>
                      )}
                      {sf.parameters.filter(p => p.type === 'label_value').length > 0 && (
                        <div>
                          Значения:
                          {sf.parameters.filter(p => p.type === 'label_value').map(p => (
                            <div key={p.name} style={{ marginLeft: '12px' }}>
                              {p.name}: {p.values?.join(', ')}
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                </li>
              ))}
            </ul>
          ) : (
            <p>Нет стандартных фильтров</p>
          )}
    </ModalShell>
  )
}
