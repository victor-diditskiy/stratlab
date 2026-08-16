import { describe, it, expect } from 'vitest'
import { formatDatesForBackend } from './api'

describe('formatDatesForBackend', () => {
  it('форматирует date_from', () => {
    const result = formatDatesForBackend({ date_from: ['2024-01-01'] })
    expect(result.date_from).toEqual(['2024-01-01 00:00:00 +0000 UTC'])
  })

  it('форматирует date_to', () => {
    const result = formatDatesForBackend({ date_to: ['2024-12-31'] })
    expect(result.date_to).toEqual(['2024-12-31 00:00:00 +0000 UTC'])
  })

  it('не меняет другие параметры', () => {
    const result = formatDatesForBackend({ window: ['20'], threshold: ['0.5'] })
    expect(result).toEqual({ window: ['20'], threshold: ['0.5'] })
  })

  it('форматирует несколько дат', () => {
    const result = formatDatesForBackend({
      date_from: ['2024-01-01', '2024-02-01'],
      window: ['20'],
    })
    expect(result.date_from).toEqual([
      '2024-01-01 00:00:00 +0000 UTC',
      '2024-02-01 00:00:00 +0000 UTC',
    ])
    expect(result.window).toEqual(['20'])
  })

  it('идемпотентен: не форматирует уже отформатированную дату', () => {
    const result = formatDatesForBackend({ date_from: ['2024-01-01 00:00:00 +0000 UTC'] })
    expect(result.date_from).toEqual(['2024-01-01 00:00:00 +0000 UTC'])
  })

  it('идемпотентен: смесь чистых и отформатированных дат', () => {
    const result = formatDatesForBackend({
      date_from: ['2024-01-01', '2024-01-01 00:00:00 +0000 UTC'],
      date_to: ['2024-12-31 00:00:00 +0000 UTC', '2025-01-01'],
    })
    expect(result.date_from).toEqual([
      '2024-01-01 00:00:00 +0000 UTC',
      '2024-01-01 00:00:00 +0000 UTC',
    ])
    expect(result.date_to).toEqual([
      '2024-12-31 00:00:00 +0000 UTC',
      '2025-01-01 00:00:00 +0000 UTC',
    ])
  })

  it('идемпотентен: применить дважды к одним и тем же данным', () => {
    const input = { date_from: ['2024-01-01'], date_to: ['2024-12-31'] }
    const once = formatDatesForBackend(input)
    const twice = formatDatesForBackend(once)
    expect(twice).toEqual(once)
    expect(twice.date_from).toEqual(['2024-01-01 00:00:00 +0000 UTC'])
    expect(twice.date_to).toEqual(['2024-12-31 00:00:00 +0000 UTC'])
  })

  it('не ломается на пустых массивах', () => {
    const result = formatDatesForBackend({ date_from: [] })
    expect(result.date_from).toEqual([])
  })

  it('не ломается на пустом объекте', () => {
    const result = formatDatesForBackend({})
    expect(result).toEqual({})
  })
})
