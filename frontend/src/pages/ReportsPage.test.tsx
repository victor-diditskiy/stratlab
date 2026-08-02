import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { ReportsPage } from './ReportsPage'

// Мок fetch
const mockFetch = vi.fn()
global.fetch = mockFetch

// Мок хуков
vi.mock('../hooks', () => ({
  useLabels: () => ({
    availableLabels: ['label1', 'label2'],
    availableTradingSystems: ['TS1', 'TS2'],
    labelValuesMap: { label1: ['v1', 'v2'] },
    loading: false,
  }),
  useAbortController: () => [{}, null, vi.fn()],
}))

// Мок config
vi.mock('../config', () => ({
  config: { apiBaseUrl: 'http://localhost:3001' }
}))

describe('ReportsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('рендерит заголовок "Отчеты"', () => {
    render(<ReportsPage />, { wrapper: MemoryRouter })
    expect(screen.getByText('Отчеты')).toBeInTheDocument()
  })

  it('показывает кнопку поиска', () => {
    render(<ReportsPage />, { wrapper: MemoryRouter })
    expect(screen.getByText('Найти отчеты')).toBeInTheDocument()
  })

  it('показывает селект лимита', () => {
    render(<ReportsPage />, { wrapper: MemoryRouter })
    expect(screen.getByRole('combobox')).toBeInTheDocument()
  })

  it('загружает отчеты при клике на кнопку', async () => {
    const mockReports = [{
      id: '123',
      ts_name: 'Test TS',
      report_type: 'general',
      execution_id: 'exec-1',
      idempotency_key: 'window=20;period=50'
    }]

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: mockReports })
    })

    render(<ReportsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти отчеты')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalled()
    })
  })

  it('показывает сообщение "Нет отчетов" при пустом результате', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: [] })
    })

    render(<ReportsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти отчеты')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Нет отчетов')).toBeInTheDocument()
    })
  })

  it('показывает таблицу с отчетами', async () => {
    const mockReports = [{
      id: '123',
      ts_name: 'Test TS',
      report_type: 'general',
      execution_id: 'exec-1',
      idempotency_key: 'window=20'
    }]

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ reports: mockReports })
    })

    render(<ReportsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти отчеты')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Test TS')).toBeInTheDocument()
    })
  })

  it('показывает спиннер при загрузке', async () => {
    mockFetch.mockImplementation(() => new Promise(() => {})) // бесконечный промис

    render(<ReportsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти отчеты')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Поиск...')).toBeInTheDocument()
    })
  })
})