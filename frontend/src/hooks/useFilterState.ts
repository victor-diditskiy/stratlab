import { useState, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { LabelFilterState } from '../types'

/**
 * Хук для управления состоянием фильтра и URL-параметрами
 * @param key - ключ для localStorage (опционально)
 */
export function useFilterState(key?: string) {
  const [searchParams, setSearchParams] = useSearchParams()

  const [filter, setFilterState] = useState<LabelFilterState>(() => {
    const paramsJson = searchParams.get('parameters')
    let parameters: Record<string, (string | number | boolean)[]> = {}
    if (paramsJson) {
      try {
        parameters = JSON.parse(paramsJson)
      } catch {
        // Игнорируем ошибки парсинга
      }
    }
    return {
      parameters,
      tsName: searchParams.get('ts_name') || undefined,
      executionIDs: searchParams.getAll('execution_id'),
    }
  })

  const setFilter = useCallback((newFilter: Partial<LabelFilterState>) => {
    const mergedFilter: LabelFilterState = {
      ...filter,
      ...newFilter,
      executionIDs: newFilter.executionIDs ?? filter.executionIDs,
    }
    setFilterState(mergedFilter)

    const params = new URLSearchParams()
    if (Object.keys(mergedFilter.parameters).length > 0) {
      params.set('parameters', JSON.stringify(mergedFilter.parameters))
    }
    if (mergedFilter.tsName) {
      params.set('ts_name', mergedFilter.tsName)
    }
    mergedFilter.executionIDs.forEach(id => params.append('execution_id', id))
    setSearchParams(params, { replace: true })
  }, [setSearchParams, filter])

  return [filter, setFilter] as const
}