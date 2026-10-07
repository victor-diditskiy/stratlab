import type { GeneralReportItem } from '../types'

// Метрики для отображения в таблице сравнения (порядок как в окне general отчета)
export const METRICS = [
  // Группа 1: Ключевые метрики
  { key: 'profit_percent', label: 'Прибыль %', format: 'percent' },
  { key: 'annual_return', label: 'Годовая доходность', format: 'percent' },
  { key: 'avg_profit_percent', label: 'Средняя прибыль %', format: 'percent' },
  { key: 'deal_count', label: 'Количество сделок', format: 'number' },
  { key: 'profit_factor', label: 'Profit Factor', format: 'number' },
  { key: 'recovery_factor', label: 'Recovery Factor', format: 'number' },
  { key: 'fixed_recovery_factor', label: 'Fixed Recovery Factor', format: 'number' },
  { key: 'max_drawdown_percent', label: 'Макс. просадка %', format: 'percent' },
  { key: 'max_drawdown_period_days', label: 'Период макс. просадки', format: 'number' },
  { key: 'fixed_max_drawdown_percent', label: 'Фикс. макс. просадка %', format: 'percent' },
  { key: 'avg_bars', label: 'Среднее число торговых дней', format: 'number' },
  { key: 'median_bars', label: 'Медиана торговых дней', format: 'number' },
  { key: 'break_even_percent', label: 'Безубыточные сделки %', format: 'percent' },
  { key: 'break_even_count', label: 'Безубыточные сделки', format: 'number' },
  { key: 'consecutive_loss_drag', label: 'Доля прибыли, потерянная худшей серией', format: 'percent' },
  // Группа 2: Базовые метрики
  { key: 'total_profit', label: 'Прибыль', format: 'number' },
  { key: 'total_commission', label: 'Комиссия', format: 'number' },
  { key: 'total_commission_percent', label: 'Комиссия %', format: 'percent' },
  { key: 'total_slippage', label: 'Проскальзывание', format: 'number' },
  { key: 'total_slippage_percent', label: 'Проскальзывание %', format: 'percent' },
  // Группа 3: Доходность
  { key: 'monthly_return', label: 'Месячная доходность', format: 'percent' },
  { key: 'total_mfe', label: 'MFE', format: 'number' },
  { key: 'total_mfe_percent', label: 'MFE %', format: 'percent' },
  { key: 'total_mae', label: 'MAE', format: 'number' },
  { key: 'total_mae_percent', label: 'MAE %', format: 'percent' },
  { key: 'avg_mfe', label: 'Avg MFE', format: 'number' },
  { key: 'avg_mae', label: 'Avg MAE', format: 'number' },
  // Группа 4: Сделки
  { key: 'avg_profit', label: 'Средняя прибыль', format: 'number' },
  // Группа 5: Выигрышные сделки
  { key: 'win_count', label: 'Количество', format: 'number' },
  { key: 'win_percent', label: 'Выиграно %', format: 'percent' },
  { key: 'total_win_profit', label: 'Общая прибыль', format: 'number' },
  { key: 'avg_win_profit', label: 'Средняя прибыль', format: 'number' },
  { key: 'avg_win_percent', label: 'Средняя прибыль %', format: 'percent' },
  { key: 'max_consecutive_wins', label: 'Max побед подряд', format: 'number' },
  // Группа 6: Убыточные сделки
  { key: 'lose_count', label: 'Количество', format: 'number' },
  { key: 'lose_percent', label: 'Убыточно %', format: 'percent' },
  { key: 'total_loss', label: 'Общий убыток', format: 'number' },
  { key: 'avg_loss', label: 'Средний убыток', format: 'number' },
  { key: 'avg_loss_percent', label: 'Средний убыток %', format: 'percent' },
  { key: 'max_consecutive_losses', label: 'Max поражений подряд', format: 'number' },
  // Группа 7: Риск-метрики
  { key: 'max_drawdown', label: 'Max просадка', format: 'number' },
  { key: 'max_drawdown_date', label: 'День макс. просадки', format: 'date' },
  { key: 'max_drawdown_period_start', label: 'Дата начала', format: 'date' },
  { key: 'max_drawdown_period_end', label: 'Дата окончания', format: 'date' },
  { key: 'fixed_max_drawdown', label: 'Фикс. макс. просадка', format: 'number' },
  { key: 'fixed_max_drawdown_date', label: 'День фикс. макс. просадки', format: 'date' },
  { key: 'payoff_ratio', label: 'Отношение среднего выигрыша к среднему убытку', format: 'number' },
  { key: 'sharpe_ratio', label: 'Sharpe Ratio', format: 'number' },
  { key: 'sortino_ratio', label: 'Sortino Ratio', format: 'number' },
  { key: 'calmar_ratio', label: 'Calmar Ratio', format: 'number' },
  { key: 'win_loss_ratio', label: 'Win/Loss Ratio', format: 'number' },
  { key: 'max_win_to_avg_win', label: 'Max Win / Avg Win', format: 'number' },
  { key: 'consecutive_loss_drag', label: 'Потери от серии убытков', format: 'percent' },
  // Группа 8: Статистические метрики
  { key: 'std_dev', label: 'Std Dev', format: 'number' },
  { key: 'std_negative_dev', label: 'Std Negative Dev', format: 'number' },
  { key: 'semideviation', label: 'Semideviation', format: 'number' },
  { key: 'upside_semideviation', label: 'Upside Semideviation', format: 'number' },
  { key: 'downside_semideviation', label: 'Downside Semideviation', format: 'number' },
  { key: 'deviation_stability', label: 'Коэф. стабильности', format: 'number' },
] as const

