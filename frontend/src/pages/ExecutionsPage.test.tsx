import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { ExecutionsPage } from './ExecutionsPage'

// Мок хуков
vi.mock('../hooks', () => ({
  useLabels: () => ({
    availableLabels: ['label1', 'label2'],
    availableTradingSystems: ['TS1', 'TS2'],
    labelValuesMap: { label1: ['v1', 'v2'] },
    loading: false,
  }),
  useFilterState: () => [{ parameters: {}, executionIDs: [] }, vi.fn()],
  useLabelAutocomplete: () => ({
    labelSearch: '',
    selectedLabel: '',
    showLabelDropdown: false,
    showLabelValueDropdown: false,
    labelValue: '',
    filteredLabelValues: [],
    selectedValues: new Set(),
    isLabelAddDisabled: true,
    setShowLabelDropdown: vi.fn(),
    setShowLabelValueDropdown: vi.fn(),
    setLabelValue: vi.fn(),
    handleLabelSearchChange: vi.fn(),
    handleSelectLabel: vi.fn(),
    handleToggleLabelValue: vi.fn(),
    resetLabelState: vi.fn(),
  }),
  useDateMultiselect: () => ({
    searchValue: '',
    showDropdown: false,
    selectedDates: new Set(),
    filteredDates: [],
    onSearchChange: vi.fn(),
    onShowDropdown: vi.fn(),
    onSelectDate: vi.fn(),
    onApply: vi.fn(),
  }),
  useTsAutocomplete: () => ({
    showTsDropdown: false,
    tsSearch: '',
    setShowTsDropdown: vi.fn(),
    setTsSearch: vi.fn(),
    handleSelectTS: vi.fn(),
    handleRemoveTS: vi.fn(),
  }),
  useExecutionId: () => ({
    executionIDSearch: '',
    setExecutionIDSearch: vi.fn(),
    handleRemoveExecutionID: vi.fn(),
  }),
  useSavedFilters: () => ({
    saveName: '',
    setSaveName: vi.fn(),
    editingFilterId: null,
    editingFilterName: '',
    setEditingFilterName: vi.fn(),
    showSaveModal: false,
    setShowSaveModal: vi.fn(),
    showSavedDropdown: false,
    setShowSavedDropdown: vi.fn(),
    expandedFilters: new Set(),
    allSavedFilters: [],
    toggleFilterExpand: vi.fn(),
    handleSaveNewFilter: vi.fn(),
    handleStartEdit: vi.fn(),
    handleSaveEdit: vi.fn(),
    handleCancelEdit: vi.fn(),
    handleDeleteFilter: vi.fn(),
  }),
  useEnterHandler: vi.fn(),
}))

// Мок API-хуков
const mockRefetch = vi.fn()
let mockExecutions: unknown[] = []
let mockIsFetching = false
let mockGeneralReportData: unknown = null
let mockGeneralReportLoading = false
let mockCapitalReportData: unknown = null
let mockCapitalReportLoading = false
const mockDeleteMutate = vi.fn()
let mockDeleteIsPending = false

vi.mock('../api/hooks', () => ({
  useExecutions: () => ({
    data: mockExecutions,
    isFetching: mockIsFetching,
    refetch: mockRefetch,
  }),
  useReportByExecution: () => ({
    data: mockGeneralReportData,
    isFetching: mockGeneralReportLoading,
  }),
  useCapitalReport: () => ({
    data: mockCapitalReportData,
    isFetching: mockCapitalReportLoading,
  }),
  useDeleteExecutions: () => ({
    mutate: mockDeleteMutate,
    isPending: mockDeleteIsPending,
  }),
  useScenarioFilters: () => ({ data: [], isFetching: false }),
}))

// Мок config
vi.mock('../config', () => ({
  config: { apiBaseUrl: 'http://localhost:3001' }
}))

function createWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: ReactNode }) =>
    <QueryClientProvider client={qc}><MemoryRouter>{children}</MemoryRouter></QueryClientProvider>
}

describe('ExecutionsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockExecutions = []
    mockIsFetching = false
    mockGeneralReportData = null
    mockGeneralReportLoading = false
    mockCapitalReportData = null
    mockCapitalReportLoading = false
    mockDeleteIsPending = false
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('рендерит заголовок "Прогоны"', () => {
    render(<ExecutionsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Прогоны')).toBeInTheDocument()
  })

  it('показывает кнопку поиска', () => {
    render(<ExecutionsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Найти прогоны')).toBeInTheDocument()
  })

  it('загружает прогоны при клике', async () => {
    mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    render(<ExecutionsPage />, { wrapper: createWrapper() })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Test TS')).toBeInTheDocument()
    })
  })

  it('показывает сообщение "Нет прогонов" при пустом результате', () => {
    render(<ExecutionsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Нет прогонов')).toBeInTheDocument()
  })

  it('показывает кнопку удаления при наличии прогонов', async () => {
    mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    render(<ExecutionsPage />, { wrapper: createWrapper() })

    const searchButton = screen.getByText('Найти прогоны')
    fireEvent.click(searchButton)

    await waitFor(() => {
      expect(screen.getByText('Выбрать все')).toBeInTheDocument()
    })
  })

  it('показывает кнопки действий для каждого прогона', async () => {
    mockExecutions = [{
      id: 'exec-1',
      ts_name: 'Test TS',
      from_date: '2024-01-01',
      to_date: '2024-12-31',
      total_deals: 100,
      profit_rel: 10.5
    }]

    render(<ExecutionsPage />, { wrapper: createWrapper() })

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
