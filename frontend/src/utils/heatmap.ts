// Расчёт перцентиля для тепловой карты
export function calculatePercentile(value: number, sortedValues: number[]): number {
  if (sortedValues.length === 0) return 50

  // Если значение больше максимального
  const max = sortedValues[sortedValues.length - 1]
  if (value > max) return 100

  // Если значение равно максимальному
  if (value === max) return 100

  // Иначе: считаем сколько элементов <= value
  const count = sortedValues.filter(v => v <= value).length
  return (count / sortedValues.length) * 100
}

// Получить цвет для тепловой карты на основе перцентиля
export function getHeatmapColor(value: number, sortedValues: number[]): string {
  const percentile = calculatePercentile(value, sortedValues)
  if (percentile <= 10) return '#DC3545'  // красный
  if (percentile <= 30) return '#E85D75' // розовый
  if (percentile <= 60) return '#FFFFFF' // нейтральный
  if (percentile <= 90) return '#90EE90' // светло-зелёный
  return '#28A745'                        // зелёный
}

// Проверить, является ли цвет тёмным (для выбора цвета текста)
export function isHeatmapColorDark(color: string): boolean {
  // Тёмные цвета - красный и розовый
  return color === '#DC3545' || color === '#E85D75'
}

// Цвета для heatmap (экспорт для возможного переиспользования)
export const HEATMAP_COLORS = {
  worst: '#DC3545',
  bad: '#E85D75',
  neutral: '#FFFFFF',
  good: '#90EE90',
  best: '#28A745',
} as const

// Рассчитать тепловую карту для куба данных
export function computeHeatmap(
  data: Record<string, Record<string, Record<string, number | null>>>,
  mode: 'layer' | 'table'
): Record<string, Record<string, Record<string, string>>> {
  const heatmap: Record<string, Record<string, Record<string, string>>> = {}

  for (const [layerValue, colData] of Object.entries(data)) {
    // Собираем значения для шкалы цветов
    const allValues: number[] = []
    if (mode === 'layer') {
      // Глобальная шкала: все значения из всех слоёв
      for (const [, xyData] of Object.entries(data)) {
        for (const [, yData] of Object.entries(xyData)) {
          for (const [, value] of Object.entries(yData)) {
            if (value != null && Number.isFinite(value)) allValues.push(value)
          }
        }
      }
    } else {
      // Per-table шкала: значения только из текущего слоя
      for (const [, yData] of Object.entries(colData)) {
        for (const [, value] of Object.entries(yData)) {
          if (value != null && Number.isFinite(value)) allValues.push(value)
        }
      }
    }

    if (allValues.length === 0) continue
    allValues.sort((a, b) => a - b)

    heatmap[layerValue] = {}
    for (const [colValue, rowData] of Object.entries(colData)) {
      heatmap[layerValue][colValue] = {}
      for (const [rowValue, value] of Object.entries(rowData)) {
        if (value == null || !Number.isFinite(value)) continue
        heatmap[layerValue][colValue][rowValue] = getHeatmapColor(value, allValues)
      }
    }
  }

  return heatmap
}
