import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { ComparisonPage } from './ComparisonPage'

vi.mock('../components', () => ({
  MultiFilter: () => <div />,
  ConfigModal: () => null,
}))

vi.mock('../hooks', () => ({
  useLabels: () => ({ availableLabels: [], availableTradingSystems: [], labelValuesMap: {}, loading: false }),
  useFilterState: () => [{ parameters: {}, executionIDs: [] }, vi.fn()],
}))

vi.mock('../api/hooks', () => ({
  useGeneralReports: () => ({ data: [{
    id: 'report-1',
    ts_name: 'Synthetic',
    idempotency_key: '',
    profit_percent: 0,
    annual_return: null,
  }], isFetching: false }),
}))

vi.mock('../modules/ReportComparisonModule', () => ({
  useComparisonReportIds: () => [[], vi.fn()],
  removeFromComparison: vi.fn(),
}))

function createWrapper() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}><MemoryRouter>{children}</MemoryRouter></QueryClientProvider>
  )
}

describe('ComparisonPage', () => {
  it('displays zero percent and unknown percent without conflating them', () => {
    Object.defineProperty(globalThis, 'localStorage', {
      configurable: true,
      value: { getItem: () => null, setItem: vi.fn(), removeItem: vi.fn() },
    })
    render(<ComparisonPage />, { wrapper: createWrapper() })
    fireEvent.click(screen.getByText('Найти отчеты'))

    const profitRow = screen.getByText('Прибыль %').closest('tr')
    const annualReturnRow = screen.getByText('Годовая доходность').closest('tr')
    expect(within(profitRow!).getByText('0.00%')).toBeInTheDocument()
    expect(within(annualReturnRow!).getByText('—')).toBeInTheDocument()
  })
})
