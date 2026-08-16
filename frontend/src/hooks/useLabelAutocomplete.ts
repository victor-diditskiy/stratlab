import { useState, useEffect } from 'react'
import type { LabelFilterState } from '../types'

interface UseLabelAutocompleteConfig {
  availableLabels: string[]
  labelValuesMap: Record<string, string[]>
  filterValue: LabelFilterState
  maxLabels?: number
  disableLabelsOnly?: boolean
}

/**
 * Хук для управления состоянием автокомплита меток в MultiFilter.
 *
 * Инкапсулирует:
 * - labelSearch / selectedLabel / labelValue / selectedValues
 * - showLabelDropdown / showLabelValueDropdown
 * - handleLabelSearchChange (поиск + автоподбор метки + синхронизация)
 * - handleSelectLabel / handleToggleLabelValue
 */
export function useLabelAutocomplete({
  availableLabels,
  labelValuesMap,
  filterValue,
  maxLabels,
  disableLabelsOnly,
}: UseLabelAutocompleteConfig) {
  const [labelSearch, setLabelSearch] = useState('')
  const [selectedLabel, setSelectedLabel] = useState('')
  const [showLabelDropdown, setShowLabelDropdown] = useState(false)
  const [showLabelValueDropdown, setShowLabelValueDropdown] = useState(false)
  const [labelValue, setLabelValue] = useState('')
  const [selectedValues, setSelectedValues] = useState<Set<string>>(new Set())

  // Синхронизация selectedValues с filterValue.parameters при смене метки
  useEffect(() => {
    if (selectedLabel && filterValue.parameters[selectedLabel]) {
      setSelectedValues(new Set(filterValue.parameters[selectedLabel].map(v => String(v))))
    }
  }, [filterValue.parameters, selectedLabel])

  const labelValues = selectedLabel ? (labelValuesMap[selectedLabel] || []) : []
  const filteredLabelValues = labelValues
    .filter(v => v.toLowerCase().includes(labelValue.toLowerCase()))
    .sort((a, b) => {
      const numA = parseFloat(a)
      const numB = parseFloat(b)
      if (!isNaN(numA) && !isNaN(numB) && a === String(numA) && b === String(numB)) {
        return numA - numB
      }
      return a.localeCompare(b)
    })

  const handleLabelSearchChange = (v: string) => {
    setLabelSearch(v)
    const matchedLabel = availableLabels.find(l => l.toLowerCase() === v.toLowerCase())
    const labelToUse = matchedLabel || v
    setSelectedLabel(labelToUse)
    const existingValues = filterValue.parameters[labelToUse]
    setSelectedValues(existingValues
      ? new Set(existingValues.map(v => String(v)))
      : new Set(),
    )
  }

  const handleSelectLabel = (label: string) => {
    setSelectedLabel(label)
    setLabelSearch(label)
    setShowLabelDropdown(false)
    setLabelValue('')
    const existingValues = filterValue.parameters[label]
    setSelectedValues(existingValues
      ? new Set(existingValues.map(v => String(v)))
      : new Set(),
    )
    setShowLabelValueDropdown(true)
  }

  const handleToggleLabelValue = (val: string) => {
    const existingValues = filterValue.parameters[selectedLabel] || []
    if (existingValues.includes(val)) return

    setSelectedValues(prev => {
      const next = new Set(prev)
      if (next.has(val)) {
        next.delete(val)
      } else {
        next.add(val)
      }
      return next
    })
  }

  const isLabelAddDisabled = Boolean(
    (!selectedLabel) ||
    (selectedLabel && labelValue.trim() === '' && selectedValues.size === 0 && !filterValue.parameters[selectedLabel] && (
      disableLabelsOnly ||
      (maxLabels !== undefined && Object.keys(filterValue.parameters).length >= maxLabels)
    ))
  )

  const resetLabelState = () => {
    setLabelSearch('')
    setSelectedLabel('')
    setLabelValue('')
    setSelectedValues(new Set())
    setShowLabelDropdown(false)
    setShowLabelValueDropdown(false)
  }

  return {
    // Состояние
    labelSearch,
    selectedLabel,
    showLabelDropdown,
    showLabelValueDropdown,
    labelValue,
    filteredLabelValues,
    selectedValues,

    // Флаги
    isLabelAddDisabled,

    // Сеттеры (проброшенные)
    setShowLabelDropdown,
    setShowLabelValueDropdown,
    setLabelValue,

    // Обработчики
    handleLabelSearchChange,
    handleSelectLabel,
    handleToggleLabelValue,
    resetLabelState,
  }
}
