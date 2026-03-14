import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Space, Modal, Form, Input, Select, message, Popconfirm, Typography } from 'antd';
import { SafetyCertificateOutlined, PlusOutlined, DeleteOutlined, DownloadOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface Certificate {
  id: string;
  name: string;
  type: string;
  subject: string;
  issuer: string;
  not_before: string;
  not_after: string;
  algorithm: string;
  key_bits: number;
  status: string;
  usage: string;
}

const typeColors: Record<string, string> = { ca: 'gold', server: 'blue', client: 'green' };
const statusColors: Record<string, string> = { valid: 'success', expired: 'error', revoked: 'warning' };

export default function Certificates() {
  const [certs, setCerts] = useState<Certificate[]>([]);
  const [loading, setLoading] = useState(true);
  const [csrOpen, setCsrOpen] = useState(false);
  const [csrResult, setCsrResult] = useState<string | null>(null);
  const [form] = Form.useForm();

  const fetchCerts = async () => {
    try {
      const data = await api.get('certs').json<{ certificates: Certificate[] }>();
      setCerts(data.certificates);
    } catch {
      message.error('Не удалось загрузить сертификаты');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchCerts(); }, []);

  const handleDelete = async (id: string) => {
    try {
      await api.delete(`certs/${id}`);
      message.success('Сертификат удалён');
      fetchCerts();
    } catch (e: any) {
      const body = await e?.response?.json?.().catch(() => null);
      message.error(body?.error || 'Ошибка удаления');
    }
  };

  const handleGenerateCSR = async (values: any) => {
    try {
      const data = await api.post('certs/csr', { json: values }).json<{ csr: string }>();
      setCsrResult(data.csr);
      message.success('CSR сгенерирован');
    } catch {
      message.error('Ошибка генерации CSR');
    }
  };

  const columns = [
    {
      title: 'Тип',
      dataIndex: 'type',
      key: 'type',
      width: 80,
      render: (t: string) => <Tag color={typeColors[t]}>{t.toUpperCase()}</Tag>,
    },
    { title: 'Имя', dataIndex: 'name', key: 'name', render: (n: string) => <Text strong>{n}</Text> },
    { title: 'Subject', dataIndex: 'subject', key: 'subject', ellipsis: true },
    { title: 'Алгоритм', dataIndex: 'algorithm', key: 'algo', render: (a: string, r: Certificate) => `${a} (${r.key_bits} бит)` },
    {
      title: 'Срок действия',
      key: 'validity',
      render: (_: any, r: Certificate) => (
        <Text type="secondary" style={{ fontSize: 12 }}>
          {new Date(r.not_before).toLocaleDateString('ru')} — {new Date(r.not_after).toLocaleDateString('ru')}
        </Text>
      ),
    },
    {
      title: 'Статус',
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color={statusColors[s]}>{s === 'valid' ? 'Действителен' : s === 'expired' ? 'Истёк' : s}</Tag>,
    },
    {
      title: 'Действия',
      key: 'actions',
      render: (_: any, r: Certificate) => (
        <Space>
          <Button size="small" icon={<DownloadOutlined />} />
          {r.type !== 'ca' && (
            <Popconfirm title="Удалить сертификат?" onConfirm={() => handleDelete(r.id)}>
              <Button size="small" danger icon={<DeleteOutlined />} />
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Card
        title={<><SafetyCertificateOutlined /> Сертификаты</>}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => { setCsrOpen(true); setCsrResult(null); }}>
            Генерировать CSR
          </Button>
        }
      >
        <Table
          dataSource={certs}
          columns={columns}
          rowKey="id"
          loading={loading}
          size="small"
          pagination={false}
        />
      </Card>

      <Modal
        title="Генерация Certificate Signing Request"
        open={csrOpen}
        onCancel={() => setCsrOpen(false)}
        onOk={() => form.submit()}
        okText="Сгенерировать"
        cancelText="Закрыть"
        width={600}
      >
        <Form form={form} layout="vertical" onFinish={handleGenerateCSR}>
          <Form.Item name="common_name" label="Common Name (CN)" rules={[{ required: true }]}>
            <Input placeholder="mik-gost-01.local" />
          </Form.Item>
          <Form.Item name="organization" label="Organization (O)" initialValue="NRNU MEPhI">
            <Input />
          </Form.Item>
          <Form.Item name="algorithm" label="Алгоритм ключа" initialValue="Ed25519">
            <Select options={[
              { value: 'Ed25519', label: 'Ed25519' },
              { value: 'ГОСТ Р 34.10-2012', label: 'ГОСТ Р 34.10-2012' },
              { value: 'RSA-2048', label: 'RSA-2048' },
            ]} />
          </Form.Item>
        </Form>
        {csrResult && (
          <pre style={{ background: '#1a1a1a', padding: 12, borderRadius: 8, fontSize: 11, whiteSpace: 'pre-wrap', marginTop: 16 }}>
            {csrResult}
          </pre>
        )}
      </Modal>
    </div>
  );
}
