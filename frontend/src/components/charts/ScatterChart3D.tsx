import { useEffect, useRef, useMemo, useCallback } from 'react'
import { lightningChart, Chart3D, PointSeries3D, ColorHEX, SolidFill } from '@lightningchart/lcjs'
import type { GeneralReportItem } from '../../types'
import { canonicalScatterCoordinates } from '../../utils/metrics'

interface Point3D {
  x: number
  y: number
  z: number
  report: GeneralReportItem
  year: number
}

interface YearGroup {
  year: number
  points: Point3D[]
  series: PointSeries3D | null
}

// Цвета для разных лет (от старых к новым)
const YEAR_COLORS = [
  '#FF6B6B', // 2024 и ранее - красный
  '#4ECDC4', // 2025 - бирюзовый
  '#45B7D1', // 2026 - синий
  '#96CEB4', // 2027 - зеленый
  '#FFEAA7', // 2028 - желтый
  '#DDA0DD', // 2029 - фиолетовый
  '#98D8C8', // 2030 - мятный
]

const getColorForYear = (year: number, minYear: number): string => {
  const index = Math.min(year - minYear, YEAR_COLORS.length - 1)
  return YEAR_COLORS[index]
}

interface ScatterChart3DProps {
  reports: GeneralReportItem[]
  onPointSelect?: (report: GeneralReportItem | undefined) => void
  xLabel?: string
  yLabel?: string
  zLabel?: string
}

const ScatterChart3D = ({ reports = [], onPointSelect, xLabel = 'X', yLabel = 'Y', zLabel = 'Z' }: ScatterChart3DProps) => {
  const chartContainerRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<Chart3D | null>(null)
  const yearGroupsRef = useRef<YearGroup[]>([])
  const pointsRef = useRef<Point3D[]>([])
  const onPointSelectRef = useRef(onPointSelect)

  // Convert reports to 3D points grouped by year
  const yearGroups: YearGroup[] = useMemo(() => {
    // Extract year from created_at
    const getYear = (dateStr: string) => {
      const year = new Date(dateStr).getFullYear()
      return isNaN(year) ? 2024 : year
    }

    // Group reports by year
    const groups: Record<number, Point3D[]> = {}
    reports.forEach(report => {
      const coordinates = canonicalScatterCoordinates(report)
      if (!coordinates) return
      const year = getYear(report.created_at)
      if (!groups[year]) {
        groups[year] = []
      }
      groups[year].push({
        ...coordinates,
        report,
        year,
      })
    })

    // Sort years
    const sortedYears = Object.keys(groups).map(Number).sort()

    // Create year groups with colors
    return sortedYears.map(year => ({
      year,
      points: groups[year],
      series: null as PointSeries3D | null,
    }))
  }, [reports])

  // Keep refs up to date
  useEffect(() => {
    pointsRef.current = yearGroups.flatMap(g => g.points)
  }, [yearGroups])

  useEffect(() => {
    onPointSelectRef.current = onPointSelect
  }, [onPointSelect])

  // Handle cursor target change
  const handleCursorChange = useCallback((event: { hit?: { x: number; y: number; z: number } }) => {
    const hit = event.hit
    if (!hit) {
      onPointSelectRef.current?.(undefined)
      return
    }
    // Find report by coordinates (with tolerance)
    const point = pointsRef.current.find(p =>
      Math.abs(p.x - hit.x) < 0.01 &&
      Math.abs(p.y - hit.y) < 0.01 &&
      Math.abs(p.z - hit.z) < 0.01
    )
    if (point) {
      onPointSelectRef.current?.(point.report)
    }
  }, [])

  // Create chart and setup event listener
  useEffect(() => {
    if (!chartContainerRef.current) return

    const lc = lightningChart({
      license: "0002-n/xqDa3mVF2f4Md6+pBFRjf7XwxcLgD4arJSGVVJhejJbuCYS56PI1rlyNQfZ5/p9UOSzhHxQFVK4axDWvQ+g9czbdBx-MEUCIAETUhHUZ5YafYsDp1uAsNnSlWbhiVVEAZfaskhaCURJAiEAhYNTA6spx0SURgBQKugxkzE5fFvfY8dBZh8cTzHV20Y=",
      licenseInformation: {
        appTitle: "LightningChart JS Trial",
        company: "LightningChart Ltd."
      },
    })
    const chart = lc.Chart3D({
      container: chartContainerRef.current,
    })

    chartRef.current = chart
    chart.setTitle('3D Scatter Plot')

    // Set axis titles
    chart.getDefaultAxisX().setTitle(xLabel)
    chart.getDefaultAxisY().setTitle(yLabel)
    chart.getDefaultAxisZ().setTitle(zLabel)

    // Add cursor event listener
    const handleCursor = (event: { hit?: { x: number; y: number; z: number } }) => handleCursorChange(event)
    chart.addEventListener('cursortargetchange', handleCursor)

    return () => {
      chart.dispose()
    }
  }, [xLabel, yLabel, zLabel, handleCursorChange])

  // Update points when they change - create separate series for each year
  useEffect(() => {
    const chart = chartRef.current
    if (!chart) return

    // Clear existing series
    chart.getSeries().forEach(s => s.dispose())
    if (yearGroups.length === 0) {
      yearGroupsRef.current = []
      return
    }

    const minYear = Math.min(...yearGroups.map(g => g.year))
    yearGroupsRef.current = []

    // Create series for each year
    yearGroups.forEach(group => {
      const color = getColorForYear(group.year, minYear)
      const series = chart.addPointSeries()
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      ;(series as any).setPointStyle({
        size: 10,
        shape: 'sphere',
        fillStyle: new SolidFill({ color: ColorHEX(color) })
      })

      if (group.points.length > 0) {
        const simplePoints = group.points.map(p => ({ x: p.x, y: p.y, z: p.z }))
        series.add(simplePoints)
      }

      // Store reference for cleanup
      const groupRef: YearGroup = { ...group, series }
      yearGroupsRef.current.push(groupRef)
    })
  }, [yearGroups])

  return (
    <div
      ref={chartContainerRef}
      style={{ width: '100%', minHeight: '600px', height: '80%', background: '#1a1a1a' }}
    />
  )
}

export default ScatterChart3D
