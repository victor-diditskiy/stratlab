import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MultiFilter } from './MultiFilter'

const defaultProps = {
  availableLabels: ['ticker', 'exchange', 'year'],
  availableTradingSystems: ['TS1', 'TS2'],
  labelValuesMap: {
    ticker: ['AAPL', 'GOOGL', 'MSFT'],
    exchange: ['MOEX', 'SPB'],
    year: ['2023', '2024', '2025'],
  },
  value: {
    parameters: {},
    tsName: '',
    executionIDs: [],
  },
  onChange: vi.fn(),
  onApplyFilter: vi.fn(),
  onApplySavedFilter: vi.fn(),
  onDeleteFilter: vi.fn(),
  onSaveFilter: vi.fn(),
  filterKey: 'default',
}

describe('MultiFilter', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('рендерит все элементы управления', () => {
    render(<MultiFilter {...defaultProps} />)

    expect(screen.getByPlaceholderText('Название ТС...')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Execution ID...')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Выберите параметр...')).toBeInTheDocument()
    expect(screen.getByText('Добавить')).toBeInTheDocument()
  })

  it('показывает dropdown с метками при фокусе', async () => {
    render(<MultiFilter {...defaultProps} />)

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    await waitFor(() => {
      expect(screen.getByText('ticker')).toBeInTheDocument()
      expect(screen.getByText('exchange')).toBeInTheDocument()
      expect(screen.getByText('year')).toBeInTheDocument()
    })
  })

  it('показывает dropdown со значениями при выборе метки', async () => {
    render(<MultiFilter {...defaultProps} />)

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // После выбора метки должен появиться dropdown со значениями
    await waitFor(() => {
      expect(screen.getByText('AAPL')).toBeInTheDocument()
      expect(screen.getByText('GOOGL')).toBeInTheDocument()
      expect(screen.getByText('MSFT')).toBeInTheDocument()
    })
  })

  it('добавляет значение в фильтр при клике на чекбокс и кнопку "Добавить"', async () => {
    const onChange = vi.fn()
    render(<MultiFilter {...defaultProps} onChange={onChange} />)

    // Выбираем метку
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Выбираем значение через чекбокс
    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Нажимаем "Добавить"
    const addButton = screen.getByText('Добавить')
    fireEvent.click(addButton)

    // Проверяем что onChange вызван с правильным значением
    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: {
            ticker: ['AAPL'],
          },
        })
      )
    })
  })

  it('добавляет несколько значений при множественном выборе', async () => {
    const onChange = vi.fn()
    render(<MultiFilter {...defaultProps} onChange={onChange} />)

    // Выбираем метку
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Выбираем несколько значений через чекбоксы
    const aaplCheckbox = await screen.findByText('AAPL')
    const googlCheckbox = await screen.findByText('GOOGL')
    fireEvent.click(aaplCheckbox)
    fireEvent.click(googlCheckbox)

    // Нажимаем "Добавить"
    const addButton = screen.getByText('Добавить')
    fireEvent.click(addButton)

    // Проверяем что добавлены оба значения
    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: {
            ticker: expect.arrayContaining(['AAPL', 'GOOGL']),
          },
        })
      )
    })
  })

  it('добавляет значение вручную через текстовое поле', async () => {
    const onChange = vi.fn()
    render(<MultiFilter {...defaultProps} onChange={onChange} />)

    // Выбираем метку
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Вводим значение вручную
    const valueInput = screen.getByPlaceholderText('Значение (опционально)')
    fireEvent.change(valueInput, { target: { value: 'CUSTOM' } })

    // Нажимаем "Добавить"
    const addButton = screen.getByText('Добавить')
    fireEvent.click(addButton)

    // Проверяем что добавлено кастомное значение
    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: {
            ticker: ['CUSTOM'],
          },
        })
      )
    })
  })

  it('не добавляет дубликаты значений', async () => {
    const onChange = vi.fn()
    render(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        value={{
          parameters: { ticker: ['AAPL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    // Выбираем метку
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Выбираем уже существующее значение
    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Нажимаем "Добавить"
    const addButton = screen.getByText('Добавить')
    fireEvent.click(addButton)

    // Проверяем что значение не добавлено повторно
    await waitFor(() => {
      expect(onChange).not.toHaveBeenCalled()
    })
  })

  it('сбрасывает выбранные значения при смене метки', async () => {
    render(<MultiFilter {...defaultProps} />)

    // Выбираем метку ticker
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Выбираем AAPL
    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Меняем метку на exchange
    fireEvent.focus(labelInput)
    fireEvent.change(labelInput, { target: { value: '' } })
    const exchangeOption = await screen.findByText('exchange')
    fireEvent.click(exchangeOption)

    // Проверяем что выбранные значения сброшены (нет галочки у MOEX)
    await waitFor(() => {
      const moexCheckbox = screen.getByText('MOEX')
      const checkbox = moexCheckbox.parentElement?.querySelector('input[type="checkbox"]')
      expect(checkbox).not.toBeChecked()
    })
  })

  it('отображает выбранные параметры как чипы', async () => {
    const onChange = vi.fn()
    render(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        value={{
          parameters: { ticker: ['AAPL', 'GOOGL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    expect(screen.getByText('ticker:AAPL,GOOGL')).toBeInTheDocument()
  })

  it('удаляет параметр при клике на крестик', async () => {
    const onChange = vi.fn()
    render(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        value={{
          parameters: { ticker: ['AAPL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    // Находим кнопку удаления (крестик)
    const deleteButtons = screen.getAllByLabelText('Удалить')
    fireEvent.click(deleteButtons[0])

    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({
        parameters: {},
      })
    )
  })

  it('кнопка "Добавить" активна при выбранном значении', async () => {
    render(<MultiFilter {...defaultProps} />)

    const addButton = screen.getByText('Добавить') as HTMLButtonElement

    // Кнопка должна быть disabled без выбранных значений
    expect(addButton).toBeDisabled()

    // Выбираем метку и значение
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Кнопка должна быть активна
    await waitFor(() => {
      expect(addButton).not.toBeDisabled()
    })
  })

  it('работает с параметром disableLabelsOnly', async () => {
    const onChange = vi.fn()
    render(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        disableLabelsOnly={true}
      />
    )

    // Выбираем метку без значения
    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    // Кнопка должна быть disabled (метка требует значение)
    const addButton = screen.getByText('Добавить') as HTMLButtonElement
    expect(addButton).toBeDisabled()

    // Выбираем значение
    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Теперь кнопка активна
    await waitFor(() => {
      expect(addButton).not.toBeDisabled()
    })
  })

  it('показывает название ТС как чип', async () => {
    render(
      <MultiFilter
        {...defaultProps}
        value={{
          parameters: {},
          tsName: 'TS1',
          executionIDs: [],
        }}
      />
    )

    expect(screen.getByText('TS1')).toBeInTheDocument()
  })

  it('удаляет ТС при клике на крестик', async () => {
    const onChange = vi.fn()
    render(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        value={{
          parameters: {},
          tsName: 'TS1',
          executionIDs: [],
        }}
      />
    )

    const deleteButtons = screen.getAllByLabelText('Удалить')
    fireEvent.click(deleteButtons[0])

    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({
        tsName: undefined,
      })
    )
  })
})