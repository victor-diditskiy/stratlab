import { useEffect } from 'react'

interface ConfigModalProps {
  config: Record<string, string>
  tsName: string
  onClose: () => void
}

export function ConfigModal({ config, tsName, onClose }: ConfigModalProps) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [onClose])

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content modal-config" onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h3>Конфиг: {tsName}</h3>
          <button className="modal-close" onClick={onClose}>×</button>
        </div>
        <div className="modal-body">
          <pre className="config-display">{JSON.stringify(config, null, 2)}</pre>
        </div>
      </div>
    </div>
  )
}