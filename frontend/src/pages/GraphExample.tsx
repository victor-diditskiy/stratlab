import { useMemo } from 'react';
import { LightweightChart } from '../components/charts/LightweightChart';

interface CandleData {
  time: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume?: number;
}

// Generate mock OHLCV data
function generateData(count: number = 50): CandleData[] {
  const data: CandleData[] = [];
  let price = 150;
  const startDate = new Date('2024-01-01');

  for (let i = 0; i < count; i++) {
    const date = new Date(startDate);
    date.setDate(date.getDate() + i);

    const volatility = 5;
    const open = price;
    const close = price + (Math.random() - 0.5) * volatility * 2;
    const high = Math.max(open, close) + Math.random() * volatility;
    const low = Math.min(open, close) - Math.random() * volatility;
    const volume = Math.floor(Math.random() * 1000000);

    data.push({
      time: date.toISOString().split('T')[0],
      open: Number(open.toFixed(2)),
      high: Number(high.toFixed(2)),
      low: Number(low.toFixed(2)),
      close: Number(close.toFixed(2)),
      volume,
    });

    price = close;
  }

  return data;
}

export function GraphExample() {
  const data = useMemo(() => generateData(50), []);

  return (
    <div className="page">
      <h2>Примеры графиков</h2>
      <p style={{ color: '#888', marginBottom: 24 }}>
        TradingView Lightweight Charts — свечи + объёмы
      </p>

      <div className="charts-grid">
        <div className="chart-card" style={{ gridColumn: '1 / -1' }}>
          <LightweightChart data={data} />
        </div>
      </div>
    </div>
  );
}