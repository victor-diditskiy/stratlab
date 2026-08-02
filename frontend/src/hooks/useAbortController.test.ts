import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { useAbortController } from './useAbortController'

describe('useAbortController', () => {
  it('возвращает ref для AbortController', () => {
    const { result } = renderHook(() => useAbortController())
    const [ref] = result.current

    expect(ref).toBeDefined()
    expect(ref.current).toBeNull()
  })

  it('создаёт новый AbortController при вызове createNewController', () => {
    const { result } = renderHook(() => useAbortController())
    const [ref, createNewController] = result.current

    act(() => {
      createNewController()
    })

    expect(ref.current).toBeInstanceOf(AbortController)
  })

  it('устанавливает current в null после abortRequest', () => {
    const { result } = renderHook(() => useAbortController())
    const [ref, createNewController, abortRequest] = result.current

    act(() => {
      createNewController()
    })

    expect(ref.current).toBeInstanceOf(AbortController)

    act(() => {
      abortRequest()
    })

    expect(ref.current).toBeNull()
  })

  it('вызывает abort на предыдущем контроллере', () => {
    const { result } = renderHook(() => useAbortController())
    const [ref, createNewController, abortRequest] = result.current

    const abortMock = vi.fn()

    act(() => {
      createNewController()
    })

    // Мокаем abort
    const originalAbort = ref.current?.abort
    if (ref.current) {
      ref.current.abort = abortMock
    }

    act(() => {
      abortRequest()
    })

    expect(abortMock).toHaveBeenCalled()

    // Восстанавливаем
    if (ref.current) {
      ref.current.abort = originalAbort!
    }
  })
})