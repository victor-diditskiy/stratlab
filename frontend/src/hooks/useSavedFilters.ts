import { useState, useEffect, useMemo } from 'react'
import {
  getSavedFilters,
  saveFilter as saveFilterToStorage,
  updateFilterName,
  deleteFilter as deleteFilterFromStorage,
} from '../utils/savedFilters'
import type { SavedFilter, LabelFilterState } from '../types'

interface UseSavedFiltersConfig {
  storageKey: string
  filterValue: LabelFilterState
  cubeLabels?: [string, string, string]
  onSaveFilter?: (name: string) => void
  onDeleteFilter?: (id: string) => void
}

/**
 * Хук для управления кастомными фильтрами (сохранение, редактирование, удаление).
 */
export function useSavedFilters({
  storageKey,
  filterValue,
  cubeLabels,
  onSaveFilter,
  onDeleteFilter,
}: UseSavedFiltersConfig) {
  const [saveName, setSaveName] = useState('')
  const [editingFilterId, setEditingFilterId] = useState<string | null>(null)
  const [editingFilterName, setEditingFilterName] = useState('')
  const [showSaveModal, setShowSaveModal] = useState(false)
  const [showSavedDropdown, setShowSavedDropdown] = useState(false)
  const [filtersTrigger, setFiltersTrigger] = useState(0)
  const [expandedFilters, setExpandedFilters] = useState<Set<string>>(new Set())

  const allSavedFilters = useMemo(() => {
    const all = getSavedFilters()
    const currentKey = storageKey
    return [...all].sort((a, b) => {
      const aIsCurrent = a.id.startsWith(currentKey + ':')
      const bIsCurrent = b.id.startsWith(currentKey + ':')
      if (aIsCurrent && !bIsCurrent) return -1
      if (!aIsCurrent && bIsCurrent) return 1
      return 0
    })
  }, [storageKey, filtersTrigger])

  // Закрытие окна загрузки при клике вне
  useEffect(() => {
    if (!showSavedDropdown) return
    const handleClickOutside = () => setShowSavedDropdown(false)
    document.addEventListener('click', handleClickOutside)
    return () => document.removeEventListener('click', handleClickOutside)
  }, [showSavedDropdown])

  const toggleFilterExpand = (filterId: string) => {
    setExpandedFilters(prev => {
      const next = new Set(prev)
      if (next.has(filterId)) {
        next.delete(filterId)
      } else {
        next.add(filterId)
      }
      return next
    })
  }

  const handleSaveNewFilter = () => {
    if (saveName.trim()) {
      saveFilterToStorage(storageKey, saveName.trim(), filterValue, cubeLabels)
      onSaveFilter?.(saveName.trim())
      setShowSaveModal(false)
      setSaveName('')
      setFiltersTrigger(t => t + 1)
    }
  }

  const handleStartEdit = (filter: SavedFilter) => {
    setEditingFilterId(filter.id)
    setEditingFilterName(filter.name)
  }

  const handleSaveEdit = () => {
    if (editingFilterId && editingFilterName.trim()) {
      updateFilterName(editingFilterId, editingFilterName.trim())
      setFiltersTrigger(t => t + 1)
      setEditingFilterId(null)
      setEditingFilterName('')
    }
  }

  const handleCancelEdit = () => {
    setEditingFilterId(null)
    setEditingFilterName('')
  }

  const handleDeleteFilter = (filterId: string) => {
    deleteFilterFromStorage(filterId)
    onDeleteFilter?.(filterId)
    setFiltersTrigger(t => t + 1)
  }

  return {
    saveName,
    setSaveName,
    editingFilterId,
    editingFilterName,
    setEditingFilterName,
    showSaveModal,
    setShowSaveModal,
    showSavedDropdown,
    setShowSavedDropdown,
    expandedFilters,
    allSavedFilters,
    toggleFilterExpand,
    handleSaveNewFilter,
    handleStartEdit,
    handleSaveEdit,
    handleCancelEdit,
    handleDeleteFilter,
  }
}
