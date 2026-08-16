import { ModalShell } from './ModalShell'

interface ConfigModalProps {
  config: Record<string, string>
  tsName: string
  onClose: () => void
}

export function ConfigModal({ config, tsName, onClose }: ConfigModalProps) {
  return (
    <ModalShell title={`Конфиг: ${tsName}`} onClose={onClose} className="modal-config">
      <pre className="config-display">{JSON.stringify(config, null, 2)}</pre>
    </ModalShell>
  )
}