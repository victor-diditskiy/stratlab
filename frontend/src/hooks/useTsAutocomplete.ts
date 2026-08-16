import { useState } from 'react'
import type { LabelFilterState } from '../types'

interface UseTsAutocompleteConfig {
  filterValue: LabelFilterState
  onChange: (value: LabelFilterState) => void
}

/**
 * Хук для управления автокомплитом Trading Systems.
 */
export function useTsAutocomplete({ filterValue, onChange }: UseTsAutocompleteConfig) {
  const [showTsDropdown, setShowTsDropdown] = useState(false)
  const [tsSearch, setTsSearch] = useState(filterValue.tsName || '')

  const handleSelectTS = (tsName: string) => {
    onChange({ ...filterValue, tsName })
    setTsSearch(tsName)
    setShowTsDropdown(false)
  }

  const handleRemoveTS = () => {
    onChange({ ...filterValue, tsName: undefined })
    setTsSearch('')
  }

  return {
    showTsDropdown,
    setShowTsDropdown,
    tsSearch,
    setTsSearch,
    handleSelectTS,
    handleRemoveTS,
  }
}
