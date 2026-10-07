import { createChart, ColorType } from 'lightweight-charts';
import { useEffect, useRef } from 'react';
import type { CapitalPoint } from '../../types'

interface CapitalChartProps {
  data: CapitalPoint[];
}

export function CapitalChart({ data }: CapitalChartProps) {
  const chartContainerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<ReturnType<typeof createChart> | null>(null);

  useEffect(() => {
    if (!chartContainerRef.current || data.length === 0) return;

    // Prepare data for line series - lightweight-charts expects yyyy-mm-dd
    const formatDate = (dateStr: string) => dateStr.slice(0, 10);

    const lineData = data.flatMap(d => d.capital == null ? [] : [{
      time: formatDate(d.date),
      value: d.capital,
    }]);

    const percentData = data.flatMap(d => d.profit_percent == null ? [] : [{
      time: formatDate(d.date),
      value: d.profit_percent,
    }]);

    const chart = createChart(chartContainerRef.current, {
      layout: {
        background: { type: ColorType.Solid, color: '#1a1a2e' },
        textColor: '#d1d4dc',
      },
      grid: {
        vertLines: { color: '#2b2b43' },
        horzLines: { color: '#2b2b43' },
      },
      width: chartContainerRef.current.clientWidth,
      height: 800,
      leftPriceScale: {
        visible: true,
        borderColor: '#2b2b43',
      },
      rightPriceScale: {
        visible: true,
        borderColor: '#2b2b43',
      },
      timeScale: {
        timeVisible: true,
        secondsVisible: false,
      },
    });

    // Capital line on left scale
    const capitalSeries = chart.addLineSeries({
      color: '#26a69a',
      lineWidth: 2,
      priceScaleId: 'left',
    });
    if (lineData.length > 0) capitalSeries.setData(lineData);

    // Profit % line on right scale
    const profitSeries = chart.addLineSeries({
      color: '#f59e0b',
      lineWidth: 2,
      priceScaleId: 'right',
      priceFormat: {
        type: 'custom',
        minMove: 0.0001,
        formatter: (value: number) => `${(value * 100).toFixed(2)}%`,
      },
    });
    if (percentData.length > 0) profitSeries.setData(percentData);

    // Configure price scales
    chart.priceScale('left').applyOptions({
      borderColor: '#2b2b43',
    });
    chart.priceScale('right').applyOptions({
      borderColor: '#2b2b43',
    });

    chartRef.current = chart;

    const handleResize = () => {
      if (chartContainerRef.current && chartRef.current) {
        chartRef.current.applyOptions({
          width: chartContainerRef.current.clientWidth,
          height: chartContainerRef.current.clientHeight,
        });
      }
    };

    window.addEventListener('resize', handleResize);

    return () => {
      window.removeEventListener('resize', handleResize);
      if (chartRef.current) {
        chartRef.current.remove();
        chartRef.current = null;
      }
    };
  }, [data]);

  return (
    <div>
      <div ref={chartContainerRef} style={{ width: '100%' }} />
      <div style={{ display: 'flex', gap: 24, marginTop: 12, justifyContent: 'center' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{ width: 16, height: 3, background: '#26a69a', borderRadius: 2 }} />
          <span style={{ color: '#d1d4dc', fontSize: 13 }}>Капитал</span>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{ width: 16, height: 3, background: '#f59e0b', borderRadius: 2 }} />
          <span style={{ color: '#d1d4dc', fontSize: 13 }}>Прибыль (%)</span>
        </div>
      </div>
    </div>
  );
}
