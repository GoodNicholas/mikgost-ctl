import { useEffect, useState } from 'react';
import { Card, Table, Tag, Badge, Typography, message } from 'antd';
import { GlobalOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface NetInterface {
  name: string;
  type: string;
  mac: string;
  ipv4: string;
  ipv6: string;
  mtu: number;
  speed: string;
  status: string;
  rx_bytes: number;
  tx_bytes: number;
  flags: string[];
}

function formatBytes(bytes: number): string {
  if (bytes > 1e9) return `${(bytes / 1e9).toFixed(1)} ГБ`;
  if (bytes > 1e6) return `${(bytes / 1e6).toFixed(1)} МБ`;
  return `${(bytes / 1e3).toFixed(1)} КБ`;
}

const typeColors: Record<string, string> = { ethernet: 'blue', wireless: 'green', loopback: 'default', tunnel: 'purple' };

export default function Interfaces() {
  const [interfaces, setInterfaces] = useState<NetInterface[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('network/interfaces').json<{ interfaces: NetInterface[] }>()
      .then(data => setInterfaces(data.interfaces))
      .catch(() => message.error('Не удалось загрузить интерфейсы'))
      .finally(() => setLoading(false));
  }, []);

  const columns = [
    {
      title: 'Статус',
      dataIndex: 'status',
      key: 'status',
      width: 70,
      render: (s: string) => <Badge status={s === 'up' ? 'success' : 'error'} text={s.toUpperCase()} />,
    },
    { title: 'Интерфейс', dataIndex: 'name', key: 'name', render: (n: string) => <Text strong>{n}</Text> },
    { title: 'Тип', dataIndex: 'type', key: 'type', render: (t: string) => <Tag color={typeColors[t]}>{t}</Tag> },
    { title: 'IPv4', dataIndex: 'ipv4', key: 'ipv4', render: (v: string) => v || '—' },
    { title: 'MAC', dataIndex: 'mac', key: 'mac', render: (m: string) => <Text code style={{ fontSize: 11 }}>{m || '—'}</Text> },
    { title: 'MTU', dataIndex: 'mtu', key: 'mtu' },
    { title: 'Скорость', dataIndex: 'speed', key: 'speed', render: (s: string) => s || '—' },
    {
      title: 'Трафик',
      key: 'traffic',
      render: (_: any, r: NetInterface) => r.status === 'up'
        ? <Text type="secondary" style={{ fontSize: 12 }}>↑{formatBytes(r.tx_bytes)} ↓{formatBytes(r.rx_bytes)}</Text>
        : '—',
    },
  ];

  return (
    <Card title={<><GlobalOutlined /> Сетевые интерфейсы</>}>
      <Table dataSource={interfaces} columns={columns} rowKey="name" loading={loading} size="small" pagination={false} />
    </Card>
  );
}
