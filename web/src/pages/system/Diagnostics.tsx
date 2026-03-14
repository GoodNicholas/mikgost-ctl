import { useState } from 'react';
import { Card, Descriptions, Button, Tag, Spin, message, Typography, Table, Row, Col } from 'antd';
import { ToolOutlined, ReloadOutlined, ApiOutlined } from '@ant-design/icons';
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

interface ListeningPort {
  protocol: string;
  address: string;
  port: number;
}

interface ActiveConnection {
  protocol: string;
  local_addr: string;
  local_port: number;
  remote_addr: string;
  remote_port: number;
  state: string;
}

export default function Diagnostics() {
  const [info, setInfo] = useState<SystemInfo | null>(null);
  const [loading, setLoading] = useState(false);
  const [chainValid, setChainValid] = useState<boolean | null>(null);
  const [listening, setListening] = useState<ListeningPort[]>([]);
  const [connections, setConnections] = useState<ActiveConnection[]>([]);

  const fetchAll = async () => {
    setLoading(true);
    try {
      const [infoData, connData] = await Promise.all([
        api.get('system/info').json<SystemInfo>(),
        api.get('system/connections').json<{
          listening: ListeningPort[];
          connections: ActiveConnection[];
        }>(),
      ]);
      setInfo(infoData);
      setListening(connData.listening || []);
      setConnections(connData.connections || []);
    } catch {
      message.error('Ошибка загрузки');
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

  const listenColumns = [
    { title: 'Протокол', dataIndex: 'protocol', key: 'proto', width: 80, render: (v: string) => <Tag>{v}</Tag> },
    { title: 'Адрес', dataIndex: 'address', key: 'addr', render: (v: string) => <Text code>{v}</Text> },
    { title: 'Порт', dataIndex: 'port', key: 'port', width: 80, sorter: (a: ListeningPort, b: ListeningPort) => a.port - b.port, render: (v: number) => <Text strong>{v}</Text> },
  ];

  const connColumns = [
    { title: 'Протокол', dataIndex: 'protocol', key: 'proto', width: 70, render: (v: string) => <Tag>{v}</Tag> },
    {
      title: 'Локальный',
      key: 'local',
      render: (_: any, r: ActiveConnection) => <Text code>{r.local_addr}:{r.local_port}</Text>,
    },
    {
      title: 'Удалённый',
      key: 'remote',
      render: (_: any, r: ActiveConnection) => <Text code>{r.remote_addr}:{r.remote_port}</Text>,
    },
    {
      title: 'Состояние',
      dataIndex: 'state',
      key: 'state',
      width: 120,
      render: (s: string) => <Tag color={s === 'ESTABLISHED' ? 'green' : 'default'}>{s}</Tag>,
    },
  ];

  return (
    <div>
      <Card
        title={<><ToolOutlined /> Диагностика системы</>}
        extra={<Button icon={<ReloadOutlined />} onClick={() => { fetchAll(); verifyChain(); }}>Обновить</Button>}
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

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col xs={24} lg={12}>
          <Card
            title={<><ApiOutlined /> Открытые порты ({listening.length})</>}
            size="small"
          >
            <Table
              dataSource={listening}
              columns={listenColumns}
              rowKey={(r, i) => `${r.protocol}-${r.port}-${i}`}
              size="small"
              pagination={false}
              scroll={{ y: 300 }}
              locale={{ emptyText: 'Нажмите «Обновить»' }}
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card
            title={<><ApiOutlined /> Активные соединения ({connections.length})</>}
            size="small"
          >
            <Table
              dataSource={connections}
              columns={connColumns}
              rowKey={(r, i) => `${r.protocol}-${r.local_port}-${r.remote_port}-${i}`}
              size="small"
              pagination={false}
              scroll={{ y: 300 }}
              locale={{ emptyText: 'Нажмите «Обновить»' }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
