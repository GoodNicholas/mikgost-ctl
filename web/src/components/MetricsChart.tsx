import { useMetricsStore } from '../stores/metricsStore';

export default function MetricsChart() {
  const { history } = useMetricsStore();

  if (history.length < 2) {
    return <div style={{ textAlign: 'center', padding: 40, color: '#888' }}>Ожидание данных...</div>;
  }

  const width = 800;
  const height = 200;
  const padding = { top: 20, right: 20, bottom: 30, left: 50 };
  const chartW = width - padding.left - padding.right;
  const chartH = height - padding.top - padding.bottom;

  const tMin = history[0].timestamp;
  const tMax = history[history.length - 1].timestamp;
  const tRange = tMax - tMin || 1;

  const toX = (t: number) => padding.left + ((t - tMin) / tRange) * chartW;
  const toY = (v: number) => padding.top + chartH - (v / 100) * chartH;

  const makePath = (key: 'cpu' | 'ram' | 'temp') =>
    history
      .map((p, i) => {
        const x = toX(p.timestamp);
        const y = toY(key === 'temp' ? p.temp : p[key]);
        return `${i === 0 ? 'M' : 'L'} ${x} ${y}`;
      })
      .join(' ');

  return (
    <svg viewBox={`0 0 ${width} ${height}`} style={{ width: '100%', height: 200 }}>
      {/* Grid lines */}
      {[0, 25, 50, 75, 100].map((v) => (
        <g key={v}>
          <line
            x1={padding.left} y1={toY(v)} x2={width - padding.right} y2={toY(v)}
            stroke="#333" strokeDasharray="4"
          />
          <text x={padding.left - 8} y={toY(v) + 4} fill="#888" fontSize={10} textAnchor="end">
            {v}%
          </text>
        </g>
      ))}

      {/* Lines */}
      <path d={makePath('cpu')} fill="none" stroke="#1890ff" strokeWidth={2} />
      <path d={makePath('ram')} fill="none" stroke="#52C41A" strokeWidth={2} />
      <path d={makePath('temp')} fill="none" stroke="#FF4D4F" strokeWidth={1.5} strokeDasharray="4" />

      {/* Legend */}
      <circle cx={padding.left + 10} cy={height - 8} r={4} fill="#1890ff" />
      <text x={padding.left + 20} y={height - 4} fill="#ccc" fontSize={11}>CPU</text>
      <circle cx={padding.left + 70} cy={height - 8} r={4} fill="#52C41A" />
      <text x={padding.left + 80} y={height - 4} fill="#ccc" fontSize={11}>RAM</text>
      <circle cx={padding.left + 130} cy={height - 8} r={4} fill="#FF4D4F" />
      <text x={padding.left + 140} y={height - 4} fill="#ccc" fontSize={11}>Temp</text>
    </svg>
  );
}
