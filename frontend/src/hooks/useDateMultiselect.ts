import { useState, useEffect, useMemo } from 'react'
import { sortDatesDesc } from '../utils/multiFilterHelpers'
import type { LabelFilterState } from '../types'

interface UseDateMultiselectConfig {
  direction: 'from' | 'to'
  labelValuesMap: Record<string, string[]>
  filterValue: LabelFilterState
  onChange: (value: LabelFilterState) => void
}

/**
 * Хук для управления состоянием DateMultiselect.
 * Инкапсулирует поиск, выбор дат, синхронизацию с filterValue и применение.
 */
export function useDateMultiselect({
  direction,
  labelValuesMap,
  filterValue,
  onChange,
}: UseDateMultiselectConfig) {
  const [searchValue, setSearchValue] = useState('')
  const [showDropdown, setShowDropdown] = useState(false)
  const [selectedDates, setSelectedDates] = useState<Set<string>>(new Set())

  // Синхронизация selectedDates с filterValue.parameters
  useEffect(() => {
    const dateValues = filterValue.parameters[`date_${direction}`]
    if (dateValues) {
      setSelectedDates(new Set(dateValues.map(v => String(v).split('T')[0].split(' ')[0])))
    }
  }, [filterValue.parameters, direction])

  const dateSorted = useMemo(
    () => sortDatesDesc(labelValuesMap[`date_${direction}`] || []),
    [labelValuesMap, direction],
  )

  const filteredDates = dateSorted.formattedDates.filter(v =>
    v.includes(searchValue)
  )

  const handleSelectDate = (val: string) => {
    const normalizedDate = val.split('T')[0].split(' ')[0]
    setSelectedDates(prev => {
      const next = new Set(prev)
      if (next.has(normalizedDate)) {
        next.delete(normalizedDate)
      } else {
        next.add(normalizedDate)
      }
      return next
    })
  }

  const handleApply = () => {
    onChange({
      ...filterValue,
      parameters: {
        ...filterValue.parameters,
        [`date_${direction}`]: [...selectedDates],
      },
    })
    setSearchValue('')
    setShowDropdown(false)
  }

  return {
    searchValue,
    showDropdown,
    selectedDates,
    filteredDates,
    onSearchChange: setSearchValue,
    onShowDropdown: setShowDropdown,
    onSelectDate: handleSelectDate,
    onApply: handleApply,
  }
}
