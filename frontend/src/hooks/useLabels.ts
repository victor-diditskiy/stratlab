import { useExecutionLabels, useTradingSystems, useLabelValues } from '../api/hooks'

interface LabelsState {
  availableLabels: string[]
  availableTradingSystems: string[]
  labelValuesMap: Record<string, string[]>
  loading: boolean
}

/**
 * Хук для загрузки справочных данных (метки, ТС, значения меток).
 * Данные кэшируются через React Query с staleTime: 5 мин.
 */
export function useLabels(): LabelsState {
  const labels = useExecutionLabels()
  const tradingSystems = useTradingSystems()
  const labelValues = useLabelValues()

  return {
    availableLabels: labels.data ?? [],
    availableTradingSystems: tradingSystems.data ?? [],
    labelValuesMap: labelValues.data ?? {},
    loading: labels.isFetching || tradingSystems.isFetching || labelValues.isFetching,
  }
}