import { useEffect, useState, useCallback } from 'react';
import {
  Card, Table, Tag, Button, Space, Input, Select, Tabs, message,
  Badge, Typography, Tooltip,
} from 'antd';
import {
  FileTextOutlined, ReloadOutlined, DownloadOutlined,
  CheckCircleOutlined, CloseCircleOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;
const { Search } = Input;

interface LogEntry {
  id: string;
  timestamp: string;
  level: string;
  category: string;
  source: string;
  message: string;
}

interface AuditEntry {
  id: number;
  timestamp: string;
  username: string;
  action: string;
  target: string;
  details: string;
  ip_address: string;
  hash: string;
}

const levelColor: Record<string, string> = {
  info: 'blue',
  warning: 'orange',
  error: 'red',
  critical: 'red',
};

const auditActionColor: Record<string, string> = {
  login: 'blue', logout: 'default', kem_switch: 'gold', benchmark_run: 'purple',
  tunnel_create: 'green', tunnel_delete: 'red', tunnel_toggle: 'cyan',
  cert_delete: 'red', csr_generate: 'green', route_add: 'green',
  route_delete: 'red', firewall_add: 'green', firewall_delete: 'red', genesis: 'default',
};

function LogTable({ endpoint, category, loading, setLoading }: {
  endpoint: string;
  category: string;
  loading: boolean;
  setLoading: (v: boolean) => void;
}) {
  const [entries, setEntries] = useState<LogEntry[]>([]);
  const [filter, setFilter] = useState('');
  const [levelFilter, setLevelFilter] = useState<string>('');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const data = await api.get(endpoint).json<{ entries: LogEntry[] }>();
      setEntries(data.entries ?? []);
    } catch {
      message.error(`Ошибка загрузки журнала: ${category}`);
    } finally {
      setLoading(false);
    }
  }, [endpoint, category, setLoading]);

  useEffect(() => { fetchData(); }, [fetchData]);

  const displayed = entries.filter(e => {
    const textMatch = !filter || e.message.toLowerCase().includes(filter.toLowerCase()) ||
      e.source.toLowerCase().includes(filter.toLowerCase());
    const levelMatch = !levelFilter || e.level === levelFilter;
    return textMatch && levelMatch;
  });

  const columns = [
    {
      title: 'Время', dataIndex: 'timestamp', key: 'ts', width: 170,
      render: (t: string) => <Text style={{ fontSize: 12 }}>{new Date(t).toLocaleString('ru-RU')}</Text>,
    },
    {
      title: 'Уровень', dataIndex: 'level', key: 'level', width: 90,
      render: (v: string) => <Tag color={levelColor[v] || 'default'}>{v.toUpperCase()}</Tag>,
    },
    {
      title: 'Источник', dataIndex: 'source', key: 'source', width: 140,
      render: (v: string) => <Text code style={{ fontSize: 11 }}>{v}</Text>,
    },
    { title: 'Сообщение', dataIndex: 'message', key: 'msg', ellipsis: true },
  ];

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Search placeholder="Поиск..." style={{ width: 280 }} onSearch={setFilter} allowClear onChange={e => !e.target.value && setFilter('')} />
        <Select allowClear placeholder="Уровень" style={{ width: 120 }} onChange={setLevelFilter}
          options={[
            { value: 'info', label: 'INFO' },
            { value: 'warning', label: 'WARN' },
            { value: 'error', label: 'ERROR' },
          ]}
        />
        <Button icon={<ReloadOutlined />} loading={loading} onClick={fetchData}>Обновить</Button>
        <Tooltip title="Экспорт CSV">
          <Button icon={<DownloadOutlined />}
            onClick={() => window.open(`/api/v1/logs/${category}/export`, '_blank')}
          />
        </Tooltip>
      </Space>
      <Table
        dataSource={displayed}
        columns={columns}
        rowKey="id"
        loading={loading}
        size="small"
        pagination={{ pageSize: 20, showSizeChanger: true }}
        locale={{ emptyText: 'Нет записей' }}
      />
    </div>
  );
}

