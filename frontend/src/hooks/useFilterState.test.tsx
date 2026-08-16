import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { useFilterState } from './useFilterState'

// Мок localStorage для Node.js (jsdom не предоставляет глобальный localStorage)
const localStorageMock = (() => {
  let store: Record<string, string> = {}
  return {
    getItem: (key: string) => store[key] ?? null,
    setItem: (key: string, value: string) => { store[key] = value },
    removeItem: (key: string) => { delete store[key] },
    clear: () => { store = {} },
    get length() { return Object.keys(store).length },
    key: (index: number) => Object.keys(store)[index] ?? null,
  }
})()
Object.defineProperty(global, 'localStorage', { value: localStorageMock, writable: true })

const STORAGE_KEY = 'filter:test-page'

describe('useFilterState', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  afterEach(() => {
    localStorage.clear()
  })

  it('инициализирует фильтр из URL-параметров', () => {
    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?parameters={"foo":[],"bar":["baz"]}&ts_name=test-ts']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.parameters).toEqual({ foo: [], bar: ['baz'] })
    expect(filter.tsName).toBe('test-ts')
  })

  it('обновляет фильтр, URL и localStorage при вызове setFilter', () => {
    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => <MemoryRouter>{children}</MemoryRouter>,
    })

    const [, setFilter] = result.current
    act(() => {
      setFilter({ parameters: {}, tsName: 'new-ts', executionIDs: [] })
    })

    const [filter] = result.current
    expect(filter.tsName).toBe('new-ts')

    // Проверяем localStorage
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY)!)
    expect(saved.tsName).toBe('new-ts')
  })

  it('возвращает пустой фильтр при отсутствии URL-параметров', () => {
    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.parameters).toEqual({})
    expect(filter.tsName).toBeUndefined()
    expect(filter.executionIDs).toEqual([])
  })

  it('восстанавливает фильтр из localStorage при отсутствии URL-параметров', () => {
    // Сохраняем фильтр в localStorage
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      parameters: { ticker: ['SBER'] },
      tsName: 'momentum',
      executionIDs: ['exec-1'],
    }))

    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.parameters).toEqual({ ticker: ['SBER'] })
    expect(filter.tsName).toBe('momentum')
    expect(filter.executionIDs).toEqual(['exec-1'])
  })

  it('URL имеет приоритет над localStorage', () => {
    // Сохраняем старый фильтр в localStorage
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      parameters: { ticker: ['SBER'] },
      tsName: 'old-ts',
      executionIDs: [],
    }))

    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?parameters={"ticker":["GAZP"]}&ts_name=new-ts']}>
          {children}
        </MemoryRouter>
      ),
    })

    // URL должен перекрыть localStorage
    const [filter] = result.current
    expect(filter.tsName).toBe('new-ts')
    expect(filter.parameters).toEqual({ ticker: ['GAZP'] })
  })

  it('использует разные ключи localStorage для разных страниц', () => {
    // Сохраняем фильтр для страницы A
    localStorage.setItem('filter:page-a', JSON.stringify({
      parameters: { ticker: ['SBER'] },
      tsName: 'momentum',
      executionIDs: [],
    }))

    // Сохраняем фильтр для страницы B
    localStorage.setItem('filter:page-b', JSON.stringify({
      parameters: { ticker: ['GAZP'] },
      tsName: 'simple',
      executionIDs: ['exec-2'],
    }))

    // Страница A
    const { result: resultA } = renderHook(() => useFilterState('page-a'), {
      wrapper: ({ children }) => <MemoryRouter>{children}</MemoryRouter>,
    })
    expect(resultA.current[0].tsName).toBe('momentum')

    // Страница B
    const { result: resultB } = renderHook(() => useFilterState('page-b'), {
      wrapper: ({ children }) => <MemoryRouter>{children}</MemoryRouter>,
    })
    expect(resultB.current[0].tsName).toBe('simple')
  })

  it('корректно обрабатывает executionIDs в URL', () => {
    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?execution_id=exec-123']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.executionIDs).toEqual(['exec-123'])
  })

  it('корректно обрабатывает несколько execution IDs в URL', () => {
    const { result } = renderHook(() => useFilterState('test-page'), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?execution_id=exec-1&execution_id=exec-2']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.executionIDs).toEqual(['exec-1', 'exec-2'])
  })
})
