import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { readFileSync } from 'node:fs'
import { ExecutionsPage } from './pages/ExecutionsPage'

const sharedMetricFixture = JSON.parse(readFileSync('../testdata/t67_report_contract.json', 'utf8')) as {
  expected: {
    profit_percent: number
    annual_return: number
    payoff_ratio: number | null
    avg_bars: number
    metrics_contract_version: string
    risk_free_rate: number
    calendar_source: string
    provenance_source: string
  }
}

afterEach(() => vi.unstubAllGlobals())

vi.mock('./components', () => ({
  MultiFilter: () => <div />,
  DealsModal: () => null,
  ConfigModal: () => null,
}))

vi.mock('./hooks', () => ({
  useLabels: () => ({ availableLabels: [], availableTradingSystems: [], labelValuesMap: {}, loading: false }),
  useFilterState: () => [{ parameters: {}, executionIDs: [] }, vi.fn()],
}))

vi.mock('./config', () => ({ config: { apiBaseUrl: 'http://contract.test' } }))

const contractExecution = {
  id: 'execution-canonical', ts_name: 'Canonical', from_date: '2024-01-01', to_date: '2024-01-31',
  total_deals: 2, profit_fraction: sharedMetricFixture.expected.profit_percent, profit_rel: 50, annual_return: sharedMetricFixture.expected.annual_return, avg_profit_percent: null,
  profit_factor: 2, max_drawdown: null,
}
const zeroExecution = {
  id: 'execution-zero', ts_name: 'Zero', from_date: '2024-02-01', to_date: '2024-02-29',
  total_deals: 0, profit_fraction: 0, annual_return: null, avg_profit_percent: 0,
}

function createWrapper() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}><MemoryRouter>{children}</MemoryRouter></QueryClientProvider>
  )
}

describe('frontend metric contract integration', () => {
  it('preserves fraction, null, zero, alias precedence, bars and metadata through hooks into real consumers', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/api/v1/executions')) {
        return new Response(JSON.stringify({ executions: [contractExecution, zeroExecution] }), { status: 200 })
      }
      if (url.includes('/api/v2/reports/general')) {
        return new Response(JSON.stringify({ reports: [{
          id: 'report-canonical', execution_id: 'execution-canonical', ts_name: 'Canonical',
          idempotency_key: '', profit_percent: sharedMetricFixture.expected.profit_percent, profit_fraction: null, profit_rel: 50,
          annual_return: sharedMetricFixture.expected.annual_return, payoff_ratio: sharedMetricFixture.expected.payoff_ratio, win_rate: 4,
          avg_bars: sharedMetricFixture.expected.avg_bars,
          metrics_contract_version: sharedMetricFixture.expected.metrics_contract_version,
          risk_free_rate: sharedMetricFixture.expected.risk_free_rate,
          metrics_context: { risk_free_rate: sharedMetricFixture.expected.risk_free_rate,
            calendar: { source: sharedMetricFixture.expected.calendar_source } },
          metrics_provenance: { 'general.profit_percent': { state: 'canonical', source: sharedMetricFixture.expected.provenance_source } },
          unavailable_reasons: {},
        }] }), { status: 200 })
      }
      throw new Error(`Unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)
    Object.defineProperty(globalThis, 'localStorage', {
      configurable: true,
      value: { getItem: () => null, setItem: vi.fn(), removeItem: vi.fn() },
    })

    render(<ExecutionsPage />, { wrapper: createWrapper() })
    fireEvent.click(screen.getByText('Найти прогоны'))

    await screen.findByText('Canonical')
    const canonicalRow = screen.getByText('Canonical').closest('tr') as HTMLElement
    const zeroRow = screen.getByText('Zero').closest('tr') as HTMLElement
    expect(within(canonicalRow).getAllByText('50.00%')).toHaveLength(2)
    expect(within(canonicalRow).getAllByText('—')).toHaveLength(2)
    expect(zeroRow.querySelectorAll('td')[5].textContent).toBe('0.00%')
    expect(zeroRow.querySelectorAll('td')[7].textContent).toBe('0.00%')

    fireEvent.click(within(canonicalRow).getByText('Общий отчёт'))
    expect(await screen.findByText('Общий отчёт: Canonical')).toBeInTheDocument()
    const modal = document.querySelector('.modal-content') as HTMLElement
    const profitRow = within(modal).getAllByText('Прибыль %')[0].closest('tr') as HTMLElement
    expect(within(profitRow).getByText('50.00%')).toBeInTheDocument()
    expect(modal.textContent).toContain(`Версия: ${sharedMetricFixture.expected.metrics_contract_version}`)
    expect(modal.textContent).toContain('Безрисковая ставка: 0.00%')

    const payoffRow = within(modal).getByText('Отношение среднего выигрыша к среднему убытку').closest('tr') as HTMLElement
    expect(within(payoffRow).getByText('—')).toBeInTheDocument()
    const barsRow = within(modal).getByText('Среднее число торговых дней').closest('tr') as HTMLElement
    expect(within(barsRow).getByText('1,5')).toBeInTheDocument()
  })
})
