import type { MetricFormat } from './metrics'

// Parse idempotencyKey в формате key=value;key2=value2
export function parseIdempotencyKey(key: string): Record<string, string> {
  const result: Record<string, string> = {}
  if (!key) return result

  key.split(';').forEach(pair => {
    const idx = pair.indexOf('=')
    if (idx > 0) {
      const name = pair.substring(0, idx).trim()
      const value = pair.substring(idx + 1).trim()
      if (name && value) {
        result[name] = value
      }
    }
  })
  return result
}

// Форматировать значение метрики
export function formatMetricValue(value: unknown, format: MetricFormat | string): string {
  if (value === null || value === undefined || value === '') {
    return '—'
  }
  const num = Number(value)
  if (isNaN(num)) {
    return String(value)
  }
  if (format === 'date') {
    if (typeof value === 'string') {
      // Проверяем, содержит ли строка дату (YYYY-MM-DD или полная ISO)
      const dateMatch = value.match(/^(\d{4}-\d{2}-\d{2})/)
      if (dateMatch) {
        return dateMatch[1]
      }
    }
    return String(value)
  }
  if (format === 'string') {
    return String(value)
  }
  if (format === 'percent') {
    return `${(num * 100).toFixed(2)}%`
  }
  if (format === 'number') {
    return num.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
  }
  return String(value)
}

// Определить класс для значения метрики (положительное/отрицательное)
export function getNumericClass(value: unknown): string {
  if (value === null || value === undefined || value === '') {
    return ''
  }
  const num = Number(value)
  if (isNaN(num)) {
    return ''
  }
  if (num > 0) {
    return 'positive'
  }
  if (num < 0) {
    return 'negative'
  }
  return ''
}