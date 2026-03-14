import { useState, useEffect } from 'react';
import { Card, Table, Tag, Button, Row, Col, Statistic, Space, message } from 'antd';
import {
  AlertOutlined,
  ReloadOutlined,
  BugOutlined,
  SafetyOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

interface AnomalyEvent {
  id: string;
  timestamp: string;
  severity: string;
  category: string;
  source: string;
  message: string;
  action: string;
  score: number;
}

interface AnomalyStats {
  total_events: number;
  critical: number;
  warning: number;
  info: number;
  npu_utilization: number;
  npu_available: boolean;
  engine_status: string;
  last_scan: string;
}

export default function AnomalyDetection() {
  const [events, setEvents] = useState<AnomalyEvent[]>([]);
  const [stats, setStats] = useState<AnomalyStats | null>(null);
  const [loading, setLoading] = useState(false);

  const fetchData = async () => {
    setLoading(true);
    try {
      const data = await api.get('security/anomaly').json<{ events: AnomalyEvent[]; stats: AnomalyStats }>();
      setEvents(data.events);
      setStats(data.stats);
    } catch {
      message.error('Ошибка загрузки данных аномалий');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchData(); }, []);

  const severityColor: Record<string, string> = {
    critical: 'red',
    warning: 'orange',
    info: 'blue',
  };

  const categoryColor: Record<string, string> = {
    network: 'cyan',
    crypto: 'purple',
    hardware: 'volcano',
    auth: 'red',
  };

  const columns = [
    {
      title: 'Время',
      dataIndex: 'timestamp',
      key: 'time',
      width: 180,
      render: (v: string) => new Date(v).toLocaleString('ru'),
    },
    {
      title: 'Severity',
      dataIndex: 'severity',
      key: 'severity',
      width: 100,
      render: (v: string) => <Tag color={severityColor[v] || 'default'}>{v.toUpperCase()}</Tag>,
    },
    {
      title: 'Категория',
      dataIndex: 'category',
      key: 'category',
      width: 110,
      render: (v: string) => <Tag color={categoryColor[v] || 'default'}>{v}</Tag>,
    },
    {
      title: 'Сообщение',
      dataIndex: 'message',
      key: 'message',
    },
    {
      title: 'Действие',
      dataIndex: 'action',
      key: 'action',
      width: 90,
      render: (v: string) => <Tag color={v === 'block' ? 'red' : 'green'}>{v}</Tag>,
    },
    {
      title: 'Score',
      dataIndex: 'score',
      key: 'score',
      width: 80,
      sorter: (a: AnomalyEvent, b: AnomalyEvent) => a.score - b.score,
      render: (v: number) => (
        <span style={{ color: v > 0.7 ? '#FF4D4F' : v > 0.4 ? '#FAAD14' : '#52C41A' }}>
          {(v * 100).toFixed(0)}%
        </span>
      ),
    },
  ];

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="Всего событий"
              value={stats?.total_events ?? 0}
              prefix={<AlertOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="Критические"
              value={stats?.critical ?? 0}
              valueStyle={{ color: (stats?.critical ?? 0) > 0 ? '#FF4D4F' : '#52C41A' }}
              prefix={<BugOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="NPU"
              value={stats?.npu_available ? `${stats.npu_utilization.toFixed(1)}%` : 'Недоступен'}
              valueStyle={{ color: stats?.npu_available ? '#1890FF' : '#888' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="Движок"
              value={stats?.engine_status === 'rule-based' ? 'Rule-based' : 'NPU ML'}
              prefix={<SafetyOutlined />}
              valueStyle={{ color: '#1890FF' }}
            />
          </Card>
        </Col>
      </Row>

      <Card
        title={<><AlertOutlined /> События аномалий</>}
        style={{ marginTop: 16 }}
        extra={
          <Space>
            {stats?.last_scan && (
              <span style={{ color: '#888', fontSize: 12 }}>
                Последний скан: {new Date(stats.last_scan).toLocaleString('ru')}
              </span>
            )}
            <Button icon={<ReloadOutlined />} loading={loading} onClick={fetchData}>
              Сканировать
            </Button>
          </Space>
        }
      >
        <Table
          dataSource={events}
          columns={columns}
          rowKey="id"
          pagination={false}
          size="small"
          locale={{ emptyText: 'Аномалий не обнаружено' }}
        />
      </Card>
    </div>
  );
}
