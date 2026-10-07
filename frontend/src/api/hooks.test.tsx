import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import {
  useGeneralReports,
  useReports,
  useExecutions,
  useReportByExecution,
  useCapitalReport,
  useDeleteExecutions,
  queryKeys,
} from './hooks'

// Мок fetch
const mockFetch = vi.fn()
global.fetch = mockFetch

// Мок config
vi.mock('../config', () => ({
  config: { apiBaseUrl: 'http://localhost:3001' },
}))

function createWrapper() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return ({ children }: { children: ReactNode }) =>
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
}

beforeEach(() => {
  vi.clearAllMocks()
})

// ───────── queryKeys ─────────

describe('queryKeys', () => {
  it('reports формирует правильный ключ', () => {
    expect(queryKeys.reports('abc')).toEqual(['reports', 'abc'])
  })

  it('executions формирует правильный ключ', () => {
    expect(queryKeys.executions('p=1')).toEqual(['executions', 'p=1'])
  })

  it('reportByExecution формирует правильный ключ', () => {
    expect(queryKeys.reportByExecution('id-1')).toEqual(['reports', 'by-execution', 'id-1'])
  })

  it('health — статический ключ', () => {
    expect(queryKeys.health).toEqual(['health'])
  })
})

// ───────── useGeneralReports ─────────

describe('useGeneralReports', () => {
  it('возвращает reports при успешном ответе', async () => {
    const reports = [{ id: '1', profit_percent: 10 }]
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports }),
    })

    const { result } = renderHook(() => useGeneralReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual(reports)
  })

  it('возвращает пустой массив при пустом ответе', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({}),
    })

    const { result } = renderHook(() => useGeneralReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual([])
  })

  it('пробрасывает ApiError при HTTP-ошибке', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 500,
      text: async () => 'Internal Server Error',
    })

    const { result } = renderHook(() => useGeneralReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(result.current.error).toBeDefined()
  })

  it('не делает запрос при пустой строке', () => {
    renderHook(() => useGeneralReports(''), { wrapper: createWrapper() })
    expect(mockFetch).not.toHaveBeenCalled()
  })

  it('передаёт signal из AbortSignal', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: [] }),
    })

    const { result } = renderHook(() => useGeneralReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    const callArgs = mockFetch.mock.calls[0]
    expect(callArgs[0]).toContain('/api/v2/reports/general')
    expect(callArgs[1].signal).toBeDefined()
  })
})

// ───────── useReports ─────────

describe('useReports', () => {
  it('возвращает reports при успешном ответе', async () => {
    const r = [{ id: '1', report_type: 'general' }]
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: r }),
    })

    const { result } = renderHook(() => useReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual(r)
  })

  it('пробрасывает ApiError при HTTP-ошибке', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 400,
      text: async () => 'Bad Request',
    })

    const { result } = renderHook(() => useReports('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isError).toBe(true))
  })

  it('не делает запрос при пустой строке', () => {
    renderHook(() => useReports(''), { wrapper: createWrapper() })
    expect(mockFetch).not.toHaveBeenCalled()
  })
})

// ───────── useExecutions ─────────

describe('useExecutions', () => {
  it('возвращает executions при успешном ответе', async () => {
    const executions = [{ id: 'exec-1', ts_name: 'TS1', profit_rel: 5 }]
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ executions }),
    })

    const { result } = renderHook(() => useExecutions('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual([{ ...executions[0], profit_fraction: 0.05 }])
  })

  it('возвращает пустой массив при пустом ответе', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({}),
    })

    const { result } = renderHook(() => useExecutions('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual([])
  })

  it('пробрасывает ошибку при HTTP-ошибке', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 500,
      text: async () => 'Error',
    })

    const { result } = renderHook(() => useExecutions('limit=10'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isError).toBe(true))
  })

  it('не делает запрос при пустой строке', () => {
    renderHook(() => useExecutions(''), { wrapper: createWrapper() })
    expect(mockFetch).not.toHaveBeenCalled()
  })
})

// ───────── useReportByExecution ─────────

describe('useReportByExecution', () => {
  it('не делает запрос при null', () => {
    renderHook(() => useReportByExecution(null), { wrapper: createWrapper() })
    expect(mockFetch).not.toHaveBeenCalled()
  })

  it('делает запрос при переданном ID', async () => {
    const report = { id: 'r-1', profit_percent: 15 }
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: [report] }),
    })

    const { result } = renderHook(() => useReportByExecution('exec-1'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual(report)
    const callArgs = mockFetch.mock.calls[0]
    expect(callArgs[0]).toContain('execution_id=exec-1')
  })

  it('возвращает null если отчёт не найден', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: [] }),
    })

    const { result } = renderHook(() => useReportByExecution('exec-1'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toBeNull()
  })
})

// ───────── useCapitalReport ─────────

describe('useCapitalReport', () => {
  it('не делает запрос при null', () => {
    renderHook(() => useCapitalReport(null), { wrapper: createWrapper() })
    expect(mockFetch).not.toHaveBeenCalled()
  })

  it('находит capital report и парсит data', async () => {
    const capitalData = { capital_curve: [{ date: '2024-01-01', capital: 100 }] }
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        reports: [
          { id: 'r-1', report_type: 'general' },
          { id: 'r-2', report_type: 'capital', data: JSON.stringify(capitalData) },
        ],
      }),
    })

    const { result } = renderHook(() => useCapitalReport('exec-1'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toEqual(capitalData)
  })

  it('возвращает null если capital report не найден', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        reports: [{ id: 'r-1', report_type: 'general' }],
      }),
    })

    const { result } = renderHook(() => useCapitalReport('exec-1'), { wrapper: createWrapper() })

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data).toBeNull()
  })
})

// ───────── useDeleteExecutions ─────────

describe('useDeleteExecutions', () => {
  it('вызывает DELETE с правильным телом', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ deleted_count: 2 }),
    })

    const { result } = renderHook(() => useDeleteExecutions(), { wrapper: createWrapper() })
    result.current.mutate(['id-1', 'id-2'])

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(mockFetch).toHaveBeenCalledTimes(1)
    const callArgs = mockFetch.mock.calls[0]
    expect(callArgs[1].method).toBe('DELETE')
    expect(callArgs[1].body).toBe(JSON.stringify({ ids: ['id-1', 'id-2'] }))
  })

  it('возвращает deleted_count', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ deleted_count: 2 }),
    })

    const { result } = renderHook(() => useDeleteExecutions(), { wrapper: createWrapper() })
    result.current.mutate(['id-1'])

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(result.current.data?.deleted_count).toBe(2)
  })

  it('пробрасывает ошибку при неудачном DELETE', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 400,
      text: async () => 'Bad Request',
    })

    const { result } = renderHook(() => useDeleteExecutions(), { wrapper: createWrapper() })
    result.current.mutate(['id-1'])

    await waitFor(() => expect(result.current.isError).toBe(true))
  })
})
