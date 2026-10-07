import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { GeneralReportModal } from './GeneralReportModal'
import type { GeneralReportItem } from '../../types'

const mockReport: GeneralReportItem = {
  id: 'test-id',
  execution_id: 'exec-1',
  ts_name: 'TestStrategy',
  idempotency_key: 'key-1',
  created_at: '2024-01-01',
  total_profit: 15000,
  total_commission: 500,
  total_commission_percent: 0.005,
  total_slippage: 200,
  total_slippage_percent: 0.002,
  profit_percent: 0.155,
  total_mfe: 20000,
  total_mae: 5000,
  total_mfe_percent: 0.2,
  total_mae_percent: 0.05,
  annual_return: 0.1825,
  monthly_return: 0.0152,
  deal_count: 100,
  avg_profit: 150,
  avg_profit_percent: 0.015,
  win_count: 60,
  win_percent: 0.6,
  total_win_profit: 25000,
  avg_win_profit: 416.67,
  avg_win_percent: 0.0417,
  max_consecutive_wins: 8,
  lose_count: 40,
  lose_percent: 0.4,
  total_loss: 10000,
  avg_loss: 250,
  avg_loss_percent: 0.025,
  max_consecutive_losses: 5,
  max_drawdown: 3000,
  max_drawdown_percent: 0.03,
  max_drawdown_period_days: 15,
  max_drawdown_period_start: '2024-06-01',
  max_drawdown_period_end: '2024-06-15',
  fixed_max_drawdown: 2500,
  fixed_max_drawdown_percent: 0.025,
  profit_factor: 2.5,
  recovery_factor: 5,
  fixed_recovery_factor: 6,
  win_rate: 0.6,
  payoff_ratio: 2.5,
  sharpe_ratio: 1.5,
  sortino_ratio: 2.0,
  win_loss_ratio: 1.5,
  max_win_to_avg_win: 2.0,
  calmar_ratio: 1.2,
  avg_mfe: 200,
  avg_mae: 50,
  consecutive_loss_drag: 0.1,
  std_dev: 0.05,
  std_negative_dev: 0.03,
  semideviation: 0.02,
  upside_semideviation: 0.04,
  downside_semideviation: 0.02,
  deviation_stability: 1.1,
  avg_bars: 1.5,
  median_bars: 1.5,
  break_even_count: 0,
  break_even_percent: 0,
}

describe('GeneralReportModal', () => {
  it('renders all metric sections', () => {
    const onClose = vi.fn()
    render(<GeneralReportModal report={mockReport} onClose={onClose} />)

    expect(screen.getByText('Ключевые метрики')).toBeDefined()
    expect(screen.getByText('Базовые метрики')).toBeDefined()
    expect(screen.getByText('Доходность')).toBeDefined()
    expect(screen.getByText('Сделки')).toBeDefined()
    expect(screen.getByText('Выигрышные сделки')).toBeDefined()
    expect(screen.getByText('Убыточные сделки')).toBeDefined()
    expect(screen.getByText('Риск-метрики')).toBeDefined()
  })

  it('renders profit with correct formatting', () => {
    const onClose = vi.fn()
    render(<GeneralReportModal report={mockReport} onClose={onClose} />)

    // total_profit = 15000 -> "15 000"
    expect(screen.getByText(/15\s*000/)).toBeDefined()
  })

  it('renders percentages with correct format', () => {
    const onClose = vi.fn()
    render(<GeneralReportModal report={mockReport} onClose={onClose} />)

    // profit_percent = 15.5% -> "15.50%" (appears in multiple sections)
    expect(screen.getAllByText('15.50%').length).toBeGreaterThan(0)
    // unique percentage like monthly_return = 1.52%
    expect(screen.getByText('1.52%')).toBeDefined()
  })

  it('closes on overlay click', () => {
    const onClose = vi.fn()
    render(<GeneralReportModal report={mockReport} onClose={onClose} />)

    const overlay = document.querySelector('.modal-overlay')
    if (overlay) {
      fireEvent.click(overlay)
    }

    expect(onClose).toHaveBeenCalled()
  })

  it('handles empty max_drawdown_period dates', () => {
    const onClose = vi.fn()
    const reportWithEmptyDates: GeneralReportItem = {
      ...mockReport,
      max_drawdown_period_start: '',
      max_drawdown_period_end: '',
    }
    render(<GeneralReportModal report={reportWithEmptyDates} onClose={onClose} />)

    // Should render without errors (empty dates display as empty string)
    expect(screen.getByText('Общий отчёт: TestStrategy')).toBeDefined()
  })
})
