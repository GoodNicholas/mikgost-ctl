import { useMemo } from 'react';

interface SvgGaugeProps {
  percent: number;
  size?: number;
  label?: string;
  sublabel?: string;
  thresholds?: { warn: number; danger: number };
}

const COLORS = {
  ok: '#52C41A',
  warn: '#FAAD14',
  danger: '#FF4D4F',
  track: 'rgba(255,255,255,0.10)',
  text: '#ffffffd9',
  sub: '#ffffff73',
};

export default function SvgGauge({
  percent,
  size = 140,
  label,
  sublabel,
  thresholds = { warn: 60, danger: 85 },
}: SvgGaugeProps) {
  const clamp = Math.max(0, Math.min(100, percent));
  const color =
    clamp >= thresholds.danger
      ? COLORS.danger
      : clamp >= thresholds.warn
        ? COLORS.warn
        : COLORS.ok;

  // Arc geometry: 240° sweep (from 150° to 390°)
  const cx = size / 2;
  const cy = size / 2;
  const r = size * 0.36;
  const strokeW = size * 0.09;
  const startAngle = 150;
  const sweepAngle = 240;
  const endAngle = startAngle + sweepAngle;

  const polarToCart = (angle: number) => {
    const rad = ((angle - 90) * Math.PI) / 180;
    return { x: cx + r * Math.cos(rad), y: cy + r * Math.sin(rad) };
  };

  const arcPath = (from: number, to: number) => {
    const s = polarToCart(from);
    const e = polarToCart(to);
    const large = to - from > 180 ? 1 : 0;
    return `M ${s.x} ${s.y} A ${r} ${r} 0 ${large} 1 ${e.x} ${e.y}`;
  };

  const filterId = useMemo(() => `glow-${Math.random().toString(36).slice(2, 8)}`, []);
  const gradId = useMemo(() => `grad-${Math.random().toString(36).slice(2, 8)}`, []);

  const valueAngle = startAngle + (clamp / 100) * sweepAngle;

  // Tick marks at 0, 25, 50, 75, 100
  const ticks = [0, 25, 50, 75, 100];
  const tickInner = r - strokeW / 2 - 2;
  const tickOuter = r + strokeW / 2 + 2;

  const vbSize = size;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
      <svg
        width={size}
        height={size}
        viewBox={`0 0 ${vbSize} ${vbSize}`}
      >
        <defs>
          <linearGradient id={gradId} x1="0%" y1="100%" x2="100%" y2="0%">
            <stop offset="0%" stopColor={COLORS.ok} />
            <stop offset="60%" stopColor={COLORS.warn} />
            <stop offset="100%" stopColor={COLORS.danger} />
          </linearGradient>
          <filter id={filterId} x="-20%" y="-20%" width="140%" height="140%">
            <feGaussianBlur stdDeviation="3" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>

        {/* Background track */}
        <path
          d={arcPath(startAngle, endAngle)}
          fill="none"
          stroke={COLORS.track}
          strokeWidth={strokeW}
          strokeLinecap="round"
        />

        {/* Value arc */}
        {clamp > 0.5 && (
          <path
            d={arcPath(startAngle, valueAngle)}
            fill="none"
            stroke={`url(#${gradId})`}
            strokeWidth={strokeW}
            strokeLinecap="round"
            filter={`url(#${filterId})`}
          />
        )}

        {/* Tick marks */}
        {ticks.map((t) => {
          const angle = startAngle + (t / 100) * sweepAngle;
          const rad = ((angle - 90) * Math.PI) / 180;
          const inner = { x: cx + tickInner * Math.cos(rad), y: cy + tickInner * Math.sin(rad) };
          const outer = { x: cx + tickOuter * Math.cos(rad), y: cy + tickOuter * Math.sin(rad) };
          return (
            <g key={t}>
              <line
                x1={inner.x} y1={inner.y}
                x2={outer.x} y2={outer.y}
                stroke="rgba(255,255,255,0.25)"
                strokeWidth={1.5}
              />
              {/* Tick label */}
              <text
                x={cx + (r + strokeW / 2 + 12) * Math.cos(rad)}
                y={cy + (r + strokeW / 2 + 12) * Math.sin(rad)}
                textAnchor="middle"
                dominantBaseline="central"
                fill="rgba(255,255,255,0.3)"
                fontSize={size * 0.065}
              >
                {t}
              </text>
            </g>
          );
        })}

        {/* Center value */}
        <text
          x={cx}
          y={cy - size * 0.04}
          textAnchor="middle"
          dominantBaseline="central"
          fill={color}
          fontSize={size * 0.24}
          fontWeight={700}
          fontFamily="'JetBrains Mono', 'SF Mono', monospace"
        >
          {Math.round(clamp)}
        </text>
        <text
          x={cx}
          y={cy + size * 0.11}
          textAnchor="middle"
          fill={COLORS.sub}
          fontSize={size * 0.1}
        >
          %
        </text>
      </svg>
      {label && (
        <div style={{ marginTop: -8, textAlign: 'center' }}>
          <div style={{ color: COLORS.text, fontSize: 13, fontWeight: 500 }}>{label}</div>
          {sublabel && (
            <div style={{ color: COLORS.sub, fontSize: 11 }}>{sublabel}</div>
          )}
        </div>
      )}
    </div>
  );
}
