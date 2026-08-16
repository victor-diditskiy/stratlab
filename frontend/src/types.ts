export interface LabelFilterState {
  parameters: Record<string, (string | number | boolean)[]>
  tsName?: string
  executionIDs: string[]
  cubeLabels?: [string, string, string]
}

export interface SavedFilter {
  id: string
  name: string
  parameters: Record<string, (string | number | boolean)[]>
  tsName?: string
  executionIDs: string[]
  cubeLabels?: [string, string, string]
  createdAt: string
}

export interface MultiFilterProps {
  availableLabels: string[]
  availableTradingSystems?: string[]
  labelValuesMap: Record<string, string[]>
  value: LabelFilterState
  onChange: (value: LabelFilterState) => void
  onSaveFilter?: (name: string) => void
  onApplyFilter?: (filter: LabelFilterState) => void
  onApplySavedFilter?: (filter: LabelFilterState, cubeLabels?: [string, string, string]) => void
  onDeleteFilter?: (id: string) => void
  storageKey: string
  maxLabels?: number
  onMaxLabelsError?: (message: string) => void
  cubeLabels?: [string, string, string]
  disableLabelsOnly?: boolean
  hideButtons?: boolean
}

// Report types
export interface Report {
  id: string
  execution_id: string
  ts_name: string
  report_type: string
  idempotency_key: string
  created_at: string
  data: unknown
}

export interface Execution {
  id: string
  ts_name: string
  idempotency_key: string
  from_date: string
  to_date: string
  total_deals: number
  profit_rel: number
  created_at: string
  annual_return?: number
  avg_profit_percent?: number
  profit_factor?: number
  max_drawdown?: number
  deal_count?: number
}

// GeneralReportItem - response from /api/v1/reports/general
export interface GeneralReportItem {
  id: string
  execution_id: string
  ts_name: string
  idempotency_key: string
  created_at: string
  total_profit: number
  total_commission: number
  total_commission_percent: number
  total_slippage: number
  total_slippage_percent: number
  profit_percent: number
  total_mfe: number
  total_mae: number
  total_mfe_percent: number
  total_mae_percent: number
  annual_return: number
  monthly_return: number
  deal_count: number
  avg_profit: number
  avg_profit_percent: number
  win_count: number
  win_percent: number
  total_win_profit: number
  avg_win_profit: number
  avg_win_percent: number
  max_consecutive_wins: number
  lose_count: number
  lose_percent: number
  total_loss: number
  avg_loss: number
  avg_loss_percent: number
  max_consecutive_losses: number
  max_drawdown: number
  max_drawdown_percent: number
  max_drawdown_period_days: number
  max_drawdown_period_start: string
  max_drawdown_period_end: string
  fixed_max_drawdown: number
  fixed_max_drawdown_percent: number
  profit_factor: number
  recovery_factor: number
  fixed_recovery_factor: number
  win_rate: number
  sharpe_ratio: number
  sortino_ratio: number
  win_loss_ratio: number
  max_win_to_avg_win: number
  calmar_ratio: number
  avg_mfe: number
  avg_mae: number
  consecutive_loss_drag: number
  std_dev: number
  std_negative_dev: number
  semideviation: number
  upside_semideviation: number
  downside_semideviation: number
  deviation_stability: number
  max_drawdown_date?: string
  fixed_max_drawdown_date?: string
}

export interface CapitalPoint {
  date: string
  capital: number
  profit_rub: number
  profit_percent: number
}

export interface CapitalReportData {
  capital_curve: CapitalPoint[]
}

export interface DealListReportData {
  deals: DealItem[]
}

export interface DealItem {
  id: string
  execution_id: string
  num: number
  ticker: string
  type: string
  in_date: string
  in_price: number
  out_date: string
  out_price: number
  size: number
  commission: number
  profit: number
  profit_rel: number
  slippage: number
  slippage_rel: number
  mfe: number
  mfe_rel: number
  mfe_date: string
  mae: number
  mae_rel: number
  mae_date: string
}