export type MetricKey = typeof METRICS[number]['key']
export type MetricFormat = 'percent' | 'number' | 'date' | 'string'

export function canonicalScatterCoordinates(report: Pick<GeneralReportItem, 'profit_factor' | 'recovery_factor' | 'max_drawdown_percent'>) {
  const { profit_factor: x, recovery_factor: y, max_drawdown_percent: z } = report
  if (x == null || y == null || z == null) return null
  if (![x, y, z].every(Number.isFinite)) return null
  return { x, y, z }
}

// Группы метрик для разделителей (порядок как в окне general отчета)
export const METRIC_GROUPS: string[][] = [
  ['profit_percent', 'annual_return', 'avg_profit_percent', 'deal_count', 'profit_factor', 'recovery_factor', 'fixed_recovery_factor', 'max_drawdown_percent', 'max_drawdown_period_days', 'fixed_max_drawdown_percent', 'avg_bars', 'median_bars', 'break_even_count', 'break_even_percent', 'consecutive_loss_drag'],
  ['total_profit', 'total_commission', 'total_commission_percent', 'total_slippage', 'total_slippage_percent'],
  ['monthly_return', 'total_mfe', 'total_mfe_percent', 'total_mae', 'total_mae_percent', 'avg_mfe', 'avg_mae'],
  ['avg_profit'],
  ['win_count', 'win_percent', 'total_win_profit', 'avg_win_profit', 'avg_win_percent', 'max_consecutive_wins'],
  ['lose_count', 'lose_percent', 'total_loss', 'avg_loss', 'avg_loss_percent', 'max_consecutive_losses'],
  ['max_drawdown', 'max_drawdown_date', 'max_drawdown_period_start', 'max_drawdown_period_end', 'fixed_max_drawdown', 'fixed_max_drawdown_date', 'payoff_ratio', 'sharpe_ratio', 'sortino_ratio', 'calmar_ratio', 'win_loss_ratio', 'max_win_to_avg_win'],
  ['std_dev', 'std_negative_dev', 'semideviation', 'upside_semideviation', 'downside_semideviation', 'deviation_stability'],
]
