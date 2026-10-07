import { describe, it, expect } from 'vitest'
import { calculatePercentile, getHeatmapColor, isHeatmapColorDark, computeHeatmap } from './heatmap'

describe('calculatePercentile', () => {
  it('возвращает 50 для пустого массива', () => {
    expect(calculatePercentile(5, [])).toBe(50)
  })

  it('возвращает 0 если значение меньше всех элементов', () => {
    expect(calculatePercentile(1, [5, 10, 15])).toBe(0)
  })

  it('возвращает 100 если значение больше всех элементов', () => {
    expect(calculatePercentile(100, [5, 10, 15])).toBe(100)
  })

  it('возвращает корректный перцентиль', () => {
    const sorted = [10, 20, 30, 40, 50]
    expect(calculatePercentile(30, sorted)).toBe(60) // 3/5 = 60%
  })

  it('возвращает 100 если значение точно соответствует последнему элементу', () => {
    const sorted = [10, 20, 30]
    expect(calculatePercentile(30, sorted)).toBe(100)
  })

  it('работает с одинаковыми значениями', () => {
    const sorted = [5, 5, 5, 5, 5]
    expect(calculatePercentile(5, sorted)).toBe(100)
  })
})

describe('getHeatmapColor', () => {
  const sorted = [10, 20, 30, 40, 50, 60, 70, 80, 90, 100]

  it('возвращает красный для перцентиля <= 10', () => {
    expect(getHeatmapColor(10, sorted)).toBe('#DC3545')
  })

  it('возвращает розовый для перцентиля 10-30', () => {
    expect(getHeatmapColor(25, sorted)).toBe('#E85D75')
  })

  it('возвращает белый для перцентиля 30-60', () => {
    expect(getHeatmapColor(50, sorted)).toBe('#FFFFFF')
  })

  it('возвращает светло-зелёный для перцентиля 60-90', () => {
    expect(getHeatmapColor(75, sorted)).toBe('#90EE90')
  })

  it('возвращает зелёный для перцентиля > 90', () => {
    expect(getHeatmapColor(100, sorted)).toBe('#28A745')
  })
})

describe('isHeatmapColorDark', () => {
  it('возвращает true для красного', () => {
    expect(isHeatmapColorDark('#DC3545')).toBe(true)
  })

  it('возвращает true для розового', () => {
    expect(isHeatmapColorDark('#E85D75')).toBe(true)
  })

  it('возвращает false для белого', () => {
    expect(isHeatmapColorDark('#FFFFFF')).toBe(false)
  })

  it('возвращает false для светло-зелёного', () => {
    expect(isHeatmapColorDark('#90EE90')).toBe(false)
  })

  it('возвращает false для зелёного', () => {
    expect(isHeatmapColorDark('#28A745')).toBe(false)
  })

  it('возвращает false для неизвестного цвета', () => {
    expect(isHeatmapColorDark('#000000')).toBe(false)
  })
})

describe('computeHeatmap', () => {
  const cubeData: Record<string, Record<string, Record<string, number>>> = {
    'z1': {
      'x1': { 'y1': 10, 'y2': 50 },
      'x2': { 'y1': 30, 'y2': 100 },
    },
    'z2': {
      'x1': { 'y1': 5, 'y2': 20 },
    },
  }

  describe('mode=layer', () => {
    it('использует глобальную шкалу для всех слоёв', () => {
      const result = computeHeatmap(cubeData, 'layer')
      // Все значения: 5,10,20,30,50,100
      // Перцентили: 5=16%, 10=33%, 20=50%, 30=66%, 50=83%, 100=100%
      // 5 (16% <=30)  → #E85D75 (розовый)
      // 10 (33% 30-60) → #FFFFFF (белый)
      // 20 (50% 30-60) → #FFFFFF
      // 30 (66% 60-90) → #90EE90 (светло-зелёный)
      // 50 (83% 60-90) → #90EE90
      // 100 (100%)     → #28A745 (зелёный)
      expect(result['z1']['x1']['y1']).toBe('#FFFFFF')  // 10
      expect(result['z1']['x1']['y2']).toBe('#90EE90')  // 50
      expect(result['z2']['x1']['y1']).toBe('#E85D75')  // 5
      expect(result['z2']['x1']['y2']).toBe('#FFFFFF')  // 20
    })
  })

  describe('mode=table', () => {
    it('использует шкалу per-table в пределах каждого слоя', () => {
      const result = computeHeatmap(cubeData, 'table')
      // Слой z1: значения 10,30,50,100
      // Перцентили: 10(25%) → #E85D75, 30(50%) → #FFFFFF, 50(75%) → #90EE90, 100(100%) → #28A745
      expect(result['z1']['x1']['y1']).toBe('#E85D75')  // 10 в z1
      expect(result['z1']['x1']['y2']).toBe('#90EE90')  // 50 в z1

      // Слой z2: значения 5,20
      // Перцентили: 5(50%) → #FFFFFF, 20(100%) → #28A745
      expect(result['z2']['x1']['y1']).toBe('#FFFFFF')  // 5 в z2
      expect(result['z2']['x1']['y2']).toBe('#28A745')  // 20 в z2
    })
  })

  it('возвращает пустой объект для пустых данных', () => {
    expect(computeHeatmap({}, 'layer')).toEqual({})
    expect(computeHeatmap({}, 'table')).toEqual({})
  })

  it('обрабатывает один слой с одной ячейкой', () => {
    const single: Record<string, Record<string, Record<string, number>>> = {
      'a': { 'b': { 'c': 42 } },
    }
    const result = computeHeatmap(single, 'layer')
    // Единственное значение — 100%
    expect(result['a']['b']['c']).toBe('#28A745')
  })

  it('исключает NULL из шкалы и не присваивает ему цвет', () => {
    const withUnknown = { z: { x: { known: 0.5, unknown: null } } }
    const result = computeHeatmap(withUnknown, 'table')
    expect(result.z.x.known).toBe('#28A745')
    expect(result.z.x).not.toHaveProperty('unknown')
  })
})
