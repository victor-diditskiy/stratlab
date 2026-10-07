import type { CapitalReportData, CapitalPoint } from '../../types'
import { CapitalChart } from '../charts/CapitalChart'
import { ModalShell } from '../ModalShell'
import { formatMetricValue } from '../../utils/formatting'

interface CapitalReportModalProps {
  data: CapitalReportData
  onClose: () => void
}

export function CapitalReportModal({ data, onClose }: CapitalReportModalProps) {
  if (!data.capital_curve || data.capital_curve.length === 0) {
    return (
      <ModalShell title="Капитал" onClose={onClose} className="modal-capital">
        <p>Нет данных</p>
      </ModalShell>
    )
  }

  const points = data.capital_curve as CapitalPoint[]
  const knownCapital = points.flatMap(point => point.capital == null ? [] : [point.capital])
  const maxCapital = knownCapital.length ? Math.max(...knownCapital) : null
  const minCapital = knownCapital.length ? Math.min(...knownCapital) : null
  const startCapital = points.find(point => point.capital != null)?.capital ?? null
  const endCapital = [...points].reverse().find(point => point.capital != null)?.capital ?? null

  return (
    <ModalShell title="Капитал" onClose={onClose} className="modal-capital">
      <div className="capital-report">
        <div className="capital-summary">
          <div>Начальный: <strong>{formatMetricValue(startCapital, 'number')}</strong></div>
          <div>Конечный: <strong>{formatMetricValue(endCapital, 'number')}</strong></div>
          <div>Max: <strong>{formatMetricValue(maxCapital, 'number')}</strong></div>
          <div>Min: <strong>{formatMetricValue(minCapital, 'number')}</strong></div>
        </div>
        <CapitalChart data={points} />
      </div>
    </ModalShell>
  )
}
