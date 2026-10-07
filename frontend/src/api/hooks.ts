import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { config } from '../config'
import { ApiError } from './errors'
import { normalizeReportMetrics, parseReportData } from '../utils/api'
import { normalizeExecution, normalizeGeneralReport } from '../utils/metricContract'
import type { GeneralReportItem, Execution, Report, CapitalReportData, DealListReportData, DealItem } from '../types'

// --- Ключи кэша ---
export const queryKeys = {
  reports: (params: string) => ['reports', params] as const,
  executions: (params: string) => ['executions', params] as const,
  reportByExecution: (id: string) => ['reports', 'by-execution', id] as const,
  health: ['health'] as const,
  deals: (id: string) => ['deals', id] as const,
  labels: ['labels'] as const,
  tradingSystems: ['trading-systems'] as const,
  labelValues: ['label-values'] as const,
  scenarioFilters: ['scenario-filters'] as const,
}

// --- Вспомогательная утилита для fetch ---
async function apiFetch<T>(path: string, signal?: AbortSignal, init?: RequestInit): Promise<T> {
  const res = await fetch(`${config.apiBaseUrl}${path}`, { signal, ...init })
  if (!res.ok) {
    const text = await res.text().catch(() => '')
    throw new ApiError(res.status, text)
  }
  return res.json()
}

// --- Запросы ---

/** GET /api/v2/reports/general — общие отчёты (flat response) */
export function useGeneralReports(paramsString: string) {
  return useQuery({
    queryKey: queryKeys.reports('general:' + paramsString),
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ reports: GeneralReportItem[] }>(
        `/api/v2/reports/general?${paramsString}`, signal,
      )
      return (data.reports ?? []).map(report => normalizeGeneralReport(report)) as unknown as GeneralReportItem[]
    },
    enabled: paramsString.length > 0,
  })
}

/** GET /api/v1/reports — отчёты (старый формат с data/report_type) */
export function useReports(paramsString: string) {
  return useQuery({
    queryKey: queryKeys.reports('v1:' + paramsString),
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ reports: Report[] }>(
        `/api/v1/reports?${paramsString}`, signal,
      )
      return (data.reports ?? []).map(report => {
        if (report.report_type !== 'general') return report
        const normalized = normalizeReportMetrics(report.data)
        return normalized ? { ...report, data: JSON.stringify(normalized) } : report
      })
    },
    enabled: paramsString.length > 0,
  })
}

/** GET /api/v1/executions — список прогонов */
export function useExecutions(paramsString: string) {
  return useQuery({
    queryKey: queryKeys.executions(paramsString),
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ executions: Execution[] }>(
        `/api/v1/executions?${paramsString}`, signal,
      )
      return (data.executions ?? []).map(execution => normalizeExecution(execution)) as unknown as Execution[]
    },
    enabled: paramsString.length > 0,
  })
}

/** GET /api/v2/reports/general?execution_id=X — одиночный общий отчёт по прогону */
export function useReportByExecution(executionId: string | null) {
  return useQuery({
    queryKey: queryKeys.reportByExecution(executionId ?? ''),
    queryFn: async ({ signal }) => {
      const params = new URLSearchParams({ execution_id: executionId! })
      const data = await apiFetch<{ reports: GeneralReportItem[] }>(
        `/api/v2/reports/general?${params}`, signal,
      )
      const report = data.reports?.[0]
      return report ? normalizeGeneralReport(report) as unknown as GeneralReportItem : null
    },
    enabled: !!executionId,
  })
}

/** GET /api/v1/reports?execution_id=X — находит capital report по execution */
export function useCapitalReport(executionId: string | null) {
  return useQuery({
    queryKey: [...queryKeys.reportByExecution(executionId ?? ''), 'capital'],
    queryFn: async ({ signal }) => {
      const params = new URLSearchParams({ execution_id: executionId! })
      const data = await apiFetch<{ reports: Report[] }>(
        `/api/v1/reports?${params}`, signal,
      )
      const capitalReport = data.reports?.find(r => r.report_type === 'capital')
      if (!capitalReport) return null

      return parseReportData<CapitalReportData>(capitalReport.data)
    },
    enabled: !!executionId,
  })
}

// --- Справочные данные (labels, trading systems) ---

/** GET /api/v1/execution_labels — список меток */
export function useExecutionLabels() {
  return useQuery({
    queryKey: queryKeys.labels,
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ labels: { name: string }[] }>('/api/v1/execution_labels', signal)
      return data.labels?.map(l => l.name) ?? []
    },
    staleTime: 5 * 60 * 1000,
  })
}

/** GET /api/v1/available-trading-systems — список торговых систем */
export function useTradingSystems() {
  return useQuery({
    queryKey: queryKeys.tradingSystems,
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ trading_systems: string[] }>('/api/v1/available-trading-systems', signal)
      return data.trading_systems ?? []
    },
    staleTime: 5 * 60 * 1000,
  })
}

/** GET /api/v1/label_values — значения меток */
export function useLabelValues() {
  return useQuery({
    queryKey: queryKeys.labelValues,
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ labels: { label: string; values: string[] }[] }>('/api/v1/label_values', signal)
      const map: Record<string, string[]> = {}
      data.labels?.forEach(item => { map[item.label] = item.values ?? [] })
      return map
    },
    staleTime: 5 * 60 * 1000,
  })
}

/** GET /api/v1/health — проверка доступности API */
export function useHealth() {
  return useQuery({
    queryKey: queryKeys.health,
    queryFn: async ({ signal }) => {
      const res = await fetch(`${config.apiBaseUrl}/api/v1/health`, { signal })
      return res.ok
    },
    staleTime: 0,
    refetchInterval: 5000,
    initialData: null as boolean | null,
  })
}

export interface ScenarioFilter {
  name: string
  trading_system: string
  parameters: { name: string; type: string; values?: string[] }[]
}

/** GET /api/v1/scenario-filters — стандартные фильтры */
export function useScenarioFilters(opts?: { enabled?: boolean }) {
  return useQuery({
    queryKey: queryKeys.scenarioFilters,
    queryFn: async ({ signal }) => {
      const data = await apiFetch<{ scenarios: ScenarioFilter[] }>('/api/v1/scenario-filters', signal)
      return data.scenarios ?? []
    },
    enabled: opts?.enabled,
    staleTime: 30_000,
  })
}

/** GET /api/v1/deals?execution_id=X — сделки по прогону */
export function useDeals(executionId: string | null) {
  return useQuery({
    queryKey: queryKeys.deals(executionId ?? ''),
    queryFn: async ({ signal }) => {
      const params = new URLSearchParams({ execution_id: executionId! })
      const data = await apiFetch<DealListReportData>(
        `/api/v1/deals?${params}`, signal,
      )
      // API возвращает deal_type, а тип DealItem ожидает type
      return data.deals.map(d => ({ ...d, type: d.deal_type ?? d.type })) as DealItem[]
    },
    enabled: !!executionId,
    staleTime: Infinity,
  })
}

// --- Мутации ---

/** DELETE /api/v1/executions — удаление прогонов */
export function useDeleteExecutions() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (ids: string[]) => {
      const data = await apiFetch<{ deleted_count: number }>('/api/v1/executions', undefined, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ids }),
      })
      return data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['executions'] })
    },
  })
}
