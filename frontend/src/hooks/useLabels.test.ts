import React from 'react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useLabels } from './useLabels'

// Мок для fetch
const mockFetch = vi.fn()
global.fetch = mockFetch

function mockOkResponse(data: unknown) {
  return { ok: true, status: 200, json: async () => data }
}

function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return ({ children }: { children: React.ReactNode }) =>
    React.createElement(QueryClientProvider, { client: queryClient }, children)
}

describe('useLabels', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('загружает данные при монтировании', async () => {
    mockFetch.mockResolvedValueOnce(mockOkResponse({ labels: [{ name: 'label1' }, { name: 'label2' }] }))
    mockFetch.mockResolvedValueOnce(mockOkResponse({ trading_systems: ['ts1', 'ts2'] }))
    mockFetch.mockResolvedValueOnce(mockOkResponse({ labels: [{ label: 'window', values: ['10', '20'] }] }))

    const { result } = renderHook(() => useLabels(), { wrapper: createWrapper() })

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

    const { result } = renderHook(() => useLabels(), { wrapper: createWrapper() })

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.availableLabels).toEqual([])
    expect(result.current.availableTradingSystems).toEqual([])
    expect(result.current.labelValuesMap).toEqual({})
  })

  it('корректно обрабатывает пустой ответ', async () => {
    mockFetch.mockResolvedValueOnce(mockOkResponse({}))
    mockFetch.mockResolvedValueOnce(mockOkResponse({}))
    mockFetch.mockResolvedValueOnce(mockOkResponse({}))

    const { result } = renderHook(() => useLabels(), { wrapper: createWrapper() })

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.availableLabels).toEqual([])
    expect(result.current.availableTradingSystems).toEqual([])
    expect(result.current.labelValuesMap).toEqual({})
  })

  it('делает 3 запроса к API', async () => {
    mockFetch.mockResolvedValueOnce(mockOkResponse({ labels: [] }))
    mockFetch.mockResolvedValueOnce(mockOkResponse({ trading_systems: [] }))
    mockFetch.mockResolvedValueOnce(mockOkResponse({ labels: [] }))

    renderHook(() => useLabels(), { wrapper: createWrapper() })

    await waitFor(() => {})

    expect(mockFetch).toHaveBeenCalledTimes(3)
  })
})