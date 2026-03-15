import { useState, useEffect } from 'react';
import { Card, Table, Tag, Button, Modal, Form, Input, Select, Space, message, Popconfirm } from 'antd';
import {
  UserAddOutlined,
  EditOutlined,
  DeleteOutlined,
  TeamOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

interface UserItem {
  id: string;
  username: string;
  role: string;
  totp_enabled: boolean;
  created_at: string;
}

const roleColors: Record<string, string> = {
  admin: 'red',
  operator: 'blue',
  auditor: 'green',
  api: 'default',
};

export default function Users() {
  const [users, setUsers] = useState<UserItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserItem | null>(null);
  const [createForm] = Form.useForm();
  const [editForm] = Form.useForm();

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const data = await api.get('users').json<{ users: UserItem[] }>();
      setUsers(data.users);
    } catch {
      message.error('Ошибка загрузки пользователей');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchUsers(); }, []);

  const handleCreate = async () => {
    try {
      const values = await createForm.validateFields();
      await api.post('users', { json: values }).json();
      message.success('Пользователь создан');
      setCreateOpen(false);
      createForm.resetFields();
      fetchUsers();
    } catch {
      message.error('Ошибка создания пользователя');
    }
  };

  const handleEdit = async () => {
    if (!editingUser) return;
    try {
      const values = await editForm.validateFields();
      const body: Record<string, string> = {};
      if (values.role) body.role = values.role;
      if (values.password) body.password = values.password;
      await api.put(`users/${editingUser.id}`, { json: body }).json();
      message.success('Пользователь обновлён');
      setEditOpen(false);
      fetchUsers();
    } catch {
      message.error('Ошибка обновления');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await api.delete(`users/${id}`).json();
      message.success('Пользователь удалён');
      fetchUsers();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : 'Ошибка удаления';
      message.error(msg);
    }
  };

  const columns = [
    {
      title: 'Имя',
      dataIndex: 'username',
      key: 'username',
    },
    {
      title: 'Роль',
      dataIndex: 'role',
      key: 'role',
      render: (v: string) => <Tag color={roleColors[v]}>{v}</Tag>,
    },
    {
      title: 'TOTP',
      dataIndex: 'totp_enabled',
      key: 'totp',
      width: 80,
      render: (v: boolean) => <Tag color={v ? 'green' : 'default'}>{v ? 'Вкл' : 'Выкл'}</Tag>,
    },
    {
      title: 'Создан',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => new Date(v).toLocaleString('ru'),
    },
    {
      title: '',
      key: 'actions',
      width: 100,
      render: (_: unknown, record: UserItem) => (
        <Space size="small">
          <Button
            type="text"
            size="small"
            icon={<EditOutlined />}
            onClick={() => {
              setEditingUser(record);
              editForm.setFieldsValue({ role: record.role, password: '' });
              setEditOpen(true);
            }}
          />
          <Popconfirm title="Удалить пользователя?" onConfirm={() => handleDelete(record.id)}>
            <Button type="text" danger size="small" icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Card
      title={<><TeamOutlined /> Пользователи</>}
      extra={
        <Button type="primary" icon={<UserAddOutlined />} onClick={() => setCreateOpen(true)}>
          Добавить
        </Button>
      }
    >
      <Table
        dataSource={users}
        columns={columns}
        rowKey="id"
        loading={loading}
        pagination={false}
        size="small"
      />

      <Modal
        title="Новый пользователь"
        open={createOpen}
        onOk={handleCreate}
        onCancel={() => setCreateOpen(false)}
        okText="Создать"
        cancelText="Отмена"
      >
        <Form form={createForm} layout="vertical">
          <Form.Item name="username" label="Имя пользователя" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="password" label="Пароль" rules={[{ required: true, min: 6 }]}>
            <Input.Password />
          </Form.Item>
          <Form.Item name="role" label="Роль" rules={[{ required: true }]}>
            <Select options={[
              { value: 'admin', label: 'Admin' },
              { value: 'operator', label: 'Operator' },
              { value: 'auditor', label: 'Auditor' },
              { value: 'api', label: 'API' },
            ]} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={`Редактировать: ${editingUser?.username}`}
        open={editOpen}
        onOk={handleEdit}
        onCancel={() => setEditOpen(false)}
        okText="Сохранить"
        cancelText="Отмена"
      >
        <Form form={editForm} layout="vertical">
          <Form.Item name="role" label="Роль">
            <Select options={[
              { value: 'admin', label: 'Admin' },
              { value: 'operator', label: 'Operator' },
              { value: 'auditor', label: 'Auditor' },
              { value: 'api', label: 'API' },
            ]} />
          </Form.Item>
          <Form.Item name="password" label="Новый пароль (оставьте пустым, чтобы не менять)">
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
