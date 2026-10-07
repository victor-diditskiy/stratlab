import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { CapitalReportModal } from './CapitalReportModal'
import type { CapitalReportData, CapitalPoint } from '../../types'

const mockCapitalData: CapitalReportData = {
  capital_curve: [
    { date: '2024-01-01', capital: 100000, profit_rub: 0, profit_percent: 0 },
    { date: '2024-01-02', capital: 101000, profit_rub: 1000, profit_percent: 1 },
    { date: '2024-01-03', capital: 102500, profit_rub: 2500, profit_percent: 2.5 },
    { date: '2024-01-04', capital: 103000, profit_rub: 3000, profit_percent: 3 },
    { date: '2024-01-05', capital: 105000, profit_rub: 5000, profit_percent: 5 },
  ] as CapitalPoint[],
}

describe('CapitalReportModal', () => {
  it('renders capital chart with data', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={mockCapitalData} onClose={onClose} />)

    expect(screen.getByText('Начальный:')).toBeDefined()
    expect(screen.getByText('Конечный:')).toBeDefined()
    expect(screen.getByText('Max:')).toBeDefined()
    expect(screen.getByText('Min:')).toBeDefined()
  })

  it('shows correct start/end values', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={mockCapitalData} onClose={onClose} />)

    // Start: 100000, End: 105000
    // 100000 appears in "Начальный" and "Min" = 2 times
    expect(screen.getAllByText(/100\s*000/).length).toBe(2)
    // 105000 appears in "Конечный" and "Max" = 2 times
    expect(screen.getAllByText(/105\s*000/).length).toBe(2)
  })

  it('shows max value correctly', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={mockCapitalData} onClose={onClose} />)

    // Max should be 105000 - appears in both "Конечный" and "Max" sections
    expect(screen.getAllByText(/105\s*000/).length).toBe(2)
  })

  it('shows min value correctly', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={mockCapitalData} onClose={onClose} />)

    // Min should be 100000 - appears in both "Начальный" and "Min" sections
    expect(screen.getAllByText(/100\s*000/).length).toBe(2)
  })

  it('closes on overlay click', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={mockCapitalData} onClose={onClose} />)

    const overlay = document.querySelector('.modal-overlay')
    if (overlay) {
      fireEvent.click(overlay)
    }

    expect(onClose).toHaveBeenCalled()
  })

  it('shows "Нет данных" for empty capital_curve', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={{ capital_curve: [] }} onClose={onClose} />)

    expect(screen.getByText('Нет данных')).toBeDefined()
  })

  it('excludes unknown capital from summary and preserves zero', () => {
    const onClose = vi.fn()
    render(<CapitalReportModal data={{ capital_curve: [
      { date: '2024-01-01', capital: null, profit_rub: null, profit_percent: null },
      { date: '2024-01-02', capital: 0, profit_rub: 0, profit_percent: 0 },
      { date: '2024-01-03', capital: 100, profit_rub: 100, profit_percent: 0.5 },
    ] }} onClose={onClose} />)

    expect(screen.getByText('Начальный:').parentElement?.textContent).toContain('0')
    expect(screen.getByText('Min:').parentElement?.textContent).toContain('0')
    expect(screen.getByText('Конечный:').parentElement?.textContent).toContain('100')
    expect(screen.getByText('Max:').parentElement?.textContent).toContain('100')
  })
})
