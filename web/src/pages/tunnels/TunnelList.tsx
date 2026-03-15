import { useEffect, useState } from 'react';
import {
  Card, Table, Tag, Button, Space, Modal, Form, Input, Select, Steps,
  InputNumber, message, Badge, Popconfirm, Typography, Tabs, Switch,
  Descriptions, Statistic, Row, Col, Alert,
} from 'antd';
import {
  PlusOutlined, DeleteOutlined, PlayCircleOutlined, PauseCircleOutlined,
  CloudServerOutlined, SwapOutlined, UserOutlined, GlobalOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text, Title } = Typography;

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

type ModeKey = 'tls-reverse-proxy' | 'site-to-site' | 'remote-access' | 'web-portal';

const modeConfig: Record<ModeKey, { label: string; icon: React.ReactNode; desc: string; color: string }> = {
  'tls-reverse-proxy': {
    label: 'TLS Reverse Proxy',
    icon: <CloudServerOutlined />,
    desc: 'TLS-терминация с PQ KEM, проксирование до backend',
    color: 'blue',
  },
  'site-to-site': {
    label: 'Site-to-Site',
    icon: <SwapOutlined />,
    desc: 'Постоянный TLS-туннель между двумя шлюзами',
    color: 'green',
  },
  'remote-access': {
    label: 'Remote Access',
    icon: <UserOutlined />,
    desc: 'Подключение удалённых пользователей (VPN)',
    color: 'orange',
  },
  'web-portal': {
    label: 'Web Portal',
    icon: <GlobalOutlined />,
    desc: 'Clientless VPN через браузер (WebSocket proxy)',
    color: 'purple',
  },
};

const kemOptions = [
  { value: 'ml-kem-768', label: 'ML-KEM-768 (NIST FIPS 203)' },
  { value: 'ml-kem-1024', label: 'ML-KEM-1024 (NIST FIPS 203)' },
  { value: 'saber', label: 'Saber (Lattice)' },
  { value: 'hqc-256', label: 'HQC-256 (Code-based)' },
  { value: 'ecdhe-p256', label: 'ECDHE-P256 (Classical)' },
  { value: 'gost-vko', label: 'ГОСТ Р 34.10-2012 VKO' },
];

const cipherOptions = [
  { value: 'TLS_AES_256_GCM_SHA384', label: 'TLS_AES_256_GCM_SHA384' },
  { value: 'TLS_AES_128_GCM_SHA256', label: 'TLS_AES_128_GCM_SHA256' },
  { value: 'TLS_KUZNECHIK_CTR_OMAC', label: 'TLS_KUZNECHIK_CTR_OMAC (ГОСТ)' },
];

function formatBytes(bytes: number): string {
  if (bytes > 1e9) return `${(bytes / 1e9).toFixed(1)} ГБ`;
  if (bytes > 1e6) return `${(bytes / 1e6).toFixed(1)} МБ`;
  if (bytes > 1e3) return `${(bytes / 1e3).toFixed(1)} КБ`;
  return `${bytes} Б`;
}

