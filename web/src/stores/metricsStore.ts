import { create } from 'zustand';

interface InterfaceMetrics {
  name: string;
  link: boolean;
  tx_bps: number;
  rx_bps: number;
  ip_address: string;
  speed_mbps: number;
}

interface Metrics {
  cpu: { total: number; cores?: number[] };
  ram: { used_mb: number; total_mb: number; percent: number };
  temperature: number;
  entropy: number;
  npu_utilization: number;
  interfaces: InterfaceMetrics[];
  active_sessions: number;
  active_kem: string;
  uptime_sec: number;
}

interface MetricsState {
  current: Metrics | null;
  history: { timestamp: number; cpu: number; ram: number; temp: number }[];
  setCurrent: (m: Metrics) => void;
}

const MAX_HISTORY = 300; // 5 minutes at 1s interval

export const useMetricsStore = create<MetricsState>((set) => ({
  current: null,
  history: [],
  setCurrent: (m) =>
    set((state) => {
      const entry = {
        timestamp: Date.now(),
        cpu: m.cpu.total,
        ram: m.ram.percent,
        temp: m.temperature,
      };
      const history = [...state.history, entry].slice(-MAX_HISTORY);
      return { current: m, history };
    }),
}));
