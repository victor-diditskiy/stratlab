import { describe, it, expect } from 'vitest'
import { limitLabelParameters } from './multiFilterHelpers'
import type { LabelFilterState } from '../types'

type Params = LabelFilterState['parameters']

describe('limitLabelParameters', () => {
  it('возвращает объект без изменений, если maxLabels undefined', () => {
    const params: Params = { label: ['a'], skip_test: [false] }
    expect(limitLabelParameters(params, undefined)).toEqual(params)
  })

  it('сохраняет параметры с конкретными значениями даже при maxLabels', () => {
    const params: Params = {
      label: ['matrix-of-short-long-periods-v2'],
      skip_closing_on_evening_session: [false],
      skip_closing_on_morning_session: [false],
      skip_opening_on_evening_session: [false],
      skip_opening_on_morning_session: [false],
    }
    expect(limitLabelParameters(params, 3)).toEqual(params)
  })

  it('смешанные true/false флаги сохраняются', () => {
    const params: Params = {
      label: ['matrix-of-short-long-periods-v2'],
      skip_closing_on_evening_session: [true, false],
      skip_opening_on_morning_session: [true],
    }
    expect(limitLabelParameters(params, 3)).toEqual(params)
  })

  it('обрезает только параметры без значений до maxLabels, в порядке вставки', () => {
    const params: Params = {
      axis1: [],
      axis2: [],
      axis3: [],
      axis4: [],
    }
    expect(limitLabelParameters(params, 3)).toEqual({
      axis1: [],
      axis2: [],
      axis3: [],
    })
  })

  it('параметры со значениями не занимают слоты лимита пустых', () => {
    const params: Params = {
      label: ['a'],
      axis1: [],
      axis2: [],
      axis3: [],
      axis4: [],
      flag: [false],
    }
    expect(limitLabelParameters(params, 3)).toEqual({
      label: ['a'],
      axis1: [],
      axis2: [],
      axis3: [],
      flag: [false],
    })
  })

  it('оставляет до maxLabels пустых параметров и отбрасывает лишние', () => {
    const params: Params = {
      a: [],
      b: [],
      c: [],
      d: [],
      e: [],
      label: ['v'],
    }
    const result = limitLabelParameters(params, 2)
    expect(result).toEqual({ a: [], b: [], label: ['v'] })
    expect(Object.keys(result)).toHaveLength(3)
  })
})
