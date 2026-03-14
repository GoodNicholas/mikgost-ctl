import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Modal, Form, Input, InputNumber, Select, message, Popconfirm, Typography } from 'antd';
import { PlusOutlined, DeleteOutlined, FireOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface FirewallRule {
  id: string;
  chain: string;
  priority: number;
  action: string;
  protocol: string;
  src_addr: string;
  dst_addr: string;
  dst_port: string;
  comment: string;
  packets: number;
  bytes: number;
}

function formatBytes(bytes: number): string {
  if (bytes > 1e9) return `${(bytes / 1e9).toFixed(1)} ГБ`;
  if (bytes > 1e6) return `${(bytes / 1e6).toFixed(1)} МБ`;
  return `${(bytes / 1e3).toFixed(1)} КБ`;
}

export default function Firewall() {
  const [rules, setRules] = useState<FirewallRule[]>([]);
  const [loading, setLoading] = useState(true);
  const [createOpen, setCreateOpen] = useState(false);
  const [form] = Form.useForm();

  const fetchRules = async () => {
    try {
      const data = await api.get('network/firewall').json<{ rules: FirewallRule[] }>();
      setRules(data.rules);
    } catch {
      message.error('Не удалось загрузить правила');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchRules(); }, []);

  const handleCreate = async (values: any) => {
    try {
      await api.post('network/firewall', { json: values });
      message.success('Правило добавлено');
      setCreateOpen(false);
      form.resetFields();
      fetchRules();
    } catch {
      message.error('Ошибка добавления');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await api.delete(`network/firewall/${id}`);
      message.success('Правило удалено');
      fetchRules();
    } catch {
      message.error('Ошибка удаления');
    }
  };

  const columns = [
    { title: '#', dataIndex: 'priority', key: 'priority', width: 50 },
    {
      title: 'Chain',
      dataIndex: 'chain',
      key: 'chain',
      render: (c: string) => <Tag color={c === 'input' ? 'blue' : c === 'forward' ? 'green' : 'orange'}>{c.toUpperCase()}</Tag>,
    },
    {
      title: 'Действие',
      dataIndex: 'action',
      key: 'action',
      render: (a: string) => <Tag color={a === 'accept' ? 'success' : a === 'drop' ? 'error' : 'warning'}>{a.toUpperCase()}</Tag>,
    },
    { title: 'Протокол', dataIndex: 'protocol', key: 'proto', render: (p: string) => <Tag>{p}</Tag> },
    { title: 'Источник', dataIndex: 'src_addr', key: 'src' },
    { title: 'Порт', dataIndex: 'dst_port', key: 'port', render: (p: string) => p || '*' },
    { title: 'Комментарий', dataIndex: 'comment', key: 'comment', render: (c: string) => <Text type="secondary">{c}</Text> },
    {
      title: 'Счётчики',
      key: 'counters',
      render: (_: any, r: FirewallRule) => (
        <Text type="secondary" style={{ fontSize: 11 }}>
          {r.packets.toLocaleString('ru')} пакетов / {formatBytes(r.bytes)}
        </Text>
      ),
    },
    {
      title: '',
      key: 'actions',
      width: 50,
      render: (_: any, r: FirewallRule) => (
        <Popconfirm title="Удалить правило?" onConfirm={() => handleDelete(r.id)}>
          <Button size="small" danger icon={<DeleteOutlined />} />
        </Popconfirm>
      ),
    },
  ];

  return (
    <div>
      <Card
        title={<><FireOutlined /> Межсетевой экран (nftables)</>}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
            Добавить правило
          </Button>
        }
      >
        <Table dataSource={rules} columns={columns} rowKey="id" loading={loading} size="small" pagination={false} />
      </Card>

      <Modal
        title="Добавить правило межсетевого экрана"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={() => form.submit()}
        okText="Добавить"
        cancelText="Отмена"
      >
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Form.Item name="chain" label="Chain" initialValue="input">
            <Select options={[
              { value: 'input', label: 'INPUT' },
              { value: 'forward', label: 'FORWARD' },
              { value: 'output', label: 'OUTPUT' },
            ]} />
          </Form.Item>
          <Form.Item name="priority" label="Приоритет" initialValue={50}>
            <InputNumber min={1} max={999} />
          </Form.Item>
          <Form.Item name="action" label="Действие" initialValue="accept">
            <Select options={[
              { value: 'accept', label: 'ACCEPT' },
              { value: 'drop', label: 'DROP' },
              { value: 'reject', label: 'REJECT' },
            ]} />
          </Form.Item>
          <Form.Item name="protocol" label="Протокол" initialValue="tcp">
            <Select options={[
              { value: 'tcp', label: 'TCP' },
              { value: 'udp', label: 'UDP' },
              { value: 'icmp', label: 'ICMP' },
              { value: 'any', label: 'ANY' },
            ]} />
          </Form.Item>
          <Form.Item name="src_addr" label="Источник" initialValue="any">
            <Input />
          </Form.Item>
          <Form.Item name="dst_addr" label="Назначение" initialValue="any">
            <Input />
          </Form.Item>
          <Form.Item name="dst_port" label="Порт назначения">
            <Input placeholder="443" />
          </Form.Item>
          <Form.Item name="comment" label="Комментарий">
            <Input placeholder="Custom rule" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
