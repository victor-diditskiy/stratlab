import { createChart, ColorType } from 'lightweight-charts';
import { useEffect, useRef } from 'react';

interface CandleData {
  time: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume?: number;
}

interface StockChartProps {
  data: CandleData[];
  colors?: {
    backgroundColor?: string;
    textColor?: string;
    gridLinesColor?: string;
    candleUpColor?: string;
    candleDownColor?: string;
  };
}

export function LightweightChart({ data, colors = {} }: StockChartProps) {
  const chartContainerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<ReturnType<typeof createChart> | null>(null);

  const {
    backgroundColor = '#1a1a2e',
    textColor = '#d1d4dc',
    gridLinesColor = '#2b2b43',
    candleUpColor = '#26a69a',
    candleDownColor = '#ef5350',
  } = colors;

  useEffect(() => {
    if (!chartContainerRef.current) return;

    const chart = createChart(chartContainerRef.current, {
      layout: {
        background: { type: ColorType.Solid, color: backgroundColor },
        textColor,
      },
      grid: {
        vertLines: { color: gridLinesColor },
        horzLines: { color: gridLinesColor },
      },
      width: chartContainerRef.current.clientWidth,
      height: 350,
      rightPriceScale: { borderColor: gridLinesColor },
      timeScale: { timeVisible: true, secondsVisible: false },
    });

    const candleSeries = chart.addCandlestickSeries({
      upColor: candleUpColor,
      downColor: candleDownColor,
      borderUpColor: candleUpColor,
      borderDownColor: candleDownColor,
      wickUpColor: candleUpColor,
      wickDownColor: candleDownColor,
    });

    candleSeries.setData(data);
    chartRef.current = chart;

    const handleResize = () => {
      if (chartContainerRef.current && chartRef.current) {
        chartRef.current.applyOptions({ width: chartContainerRef.current.clientWidth });
      }
    };

    window.addEventListener('resize', handleResize);
    return () => {
      window.removeEventListener('resize', handleResize);
      chart.remove();
    };
  }, [data, backgroundColor, textColor, gridLinesColor, candleUpColor, candleDownColor]);

  return (
    <div>
      <h3>TradingView Lightweight Charts</h3>
      <div ref={chartContainerRef} />
    </div>
  );
}