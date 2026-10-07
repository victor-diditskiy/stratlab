import { describe, expect, it } from 'vitest'
import { canonicalScatterCoordinates } from './metrics'

describe('canonicalScatterCoordinates', () => {
  it('preserves known zero and fractional drawdown values', () => {
    expect(canonicalScatterCoordinates({ profit_factor: 0, recovery_factor: 2, max_drawdown_percent: 0.1 }))
      .toEqual({ x: 0, y: 2, z: 0.1 })
  })

  it('omits reports with unknown coordinates instead of replacing them with zero', () => {
    expect(canonicalScatterCoordinates({ profit_factor: 1, recovery_factor: null, max_drawdown_percent: 0.1 })).toBeNull()
  })
})
