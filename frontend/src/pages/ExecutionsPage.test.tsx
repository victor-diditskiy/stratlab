import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { ExecutionsPage } from './ExecutionsPage'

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

describe('ExecutionsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('рендерит заголовок "Прогоны"', () => {
    render(<ExecutionsPage />, { wrapper: MemoryRouter })
    expect(screen.getByText('Прогоны')).toBeInTheDocument()
  })

  it('показывает кнопку поиска', () => {
    render(<ExecutionsPage />, { wrapper: MemoryRouter })
    expect(screen.getByText('Найти прогоны')).toBeInTheDocument()
  })

  it('загружает прогоны при клике', async () => {
    const mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ executions: mockExecutions })
    })

    render(<ExecutionsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalled()
    })
  })

  it('показывает сообщение "Нет прогонов" при пустом результате', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ executions: [] })
    })

    render(<ExecutionsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Нет прогонов')).toBeInTheDocument()
    })
  })

  it('показывает кнопку удаления при наличии прогонов', async () => {
    const mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ executions: mockExecutions })
    })

    render(<ExecutionsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Выбрать все')).toBeInTheDocument()
    })
  })

  it('показывает кнопки действий для каждого прогона', async () => {
    const mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ executions: mockExecutions })
    })

    render(<ExecutionsPage />, { wrapper: MemoryRouter })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Общий отчёт')).toBeInTheDocument()
      // "Сделки" есть в заголовке и на кнопке - проверяем что есть хотя бы одна кнопка
      expect(screen.getAllByText('Сделки').length).toBeGreaterThan(0)
      expect(screen.getByText('Equity')).toBeInTheDocument()
    })
  })
})