import { useState, useEffect } from 'react';
import { Card, Table, Button, Space, message, Popconfirm, Tag, Typography } from 'antd';
import {
  CloudDownloadOutlined,
  PlusOutlined,
  DeleteOutlined,
  FolderOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface BackupItem {
  id: string;
  filename: string;
  size_bytes: number;
  created_at: string;
  type: string;
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1048576).toFixed(1)} MB`;
}

export default function Backup() {
  const [backups, setBackups] = useState<BackupItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);
  const [backupDir, setBackupDir] = useState('');

  const fetchBackups = async () => {
    setLoading(true);
    try {
      const data = await api.get('system/backups').json<{
        backups: BackupItem[];
        backup_dir: string;
      }>();
      setBackups(data.backups);
      setBackupDir(data.backup_dir);
    } catch {
      message.error('Ошибка загрузки списка бэкапов');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchBackups(); }, []);

  const createBackup = async () => {
    setCreating(true);
    try {
      await api.post('system/backups').json();
      message.success('Бэкап создан');
      fetchBackups();
    } catch {
      message.error('Ошибка создания бэкапа');
    } finally {
      setCreating(false);
    }
  };

  const deleteBackup = async (filename: string) => {
    try {
      await api.post('system/backups/delete', { json: { filename } }).json();
      message.success('Бэкап удалён');
      fetchBackups();
    } catch {
      message.error('Ошибка удаления');
    }
  };

  const columns = [
    {
      title: 'Файл',
      dataIndex: 'filename',
      key: 'filename',
      render: (v: string) => <Text code>{v}</Text>,
    },
    {
      title: 'Размер',
      dataIndex: 'size_bytes',
      key: 'size',
      width: 100,
      render: (v: number) => formatBytes(v),
    },
    {
      title: 'Тип',
      dataIndex: 'type',
      key: 'type',
      width: 80,
      render: (v: string) => <Tag color="blue">{v}</Tag>,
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
      width: 60,
      render: (_: unknown, record: BackupItem) => (
        <Popconfirm title="Удалить бэкап?" onConfirm={() => deleteBackup(record.filename)}>
          <Button type="text" danger icon={<DeleteOutlined />} size="small" />
        </Popconfirm>
      ),
    },
  ];

  return (
    <Card
      title={<><CloudDownloadOutlined /> Backup / Restore</>}
      extra={
        <Space>
          {backupDir && (
            <Tag icon={<FolderOutlined />}>{backupDir}</Tag>
          )}
          <Button type="primary" icon={<PlusOutlined />} loading={creating} onClick={createBackup}>
            Создать бэкап
          </Button>
        </Space>
      }
    >
      <Table
        dataSource={backups}
        columns={columns}
        rowKey="id"
        loading={loading}
        pagination={false}
        size="small"
        locale={{ emptyText: 'Нет сохранённых бэкапов' }}
      />
    </Card>
  );
}
