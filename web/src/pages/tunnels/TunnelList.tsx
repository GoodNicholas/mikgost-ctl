import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Space, Modal, Form, Input, Select, Steps, InputNumber, message, Badge, Popconfirm, Typography } from 'antd';
import { PlusOutlined, DeleteOutlined, PlayCircleOutlined, PauseCircleOutlined, ApiOutlined } from '@ant-design/icons';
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
}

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

export default function TunnelList() {
  const [tunnels, setTunnels] = useState<Tunnel[]>([]);
  const [loading, setLoading] = useState(true);
  const [createOpen, setCreateOpen] = useState(false);
  const [wizardStep, setWizardStep] = useState(0);
  const [form] = Form.useForm();

  const fetchTunnels = async () => {
    try {
      const data = await api.get('tunnels').json<{ tunnels: Tunnel[] }>();
      setTunnels(data.tunnels);
    } catch {
      message.error('Не удалось загрузить туннели');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchTunnels(); }, []);

  const handleCreate = async (values: any) => {
    try {
      await api.post('tunnels', { json: values });
      message.success('Туннель создан');
      setCreateOpen(false);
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
      message.success('Туннель удалён');
      fetchTunnels();
    } catch {
      message.error('Ошибка удаления');
    }
  };

  const columns = [
    {
      title: 'Статус',
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (s: string) => (
        <Badge status={s === 'active' ? 'success' : 'error'} text={s === 'active' ? 'UP' : 'DOWN'} />
      ),
    },
    { title: 'Имя', dataIndex: 'name', key: 'name', render: (n: string) => <Text strong>{n}</Text> },
    { title: 'Локальный адрес', dataIndex: 'local_addr', key: 'local' },
    { title: 'Удалённый адрес', dataIndex: 'remote_addr', key: 'remote' },
    {
      title: 'KEM',
      dataIndex: 'kem_profile',
      key: 'kem',
      render: (k: string) => <Tag color="blue">{k.toUpperCase()}</Tag>,
    },
    {
      title: 'Пиры',
      key: 'peers',
      width: 70,
      render: (_: any, r: Tunnel) => (
        <Tag color={r.peers?.length > 0 ? 'green' : 'default'}>
          {r.peers?.length ?? 0}
        </Tag>
      ),
    },
    {
      title: 'Трафик',
      key: 'traffic',
      render: (_: any, r: Tunnel) => (
        <Text type="secondary" style={{ fontSize: 12 }}>
          ↑{formatBytes(r.tx_bytes)} ↓{formatBytes(r.rx_bytes)}
        </Text>
      ),
    },
    {
      title: 'Аптайм',
      dataIndex: 'uptime_sec',
      key: 'uptime',
      render: (s: number) => formatUptime(s),
    },
    {
      title: 'Действия',
      key: 'actions',
      render: (_: any, r: Tunnel) => (
        <Space>
          <Button
            size="small"
            type={r.status === 'active' ? 'default' : 'primary'}
            icon={r.status === 'active' ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
            onClick={() => handleToggle(r.id)}
          />
          <Popconfirm title="Удалить туннель?" onConfirm={() => handleDelete(r.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Card
        title={<><ApiOutlined /> Туннели</>}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
            Создать
          </Button>
        }
      >
        <Table
          dataSource={tunnels}
          columns={columns}
          rowKey="id"
          loading={loading}
          size="small"
          pagination={false}
          expandable={{
            expandedRowRender: (record) => (
              record.peers?.length > 0 ? (
                <Table
                  dataSource={record.peers}
                  rowKey="ip"
                  size="small"
                  pagination={false}
                  columns={[
                    { title: 'IP', dataIndex: 'ip', key: 'ip', render: (ip: string) => <Text code>{ip}</Text> },
                    { title: 'Hostname', dataIndex: 'hostname', key: 'hostname' },
                    {
                      title: 'Подключён',
                      dataIndex: 'connected_at',
                      key: 'connected_at',
                      render: (d: string) => new Date(d).toLocaleString('ru-RU'),
                    },
                    {
                      title: 'Трафик',
                      key: 'traffic',
                      render: (_: any, p: TunnelPeer) => (
                        <Text type="secondary" style={{ fontSize: 12 }}>
                          ↑{formatBytes(p.tx_bytes)} ↓{formatBytes(p.rx_bytes)}
                        </Text>
                      ),
                    },
                  ]}
                />
              ) : <Text type="secondary">Нет подключённых устройств</Text>
            ),
            rowExpandable: () => true,
          }}
        />
      </Card>

      <Modal
        title="Создать туннель"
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
          items={[
            { title: 'Основное' },
            { title: 'Адресация' },
            { title: 'Криптография' },
            { title: 'Подтверждение' },
          ]}
        />
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <div style={{ display: wizardStep === 0 ? 'block' : 'none' }}>
            <Form.Item name="name" label="Имя туннеля" rules={[{ required: true }]}>
              <Input placeholder="VPN-Moscow" />
            </Form.Item>
          </div>
          <div style={{ display: wizardStep === 1 ? 'block' : 'none' }}>
            <Form.Item name="local_addr" label="Локальный адрес:порт" rules={[{ required: true }]}>
              <Input placeholder="0.0.0.0:4436" />
            </Form.Item>
            <Form.Item name="remote_addr" label="Удалённый адрес:порт" rules={[{ required: true }]}>
              <Input placeholder="10.0.4.1:4436" />
            </Form.Item>
          </div>
          <div style={{ display: wizardStep === 2 ? 'block' : 'none' }}>
            <Form.Item name="kem_profile" label="KEM профиль" initialValue="ml-kem-768">
              <Select options={[
                { value: 'ml-kem-768', label: 'ML-KEM-768 (NIST FIPS 203)' },
                { value: 'ml-kem-1024', label: 'ML-KEM-1024 (NIST FIPS 203)' },
                { value: 'saber', label: 'Saber (Lattice)' },
                { value: 'hqc-256', label: 'HQC-256 (Code-based)' },
                { value: 'ecdhe-p256', label: 'ECDHE-P256 (Classical)' },
                { value: 'gost-vko', label: 'ГОСТ Р 34.10-2012 VKO' },
              ]} />
            </Form.Item>
            <Form.Item name="cipher_suite" label="Cipher Suite" initialValue="TLS_AES_256_GCM_SHA384">
              <Select options={[
                { value: 'TLS_AES_256_GCM_SHA384', label: 'TLS_AES_256_GCM_SHA384' },
                { value: 'TLS_AES_128_GCM_SHA256', label: 'TLS_AES_128_GCM_SHA256' },
                { value: 'TLS_KUZNECHIK_CTR_OMAC', label: 'TLS_KUZNECHIK_CTR_OMAC (ГОСТ)' },
              ]} />
            </Form.Item>
            <Form.Item name="mtu" label="MTU" initialValue={1400}>
              <InputNumber min={576} max={9000} style={{ width: '100%' }} />
            </Form.Item>
          </div>
          <div style={{ display: wizardStep === 3 ? 'block' : 'none' }}>
            <p>Проверьте параметры и нажмите «Создать» для создания туннеля.</p>
            <p>Туннель будет создан через IPC-подключение к криптоядру.</p>
          </div>
        </Form>
      </Modal>
    </div>
  );
}
