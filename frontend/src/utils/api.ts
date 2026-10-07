import type { LabelFilterState } from '../types'
import { normalizeMetricRecord, type MetricRecord } from './metricContract'

/**
 * Форматирует даты в полный формат для отправки на бэк
 * (date_from/date_to → "YYYY-MM-DD 00:00:00 +0000 UTC")
 *
 * Идемпотентно: если дата уже отформатирована, не форматирует повторно.
 */
export function formatDatesForBackend(
  params: Record<string, (string | number | boolean)[]>,
): Record<string, (string | number | boolean)[]> {
  const DATE_SUFFIX = ' 00:00:00 +0000 UTC'
  const formatted: Record<string, (string | number | boolean)[]> = {}
  for (const [key, values] of Object.entries(params)) {
    if (key === 'date_from' || key === 'date_to') {
      formatted[key] = (values as string[]).map(d => {
        const cleanDate = d.endsWith(DATE_SUFFIX) ? d.slice(0, -DATE_SUFFIX.length) : d
        return `${cleanDate}${DATE_SUFFIX}`
      })
    } else {
      formatted[key] = values
    }
  }
  return formatted
}

/** Параметры для buildSearchParams */
export interface BuildSearchParamsOptions {
  limit?: number
}

/**
 * Строит URLSearchParams из LabelFilterState для API-запроса
 *
 * Включает: parameters (с форматированием дат), ts_name, execution_id, limit
 */
export function buildSearchParams(
  filter: LabelFilterState,
  options?: BuildSearchParamsOptions,
): URLSearchParams {
  const params = new URLSearchParams()

  if (filter.executionIDs && filter.executionIDs.length > 0) {
    filter.executionIDs.forEach(id => params.append('execution_id', id))
  }
  if (filter.tsName) {
    params.set('ts_name', filter.tsName)
  }
  if (Object.keys(filter.parameters).length > 0) {
    params.set('parameters', JSON.stringify(formatDatesForBackend(filter.parameters)))
  }
  if (options?.limit != null) {
    params.set('limit', String(options.limit))
  }

  return params
}

/**
 * Парсит data-поле отчёта.
 * Бэкенд может вернуть данные как JSON-строку или как уже распаршенный объект.
 */
export function parseReportData<T>(data: unknown): T | null {
  if (typeof data === 'string') {
    try {
      return JSON.parse(data) as T
    } catch {
      return null
    }
  }
  return data as T
}

export function normalizeReportMetrics(data: unknown): MetricRecord | null {
  const parsed = parseReportData<MetricRecord>(data)
  return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
    ? normalizeMetricRecord(parsed)
    : null
}
