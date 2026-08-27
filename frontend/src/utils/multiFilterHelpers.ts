/** Форматирование даты: убирает временную часть */
export function formatDate(dateStr: string): string {
  return dateStr.replace(/T.*$/, '').replace(/ \+0000 UTC$/, '').replace(/ \d{2}:\d{2}:\d{2}.*$/, '').trim()
}

/** Сортировка дат по убыванию. Возвращает форматированные даты + маппинг formatted→original */
export function sortDatesDesc(
  dates: string[],
): { formattedDates: string[]; dateOriginalMap: Record<string, string> } {
  const dateOriginalMap: Record<string, string> = {}

  const formattedDates = [...dates]
    .map(d => ({ original: d, formatted: formatDate(d) }))
    .sort((a, b) => b.formatted.localeCompare(a.formatted))
    .map(d => {
      dateOriginalMap[d.formatted] = d.original
      return d.formatted
    })

  return { formattedDates, dateOriginalMap }
}

type ParamValues = (string | number | boolean)[]

/**
 * Применяет maxLabels ТОЛЬКО к параметрам без значений (values.length === 0 —
 * это метки-оси куба). Параметры с конкретными значениями (булевые флаги
 * skip_*, метки с выбранными значениями) сохраняются всегда.
 */
export function limitLabelParameters(
  parameters: Record<string, ParamValues>,
  maxLabels?: number,
): Record<string, ParamValues> {
  if (maxLabels === undefined) return parameters
  const result: Record<string, ParamValues> = {}
  let emptyCount = 0
  for (const [key, values] of Object.entries(parameters)) {
    if (values.length > 0) {
      result[key] = values            // параметр с конкретными значениями — всегда сохраняем
    } else if (emptyCount < maxLabels) {
      result[key] = values            // параметр без значений (ось) — учитываем лимит
      emptyCount++
    }
    // лишние пустые (сверх лимита) — отбрасываем
  }
  return result
}
