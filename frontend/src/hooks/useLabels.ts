import { useState, useEffect } from 'react'
import { config } from '../config'

interface ExecutionLabel {
  name: string
}

interface LabelValuesItem {
  label: string
  values: string[]
}

interface LabelsState {
  availableLabels: string[]
  availableTradingSystems: string[]
  labelValuesMap: Record<string, string[]>
  loading: boolean
}

/**
 * Хук для загрузки и управления метками, торговыми системами и значениями меток
 */
export function useLabels(): LabelsState {
  const [availableLabels, setAvailableLabels] = useState<string[]>([])
  const [availableTradingSystems, setAvailableTradingSystems] = useState<string[]>([])
  const [labelValuesMap, setLabelValuesMap] = useState<Record<string, string[]>>({})
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const fetchLabels = async () => {
      setLoading(true)
      try {
        const [labelsRes, tsRes, labelValuesRes] = await Promise.all([
          fetch(`${config.apiBaseUrl}/api/v1/execution_labels`),
          fetch(`${config.apiBaseUrl}/api/v1/available-trading-systems`),
          fetch(`${config.apiBaseUrl}/api/v1/label_values`),
        ])
        const labelsData = await labelsRes.json()
        const tsData = await tsRes.json()
        const labelValuesData = await labelValuesRes.json()

        setAvailableLabels(labelsData.labels?.map((l: ExecutionLabel) => l.name) || [])
        setAvailableTradingSystems(tsData.trading_systems || [])

        // Build label values map
        const map: Record<string, string[]> = {}
        labelValuesData.labels?.forEach((item: LabelValuesItem) => {
          map[item.label] = item.values || []
        })
        setLabelValuesMap(map)
      } catch (err) {
        console.error('Failed to fetch labels:', err)
        setAvailableLabels([])
        setAvailableTradingSystems([])
        setLabelValuesMap({})
      } finally {
        setLoading(false)
      }
    }
    fetchLabels()
  }, [])

  return {
    availableLabels,
    availableTradingSystems,
    labelValuesMap,
    loading,
  }
}