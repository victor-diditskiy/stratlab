import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getSavedFilters, getSavedMetricPreference } from './savedFilters'

describe('saved metric preferences', () => {
  const values = new Map<string, string>()
  const storage = {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => { values.set(key, value) },
    removeItem: (key: string) => { values.delete(key) },
    clear: () => values.clear(),
  }

  beforeEach(() => {
    values.clear()
    vi.stubGlobal('localStorage', storage)
  })
  afterEach(() => vi.unstubAllGlobals())

  it('migrates win_rate to payoff_ratio and preserves other saved choices', () => {
    const saved = [{
      id: 'reports:1', name: 'My filter', parameters: { window: ['20'] },
      executionIDs: ['execution-1'], createdAt: '2025-01-01T00:00:00Z',
      metric: 'win_rate', cubeMetric: 'win_rate', userOption: 'keep',
    }]
    localStorage.setItem('savedFilters', JSON.stringify(saved))

    const filters = getSavedFilters()
    expect(filters[0]).toMatchObject({
      metric: 'payoff_ratio', cubeMetric: 'payoff_ratio', userOption: 'keep',
      parameters: { window: ['20'] }, executionIDs: ['execution-1'],
    })
    expect(JSON.parse(localStorage.getItem('savedFilters') ?? '[]')[0].metric).toBe('payoff_ratio')
  })

  it('migrates an existing metric preference without clearing other settings', () => {
    localStorage.setItem('cubeMetric', 'win_rate')
    localStorage.setItem('comparisonTableScale', '1.25')
    expect(getSavedMetricPreference('cubeMetric', 'profit_percent')).toBe('payoff_ratio')
    expect(localStorage.getItem('cubeMetric')).toBe('payoff_ratio')
    expect(localStorage.getItem('comparisonTableScale')).toBe('1.25')
  })
})
