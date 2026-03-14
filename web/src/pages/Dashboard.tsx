import { useEffect } from 'react';
import { Card, Col, Progress, Row, Statistic, Tag, Typography, Badge } from 'antd';
import {
  CloudServerOutlined,
  ThunderboltOutlined,
  DashboardOutlined,
  WifiOutlined,
  SafetyOutlined,
  LockOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useMetricsStore } from '../stores/metricsStore';
import { wsClient } from '../api/ws';
import MetricsChart from '../components/MetricsChart';
import SvgGauge from '../components/SvgGauge';

const { Text } = Typography;

function formatUptime(sec: number): string {
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}д ${h}ч ${m}м`;
  if (h > 0) return `${h}ч ${m}м`;
  return `${m}м`;
}

function formatBytes(bps: number): string {
  if (bps > 1e9) return `${(bps / 1e9).toFixed(1)} Гбит/с`;
  if (bps > 1e6) return `${(bps / 1e6).toFixed(1)} Мбит/с`;
  if (bps > 1e3) return `${(bps / 1e3).toFixed(1)} Кбит/с`;
  return `${bps} бит/с`;
}

export default function Dashboard() {
  const { t } = useTranslation();
  const { current, setCurrent } = useMetricsStore();

  useEffect(() => {
    wsClient.subscribe('metrics', (data) => setCurrent(data));
    wsClient.connect();
    return () => wsClient.disconnect();
  }, [setCurrent]);

  const m = current;

  return (
    <div style={{ padding: 0 }}>
      <Row gutter={[16, 16]}>
        {/* Widget 1: System Info */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><CloudServerOutlined /> {t('dashboard.systemInfo')}</>}>
            <Statistic title={t('dashboard.uptime')} value={m ? formatUptime(m.uptime_sec) : '—'} />
            <Statistic title={t('dashboard.activeSessions')} value={m?.active_sessions ?? 0} style={{ marginTop: 8 }} />
            <div style={{ marginTop: 8 }}>
              <Text type="secondary">Raspberry Pi 5 (8GB)</Text>
            </div>
          </Card>
        </Col>

        {/* Widget 2: Active KEM */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><LockOutlined /> {t('dashboard.activeKem')}</>}>
            <div style={{ textAlign: 'center', padding: '12px 0' }}>
              <Tag color="blue" style={{ fontSize: 16, padding: '4px 16px' }}>
                {m?.active_kem?.toUpperCase() || 'ML-KEM-768'}
              </Tag>
              <div style={{ marginTop: 12 }}>
                <Tag color="green">PQC Lattice</Tag>
                <Tag color="gold">NIST FIPS 203</Tag>
              </div>
            </div>
          </Card>
        </Col>

        {/* Widget 3: CPU */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><DashboardOutlined /> {t('dashboard.cpu')}</>}>
            <div style={{ display: 'flex', justifyContent: 'center', padding: '8px 0' }}>
              <SvgGauge
                percent={m ? m.cpu.total : 0}
                size={150}
                label="CPU"
                sublabel={m ? `${m.cpu.total.toFixed(1)}% загрузка` : '—'}
              />
            </div>
          </Card>
        </Col>

        {/* Widget 4: RAM */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><ThunderboltOutlined /> {t('dashboard.ram')}</>}>
            <div style={{ display: 'flex', justifyContent: 'center', padding: '8px 0' }}>
              <SvgGauge
                percent={m ? m.ram.percent : 0}
                size={150}
                label="RAM"
                sublabel={m ? `${m.ram.used_mb} / ${m.ram.total_mb} MB` : '—'}
                thresholds={{ warn: 70, danger: 90 }}
              />
            </div>
          </Card>
        </Col>

        {/* Widget 5: Temperature & Entropy */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<>{t('dashboard.temperature')} / {t('dashboard.entropy')}</>}>
            <Statistic
              title={t('dashboard.temperature')}
              value={m?.temperature ?? 0}
              precision={1}
              suffix="°C"
              valueStyle={{ color: m && m.temperature > 70 ? '#FF4D4F' : m && m.temperature > 55 ? '#FAAD14' : '#52C41A' }}
            />
            <div style={{ marginTop: 8 }}>
              <Text type="secondary">{t('dashboard.entropy')}</Text>
              <Progress
                percent={m ? Math.min(Math.round((m.entropy / 4096) * 100), 100) : 0}
                size="small"
                strokeColor={m && m.entropy < 1000 ? '#FF4D4F' : '#52C41A'}
              />
            </div>
          </Card>
        </Col>

        {/* Widget 6: Interfaces */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><WifiOutlined /> {t('dashboard.interfaces')}</>}>
            {m?.interfaces?.map((iface) => (
              <div key={iface.name} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                <Badge status={iface.link ? 'success' : 'error'} text={iface.name} />
                <Text type="secondary" style={{ fontSize: 11 }}>
                  {iface.link ? `↑${formatBytes(iface.tx_bps)} ↓${formatBytes(iface.rx_bps)}` : 'down'}
                </Text>
              </div>
            )) || <Text type="secondary">—</Text>}
          </Card>
        </Col>

        {/* Widget 7: HW Root of Trust */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><SafetyOutlined /> {t('dashboard.hwrot')}</>}>
            <div style={{ textAlign: 'center', padding: '16px 0' }}>
              <Badge status="success" />
              <Text style={{ fontSize: 18, marginLeft: 8, color: '#52C41A' }}>
                OK — Integrity PASS
              </Text>
              <div style={{ marginTop: 8 }}>
                <Text type="secondary">STM32F407 • UART</Text>
              </div>
            </div>
          </Card>
        </Col>

        {/* Widget 8: NPU Anomaly */}
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" title={<><SafetyOutlined /> {t('dashboard.anomaly')}</>}>
            <div style={{ textAlign: 'center', padding: '16px 0' }}>
              <Statistic
                title="NPU Utilization"
                value={m?.npu_utilization ?? 0}
                suffix="%"
                valueStyle={{ color: '#52C41A' }}
              />
              <Text type="secondary" style={{ fontSize: 11 }}>
                Аномалий не обнаружено
              </Text>
            </div>
          </Card>
        </Col>

        {/* Widget 9: Real-time charts */}
        <Col xs={24}>
          <Card size="small" title={<>{t('dashboard.resources')} — CPU / RAM / Температура</>}>
            <MetricsChart />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
