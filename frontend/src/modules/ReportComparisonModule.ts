import { useState, useEffect, type Dispatch, type SetStateAction } from 'react'

const STORAGE_KEY = 'comparisonReportIds'

// Хук для получения списка ID с localStorage
export function useComparisonReportIds(): [string[], Dispatch<SetStateAction<string[]>>] {
  const [ids, setIds] = useState<string[]>(() => {
    const saved = localStorage.getItem(STORAGE_KEY)
    return saved ? JSON.parse(saved) : []
  })

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(ids))
  }, [ids])

  return [ids, setIds]
}

// Добавить в сравнение
export function addToComparison(_ids: string[], setIds: Dispatch<SetStateAction<string[]>>, reportId: string) {
  const saved = localStorage.getItem(STORAGE_KEY)
  const currentIds = saved ? JSON.parse(saved) : []

  if (!currentIds.includes(reportId)) {
    const newIds = [...currentIds, reportId]
    setIds(newIds)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(newIds))
  }
}

// Добавить и перейти к сравнению
export function addAndGoToComparison(_ids: string[], setIds: Dispatch<SetStateAction<string[]>>, reportId: string) {
  const saved = localStorage.getItem(STORAGE_KEY)
  const currentIds = saved ? JSON.parse(saved) : []

  const newIds = currentIds.includes(reportId) ? currentIds : [...currentIds, reportId]
  setIds(newIds)
  localStorage.setItem(STORAGE_KEY, JSON.stringify(newIds))
  window.open(`/analytics/comparison?ids=${encodeURIComponent(JSON.stringify(newIds))}`, '_blank')
}

// Убрать из сравнения
export function removeFromComparison(_ids: string[], setIds: Dispatch<SetStateAction<string[]>>, reportId: string) {
  const saved = localStorage.getItem(STORAGE_KEY)
  const currentIds = saved ? JSON.parse(saved) : []

  const newIds = currentIds.filter((id: string) => id !== reportId)
  setIds(newIds)
  localStorage.setItem(STORAGE_KEY, JSON.stringify(newIds))
}

// Открыть отчет
export function openReport(reportId: string) {
  window.open(`/reports?ids=${encodeURIComponent(JSON.stringify([reportId]))}`, '_blank')
}

// Открыть прогон
export function openExecution(executionId: string) {
  window.open(`/executions?execution_id=${encodeURIComponent(executionId)}`, '_blank')
}

// Проверить, находится ли ID в списке
export function isInComparison(ids: string[], reportId: string): boolean {
  return ids.includes(reportId)
}