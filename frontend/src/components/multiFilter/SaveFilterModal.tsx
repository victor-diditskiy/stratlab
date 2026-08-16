import type { SaveFilterModalProps } from './types'
import { ModalShell } from '../ModalShell'

export function SaveFilterModal({ show, onClose, saveName, onNameChange, onSave }: SaveFilterModalProps) {
  if (!show) return null

  return (
    <ModalShell title="Сохранить фильтр" onClose={onClose} className="modal-small">
          <input
            type="text"
            placeholder="Название фильтра"
            value={saveName}
            onChange={(e) => onNameChange(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') onSave()
            }}
            autoFocus
          />
          <div className="modal-buttons">
            <button type="button" className="search-button" onClick={onSave} disabled={!saveName.trim()}>
              Сохранить
            </button>
            <button type="button" className="search-button" onClick={onClose}>
              Отмена
            </button>
          </div>
    </ModalShell>
  )
}
