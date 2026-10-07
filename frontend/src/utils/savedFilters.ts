import type { SavedFilter, LabelFilterState } from '../types'
import { canonicalMetricName } from './metricContract'

const STORAGE_KEY = 'savedFilters'

export function getSavedFilters(): SavedFilter[] {
  try {
    const data = localStorage.getItem(STORAGE_KEY)
    if (!data) return []
    const parsed: unknown = JSON.parse(data)
    if (!Array.isArray(parsed)) return []
    const migrated = parsed.map(migrateSavedMetricPreferences)
    if (JSON.stringify(migrated) !== JSON.stringify(parsed)) {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(migrated))
    }
    return migrated as SavedFilter[]
  } catch {
    return []
  }
}

function migrateSavedMetricPreferences(value: unknown): unknown {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return value
  const filter = { ...value } as Record<string, unknown>
  for (const key of ['metric', 'metricKey', 'metric_name', 'cubeMetric']) {
    if (typeof filter[key] === 'string') filter[key] = canonicalMetricName(filter[key] as string)
  }
  return filter
}

export function getSavedFiltersForKey(key: string): SavedFilter[] {
  const all = getSavedFilters()
  return all.filter(f => f.id.startsWith(key + ':'))
}

export function getSavedMetricPreference(key: string, fallback: string): string {
  try {
    const saved = localStorage.getItem(key)
    if (!saved) return fallback
    const canonical = canonicalMetricName(saved)
    if (canonical !== saved) localStorage.setItem(key, canonical)
    return canonical
  } catch {
    return fallback
  }
}

export function saveFilter(key: string, name: string, filter: LabelFilterState, cubeLabels?: [string, string, string]): SavedFilter {
  const all = getSavedFilters()
  const id = `${key}:${Date.now()}`
  const newFilter: SavedFilter = {
    id,
    name,
    parameters: filter.parameters,
    tsName: filter.tsName,
    executionIDs: filter.executionIDs,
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
