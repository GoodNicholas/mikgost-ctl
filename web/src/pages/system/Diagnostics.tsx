import { useState } from 'react';
import { Card, Descriptions, Button, Tag, Spin, message, Typography } from 'antd';
import { ToolOutlined, ReloadOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface SystemInfo {
  hostname: string;
  model: string;
  version: string;
  uptime_sec: number;
  go_version: string;
  arch: string;
  os: string;
  num_cpu: number;
}

export default function Diagnostics() {
  const [info, setInfo] = useState<SystemInfo | null>(null);
  const [loading, setLoading] = useState(false);
  const [chainValid, setChainValid] = useState<boolean | null>(null);

  const fetchInfo = async () => {
    setLoading(true);
    try {
      const data = await api.get('system/info').json<SystemInfo>();
      setInfo(data);
    } catch {
      message.error('Ошибка');
    } finally {
      setLoading(false);
    }
  };

  const verifyChain = async () => {
    try {
      const data = await api.get('logs/audit/verify').json<{ valid: boolean; count: number }>();
      setChainValid(data.valid);
    } catch {
      message.error('Ошибка');
    }
  };

  return (
    <div>
      <Card
        title={<><ToolOutlined /> Диагностика системы</>}
        extra={<Button icon={<ReloadOutlined />} onClick={() => { fetchInfo(); verifyChain(); }}>Обновить</Button>}
      >
        {loading ? <Spin /> : info ? (
          <Descriptions bordered column={2} size="small">
            <Descriptions.Item label="Hostname">{info.hostname}</Descriptions.Item>
            <Descriptions.Item label="Модель">{info.model}</Descriptions.Item>
            <Descriptions.Item label="Версия ПО">{info.version}</Descriptions.Item>
            <Descriptions.Item label="Архитектура">{info.arch}/{info.os}</Descriptions.Item>
            <Descriptions.Item label="CPU">{info.num_cpu} ядер</Descriptions.Item>
            <Descriptions.Item label="Go">{info.go_version}</Descriptions.Item>
            <Descriptions.Item label="Uptime">{Math.floor(info.uptime_sec / 3600)}ч {Math.floor((info.uptime_sec % 3600) / 60)}м</Descriptions.Item>
            <Descriptions.Item label="Audit Chain">
              {chainValid === null ? <Tag>Не проверено</Tag> : chainValid ? <Tag color="success">Целостна</Tag> : <Tag color="error">Нарушена</Tag>}
            </Descriptions.Item>
          </Descriptions>
        ) : (
          <Text type="secondary">Нажмите «Обновить» для загрузки информации</Text>
        )}
      </Card>
    </div>
  );
}
