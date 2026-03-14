import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Badge, message, Typography, Space } from 'antd';
import { FileTextOutlined, CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface AuditEntry {
  id: number;
  timestamp: string;
  user_id: string;
  username: string;
  action: string;
  target: string;
  details: string;
  ip_address: string;
  hash: string;
}

const actionColors: Record<string, string> = {
  login: 'blue',
  logout: 'default',
  kem_switch: 'gold',
  benchmark_run: 'purple',
  tunnel_create: 'green',
  tunnel_delete: 'red',
  tunnel_toggle: 'cyan',
  cert_delete: 'red',
  csr_generate: 'green',
  route_add: 'green',
  route_delete: 'red',
  firewall_add: 'green',
  firewall_delete: 'red',
  genesis: 'default',
};

export default function AuditLog() {
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [chainValid, setChainValid] = useState<boolean | null>(null);

  useEffect(() => {
    api.get('logs/audit').json<{ entries: AuditEntry[] }>()
      .then(data => setEntries(data.entries))
      .catch(() => message.error('Не удалось загрузить журнал'))
      .finally(() => setLoading(false));
  }, []);

  const verifyChain = async () => {
    try {
      const data = await api.get('logs/audit/verify').json<{ valid: boolean; count: number }>();
      setChainValid(data.valid);
      message.info(`Цепочка ${data.valid ? 'целостна' : 'НАРУШЕНА'} (${data.count} записей)`);
    } catch {
      message.error('Ошибка верификации');
    }
  };

  const columns = [
    { title: '#', dataIndex: 'id', key: 'id', width: 50 },
    {
      title: 'Время',
      dataIndex: 'timestamp',
      key: 'time',
      render: (t: string) => new Date(t).toLocaleString('ru'),
    },
    {
      title: 'Действие',
      dataIndex: 'action',
      key: 'action',
      render: (a: string) => <Tag color={actionColors[a] || 'default'}>{a}</Tag>,
    },
    { title: 'Пользователь', dataIndex: 'username', key: 'user' },
    { title: 'Цель', dataIndex: 'target', key: 'target' },
    { title: 'Детали', dataIndex: 'details', key: 'details', ellipsis: true },
    { title: 'IP', dataIndex: 'ip_address', key: 'ip' },
    {
      title: 'Хеш',
      dataIndex: 'hash',
      key: 'hash',
      width: 120,
      render: (h: string) => <Text code style={{ fontSize: 10 }}>{h.substring(0, 16)}...</Text>,
    },
  ];

  return (
    <Card
      title={<><FileTextOutlined /> Журнал аудита (SHA-256 hash-chain)</>}
      extra={
        <Space>
          {chainValid !== null && (
            chainValid
              ? <Badge status="success" text="Цепочка целостна" />
              : <Badge status="error" text="Цепочка нарушена!" />
          )}
          <Button icon={chainValid ? <CheckCircleOutlined /> : <CloseCircleOutlined />} onClick={verifyChain}>
            Верифицировать цепочку
          </Button>
        </Space>
      }
    >
      <Table
        dataSource={entries}
        columns={columns}
        rowKey="id"
        loading={loading}
        size="small"
        pagination={{ pageSize: 20 }}
      />
    </Card>
  );
}
