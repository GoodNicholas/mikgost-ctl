import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Modal, Form, Input, InputNumber, Select, message, Popconfirm, Typography } from 'antd';
import { PlusOutlined, DeleteOutlined, NodeIndexOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface Route {
  id: string;
  destination: string;
  gateway: string;
  interface: string;
  metric: number;
  type: string;
}

export default function Routes() {
  const [routes, setRoutes] = useState<Route[]>([]);
  const [loading, setLoading] = useState(true);
  const [createOpen, setCreateOpen] = useState(false);
  const [form] = Form.useForm();

  const fetchRoutes = async () => {
    try {
      const data = await api.get('network/routes').json<{ routes: Route[] }>();
      setRoutes(data.routes);
    } catch {
      message.error('Не удалось загрузить маршруты');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchRoutes(); }, []);

  const handleCreate = async (values: any) => {
    try {
      await api.post('network/routes', { json: values });
      message.success('Маршрут добавлен');
      setCreateOpen(false);
      form.resetFields();
      fetchRoutes();
    } catch {
      message.error('Ошибка добавления');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await api.delete(`network/routes/${id}`);
      message.success('Маршрут удалён');
      fetchRoutes();
    } catch {
      message.error('Ошибка удаления');
    }
  };

  const columns = [
    { title: 'Назначение', dataIndex: 'destination', key: 'dest', render: (d: string) => <Text strong>{d}</Text> },
    { title: 'Шлюз', dataIndex: 'gateway', key: 'gw', render: (g: string) => g || 'directly connected' },
    { title: 'Интерфейс', dataIndex: 'interface', key: 'iface', render: (i: string) => <Tag>{i}</Tag> },
    { title: 'Метрика', dataIndex: 'metric', key: 'metric' },
    { title: 'Тип', dataIndex: 'type', key: 'type', render: (t: string) => <Tag color={t === 'static' ? 'blue' : 'green'}>{t}</Tag> },
    {
      title: 'Действия',
      key: 'actions',
      render: (_: any, r: Route) => r.type === 'static' ? (
        <Popconfirm title="Удалить маршрут?" onConfirm={() => handleDelete(r.id)}>
          <Button size="small" danger icon={<DeleteOutlined />} />
        </Popconfirm>
      ) : null,
    },
  ];

  return (
    <div>
      <Card
        title={<><NodeIndexOutlined /> Таблица маршрутизации</>}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
            Добавить маршрут
          </Button>
        }
      >
        <Table dataSource={routes} columns={columns} rowKey="id" loading={loading} size="small" pagination={false} />
      </Card>

      <Modal
        title="Добавить маршрут"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={() => form.submit()}
        okText="Добавить"
        cancelText="Отмена"
      >
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Form.Item name="destination" label="Назначение" rules={[{ required: true }]}>
            <Input placeholder="172.16.0.0/16" />
          </Form.Item>
          <Form.Item name="gateway" label="Шлюз">
            <Input placeholder="192.168.1.1" />
          </Form.Item>
          <Form.Item name="interface" label="Интерфейс" initialValue="eth0">
            <Select options={[
              { value: 'eth0', label: 'eth0' },
              { value: 'tun0', label: 'tun0' },
              { value: 'wlan0', label: 'wlan0' },
            ]} />
          </Form.Item>
          <Form.Item name="metric" label="Метрика" initialValue={100}>
            <InputNumber min={0} max={9999} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
