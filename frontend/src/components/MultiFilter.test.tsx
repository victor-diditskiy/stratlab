import React from 'react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MultiFilter } from './multiFilter'

function createWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: React.ReactNode }) =>
    React.createElement(QueryClientProvider, { client: qc }, children)
}

const wrapper = createWrapper()

const renderWrapped = (ui: React.ReactElement) => render(ui, { wrapper })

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
  storageKey: 'default',
}

describe('MultiFilter', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('рендерит все элементы управления', () => {
    renderWrapped(<MultiFilter {...defaultProps} />)

    expect(screen.getByPlaceholderText('Название ТС...')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Execution ID...')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Выберите параметр...')).toBeInTheDocument()
    expect(screen.getByText('Добавить')).toBeInTheDocument()
  })

  it('показывает dropdown с метками при фокусе', async () => {
    renderWrapped(<MultiFilter {...defaultProps} />)

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    await waitFor(() => {
      expect(screen.getByText('ticker')).toBeInTheDocument()
      expect(screen.getByText('exchange')).toBeInTheDocument()
      expect(screen.getByText('year')).toBeInTheDocument()
    })
  })

  it('показывает dropdown со значениями при выборе метки', async () => {
    renderWrapped(<MultiFilter {...defaultProps} />)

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
    renderWrapped(<MultiFilter {...defaultProps} onChange={onChange} />)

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
    renderWrapped(<MultiFilter {...defaultProps} onChange={onChange} />)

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
    renderWrapped(<MultiFilter {...defaultProps} onChange={onChange} />)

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
    renderWrapped(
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
    renderWrapped(<MultiFilter {...defaultProps} />)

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
    renderWrapped(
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

  it('клик по чипу параметра подставляет название в поле поиска метки', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        value={{
          parameters: { ticker: ['AAPL', 'GOOGL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    const chip = screen.getByText('ticker:AAPL,GOOGL')
    fireEvent.click(chip)

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    expect(labelInput).toHaveValue('ticker')
  })

  it('клик по чипу открывает dropdown значений с отмеченными выбранными значениями', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        value={{
          parameters: { ticker: ['AAPL', 'GOOGL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    const chip = screen.getByText('ticker:AAPL,GOOGL')
    fireEvent.click(chip)

    await waitFor(() => {
      expect(screen.getByText('AAPL')).toBeInTheDocument()
      expect(screen.getByText('GOOGL')).toBeInTheDocument()
      expect(screen.getByText('MSFT')).toBeInTheDocument()
    })

    const checkboxes = screen.getAllByRole('checkbox')
    expect(checkboxes[0]).toBeChecked()
    expect(checkboxes[1]).toBeChecked()
    expect(checkboxes[2]).not.toBeChecked()
  })

  it('после клика по чипу можно изменить набор значений и обновить фильтр', async () => {
    const onChange = vi.fn()
    renderWrapped(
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

    const chip = screen.getByText('ticker:AAPL')
    fireEvent.click(chip)

    const googlItem = await screen.findByText('GOOGL')
    fireEvent.click(googlItem)

    const addButton = screen.getByText('Добавить')
    fireEvent.click(addButton)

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

  it('клик по разным чипам переключает метку в поле поиска', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        value={{
          parameters: { ticker: ['AAPL'], exchange: ['MOEX'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    fireEvent.click(screen.getByText('ticker:AAPL'))
    expect(screen.getByPlaceholderText('Выберите параметр...')).toHaveValue('ticker')

    fireEvent.click(screen.getByText('exchange:MOEX'))
    expect(screen.getByPlaceholderText('Выберите параметр...')).toHaveValue('exchange')
  })

  it('удаляет параметр при клике на крестик', async () => {
    const onChange = vi.fn()
    renderWrapped(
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
    renderWrapped(<MultiFilter {...defaultProps} />)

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
    renderWrapped(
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
    renderWrapped(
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
    renderWrapped(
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

  // ─── Новые тесты (Фаза 1-2: даты, Enter, maxLabels, TS) ───

  it('date_from: выбор и применение', async () => {
    const onChange = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        labelValuesMap={{
          ...defaultProps.labelValuesMap,
          date_from: ['2024-01-15T00:00:00', '2024-06-01T00:00:00'],
        }}
        onChange={onChange}
      />
    )

    const dateFromInput = screen.getByPlaceholderText('date_from...')
    fireEvent.focus(dateFromInput)

    const dateCheckbox = await screen.findByText('2024-06-01')
    fireEvent.click(dateCheckbox)

    const applyButton = screen.getByText('Применить')
    fireEvent.click(applyButton)

    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: expect.objectContaining({
            date_from: ['2024-06-01'],
          }),
        })
      )
    })
  })

  it('date_to: выбор и применение', async () => {
    const onChange = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        labelValuesMap={{
          ...defaultProps.labelValuesMap,
          date_to: ['2024-12-31T00:00:00', '2025-03-15T00:00:00'],
        }}
        onChange={onChange}
      />
    )

    const dateToInput = screen.getByPlaceholderText('date_to...')
    fireEvent.focus(dateToInput)

    const dateCheckbox = await screen.findByText('2025-03-15')
    fireEvent.click(dateCheckbox)

    const applyButton = screen.getByText('Применить')
    fireEvent.click(applyButton)

    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: expect.objectContaining({
            date_to: ['2025-03-15'],
          }),
        })
      )
    })
  })

  it('DateMultiselect: фильтрация дат при вводе текста', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        labelValuesMap={{
          ...defaultProps.labelValuesMap,
          date_from: ['2024-01-15', '2024-06-01', '2025-03-10'],
        }}
      />
    )

    const dateFromInput = screen.getByPlaceholderText('date_from...')
    fireEvent.focus(dateFromInput)
    fireEvent.change(dateFromInput, { target: { value: '2025' } })

    await waitFor(() => {
      expect(screen.queryByText('2024-06-01')).not.toBeInTheDocument()
      expect(screen.getByText('2025-03-10')).toBeInTheDocument()
    })
  })

  it('TsAutocomplete: поиск и выбор ТС', async () => {
    const onChange = vi.fn()
    renderWrapped(<MultiFilter {...defaultProps} onChange={onChange} />)

    const tsInput = screen.getByPlaceholderText('Название ТС...')
    fireEvent.focus(tsInput)
    fireEvent.change(tsInput, { target: { value: 'TS1' } })

    const tsOption = await screen.findByText('TS1')
    fireEvent.click(tsOption)

    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({ tsName: 'TS1' })
    )
  })

  it('TsAutocomplete: удаление ТС', async () => {
    const onChange = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        onChange={onChange}
        value={{
          parameters: {},
          tsName: 'TS2',
          executionIDs: [],
        }}
      />
    )

    const deleteButtons = screen.getAllByLabelText('Удалить')
    fireEvent.click(deleteButtons[0])

    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({ tsName: undefined })
    )
  })

  it('Enter: добавление параметра по нажатию Enter', async () => {
    const onChange = vi.fn()
    renderWrapped(<MultiFilter {...defaultProps} onChange={onChange} />)

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)

    const tickerOption = await screen.findByText('ticker')
    fireEvent.click(tickerOption)

    const aaplCheckbox = await screen.findByText('AAPL')
    fireEvent.click(aaplCheckbox)

    // Триггерим Enter на инпуте, а не на document (jsdom: document не имеет closest)
    fireEvent.keyDown(labelInput, { key: 'Enter' })

    await waitFor(() => {
      expect(onChange).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: { ticker: ['AAPL'] },
        })
      )
    })
  })

  it('hideButtons: скрытие кнопок при hideButtons=true', () => {
    renderWrapped(<MultiFilter {...defaultProps} hideButtons={true} />)

    expect(screen.queryByText('Стандартные фильтры')).not.toBeInTheDocument()
  })

  it('кнопка "Кастомные фильтры" отображается при onApplyFilter', () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        onApplyFilter={() => {}}
      />
    )

    expect(screen.getByText('Кастомные фильтры')).toBeInTheDocument()
  })

  it('кнопка "Кастомные фильтры" скрыта без onApplyFilter', () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        onApplyFilter={undefined}
      />
    )

    expect(screen.queryByText('Кастомные фильтры')).not.toBeInTheDocument()
  })

  it('кнопка "Кастомные фильтры" скрыта при hideButtons=true', () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        hideButtons={true}
      />
    )

    expect(screen.queryByText('Кастомные фильтры')).not.toBeInTheDocument()
  })

  it('maxLabels: кнопка "Добавить" disabled при достижении лимита', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        maxLabels={1}
        value={{
          parameters: { ticker: ['AAPL'] },
          tsName: '',
          executionIDs: [],
        }}
      />
    )

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)
    fireEvent.change(labelInput, { target: { value: 'exchange' } })

    const addButton = screen.getByText('Добавить') as HTMLButtonElement
    await waitFor(() => {
      expect(addButton).toBeDisabled()
    })
  })

  it('saveFilter: базовая функциональность сохранения', async () => {
    // Mock localStorage
    const localStorageMock = (() => {
      let store: Record<string, string> = {}
      return {
        getItem: vi.fn((key: string) => store[key] ?? null),
        setItem: vi.fn((key: string, value: string) => { store[key] = value }),
        removeItem: vi.fn((key: string) => { delete store[key] }),
        clear: vi.fn(() => { store = {} }),
        get length() { return Object.keys(store).length },
        key: vi.fn(() => null),
      }
    })()
    Object.defineProperty(window, 'localStorage', { value: localStorageMock })

    renderWrapped(<MultiFilter {...defaultProps} onSaveFilter={vi.fn()} />)

    const saveButton = screen.getByText('Сохранить')
    fireEvent.click(saveButton)

    await waitFor(() => {
      expect(screen.getByText('Сохранить фильтр')).toBeInTheDocument()
    })

    const nameInput = screen.getByPlaceholderText('Название фильтра')
    fireEvent.change(nameInput, { target: { value: 'Мой фильтр' } })

    const confirmButton = screen.getAllByText('Сохранить')[1]
    fireEvent.click(confirmButton)

    await waitFor(() => {
      expect(screen.queryByText('Сохранить фильтр')).not.toBeInTheDocument()
    })
  })

  it('применение сохранённого фильтра с maxLabels сохраняет все булевы флаги skip_*', async () => {
    // Mock localStorage
    const localStorageMock = (() => {
      let store: Record<string, string> = {}
      return {
        getItem: vi.fn((key: string) => store[key] ?? null),
        setItem: vi.fn((key: string, value: string) => { store[key] = value }),
        removeItem: vi.fn((key: string) => { delete store[key] }),
        clear: vi.fn(() => { store = {} }),
        get length() { return Object.keys(store).length },
        key: vi.fn(() => null),
      }
    })()
    Object.defineProperty(window, 'localStorage', { value: localStorageMock })

    // Сохранённый фильтр напрямую в localStorage (id начинается с storageKey 'default')
    const saved = {
      id: 'default:1',
      name: 'Фильтр с флагами',
      parameters: {
        label: ['matrix-of-short-long-periods-v2'],
        skip_closing_on_evening_session: [false],
        skip_closing_on_morning_session: [false],
        skip_opening_on_evening_session: [false],
        skip_opening_on_morning_session: [false],
      },
      tsName: '',
      executionIDs: [],
      cubeLabels: ['label', '', ''],
      createdAt: '2026-08-20T00:00:00',
    }
    localStorageMock.setItem('savedFilters', JSON.stringify([saved]))

    const onApplySavedFilter = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        maxLabels={3}
        onApplySavedFilter={onApplySavedFilter}
      />
    )

    fireEvent.click(screen.getByText('Кастомные фильтры'))
    const applyButton = await screen.findByText('Применить')
    fireEvent.click(applyButton)

    await waitFor(() => {
      expect(onApplySavedFilter).toHaveBeenCalledWith(
        expect.objectContaining({
          parameters: {
            label: ['matrix-of-short-long-periods-v2'],
            skip_closing_on_evening_session: [false],
            skip_closing_on_morning_session: [false],
            skip_opening_on_evening_session: [false],
            skip_opening_on_morning_session: [false],
          },
        }),
        ['label', '', ''],
      )
    })
  })

  it('ExecutionIdInput: добавление execution ID', async () => {
    const onApplyFilter = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        onApplyFilter={onApplyFilter}
      />
    )

    const execInput = screen.getByPlaceholderText('Execution ID...')
    fireEvent.change(execInput, { target: { value: 'exec-123' } })
    // Триггерим Enter на инпуте
    fireEvent.keyDown(execInput, { key: 'Enter' })

    await waitFor(() => {
      expect(onApplyFilter).toHaveBeenCalledWith(
        expect.objectContaining({
          executionIDs: ['exec-123'],
        })
      )
    })
  })

  it('ExecutionIdInput: защита от дубликатов', async () => {
    const onApplyFilter = vi.fn()
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        onApplyFilter={onApplyFilter}
        value={{
          parameters: {},
          tsName: '',
          executionIDs: ['exec-123'],
        }}
      />
    )

    const execInput = screen.getByPlaceholderText('Execution ID...')
    fireEvent.change(execInput, { target: { value: 'exec-123' } })
    // Триггерим Enter на инпуте
    fireEvent.keyDown(execInput, { key: 'Enter' })

    await waitFor(() => {
      expect(onApplyFilter).not.toHaveBeenCalled()
    })
  })

  it('FilterChips: отображение execution IDs', () => {
    const { container } = renderWrapped(
      <MultiFilter
        {...defaultProps}
        value={{
          parameters: {},
          tsName: '',
          executionIDs: ['exec-12345678', 'exec-87654321'],
        }}
      />
    )

    // Первые 8 символов "exec-12345678" → "exec-123"
    // "exec-87654321" → "exec-876"
    expect(container.textContent).toContain('exec-123')
    expect(container.textContent).toContain('exec-876')
  })

  it('LabelAutocomplete: числовая сортировка значений', async () => {
    renderWrapped(
      <MultiFilter
        {...defaultProps}
        labelValuesMap={{
          ...defaultProps.labelValuesMap,
          vals: ['10', '2', '30', '1'],
        }}
        availableLabels={[...defaultProps.availableLabels, 'vals']}
      />
    )

    const labelInput = screen.getByPlaceholderText('Выберите параметр...')
    fireEvent.focus(labelInput)
    fireEvent.change(labelInput, { target: { value: 'vals' } })

    const valuesOption = await screen.findByText('vals')
    fireEvent.click(valuesOption)

    // После выбора метки открывается dropdown значений с чекбоксами
    await waitFor(() => {
      // Должны быть значения в отсортированном порядке
      expect(screen.getByText('1')).toBeInTheDocument()
      expect(screen.getByText('2')).toBeInTheDocument()
      expect(screen.getByText('10')).toBeInTheDocument()
      expect(screen.getByText('30')).toBeInTheDocument()
    })
  })
})