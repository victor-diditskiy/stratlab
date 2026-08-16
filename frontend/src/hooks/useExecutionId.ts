import { useState } from 'react'
import type { LabelFilterState } from '../types'

interface UseExecutionIdConfig {
  filterValue: LabelFilterState
  onChange: (value: LabelFilterState) => void
}

/**
 * Хук для управления полем ввода Execution ID.
 */
export function useExecutionId({ filterValue, onChange }: UseExecutionIdConfig) {
  const [executionIDSearch, setExecutionIDSearch] = useState('')

  const handleRemoveExecutionID = (execID: string) => {
    onChange({ ...filterValue, executionIDs: filterValue.executionIDs.filter(id => id !== execID) })
  }

  return {
    executionIDSearch,
    setExecutionIDSearch,
    handleRemoveExecutionID,
  }
}
