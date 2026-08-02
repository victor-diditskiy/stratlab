import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { useLabels } from './useLabels'

// Мок для fetch
const mockFetch = vi.fn()
global.fetch = mockFetch

describe('useLabels', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('загружает данные при монтировании', async () => {
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ labels: [{ name: 'label1' }, { name: 'label2' }] }),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ trading_systems: ['ts1', 'ts2'] }),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ labels: [{ label: 'window', values: ['10', '20'] }] }),
    })

    const { result } = renderHook(() => useLabels())

    // Изначально loading = true
    expect(result.current.loading).toBe(true)

    // Ждём загрузки
    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.availableLabels).toEqual(['label1', 'label2'])
    expect(result.current.availableTradingSystems).toEqual(['ts1', 'ts2'])
    expect(result.current.labelValuesMap).toEqual({ window: ['10', '20'] })
  })

  it('устанавливает пустые массивы при ошибке', async () => {
    mockFetch.mockRejectedValueOnce(new Error('Network error'))

    const { result } = renderHook(() => useLabels())

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.availableLabels).toEqual([])
    expect(result.current.availableTradingSystems).toEqual([])
    expect(result.current.labelValuesMap).toEqual({})
  })

  it('корректно обрабатывает пустой ответ', async () => {
    mockFetch.mockResolvedValueOnce({
      json: async () => ({}),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({}),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({}),
    })

    const { result } = renderHook(() => useLabels())

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.availableLabels).toEqual([])
    expect(result.current.availableTradingSystems).toEqual([])
    expect(result.current.labelValuesMap).toEqual({})
  })

  it('делает 3 запроса к API', async () => {
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ labels: [] }),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ trading_systems: [] }),
    })
    mockFetch.mockResolvedValueOnce({
      json: async () => ({ labels: [] }),
    })

    renderHook(() => useLabels())

    await waitFor(() => {})

    expect(mockFetch).toHaveBeenCalledTimes(3)
  })
})