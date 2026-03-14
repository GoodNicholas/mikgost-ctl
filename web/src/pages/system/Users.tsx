import { useEffect, useState } from 'react';
import { Card, Table, Tag, Typography, message } from 'antd';
import { UserOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface User {
  id: string;
  username: string;
  role: string;
  totp_enabled: boolean;
  created_at: string;
}

const roleColors: Record<string, string> = { admin: 'red', operator: 'blue', auditor: 'green', api: 'default' };

export default function Users() {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('users').json<{ users: User[] }>()
      .then(data => setUsers(data.users))
      .catch(() => message.error('Не удалось загрузить пользователей'))
      .finally(() => setLoading(false));
  }, []);

  const columns = [
    { title: 'Имя', dataIndex: 'username', key: 'username', render: (u: string) => <Text strong>{u}</Text> },
    {
      title: 'Роль',
      dataIndex: 'role',
      key: 'role',
      render: (r: string) => <Tag color={roleColors[r]}>{r.toUpperCase()}</Tag>,
    },
    {
      title: 'TOTP',
      dataIndex: 'totp_enabled',
      key: 'totp',
      render: (t: boolean) => <Tag color={t ? 'success' : 'default'}>{t ? 'Включён' : 'Выключен'}</Tag>,
    },
    {
      title: 'Создан',
      dataIndex: 'created_at',
      key: 'created',
      render: (t: string) => new Date(t).toLocaleString('ru'),
    },
  ];

  return (
    <Card title={<><UserOutlined /> Пользователи</>}>
      <Table dataSource={users} columns={columns} rowKey="id" loading={loading} size="small" pagination={false} />
    </Card>
  );
}
