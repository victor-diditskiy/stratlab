import { describe, it, expect } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { useFilterState } from './useFilterState'

// Вспомогательный компонент для оборачивания хука в Router
function Wrapper({ children }: { children: React.ReactNode }) {
  return <MemoryRouter>{children}</MemoryRouter>
}

describe('useFilterState', () => {
  it('инициализирует фильтр из URL-параметров', () => {
    const { result } = renderHook(() => useFilterState('test'), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?parameters={"foo":[],"bar":["baz"]}&ts_name=test-ts']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.parameters).toHaveProperty('foo')
    expect(filter.parameters.foo).toEqual([])
    expect(filter.parameters).toHaveProperty('bar')
    expect(filter.parameters.bar).toContain('baz')
    expect(filter.tsName).toBe('test-ts')
  })

  it('обновляет фильтр и URL при вызове setFilter', async () => {
    const { result } = renderHook(() => useFilterState(), {
      wrapper: ({ children }) => <MemoryRouter>{children}</MemoryRouter>,
    })

    const [, setFilter] = result.current

    act(() => {
      setFilter({
        parameters: { 'new-label': [], 'key': ['value'] },
        tsName: 'new-ts',
      })
    })

    const [updatedFilter] = result.current
    expect(updatedFilter.parameters).toHaveProperty('new-label')
    expect(updatedFilter.parameters['new-label']).toEqual([])
    expect(updatedFilter.parameters).toHaveProperty('key')
    expect(updatedFilter.parameters.key).toContain('value')
    expect(updatedFilter.tsName).toBe('new-ts')
  })

  it('возвращает пустой фильтр при отсутствии URL-параметров', () => {
    const { result } = renderHook(() => useFilterState(), {
      wrapper: ({ children }) => (
        <MemoryRouter>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.parameters).toEqual({})
    expect(filter.tsName).toBeUndefined()
  })

  it('корректно обрабатывает executionIDs', () => {
    const { result } = renderHook(() => useFilterState(), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?execution_id=exec-123']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.executionIDs).toContain('exec-123')
  })

  it('корректно обрабатывает несколько execution IDs', () => {
    const { result } = renderHook(() => useFilterState(), {
      wrapper: ({ children }) => (
        <MemoryRouter initialEntries={['/?execution_id=exec-1&execution_id=exec-2']}>
          {children}
        </MemoryRouter>
      ),
    })

    const [filter] = result.current
    expect(filter.executionIDs).toContain('exec-1')
    expect(filter.executionIDs).toContain('exec-2')
  })
})