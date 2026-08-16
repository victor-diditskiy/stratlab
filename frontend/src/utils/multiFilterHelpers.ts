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
