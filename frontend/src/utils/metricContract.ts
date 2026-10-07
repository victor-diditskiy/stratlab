export type MetricValue = number | null
export type MetricRecord = Record<string, unknown>

export const METRIC_ALIASES: Record<string, readonly string[]> = {
  payoff_ratio: ['win_rate'],
  profit_fraction: ['profit_rel'],
}

export const CANONICAL_METRIC_KEYS = [
  'total_profit', 'profit_percent', 'annual_return', 'monthly_return',
  'avg_profit_percent', 'profit_factor', 'payoff_ratio', 'profit_fraction',
  'max_drawdown', 'max_drawdown_percent', 'avg_bars', 'median_bars',
  'break_even_count', 'break_even_percent', 'consecutive_loss_drag',
] as const

export function hasOwn(value: object, key: PropertyKey): boolean {
  return Object.prototype.hasOwnProperty.call(value, key)
}

export function nullableNumber(value: unknown): MetricValue {
  if (value === null || value === undefined || value === '') return null
  if (typeof value === 'number') return Number.isFinite(value) ? value : null
  if (typeof value === 'string' && value.trim() !== '') {
    const parsed = Number(value)
    return Number.isFinite(parsed) ? parsed : null
  }
  return null
}

/** Canonical fields win by property presence, including explicit null and zero. */
export function canonicalMetricValue(source: MetricRecord, key: string): MetricValue {
  if (hasOwn(source, key)) return nullableNumber(source[key])
  for (const alias of METRIC_ALIASES[key] ?? []) {
    if (!hasOwn(source, alias)) continue
    const value = nullableNumber(source[alias])
    if (key === 'profit_fraction' && value !== null && alias === 'profit_rel') return value / 100
    return value
  }
  return null
}

export function normalizeMetricRecord<T extends object>(source: T): T & Record<string, MetricValue> {
  const input = source as MetricRecord
  const normalized: MetricRecord = { ...input }
  for (const key of CANONICAL_METRIC_KEYS) {
    const aliases = METRIC_ALIASES[key] ?? []
    if (hasOwn(input, key) || aliases.some(alias => hasOwn(input, alias))) {
      normalized[key] = canonicalMetricValue(input, key)
    }
  }
  if (hasOwn(input, 'profit_fraction')) normalized.profit_rel = canonicalMetricValue(input, 'profit_fraction')
  else if (hasOwn(input, 'profit_rel')) normalized.profit_fraction = canonicalMetricValue(input, 'profit_fraction')
  if (hasOwn(input, 'payoff_ratio')) normalized.win_rate = canonicalMetricValue(input, 'payoff_ratio')
  else if (hasOwn(input, 'win_rate')) normalized.payoff_ratio = canonicalMetricValue(input, 'payoff_ratio')
  return normalized as T & Record<string, MetricValue>
}

export function canonicalMetricName(name: string): string {
  return name === 'win_rate' ? 'payoff_ratio' : name
}

export function normalizeGeneralReport<T extends object>(source: T): T & Record<string, MetricValue> {
  return normalizeMetricRecord(source)
}

export function normalizeExecution<T extends object>(source: T): T & Record<string, MetricValue> {
  return normalizeMetricRecord(source)
}
