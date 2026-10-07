import type { GeneralReportItem } from '../../types'
import { formatMetricValue } from '../../utils/formatting'
import { ModalShell } from '../ModalShell'

interface GeneralReportModalProps {
  report: GeneralReportItem
  onClose: () => void
}

export function GeneralReportModal({ report, onClose }: GeneralReportModalProps) {
  const formatNum = (n: number | null | undefined) => formatMetricValue(n, 'number')
  const formatPercent = (n: number | null | undefined) => formatMetricValue(n, 'percent')

  return (
    <ModalShell title={`Общий отчёт: ${report.ts_name}`} onClose={onClose}>
          <div className="report-section">
            <h4>Контекст метрик</h4>
            <div>Версия: {report.metrics_contract_version ?? 'unknown'}</div>
            <div>Безрисковая ставка: {report.metrics_context?.risk_free_rate == null ? 'unknown' : formatPercent(report.metrics_context.risk_free_rate)}</div>
            {Object.keys(report.unavailable_reasons ?? {}).length > 0 && (
              <ul aria-label="Причины недоступности метрик">
                {Object.entries(report.unavailable_reasons ?? {}).map(([metric, reason]) => <li key={metric}>{metric}: {reason}</li>)}
              </ul>
            )}
          </div>
          <div className="report-grid">
            <div className="report-section">
              <h4>Ключевые метрики</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Прибыль %</td><td>{formatPercent(report.profit_percent)}</td></tr>
                  <tr><td>Годовая доходность</td><td>{formatPercent(report.annual_return)}</td></tr>
                  <tr><td>Средняя прибыль %</td><td>{formatPercent(report.avg_profit_percent)}</td></tr>
                  <tr><td>Количество сделок</td><td>{formatMetricValue(report.deal_count, 'number')}</td></tr>
                  <tr><td>Profit Factor</td><td>{formatNum(report.profit_factor)}</td></tr>
                  <tr><td>Recovery Factor</td><td>{formatNum(report.recovery_factor)}</td></tr>
                  <tr><td>Max просадка %</td><td>{formatPercent(report.max_drawdown_percent)}</td></tr>
                  <tr><td>Период макс. просадки</td><td>{formatMetricValue(report.max_drawdown_period_days, 'number')} дней</td></tr>
                  <tr><td>Фикс. макс. просадка %</td><td>{formatPercent(report.fixed_max_drawdown_percent)}</td></tr>
                  <tr><td>Отношение среднего выигрыша к среднему убытку</td><td>{formatNum(report.payoff_ratio)}</td></tr>
                  <tr><td>Среднее число торговых дней</td><td>{formatNum(report.avg_bars)}</td></tr>
                  <tr><td>Медиана торговых дней</td><td>{formatNum(report.median_bars)}</td></tr>
                  <tr><td>Безубыточные сделки</td><td>{formatMetricValue(report.break_even_count, 'number')} ({formatPercent(report.break_even_percent)})</td></tr>
                  <tr><td>Доля прибыли, потерянная худшей серией</td><td>{formatPercent(report.consecutive_loss_drag)}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Базовые метрики</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Прибыль</td><td>{formatNum(report.total_profit)}</td></tr>
                  <tr><td>Прибыль %</td><td>{formatPercent(report.profit_percent)}</td></tr>
                  <tr><td>Комиссия</td><td>{formatNum(report.total_commission)}</td></tr>
                  <tr><td>Комиссия %</td><td>{formatPercent(report.total_commission_percent)}</td></tr>
                  <tr><td>Проскальзывание</td><td>{formatNum(report.total_slippage)}</td></tr>
                  <tr><td>Проскальзывание %</td><td>{formatPercent(report.total_slippage_percent)}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Доходность</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Годовая доходность</td><td>{formatPercent(report.annual_return)}</td></tr>
                  <tr><td>Месячная доходность</td><td>{formatPercent(report.monthly_return)}</td></tr>
                  <tr><td>MFE</td><td>{formatNum(report.total_mfe)}</td></tr>
                  <tr><td>MFE %</td><td>{formatPercent(report.total_mfe_percent)}</td></tr>
                  <tr><td>MAE</td><td>{formatNum(report.total_mae)}</td></tr>
                  <tr><td>MAE %</td><td>{formatPercent(report.total_mae_percent)}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Сделки</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Количество сделок</td><td>{report.deal_count}</td></tr>
                  <tr><td>Средняя прибыль</td><td>{formatNum(report.avg_profit)}</td></tr>
                  <tr><td>Средняя прибыль %</td><td>{formatPercent(report.avg_profit_percent)}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Выигрышные сделки</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Количество</td><td>{formatMetricValue(report.win_count, 'number')} ({formatPercent(report.win_percent)})</td></tr>
                  <tr><td>Общая прибыль</td><td>{formatNum(report.total_win_profit)}</td></tr>
                  <tr><td>Средняя прибыль</td><td>{formatNum(report.avg_win_profit)}</td></tr>
                  <tr><td>Средняя прибыль %</td><td>{formatPercent(report.avg_win_percent)}</td></tr>
                  <tr><td>Max побед подряд</td><td>{formatMetricValue(report.max_consecutive_wins, 'number')}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Убыточные сделки</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Количество</td><td>{formatMetricValue(report.lose_count, 'number')} ({formatPercent(report.lose_percent)})</td></tr>
                  <tr><td>Общий убыток</td><td>{formatNum(report.total_loss)}</td></tr>
                  <tr><td>Средний убыток</td><td>{formatNum(report.avg_loss)}</td></tr>
                  <tr><td>Средний убыток %</td><td>{formatPercent(report.avg_loss_percent)}</td></tr>
                  <tr><td>Max поражений подряд</td><td>{formatMetricValue(report.max_consecutive_losses, 'number')}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="report-section">
              <h4>Риск-метрики</h4>
              <table className="report-table">
                <tbody>
                  <tr><td>Profit Factor</td><td>{formatNum(report.profit_factor)}</td></tr>
                  <tr><td>Recovery Factor</td><td>{formatNum(report.recovery_factor)}</td></tr>
                  <tr><td>Max просадка %</td><td>{formatPercent(report.max_drawdown_percent)}</td></tr>
                  <tr><td>Период макс. просадки</td><td>{formatMetricValue(report.max_drawdown_period_days, 'number')} дней</td></tr>
                  <tr><td>Фикс. макс. просадка %</td><td>{formatPercent(report.fixed_max_drawdown_percent)}</td></tr>
                  <tr><td>Max просадка</td><td>{formatNum(report.max_drawdown)}</td></tr>
                  <tr><td>Дата начала</td><td>{report.max_drawdown_period_start || '-'}</td></tr>
                  <tr><td>Дата окончания</td><td>{report.max_drawdown_period_end || '-'}</td></tr>
                  <tr><td>Фикс. макс. просадка</td><td>{formatNum(report.fixed_max_drawdown)}</td></tr>
                  <tr><td>Sharpe Ratio</td><td>{formatNum(report.sharpe_ratio)}</td></tr>
                  <tr><td>Sortino Ratio</td><td>{formatNum(report.sortino_ratio)}</td></tr>
                </tbody>
              </table>
            </div>
        </div>
      </ModalShell>
  )
}
