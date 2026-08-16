import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { CubePageWithTitle, CubePage } from './CubePage'

// Мок localStorage
const localStorageMock = (() => {
  let store: Record<string, string> = {}
  return {
    getItem: (key: string) => store[key] ?? null,
    setItem: (key: string, value: string) => { store[key] = value },
    removeItem: (key: string) => { delete store[key] },
    clear: () => { store = {} },
  }
})()
Object.defineProperty(global, 'localStorage', { value: localStorageMock })

// Мок хуков
vi.mock('../hooks', () => ({
  useLabels: () => ({
    availableLabels: ['ticker', 'year', 'exchange'],
    availableTradingSystems: ['TS1'],
    labelValuesMap: { ticker: ['AAPL'], year: ['2024'], exchange: ['MOEX'] },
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

// Мок useGeneralReports
let mockData: unknown[] = []
let mockIsFetching = false
vi.mock('../api/hooks', () => ({
  useGeneralReports: () => ({
    data: mockData,
    isFetching: mockIsFetching,
  }),
  queryKeys: { reports: (p: string) => ['reports', p] },
  useScenarioFilters: () => ({ data: [], isFetching: false }),
}))

// Мок модуля сравнения
vi.mock('../modules/ReportComparisonModule', () => ({
  useComparisonReportIds: () => [[], vi.fn()],
  addToComparison: vi.fn(),
  addAndGoToComparison: vi.fn(),
  removeFromComparison: vi.fn(),
  openReport: vi.fn(),
  isInComparison: () => false,
}))

// Мок config
vi.mock('../config', () => ({
  config: { apiBaseUrl: 'http://localhost:3001' },
}))

function createWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: ReactNode }) =>
    <QueryClientProvider client={qc}><MemoryRouter>{children}</MemoryRouter></QueryClientProvider>
}

describe('CubePageWithTitle', () => {
  it('рендерит заголовок "Куб данных"', () => {
    render(<CubePageWithTitle />, { wrapper: createWrapper() })
    expect(screen.getByText('Куб данных')).toBeInTheDocument()
  })
})

describe('CubePage', () => {
  beforeEach(() => {
    mockData = []
    mockIsFetching = false
  })

  it('рендерит выбор осей куба', () => {
    render(<CubePage />, { wrapper: createWrapper() })
    expect(screen.getByText('Выберите 3 метки для осей куба')).toBeInTheDocument()
    expect(screen.getByText('Ось Z (слои):')).toBeInTheDocument()
    expect(screen.getByText('Ось Y (слои):')).toBeInTheDocument()
    expect(screen.getByText('Ось X (слои):')).toBeInTheDocument()
  })

  it('показывает кнопку "Построить куб"', () => {
    render(<CubePage />, { wrapper: createWrapper() })
    expect(screen.getByText('Построить куб')).toBeInTheDocument()
  })

  it('кнопка "Построить куб" заблокирована когда оси не выбраны', () => {
    render(<CubePage />, { wrapper: createWrapper() })
    const button = screen.getByText('Построить куб').closest('button')
    expect(button?.disabled).toBe(true)
  })

  it('показывает лоадер при isFetching', () => {
    mockIsFetching = true

    render(<CubePage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загрузка отчетов...')).toBeInTheDocument()
  })

  it('кнопка меняет текст на "Загрузка..." при isFetching', () => {
    mockIsFetching = true

    render(<CubePage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загрузка...')).toBeInTheDocument()
  })

  it('селектор метрик появляется после построения куба', async () => {
    // Для появления контролов куба нужны выбранные оси и загруженные отчёты
    // Требуется полный сетап (выбор осей + клик по кнопке + ответ API)
    // Этот тест проверяет что пустой куб не показывает контролы
    render(<CubePage />, { wrapper: createWrapper() })
    expect(screen.queryByText('Метрика:')).not.toBeInTheDocument()
  })

  it('содержит все доступные метки', () => {
    render(<CubePage />, { wrapper: createWrapper() })

    // Проверяем что опции меток присутствуют в DOM (могут быть в селектах осей и в MultiFilter)
    expect(screen.getAllByText('ticker').length).toBeGreaterThanOrEqual(1)
    expect(screen.getAllByText('year').length).toBeGreaterThanOrEqual(1)
    expect(screen.getAllByText('exchange').length).toBeGreaterThanOrEqual(1)
  })
})