function AuditTab({ loading, setLoading }: { loading: boolean; setLoading: (v: boolean) => void }) {
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [chainValid, setChainValid] = useState<boolean | null>(null);
  const [filter, setFilter] = useState('');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const data = await api.get('logs/audit').json<{ entries: AuditEntry[] }>();
      setEntries(data.entries ?? []);
    } catch {
      message.error('Не удалось загрузить журнал аудита');
    } finally {
      setLoading(false);
    }
  }, [setLoading]);

  useEffect(() => { fetchData(); }, [fetchData]);

  const verifyChain = async () => {
    try {
      const data = await api.get('logs/audit/verify').json<{ valid: boolean; count: number }>();
      setChainValid(data.valid);
      message.info(`Цепочка ${data.valid ? 'целостна' : 'НАРУШЕНА'} (${data.count} записей)`);
    } catch {
      message.error('Ошибка верификации');
    }
  };

  const displayed = entries.filter(e =>
    !filter || e.action.includes(filter) || e.username.includes(filter) || e.target.includes(filter)
  );

  const columns = [
    { title: '#', dataIndex: 'id', key: 'id', width: 50 },
    {
      title: 'Время', dataIndex: 'timestamp', key: 'ts', width: 170,
      render: (t: string) => <Text style={{ fontSize: 12 }}>{new Date(t).toLocaleString('ru-RU')}</Text>,
    },
    {
      title: 'Действие', dataIndex: 'action', key: 'action', width: 140,
      render: (a: string) => <Tag color={auditActionColor[a] || 'default'}>{a}</Tag>,
    },
    { title: 'Пользователь', dataIndex: 'username', key: 'user', width: 120 },
    { title: 'Цель', dataIndex: 'target', key: 'target', width: 130 },
    { title: 'Детали', dataIndex: 'details', key: 'details', ellipsis: true },
    { title: 'IP', dataIndex: 'ip_address', key: 'ip', width: 110 },
    {
      title: 'Хеш', dataIndex: 'hash', key: 'hash', width: 110,
      render: (h: string) => <Text code style={{ fontSize: 10 }}>{h.substring(0, 12)}…</Text>,
    },
  ];

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Search placeholder="Поиск..." style={{ width: 280 }} onSearch={setFilter} allowClear onChange={e => !e.target.value && setFilter('')} />
        <Button icon={<ReloadOutlined />} loading={loading} onClick={fetchData}>Обновить</Button>
        {chainValid !== null && (
          chainValid
            ? <Badge status="success" text="Цепочка целостна" />
            : <Badge status="error" text="Цепочка нарушена!" />
        )}
        <Button
          icon={chainValid ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
          onClick={verifyChain}
        >
          Верифицировать
        </Button>
        <Tooltip title="Экспорт CSV">
          <Button icon={<DownloadOutlined />}
            onClick={() => window.open('/api/v1/logs/audit/export', '_blank')}
          />
        </Tooltip>
      </Space>
      <Table
        dataSource={displayed}
        columns={columns}
        rowKey="id"
        loading={loading}
        size="small"
        pagination={{ pageSize: 20, showSizeChanger: true }}
      />
    </div>
  );
}

export default function Logs() {
  const [loading, setLoading] = useState(false);
  const [activeTab, setActiveTab] = useState('system');

  const tabItems = [
    {
      key: 'system',
      label: 'Системный',
      children: <LogTable endpoint="logs/system" category="system" loading={loading} setLoading={setLoading} />,
    },
    {
      key: 'handshake',
      label: 'TLS Handshake',
      children: <LogTable endpoint="logs/handshake" category="handshake" loading={loading} setLoading={setLoading} />,
    },
    {
      key: 'audit',
      label: 'Аудит (hash-chain)',
      children: <AuditTab loading={loading} setLoading={setLoading} />,
    },
    {
      key: 'anomaly',
      label: 'Аномалии',
      children: <LogTable endpoint="logs/anomaly" category="anomaly" loading={loading} setLoading={setLoading} />,
    },
  ];

  return (
    <Card title={<><FileTextOutlined /> Журналы</>}>
      <Tabs activeKey={activeTab} onChange={setActiveTab} items={tabItems} />
    </Card>
  );
}
