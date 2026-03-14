import { useState, useEffect } from 'react';
import { Card, Table, Tag, message } from 'antd';
import { Typography } from 'antd';
import { FileProtectOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text, Link } = Typography;

interface LicenseItem {
  component: string;
  license: string;
  version: string;
  url: string;
}

export default function Licenses() {
  const [licenses, setLicenses] = useState<LicenseItem[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    setLoading(true);
    api.get('system/licenses')
      .json<{ licenses: LicenseItem[] }>()
      .then((data) => setLicenses(data.licenses))
      .catch(() => message.error('Ошибка загрузки лицензий'))
      .finally(() => setLoading(false));
  }, []);

  const columns = [
    {
      title: 'Компонент',
      dataIndex: 'component',
      key: 'component',
      render: (v: string) => <Text strong>{v}</Text>,
    },
    {
      title: 'Лицензия',
      dataIndex: 'license',
      key: 'license',
      render: (v: string) => {
        const color = v.includes('MIT') ? 'green' : v.includes('BSD') ? 'blue' : v.includes('GPL') ? 'orange' : 'default';
        return <Tag color={color}>{v}</Tag>;
      },
    },
    {
      title: 'Версия',
      dataIndex: 'version',
      key: 'version',
      render: (v: string) => <Text code>{v}</Text>,
    },
    {
      title: 'Ссылка',
      dataIndex: 'url',
      key: 'url',
      render: (v: string) => v ? <Link href={v} target="_blank">{v}</Link> : '—',
    },
  ];

  return (
    <Card title={<><FileProtectOutlined /> Лицензии компонентов</>}>
      <Table
        dataSource={licenses}
        columns={columns}
        rowKey="component"
        loading={loading}
        pagination={false}
        size="small"
      />
    </Card>
  );
}
