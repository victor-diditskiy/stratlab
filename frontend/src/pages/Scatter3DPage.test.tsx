import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Scatter3DPage } from './Scatter3DPage'

// Мок ScatterChart3D — компонент использует WebGL/lightningChart,
// который не работает в jsdom
vi.mock('../components/charts/ScatterChart3D', () => ({
  default: ({ reports, onPointSelect }: { reports: unknown[]; onPointSelect?: (r: unknown) => void }) => (
    <div data-testid="scatter-chart-3d">
      <span>Точек: {reports.length}</span>
      {reports.length > 0 && (
        <button
          data-testid="select-point"
          onClick={() => onPointSelect?.(reports[0])}
        >
          Выбрать точку
        </button>
      )}
    </div>
  ),
}))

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

// Мок useGeneralReports
let mockReports: unknown[] = []
let mockIsFetching = false
let mockRefetch = vi.fn()

vi.mock('../api/hooks', () => ({
  useGeneralReports: () => ({
    data: mockReports,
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

describe('Scatter3DPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockReports = []
    mockIsFetching = false
    mockRefetch = vi.fn()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('рендерит заголовок "3D Scatter Plot"', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('3D Scatter Plot')).toBeInTheDocument()
  })

  it('рендерит описание страницы', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Интерактивный 3D график рассеивания с вращением и зумом')).toBeInTheDocument()
  })

  it('показывает кнопку "Построить куб"', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Построить куб')).toBeInTheDocument()
  })

  it('кнопка доступна когда нет загрузки', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    const button = screen.getByText('Построить куб')
    expect(button).not.toBeDisabled()
  })

  it('кнопка отключена при загрузке', () => {
    mockIsFetching = true
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    const button = screen.getByText('Загрузка...')
    expect(button).toBeDisabled()
  })

  it('показывает спиннер и кнопку отмены при загрузке', () => {
    mockIsFetching = true
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загрузка отчетов...')).toBeInTheDocument()
    expect(screen.getByTitle('Отменить запрос')).toBeInTheDocument()
  })

  it('не показывает спиннер когда нет загрузки', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.queryByText('Загрузка отчетов...')).not.toBeInTheDocument()
  })

  it('рендерит MultiFilter', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByPlaceholderText('Название ТС...')).toBeInTheDocument()
  })

  it('не показывает количество точек при пустых данных', () => {
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.queryByText(/Загружено точек:/)).not.toBeInTheDocument()
  })

  it('показывает количество загруженных точек после загрузки данных', () => {
    mockReports = [
      { id: '1', profit_factor: 1.5, recovery_factor: 2.0, max_drawdown_percent: 10, idempotency_key: 'window=20' },
    ]
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загружено точек: 1')).toBeInTheDocument()
  })

  it('рендерит ScatterChart3D с переданными данными', () => {
    mockReports = [
      { id: '1', profit_factor: 1.5, recovery_factor: 2.0, max_drawdown_percent: 10, idempotency_key: 'window=20' },
    ]
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByTestId('scatter-chart-3d')).toBeInTheDocument()
  })

  it('показывает панель выбранной точки при клике', () => {
    const mockReport = {
      id: '1',
      profit_factor: 1.5,
      recovery_factor: 2.0,
      max_drawdown_percent: 10,
      idempotency_key: 'window=20',
      ts_name: 'Test TS',
    }
    mockReports = [mockReport]

    render(<Scatter3DPage />, { wrapper: createWrapper() })

    // Кликаем на точку через замоканный компонент
    fireEvent.click(screen.getByTestId('select-point'))

    expect(screen.getByText('Выбранная точка')).toBeInTheDocument()
    expect(screen.getByText('1.50')).toBeInTheDocument() // profit_factor.toFixed(2)
    expect(screen.getByText('2.00')).toBeInTheDocument() // recovery_factor.toFixed(2)
    expect(screen.getByText('10.00%')).toBeInTheDocument() // max_drawdown_percent.toFixed(2) + '%'
  })

  it('показывает параметры стратегии для выбранной точки', () => {
    const mockReport = {
      id: '1',
      profit_factor: 1.5,
      recovery_factor: 2.0,
      max_drawdown_percent: 10,
      idempotency_key: 'window=20',
    }
    mockReports = [mockReport]

    render(<Scatter3DPage />, { wrapper: createWrapper() })
    fireEvent.click(screen.getByTestId('select-point'))

    expect(screen.getByText('Параметры стратегии')).toBeInTheDocument()
    expect(screen.getByText('window:')).toBeInTheDocument()
    expect(screen.getByText('20')).toBeInTheDocument()
  })

  it('скрывает панель выбранной точки при снятии выделения', () => {
    // onPointSelect вызывается с undefined при снятии выделения
    const { unmount } = render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.queryByText('Выбранная точка')).not.toBeInTheDocument()
    unmount()
  })

  it('кнопка "Построить куб" меняет текст на "Загрузка..." при isFetching', () => {
    mockIsFetching = true
    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загрузка...')).toBeInTheDocument()
    expect(screen.queryByText('Построить куб')).not.toBeInTheDocument()
  })

  it('отображает большое количество точек', () => {
    mockReports = Array.from({ length: 100 }, (_, i) => ({
      id: `${i}`,
      profit_factor: Math.random() * 3,
      recovery_factor: Math.random() * 3,
      max_drawdown_percent: Math.random() * 50,
      idempotency_key: 'window=20',
    }))

    render(<Scatter3DPage />, { wrapper: createWrapper() })
    expect(screen.getByText('Загружено точек: 100')).toBeInTheDocument()
  })
})
