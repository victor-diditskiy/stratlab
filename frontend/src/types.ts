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
export type NullableMetric = number | null
export type MetricsContractVersion = 't67-v1' | string

export interface MetricsContractMetadata {
  metrics_contract_version?: MetricsContractVersion
  metrics_context?: {
    risk_free_rate?: NullableMetric
    metrics_contract_version?: MetricsContractVersion
    [key: string]: unknown
  } | null
  metrics_provenance?: Record<string, { state?: string; source?: string; reason?: string }>
  unavailable_reasons?: Record<string, string>
}

export type CanonicalMetricRecord = MetricsContractMetadata & {
  [key: string]: unknown
  profit_fraction?: NullableMetric
  profit_percent?: NullableMetric
  payoff_ratio?: NullableMetric
  win_loss_ratio?: NullableMetric
  max_win_to_avg_win?: NullableMetric
  calmar_ratio?: NullableMetric
  avg_mfe?: NullableMetric
  avg_mae?: NullableMetric
  consecutive_loss_drag?: NullableMetric
  std_dev?: NullableMetric
  std_negative_dev?: NullableMetric
  semideviation?: NullableMetric
  upside_semideviation?: NullableMetric
  downside_semideviation?: NullableMetric
  deviation_stability?: NullableMetric
}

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
  profit_rel: NullableMetric
  created_at: string
  annual_return?: NullableMetric
  avg_profit_percent?: NullableMetric
  profit_factor?: NullableMetric
  max_drawdown?: NullableMetric
  max_drawdown_percent?: NullableMetric
  deal_count?: number | null
  profit_fraction?: NullableMetric
  metrics_contract_version?: MetricsContractVersion
  metrics_context?: MetricsContractMetadata['metrics_context']
  metrics_provenance?: MetricsContractMetadata['metrics_provenance']
}

// GeneralReportItem - response from /api/v1/reports/general
export interface GeneralReportItem extends MetricsContractMetadata {
  id: string
  execution_id: string
  ts_name: string
  idempotency_key: string
  created_at: string
  total_profit: NullableMetric
  total_commission: NullableMetric
  total_commission_percent: NullableMetric
  total_slippage: NullableMetric
  total_slippage_percent: NullableMetric
  profit_percent: NullableMetric
  total_mfe: NullableMetric
  total_mae: NullableMetric
  total_mfe_percent: NullableMetric
  total_mae_percent: NullableMetric
  annual_return: NullableMetric
  monthly_return: NullableMetric
  deal_count: number | null
  avg_profit: NullableMetric
  avg_profit_percent: NullableMetric
  win_count: number | null
  win_percent: NullableMetric
  total_win_profit: NullableMetric
  avg_win_profit: NullableMetric
  avg_win_percent: NullableMetric
  max_consecutive_wins: number | null
  lose_count: number | null
  lose_percent: NullableMetric
  total_loss: NullableMetric
  avg_loss: NullableMetric
  avg_loss_percent: NullableMetric
  max_consecutive_losses: number | null
  max_drawdown: NullableMetric
  max_drawdown_percent: NullableMetric
  max_drawdown_period_days: number | null
  max_drawdown_period_start: string | null
  max_drawdown_period_end: string | null
  fixed_max_drawdown: NullableMetric
  fixed_max_drawdown_percent: NullableMetric
  profit_factor: NullableMetric
  recovery_factor: NullableMetric
  fixed_recovery_factor: NullableMetric
  win_rate: NullableMetric
  payoff_ratio?: NullableMetric
  avg_bars?: NullableMetric
  median_bars?: NullableMetric
  break_even_count?: number | null
  break_even_percent?: NullableMetric
  sharpe_ratio: NullableMetric
  sortino_ratio: NullableMetric
  win_loss_ratio: NullableMetric
  max_win_to_avg_win: NullableMetric
  calmar_ratio: NullableMetric
  avg_mfe: NullableMetric
  avg_mae: NullableMetric
  consecutive_loss_drag: NullableMetric
  std_dev: NullableMetric
  std_negative_dev: NullableMetric
  semideviation: NullableMetric
  upside_semideviation: NullableMetric
  downside_semideviation: NullableMetric
  deviation_stability: NullableMetric
  max_drawdown_date?: string | null
  fixed_max_drawdown_date?: string | null
}

export interface CapitalPoint {
  date: string
  capital: NullableMetric
  profit_rub: NullableMetric
  profit_percent: NullableMetric
  unavailable_reason?: string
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
  deal_type?: string
  in_date: string
  in_price: NullableMetric
  out_date: string | null
  out_price: NullableMetric
  size: number | null
  commission: NullableMetric
  profit: NullableMetric
  profit_rel: NullableMetric
  slippage: NullableMetric
  slippage_rel: NullableMetric
  mfe: NullableMetric
  mfe_rel: NullableMetric
  mfe_date: string | null
  mae: NullableMetric
  mae_rel: NullableMetric
  mae_date: string | null
  report_ordinal?: number | null
}
