import { describe, it, expect } from 'vitest'
import { parseIdempotencyKey, formatMetricValue, getNumericClass } from './formatting'

describe('parseIdempotencyKey', () => {
  it('возвращает пустой объект для пустой строки', () => {
    expect(parseIdempotencyKey('')).toEqual({})
  })

  it('парсит простую пару key=value', () => {
    expect(parseIdempotencyKey('window=20')).toEqual({ window: '20' })
  })

  it('парсит несколько пар', () => {
    expect(parseIdempotencyKey('window=20;period=50;threshold=0.5'))
      .toEqual({ window: '20', period: '50', threshold: '0.5' })
  })

  it('игнорирует пары без значения', () => {
    expect(parseIdempotencyKey('window=20;invalid;period=50'))
      .toEqual({ window: '20', period: '50' })
  })

  it('игнорирует пары без ключа', () => {
    expect(parseIdempotencyKey('=value;window=20'))
      .toEqual({ window: '20' })
  })

  it('обрезает пробелы вокруг ключа и значения', () => {
    expect(parseIdempotencyKey(' window = 20 ; period = 50 '))
      .toEqual({ window: '20', period: '50' })
  })
})

describe('formatMetricValue', () => {
  it('возвращает "—" для null', () => {
    expect(formatMetricValue(null, 'number')).toBe('—')
  })

  it('возвращает "—" для undefined', () => {
    expect(formatMetricValue(undefined, 'number')).toBe('—')
  })

  it('возвращает "—" для пустой строки', () => {
    expect(formatMetricValue('', 'number')).toBe('—')
  })

  describe('format: percent', () => {
    it('форматирует число как процент (доля → проценты)', () => {
      expect(formatMetricValue(0.05, 'percent')).toBe('5.00%')
    })

    it('форматирует 0 как 0.00%', () => {
      expect(formatMetricValue(0, 'percent')).toBe('0.00%')
    })

    it('форматирует отрицательное число', () => {
      expect(formatMetricValue(-0.1025, 'percent')).toBe('-10.25%')
    })
  })

  describe('format: number', () => {
    it('форматирует число с локалью', () => {
      expect(formatMetricValue(1000.5, 'number')).toBe('1 000,5')
    })

    it('форматирует 0', () => {
      expect(formatMetricValue(0, 'number')).toBe('0')
    })
  })

  describe('format: date', () => {
    it('извлекает дату из YYYY-MM-DD', () => {
      expect(formatMetricValue('2024-01-15', 'date')).toBe('2024-01-15')
    })

    it('извлекает дату из ISO строки', () => {
      expect(formatMetricValue('2024-01-15T10:30:00Z', 'date')).toBe('2024-01-15T10:30:00Z')
    })

    it('возвращает исходную строку если формат не распознан', () => {
      expect(formatMetricValue('not-a-date', 'date')).toBe('not-a-date')
    })
  })

  describe('format: string', () => {
    it('возвращает строку как есть', () => {
      expect(formatMetricValue('some text', 'string')).toBe('some text')
    })
  })

  it('возвращает строку если число невалидно', () => {
    expect(formatMetricValue('abc', 'number')).toBe('abc')
  })
})

describe('getNumericClass', () => {
  it('возвращает пустую строку для null', () => {
    expect(getNumericClass(null)).toBe('')
  })

  it('возвращает пустую строку для undefined', () => {
    expect(getNumericClass(undefined)).toBe('')
  })

  it('возвращает пустую строку для пустой строки', () => {
    expect(getNumericClass('')).toBe('')
  })

  it('возвращает "positive" для положительного числа', () => {
    expect(getNumericClass(10)).toBe('positive')
    expect(getNumericClass(0.01)).toBe('positive')
  })

  it('возвращает "negative" для отрицательного числа', () => {
    expect(getNumericClass(-10)).toBe('negative')
    expect(getNumericClass(-0.01)).toBe('negative')
  })

  it('возвращает пустую строку для нуля', () => {
    expect(getNumericClass(0)).toBe('')
  })

  it('возвращает пустую строку для невалидного числа', () => {
    expect(getNumericClass('abc')).toBe('')
  })

  it('работает со строковыми числами', () => {
    expect(getNumericClass('10')).toBe('positive')
    expect(getNumericClass('-5')).toBe('negative')
  })
})