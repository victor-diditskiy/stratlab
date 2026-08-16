import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { ReportsPage } from './ReportsPage'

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

// Мок useReports
const mockRefetch = vi.fn()
let mockData: unknown[] = []
let mockIsFetching = false
vi.mock('../api/hooks', () => ({
  useReports: () => ({
    data: mockData,
    isFetching: mockIsFetching,
    refetch: mockRefetch,
  }),
  queryKeys: { reports: (p: string) => ['reports', p] },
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

describe('ReportsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockData = []
    mockIsFetching = false
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('рендерит заголовок "Отчеты"', () => {
    render(<ReportsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Отчеты')).toBeInTheDocument()
  })

  it('показывает кнопку поиска', () => {
    render(<ReportsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Найти отчеты')).toBeInTheDocument()
  })

  it('показывает селект лимита', () => {
    render(<ReportsPage />, { wrapper: createWrapper() })
    expect(screen.getByRole('combobox')).toBeInTheDocument()
  })

  it('показывает сообщение "Нет отчетов" при пустом результате', () => {
    render(<ReportsPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Нет отчетов')).toBeInTheDocument()
  })

  it('показывает таблицу с отчетами', () => {
    mockData = [{
      id: '123',
      ts_name: 'Test TS',
      report_type: 'general',
      execution_id: 'exec-1',
      idempotency_key: 'window=20',
    }]

    render(<ReportsPage />, { wrapper: createWrapper() })

    expect(screen.getByText('Test TS')).toBeInTheDocument()
  })

  it('показывает спиннер при загрузке', async () => {
    mockIsFetching = true

    render(<ReportsPage />, { wrapper: createWrapper() })

    expect(screen.getByText('Загрузка отчетов...')).toBeInTheDocument()
  })
})
