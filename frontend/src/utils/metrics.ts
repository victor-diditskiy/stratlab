// Метрики для отображения в таблице сравнения (порядок как в окне general отчета)
export const METRICS = [
  // Группа 1: Ключевые метрики
  { key: 'profit_percent', label: 'Прибыль %', format: 'percent' },
  { key: 'annual_return', label: 'Годовая доходность', format: 'percent' },
  { key: 'avg_profit_percent', label: 'Средняя прибыль %', format: 'percent' },
  { key: 'deal_count', label: 'Количество сделок', format: 'number' },
  { key: 'profit_factor', label: 'Profit Factor', format: 'number' },
  { key: 'recovery_factor', label: 'Recovery Factor', format: 'number' },
  { key: 'max_drawdown_percent', label: 'Макс. просадка %', format: 'percent' },
  { key: 'max_drawdown_period_days', label: 'Период макс. просадки', format: 'number' },
  { key: 'fixed_max_drawdown_percent', label: 'Фикс. макс. просадка %', format: 'percent' },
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
  { key: 'win_rate', label: 'Коэф. выигрыша', format: 'number' },
  { key: 'sharpe_ratio', label: 'Sharpe Ratio', format: 'number' },
  { key: 'sortino_ratio', label: 'Sortino Ratio', format: 'number' },
] as const

export type MetricKey = typeof METRICS[number]['key']
export type MetricFormat = 'percent' | 'number' | 'date' | 'string'

// Группы метрик для разделителей (порядок как в окне general отчета)
export const METRIC_GROUPS: string[][] = [
  ['profit_percent', 'annual_return', 'avg_profit_percent', 'deal_count', 'profit_factor', 'recovery_factor', 'max_drawdown_percent', 'max_drawdown_period_days', 'fixed_max_drawdown_percent'],
  ['total_profit', 'total_commission', 'total_commission_percent', 'total_slippage', 'total_slippage_percent'],
  ['monthly_return', 'total_mfe', 'total_mfe_percent', 'total_mae', 'total_mae_percent'],
  ['avg_profit'],
  ['win_count', 'win_percent', 'total_win_profit', 'avg_win_profit', 'avg_win_percent', 'max_consecutive_wins'],
  ['lose_count', 'lose_percent', 'total_loss', 'avg_loss', 'avg_loss_percent', 'max_consecutive_losses'],
  ['max_drawdown', 'max_drawdown_date', 'max_drawdown_period_start', 'max_drawdown_period_end', 'fixed_max_drawdown', 'fixed_max_drawdown_date', 'win_rate', 'sharpe_ratio', 'sortino_ratio'],
]
