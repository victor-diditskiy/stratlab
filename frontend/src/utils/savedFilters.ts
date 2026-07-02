import type { SavedFilter, LabelFilterState } from '../types'

const STORAGE_KEY = 'savedFilters'

export function getSavedFilters(): SavedFilter[] {
  try {
    const data = localStorage.getItem(STORAGE_KEY)
    return data ? JSON.parse(data) : []
  } catch {
    return []
  }
}

export function getSavedFiltersForKey(key: string): SavedFilter[] {
  const all = getSavedFilters()
  return all.filter(f => f.id.startsWith(key + ':'))
}

export function saveFilter(key: string, name: string, filter: LabelFilterState, cubeLabels?: [string, string, string]): SavedFilter {
  const all = getSavedFilters()
  const id = `${key}:${Date.now()}`
  const newFilter: SavedFilter = {
    id,
    name,
    labels: filter.labels,
    labelValues: filter.labelValues,
    tsName: filter.tsName,
    executionID: filter.executionID,
    cubeLabels,
    createdAt: new Date().toISOString(),
  }
  all.push(newFilter)
  localStorage.setItem(STORAGE_KEY, JSON.stringify(all))
  return newFilter
}

export function updateFilterName(id: string, name: string): void {
  const all = getSavedFilters()
  const idx = all.findIndex(f => f.id === id)
  if (idx >= 0) {
    all[idx].name = name
    localStorage.setItem(STORAGE_KEY, JSON.stringify(all))
  }
}

export function deleteFilter(id: string): void {
  const all = getSavedFilters()
  const filtered = all.filter(f => f.id !== id)
  localStorage.setItem(STORAGE_KEY, JSON.stringify(filtered))
}