function formatUptime(sec: number): string {
  if (sec === 0) return '—';
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}д ${h}ч`;
  if (h > 0) return `${h}ч ${m}м`;
  return `${m}м`;
}

function ModeTable({ tunnels, mode, loading, onToggle, onDelete }: {
  tunnels: Tunnel[];
  mode: ModeKey;
  loading: boolean;
  onToggle: (id: string) => void;
  onDelete: (id: string) => void;
}) {
  const filtered = tunnels.filter(t => t.mode === mode);
  const cfg = modeConfig[mode];

  const baseColumns = [
    {
      title: 'Статус', dataIndex: 'status', key: 'status', width: 80,
      render: (s: string) => <Badge status={s === 'active' ? 'success' : 'error'} text={s === 'active' ? 'UP' : 'DOWN'} />,
    },
    { title: 'Имя', dataIndex: 'name', key: 'name', render: (n: string) => <Text strong>{n}</Text> },
    { title: 'Адрес', dataIndex: 'local_addr', key: 'local' },
    {
      title: 'KEM', dataIndex: 'kem_profile', key: 'kem',
      render: (k: string) => <Tag color="blue">{k.toUpperCase()}</Tag>,
    },
  ];

  // Mode-specific columns
  const modeColumns: Record<string, any[]> = {
    'tls-reverse-proxy': [
      { title: 'Backend', dataIndex: 'backend_addr', key: 'backend', render: (v: string) => <Text code>{v || '—'}</Text> },
      { title: 'SNI', dataIndex: 'sni_routing', key: 'sni', width: 60, render: (v: boolean) => v ? <Tag color="green">Да</Tag> : <Tag>Нет</Tag> },
      { title: 'mTLS', dataIndex: 'mutual_tls', key: 'mtls', width: 60, render: (v: boolean) => v ? <Tag color="green">Да</Tag> : <Tag>Нет</Tag> },
    ],
    'site-to-site': [
      { title: 'Пир', dataIndex: 'remote_addr', key: 'peer', render: (v: string) => <Text code>{v || '—'}</Text> },
      { title: 'DPD', dataIndex: 'dpd_interval', key: 'dpd', width: 70, render: (v: number) => v ? `${v}с` : '—' },
      { title: 'Авто', dataIndex: 'auto_reconnect', key: 'auto', width: 60, render: (v: boolean) => v ? <Tag color="green">Да</Tag> : <Tag>Нет</Tag> },
    ],
    'remote-access': [
      { title: 'Пул адресов', dataIndex: 'addr_pool', key: 'pool', render: (v: string) => <Text code>{v || '—'}</Text> },
      { title: 'Split', dataIndex: 'split_tunnel', key: 'split', width: 60, render: (v: boolean) => v ? <Tag color="green">Да</Tag> : <Tag>Нет</Tag> },
    ],
    'web-portal': [
      { title: 'Proxy Target', dataIndex: 'proxy_target', key: 'target', render: (v: string) => <Text code>{v || '—'}</Text> },
    ],
  };

  const trafficColumns = [
    {
      title: 'Пиры', key: 'peers', width: 70,
      render: (_: any, r: Tunnel) => <Tag color={r.peers?.length > 0 ? 'green' : 'default'}>{r.peers?.length ?? 0}</Tag>,
    },
    {
      title: 'Трафик', key: 'traffic',
      render: (_: any, r: Tunnel) => <Text type="secondary" style={{ fontSize: 12 }}>↑{formatBytes(r.tx_bytes)} ↓{formatBytes(r.rx_bytes)}</Text>,
    },
    { title: 'Аптайм', dataIndex: 'uptime_sec', key: 'uptime', render: (s: number) => formatUptime(s) },
    {
      title: 'Действия', key: 'actions',
      render: (_: any, r: Tunnel) => (
        <Space>
          <Button size="small" type={r.status === 'active' ? 'default' : 'primary'}
            icon={r.status === 'active' ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
            onClick={() => onToggle(r.id)} />
          <Popconfirm title="Удалить?" onConfirm={() => onDelete(r.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const columns = [...baseColumns, ...(modeColumns[mode] || []), ...trafficColumns];

  return (
    <>
      <Alert message={cfg.desc} type="info" showIcon style={{ marginBottom: 16 }} />
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col span={6}><Statistic title="Всего" value={filtered.length} /></Col>
        <Col span={6}><Statistic title="Активных" value={filtered.filter(t => t.status === 'active').length} valueStyle={{ color: '#52c41a' }} /></Col>
        <Col span={6}><Statistic title="Пиров" value={filtered.reduce((acc, t) => acc + (t.peers?.length ?? 0), 0)} /></Col>
        <Col span={6}><Statistic title="Трафик" value={formatBytes(filtered.reduce((acc, t) => acc + t.rx_bytes + t.tx_bytes, 0))} /></Col>
      </Row>
      <Table
        dataSource={filtered}
        columns={columns}
        rowKey="id"
        loading={loading}
        size="small"
        pagination={false}
        expandable={{
          expandedRowRender: (record) => (
            record.peers?.length > 0 ? (
              <Table dataSource={record.peers} rowKey="ip" size="small" pagination={false}
                columns={[
                  { title: 'IP', dataIndex: 'ip', key: 'ip', render: (ip: string) => <Text code>{ip}</Text> },
                  { title: 'Hostname', dataIndex: 'hostname', key: 'hostname' },
                  { title: 'Подключён', dataIndex: 'connected_at', key: 'connected_at', render: (d: string) => new Date(d).toLocaleString('ru-RU') },
                  { title: 'Трафик', key: 'traffic', render: (_: any, p: TunnelPeer) => <Text type="secondary" style={{ fontSize: 12 }}>↑{formatBytes(p.tx_bytes)} ↓{formatBytes(p.rx_bytes)}</Text> },
                ]}
              />
            ) : <Text type="secondary">Нет подключённых устройств</Text>
          ),
          rowExpandable: () => true,
        }}
      />
    </>
  );
}

export default function TunnelList() {
  const [tunnels, setTunnels] = useState<Tunnel[]>([]);
  const [loading, setLoading] = useState(true);
  const [createOpen, setCreateOpen] = useState(false);
  const [wizardStep, setWizardStep] = useState(0);
  const [activeMode, setActiveMode] = useState<ModeKey>('tls-reverse-proxy');
  const [form] = Form.useForm();

  const fetchTunnels = async () => {
    try {
      const data = await api.get('tunnels').json<{ tunnels: Tunnel[] }>();
      setTunnels(data.tunnels);
    } catch {
      message.error('Не удалось загрузить данные');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchTunnels(); }, []);

  const handleCreate = async (values: any) => {
    try {
      await api.post('tunnels', { json: { ...values, mode: activeMode } });
      message.success('Канал создан');
      setCreateOpen(false);
      setWizardStep(0);
      form.resetFields();
      fetchTunnels();
    } catch {
      message.error('Ошибка создания');
    }
  };

  const handleToggle = async (id: string) => {
    try {
      await api.post(`tunnels/${id}/toggle`);
      fetchTunnels();
    } catch {
      message.error('Ошибка переключения');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await api.delete(`tunnels/${id}`);
      message.success('Удалено');
      fetchTunnels();
    } catch {
      message.error('Ошибка удаления');
    }
  };

  const openCreateWizard = () => {
    form.resetFields();
    setWizardStep(0);
    setCreateOpen(true);
  };

  const modeSteps: Record<ModeKey, { title: string }[]> = {
    'tls-reverse-proxy': [{ title: 'Основное' }, { title: 'Backend' }, { title: 'Криптография' }, { title: 'Подтверждение' }],
    'site-to-site': [{ title: 'Основное' }, { title: 'Пир' }, { title: 'Криптография' }, { title: 'Подтверждение' }],
    'remote-access': [{ title: 'Основное' }, { title: 'Адресация' }, { title: 'Криптография' }, { title: 'Подтверждение' }],
    'web-portal': [{ title: 'Основное' }, { title: 'Proxy' }, { title: 'Криптография' }, { title: 'Подтверждение' }],
  };

  const renderWizardStep1 = () => {
    switch (activeMode) {
      case 'tls-reverse-proxy':
        return (
          <>
            <Form.Item name="backend_addr" label="Backend (IP:порт)" rules={[{ required: true }]}>
              <Input placeholder="192.168.1.100:443" />
            </Form.Item>
            <Form.Item name="sni_routing" label="SNI маршрутизация" valuePropName="checked" initialValue={false}>
              <Switch />
            </Form.Item>
            <Form.Item name="mutual_tls" label="mTLS (клиентский сертификат)" valuePropName="checked" initialValue={false}>
              <Switch />
            </Form.Item>
          </>
        );
      case 'site-to-site':
        return (
          <>
            <Form.Item name="remote_addr" label="Адрес пира (IP:порт)" rules={[{ required: true }]}>
              <Input placeholder="203.0.113.10:4434" />
            </Form.Item>
            <Form.Item name="mutual_tls" label="Взаимная mTLS" valuePropName="checked" initialValue={true}>
              <Switch defaultChecked />
            </Form.Item>
            <Form.Item name="dpd_interval" label="DPD интервал (сек)" initialValue={30}>
              <InputNumber min={5} max={300} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="auto_reconnect" label="Авто-переподключение" valuePropName="checked" initialValue={true}>
              <Switch defaultChecked />
            </Form.Item>
          </>
        );
      case 'remote-access':
        return (
          <>
            <Form.Item name="addr_pool" label="Address Pool (CIDR)" rules={[{ required: true }]}>
              <Input placeholder="10.8.0.0/24" />
            </Form.Item>
            <Form.Item name="split_tunnel" label="Split Tunneling" valuePropName="checked" initialValue={true}>
              <Switch defaultChecked />
            </Form.Item>
          </>
        );
      case 'web-portal':
        return (
          <>
            <Form.Item name="proxy_target" label="Internal Proxy Target" rules={[{ required: true }]}>
              <Input placeholder="http://192.168.1.50:8080" />
            </Form.Item>
          </>
        );
    }
  };

  const cfg = modeConfig[activeMode];

  const tabItems = (Object.keys(modeConfig) as ModeKey[]).map((mode) => {
    const mc = modeConfig[mode];
    const count = tunnels.filter(t => t.mode === mode).length;
    const active = tunnels.filter(t => t.mode === mode && t.status === 'active').length;
    return {
      key: mode,
      label: (
        <span>
          {mc.icon} {mc.label}{' '}
          <Tag color={active > 0 ? mc.color : 'default'} style={{ marginLeft: 4 }}>
            {active}/{count}
          </Tag>
        </span>
      ),
      children: (
        <ModeTable
          tunnels={tunnels}
          mode={mode}
          loading={loading}
          onToggle={handleToggle}
          onDelete={handleDelete}
        />
      ),
    };
  });

  return (
    <div>
      <Card
        title={<Title level={4} style={{ margin: 0 }}>Режимы работы криптошлюза</Title>}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreateWizard}>
            Создать {cfg.label}
          </Button>
        }
      >
        <Tabs
          activeKey={activeMode}
          onChange={(k) => setActiveMode(k as ModeKey)}
          items={tabItems}
          type="card"
        />
      </Card>

      <Modal
        title={<>{cfg.icon} Создать: {cfg.label}</>}
        open={createOpen}
        width={640}
        onCancel={() => { setCreateOpen(false); setWizardStep(0); }}
        footer={
          <Space>
            <Button onClick={() => { setCreateOpen(false); setWizardStep(0); }}>Отмена</Button>
            {wizardStep > 0 && <Button onClick={() => setWizardStep(wizardStep - 1)}>Назад</Button>}
            {wizardStep < 3 ? (
              <Button type="primary" onClick={() => setWizardStep(wizardStep + 1)}>Далее</Button>
            ) : (
              <Button type="primary" onClick={() => form.submit()}>Создать</Button>
            )}
          </Space>
        }
      >
        <Steps current={wizardStep} size="small" style={{ marginBottom: 16 }}
          items={modeSteps[activeMode]} />

        <Form form={form} layout="vertical" onFinish={handleCreate}>
          {/* Step 0: Basic */}
          <div style={{ display: wizardStep === 0 ? 'block' : 'none' }}>
            <Form.Item name="name" label="Имя" rules={[{ required: true }]}>
              <Input placeholder={activeMode === 'tls-reverse-proxy' ? 'Web-Backend' : activeMode === 'site-to-site' ? 'SPB-Office' : 'My-Tunnel'} />
            </Form.Item>
            <Form.Item name="local_addr" label="Локальный адрес:порт" rules={[{ required: true }]}>
              <Input placeholder="0.0.0.0:4433" />
            </Form.Item>
          </div>

          {/* Step 1: Mode-specific */}
          <div style={{ display: wizardStep === 1 ? 'block' : 'none' }}>
            {renderWizardStep1()}
          </div>

          {/* Step 2: Crypto */}
          <div style={{ display: wizardStep === 2 ? 'block' : 'none' }}>
            <Form.Item name="kem_profile" label="KEM профиль" initialValue="ml-kem-768">
              <Select options={kemOptions} />
            </Form.Item>
            <Form.Item name="cipher_suite" label="Cipher Suite" initialValue="TLS_AES_256_GCM_SHA384">
              <Select options={cipherOptions} />
            </Form.Item>
          </div>

          {/* Step 3: Confirmation */}
          <div style={{ display: wizardStep === 3 ? 'block' : 'none' }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label="Режим"><Tag color={cfg.color}>{cfg.label}</Tag></Descriptions.Item>
              <Descriptions.Item label="Имя">{form.getFieldValue('name') || '—'}</Descriptions.Item>
              <Descriptions.Item label="Адрес">{form.getFieldValue('local_addr') || '—'}</Descriptions.Item>
              <Descriptions.Item label="KEM">{form.getFieldValue('kem_profile') || 'ml-kem-768'}</Descriptions.Item>
              <Descriptions.Item label="Cipher">{form.getFieldValue('cipher_suite') || 'TLS_AES_256_GCM_SHA384'}</Descriptions.Item>
            </Descriptions>
            <Alert
              style={{ marginTop: 12 }}
              message="Канал будет создан через IPC-подключение к криптоядру mik-gostd."
              type="info"
              showIcon
            />
          </div>
        </Form>
      </Modal>
    </div>
  );
}
