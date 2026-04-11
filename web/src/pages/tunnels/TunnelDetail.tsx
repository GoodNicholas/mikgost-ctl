import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card, Descriptions, Tag, Button, Space, Table, Statistic,
  Row, Col, Badge, Spin, Alert, Typography,
} from 'antd';
import {
  ArrowLeftOutlined, PlayCircleOutlined, PauseCircleOutlined,
  UserOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface TunnelPeer {
  ip: string;
  hostname: string;
  connected_at: string;
  rx_bytes: number;
  tx_bytes: number;
}

interface Tunnel {
  id: string;
  name: string;
  mode: string;
  local_addr: string;
  remote_addr: string;
  kem_profile: string;
  cipher_suite: string;
  status: string;
  rx_bytes: number;
  tx_bytes: number;
  uptime_sec: number;
  created_at: string;
  peers: TunnelPeer[];
  backend_addr?: string;
  sni_routing?: boolean;
  mutual_tls?: boolean;
  dpd_interval?: number;
  auto_reconnect?: boolean;
  addr_pool?: string;
  split_tunnel?: boolean;
  proxy_target?: string;
}

const modeColor: Record<string, string> = {
  'tls-reverse-proxy': 'blue',
  'site-to-site': 'green',
  'remote-access': 'orange',
  'web-portal': 'purple',
};

const modeLabel: Record<string, string> = {
  'tls-reverse-proxy': 'TLS Reverse Proxy',
  'site-to-site': 'Site-to-Site',
  'remote-access': 'Remote Access',
  'web-portal': 'Web Portal',
};

function formatBytes(bytes: number): string {
  if (bytes > 1e9) return `${(bytes / 1e9).toFixed(2)} ГБ`;
  if (bytes > 1e6) return `${(bytes / 1e6).toFixed(2)} МБ`;
  if (bytes > 1e3) return `${(bytes / 1e3).toFixed(1)} КБ`;
  return `${bytes} Б`;
}

function formatUptime(sec: number): string {
  if (!sec) return '—';
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  if (d > 0) return `${d}д ${h}ч ${m}м`;
  if (h > 0) return `${h}ч ${m}м ${s}с`;
  return `${m}м ${s}с`;
}

export default function TunnelDetail() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [tunnel, setTunnel] = useState<Tunnel | null>(null);
  const [loading, setLoading] = useState(true);
  const [toggleLoading, setToggleLoading] = useState(false);

  const fetchTunnel = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const data = await api.get(`tunnels/${id}`).json<Tunnel>();
      setTunnel(data);
    } catch {
      setTunnel(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchTunnel(); }, [id]);

  const handleToggle = async () => {
    if (!id) return;
    setToggleLoading(true);
    try {
      await api.post(`tunnels/${id}/toggle`);
      fetchTunnel();
    } finally {
      setToggleLoading(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  if (!tunnel) {
    return (
      <Alert
        message="Туннель не найден"
        description={`Канал с ID "${id}" не существует или недоступен.`}
        type="error"
        action={<Button onClick={() => navigate('/modes')}>Назад</Button>}
      />
    );
  }

  const isActive = tunnel.status === 'active';

  const peerColumns = [
    {
      title: 'IP адрес', dataIndex: 'ip', key: 'ip',
      render: (ip: string) => <Text code>{ip}</Text>,
    },
    { title: 'Hostname', dataIndex: 'hostname', key: 'hostname' },
    {
      title: 'Подключён', dataIndex: 'connected_at', key: 'connected_at',
      render: (d: string) => new Date(d).toLocaleString('ru-RU'),
    },
    {
      title: 'Трафик', key: 'traffic',
      render: (_: any, p: TunnelPeer) => (
        <Text type="secondary">↑{formatBytes(p.tx_bytes)} ↓{formatBytes(p.rx_bytes)}</Text>
      ),
    },
  ];

  return (
    <Space direction="vertical" style={{ width: '100%' }} size={16}>
      {/* Header */}
      <Card
        title={
          <Space>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/modes')} />
            <span>{tunnel.name}</span>
            <Tag color={modeColor[tunnel.mode] || 'default'}>{modeLabel[tunnel.mode] || tunnel.mode}</Tag>
            <Badge status={isActive ? 'success' : 'default'} text={isActive ? 'Активен' : 'Неактивен'} />
          </Space>
        }
        extra={
          <Button
            type={isActive ? 'default' : 'primary'}
            icon={isActive ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
            loading={toggleLoading}
            onClick={handleToggle}
          >
            {isActive ? 'Остановить' : 'Запустить'}
          </Button>
        }
      >
        {/* Traffic stats */}
        <Row gutter={16} style={{ marginBottom: 16 }}>
          <Col span={6}>
            <Statistic title="Исходящий трафик" value={formatBytes(tunnel.tx_bytes)} />
          </Col>
          <Col span={6}>
            <Statistic title="Входящий трафик" value={formatBytes(tunnel.rx_bytes)} />
          </Col>
          <Col span={6}>
            <Statistic title="Аптайм" value={formatUptime(tunnel.uptime_sec)} />
          </Col>
          <Col span={6}>
            <Statistic
              title="Пиры"
              value={tunnel.peers?.length ?? 0}
              prefix={<UserOutlined />}
              valueStyle={{ color: (tunnel.peers?.length ?? 0) > 0 ? '#52c41a' : undefined }}
            />
          </Col>
        </Row>

        {/* Main config */}
        <Descriptions bordered column={2} size="small">
          <Descriptions.Item label="ID"><Text code>{tunnel.id}</Text></Descriptions.Item>
          <Descriptions.Item label="Режим">
            <Tag color={modeColor[tunnel.mode]}>{modeLabel[tunnel.mode] || tunnel.mode}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Локальный адрес"><Text code>{tunnel.local_addr}</Text></Descriptions.Item>
          {tunnel.remote_addr && (
            <Descriptions.Item label="Удалённый адрес"><Text code>{tunnel.remote_addr}</Text></Descriptions.Item>
          )}
          <Descriptions.Item label="KEM профиль">
            <Tag color="purple">{tunnel.kem_profile}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Cipher Suite">
            <Tag color="cyan">{tunnel.cipher_suite}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Создан">
            {new Date(tunnel.created_at).toLocaleString('ru-RU')}
          </Descriptions.Item>
          <Descriptions.Item label="Статус">
            <Badge status={isActive ? 'success' : 'default'} text={isActive ? 'Активен' : 'Неактивен'} />
          </Descriptions.Item>

          {/* Mode-specific fields */}
          {tunnel.backend_addr && (
            <Descriptions.Item label="Backend адрес"><Text code>{tunnel.backend_addr}</Text></Descriptions.Item>
          )}
          {tunnel.proxy_target && (
            <Descriptions.Item label="Proxy Target"><Text code>{tunnel.proxy_target}</Text></Descriptions.Item>
          )}
          {tunnel.addr_pool && (
            <Descriptions.Item label="Address Pool"><Text code>{tunnel.addr_pool}</Text></Descriptions.Item>
          )}
          {tunnel.dpd_interval !== undefined && tunnel.dpd_interval > 0 && (
            <Descriptions.Item label="DPD интервал">{tunnel.dpd_interval}с</Descriptions.Item>
          )}
          {tunnel.sni_routing !== undefined && (
            <Descriptions.Item label="SNI маршрутизация">
              <Tag color={tunnel.sni_routing ? 'green' : 'default'}>{tunnel.sni_routing ? 'Вкл' : 'Выкл'}</Tag>
            </Descriptions.Item>
          )}
          {tunnel.mutual_tls !== undefined && (
            <Descriptions.Item label="mTLS">
              <Tag color={tunnel.mutual_tls ? 'green' : 'default'}>{tunnel.mutual_tls ? 'Вкл' : 'Выкл'}</Tag>
            </Descriptions.Item>
          )}
          {tunnel.auto_reconnect !== undefined && (
            <Descriptions.Item label="Авто-переподключение">
              <Tag color={tunnel.auto_reconnect ? 'green' : 'default'}>{tunnel.auto_reconnect ? 'Вкл' : 'Выкл'}</Tag>
            </Descriptions.Item>
          )}
          {tunnel.split_tunnel !== undefined && (
            <Descriptions.Item label="Split Tunneling">
              <Tag color={tunnel.split_tunnel ? 'green' : 'default'}>{tunnel.split_tunnel ? 'Вкл' : 'Выкл'}</Tag>
            </Descriptions.Item>
          )}
        </Descriptions>
      </Card>

      {/* Peers */}
      <Card title={<><UserOutlined /> Подключённые пиры ({tunnel.peers?.length ?? 0})</>}>
        <Table
          dataSource={tunnel.peers ?? []}
          columns={peerColumns}
          rowKey="ip"
          size="small"
          pagination={false}
          locale={{ emptyText: 'Нет подключённых устройств' }}
        />
      </Card>
    </Space>
  );
}
