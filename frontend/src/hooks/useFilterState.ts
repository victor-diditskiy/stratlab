import { useState, useCallback, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { LabelFilterState } from '../types'

const STORAGE_PREFIX = 'filter:'

function readFromURL(searchParams: URLSearchParams): LabelFilterState | null {
  const paramsJson = searchParams.get('parameters')
  const executionIDs = searchParams.getAll('execution_id')
  const tsName = searchParams.get('ts_name') || undefined
  const cubeLabelsParam = searchParams.getAll('cube_labels')

  if (!paramsJson && !executionIDs.length && !tsName && !cubeLabelsParam.length) return null

  try {
    return {
      parameters: paramsJson ? JSON.parse(paramsJson) : {},
      tsName,
      executionIDs,
      cubeLabels: cubeLabelsParam.length === 3
        ? [cubeLabelsParam[0], cubeLabelsParam[1], cubeLabelsParam[2]] as [string, string, string]
        : undefined,
    }
  } catch {
    return null
  }
}

function readFromStorage(pageKey: string): LabelFilterState | null {
  try {
    const saved = localStorage.getItem(`${STORAGE_PREFIX}${pageKey}`)
    if (!saved) return null
    return JSON.parse(saved) as LabelFilterState
  } catch {
    return null
  }
}

function writeToURL(filter: LabelFilterState, setSearchParams: (params: URLSearchParams, opts?: { replace?: boolean }) => void) {
  const params = new URLSearchParams()
  if (Object.keys(filter.parameters).length > 0) {
    params.set('parameters', JSON.stringify(filter.parameters))
  }
  if (filter.tsName) {
    params.set('ts_name', filter.tsName)
  }
  filter.executionIDs.forEach(id => params.append('execution_id', id))
  if (filter.cubeLabels) {
    filter.cubeLabels.forEach(l => params.append('cube_labels', l))
  }
  setSearchParams(params, { replace: true })
}

function writeToStorage(pageKey: string, filter: LabelFilterState) {
  localStorage.setItem(`${STORAGE_PREFIX}${pageKey}`, JSON.stringify(filter))
}

/**
 * Хук для управления состоянием фильтра с URL+localStorage персистентностью.
 *
 * Приоритет инициализации:
 *   1. URL search params (copy/paste фильтра, навигация из меню)
 *   2. localStorage (предыдущая сессия)
 *   3. Пустой фильтр
 *
 * При изменении фильтра:
 *   - Обновляется URL (для copy/paste и закладок)
 *   - Сохраняется в localStorage (для восстановления при навигации)
 */
export function useFilterState(pageKey: string): [
  LabelFilterState,
  (filter: LabelFilterState) => void,
] {
  const [searchParams, setSearchParams] = useSearchParams()

  const [filter, setFilterState] = useState<LabelFilterState>(() => {
    // Приоритет 1: URL (кто-то вставил ссылку / навигация из меню)
    const fromUrl = readFromURL(searchParams)
    if (fromUrl) return fromUrl

    // Приоритет 2: localStorage (восстанавливаем предыдущую сессию)
    const fromStorage = readFromStorage(pageKey)
    if (fromStorage) return fromStorage

    // Приоритет 3: пустой фильтр
    return { parameters: {}, executionIDs: [] }
  })

  const setFilter = useCallback((newFilter: LabelFilterState) => {
    setFilterState(newFilter)
    writeToURL(newFilter, setSearchParams)
    writeToStorage(pageKey, newFilter)
  }, [setSearchParams, pageKey])

  // При монтировании: если состояние пришло из localStorage, а URL пуст —
  // записываем фильтр обратно в URL, чтобы ссылку можно было скопировать
  useEffect(() => {
    const hasUrlParams = readFromURL(searchParams) !== null
    if (!hasUrlParams) {
      const isEmpty = Object.keys(filter.parameters).length === 0
        && !filter.tsName
        && filter.executionIDs.length === 0
      if (!isEmpty) {
        writeToURL(filter, setSearchParams)
      }
    }
    // Только на монтировании
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return [filter, setFilter]
}
