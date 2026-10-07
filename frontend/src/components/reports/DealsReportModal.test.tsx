import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { DealsReportModal } from './DealsReportModal'
import type { DealListReportData, DealItem } from '../../types'

const mockDealsData: DealListReportData = {
  deals: [
    {
      id: 'deal-1',
      execution_id: 'exec-1',
      num: 1,
      ticker: 'AAPL',
      type: 'long',
      in_date: '2024-01-01',
      out_date: '2024-01-05',
      in_price: 150,
      out_price: 155,
      size: 100,
      commission: 10,
      profit: 500,
      profit_rel: 0.033,
      slippage: 5,
      slippage_rel: 0.003,
      mfe: 600,
      mfe_rel: 0.04,
      mfe_date: '2024-01-04',
      mae: -100,
      mae_rel: -0.007,
      mae_date: '2024-01-02',
    },
    {
      id: 'deal-2',
      execution_id: 'exec-1',
      num: 2,
      ticker: 'GOOGL',
      type: 'short',
      in_date: '2024-01-06',
      out_date: '2024-01-10',
      in_price: 140,
      out_price: 135,
      size: 50,
      commission: 5,
      profit: 250,
      profit_rel: 0.036,
      slippage: 2,
      slippage_rel: 0.003,
      mfe: 300,
      mfe_rel: 0.043,
      mfe_date: '2024-01-09',
      mae: -50,
      mae_rel: -0.007,
      mae_date: '2024-01-07',
    },
    {
      id: 'deal-3',
      execution_id: 'exec-2',
      num: 3,
      ticker: 'MSFT',
      type: 'long',
      in_date: '2024-01-11',
      out_date: '2024-01-15',
      in_price: 380,
      out_price: 370,
      size: 25,
      commission: 3,
      profit: -250,
      profit_rel: -0.026,
      slippage: 1,
      slippage_rel: 0.001,
      mfe: 50,
      mfe_rel: 0.005,
      mfe_date: '2024-01-12',
      mae: -300,
      mae_rel: -0.032,
      mae_date: '2024-01-15',
    },
  ] as DealItem[],
}

describe('DealsReportModal', () => {
  it('renders deals table', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    expect(screen.getByText('Всего сделок: 3')).toBeDefined()
    expect(screen.getByText('AAPL')).toBeDefined()
    expect(screen.getByText('GOOGL')).toBeDefined()
    expect(screen.getByText('MSFT')).toBeDefined()
  })

  it('renders table headers', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    expect(screen.getByText('Тикер')).toBeDefined()
    expect(screen.getByText('Тип')).toBeDefined()
    expect(screen.getByText('Вход')).toBeDefined()
    expect(screen.getByText('Выход')).toBeDefined()
    expect(screen.getByText('Цена вх.')).toBeDefined()
    expect(screen.getByText('Цена вых.')).toBeDefined()
    expect(screen.getByText('Размер')).toBeDefined()
    expect(screen.getByText('Ком.')).toBeDefined()
    expect(screen.getByText('Прибыль')).toBeDefined()
    expect(screen.getByText('Прибыль %')).toBeDefined()
  })

  it('sorts by date when clicking header', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    const dateHeader = screen.getByText('Вход')
    fireEvent.click(dateHeader)

    // Should have sort icon after click
    expect(document.body.textContent).toContain('▲')
  })

  it('sorts by profit when clicking header', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    const profitHeader = screen.getByText('Прибыль %')
    fireEvent.click(profitHeader)

    // Should have sort icon after click
    expect(document.body.textContent).toContain('▲')
  })

  it('shows profit values with correct class', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    // First deal has positive profit
    const profitCells = document.querySelectorAll('.profit')
    expect(profitCells.length).toBeGreaterThan(0)
  })

  it('shows loss values with correct class', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    // Third deal has negative profit
    const lossCells = document.querySelectorAll('.loss')
    expect(lossCells.length).toBeGreaterThan(0)
  })

  it('keeps zero profit distinct from unknown profit', () => {
    const data: DealListReportData = {
      deals: [
        { ...mockDealsData.deals![0], num: 10, ticker: 'ZERO', profit_rel: 0 },
        { ...mockDealsData.deals![1], num: 11, ticker: 'UNKNOWN', profit_rel: null },
      ],
    }
    render(<DealsReportModal data={data} onClose={vi.fn()} />)

    const zeroRow = screen.getByText('ZERO').closest('tr')
    const unknownRow = screen.getByText('UNKNOWN').closest('tr')
    expect(zeroRow?.textContent).toContain('0.00%')
    expect(unknownRow?.textContent).toContain('—')
  })

  it('closes on overlay click', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={mockDealsData} onClose={onClose} />)

    const overlay = document.querySelector('.modal-overlay')
    if (overlay) {
      fireEvent.click(overlay)
    }

    expect(onClose).toHaveBeenCalled()
  })

  it('shows "Нет сделок" for empty deals', () => {
    const onClose = vi.fn()
    render(<DealsReportModal data={{ deals: [] }} onClose={onClose} />)

    expect(screen.getByText('Нет сделок')).toBeDefined()
  })
})
