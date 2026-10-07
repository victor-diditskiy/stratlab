import { describe, expect, it } from 'vitest'
import { canonicalMetricName, canonicalMetricValue, normalizeMetricRecord } from './metricContract'
import { normalizeReportMetrics } from './api'

describe('metric contract adapter', () => {
  it('uses canonical value by presence, distinguishing null and zero from aliases', () => {
    expect(canonicalMetricValue({ profit_fraction: 0.5, profit_rel: 50 }, 'profit_fraction')).toBe(0.5)
    expect(canonicalMetricValue({ profit_fraction: 0, profit_rel: 50 }, 'profit_fraction')).toBe(0)
    expect(canonicalMetricValue({ profit_fraction: null, profit_rel: 50 }, 'profit_fraction')).toBeNull()
    expect(canonicalMetricValue({ profit_rel: 50 }, 'profit_fraction')).toBe(0.5)
  })

  it('normalizes payoff aliases without losing explicit canonical null', () => {
    expect(canonicalMetricValue({ win_rate: 3 }, 'payoff_ratio')).toBe(3)
    expect(canonicalMetricValue({ payoff_ratio: 0, win_rate: 3 }, 'payoff_ratio')).toBe(0)
    expect(canonicalMetricValue({ payoff_ratio: null, win_rate: 3 }, 'payoff_ratio')).toBeNull()
    expect(normalizeMetricRecord({ win_rate: 3 }).payoff_ratio).toBe(3)
    expect(canonicalMetricName('win_rate')).toBe('payoff_ratio')
  })

  it('normalizes raw report JSON through the API helper', () => {
    expect(normalizeReportMetrics('{"payoff_ratio":0,"win_rate":3}')).toMatchObject({ payoff_ratio: 0, win_rate: 0 })
    expect(normalizeReportMetrics('{"profit_fraction":null,"profit_rel":50}')).toMatchObject({ profit_fraction: null, profit_rel: null })
  })
})
