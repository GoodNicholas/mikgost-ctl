import { useState, useEffect } from 'react';
import { Card, Table, Tag, Button, Descriptions, Row, Col, message, Input, Select, Space, Skeleton } from 'antd';
import {
  DesktopOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SendOutlined,
  GlobalOutlined,
  NodeIndexOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { TextArea } = Input;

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
  local_addr: string;
  port: number;
}

interface Connection {
  protocol: string;
  local_addr: string;
  remote_addr: string;
  state: string;
}

export default function Diagnostics() {
  const [sysInfo, setSysInfo] = useState<SystemInfo | null>(null);
  const [ports, setPorts] = useState<ListeningPort[]>([]);
  const [conns, setConns] = useState<Connection[]>([]);
  const [chainValid, setChainValid] = useState<boolean | null>(null);
  const [chainCount, setChainCount] = useState(0);
  const [loading, setLoading] = useState(true);

  // Diagnostics tools
  const [toolType, setToolType] = useState<'ping' | 'traceroute' | 'dns'>('ping');
  const [toolHost, setToolHost] = useState('');
  const [toolOutput, setToolOutput] = useState('');
  const [toolRunning, setToolRunning] = useState(false);

  useEffect(() => {
    setLoading(true);
    Promise.all([
      api.get('system/info').json<SystemInfo>().then(setSysInfo),
      api.get('system/connections').json<{
        listening: ListeningPort[];
        connections: Connection[];
      }>().then((d) => { setPorts(d.listening); setConns(d.connections); }),
    ]).finally(() => setLoading(false));
  }, []);

  const verifyChain = async () => {
    try {
      const d = await api.get('logs/audit/verify').json<{ valid: boolean; count: number }>();
      setChainValid(d.valid);
      setChainCount(d.count);
    } catch {
      message.error('Ошибка проверки');
    }
  };

  const runTool = async () => {
    if (!toolHost) { message.warning('Введите хост'); return; }
    setToolRunning(true);
    setToolOutput('');
    try {
      const endpoint = `system/diagnostics/${toolType}`;
      const body: Record<string, unknown> = { host: toolHost };
      if (toolType === 'ping') body.count = 4;
      const res = await api.post(endpoint, { json: body }).json<Record<string, unknown>>();

      if (toolType === 'dns') {
        const lines: string[] = [];
        if (res.a) lines.push(`A: ${(res.a as string[]).join(', ')}`);
        if (res.mx && (res.mx as string[]).length) lines.push(`MX: ${(res.mx as string[]).join(', ')}`);
        if (res.ns && (res.ns as string[]).length) lines.push(`NS: ${(res.ns as string[]).join(', ')}`);
        if (res.txt && (res.txt as string[]).length) lines.push(`TXT: ${(res.txt as string[]).join(', ')}`);
        if (res.error) lines.push(`Error: ${res.error}`);
        setToolOutput(lines.join('\n') || 'Нет записей');
      } else {
        setToolOutput(res.output as string || 'Нет данных');
      }
    } catch {
      message.error('Ошибка выполнения');
    } finally {
      setToolRunning(false);
    }
  };

  const portColumns = [
    { title: 'Протокол', dataIndex: 'protocol', key: 'protocol', width: 80 },
    { title: 'Адрес', dataIndex: 'local_addr', key: 'addr' },
    { title: 'Порт', dataIndex: 'port', key: 'port', width: 80 },
  ];

  const connColumns = [
    { title: 'Протокол', dataIndex: 'protocol', key: 'protocol', width: 80 },
    { title: 'Локальный', dataIndex: 'local_addr', key: 'local' },
    { title: 'Удалённый', dataIndex: 'remote_addr', key: 'remote' },
    {
      title: 'Состояние', dataIndex: 'state', key: 'state', width: 120,
      render: (v: string) => <Tag color={v === 'ESTABLISHED' ? 'green' : 'default'}>{v}</Tag>,
    },
  ];

  if (loading) return <Skeleton active paragraph={{ rows: 10 }} />;

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <Card title={<><DesktopOutlined /> Информация о системе</>} size="small">
            {sysInfo && (
              <Descriptions column={1} size="small" bordered>
                <Descriptions.Item label="Hostname">{sysInfo.hostname}</Descriptions.Item>
                <Descriptions.Item label="Модель">{sysInfo.model}</Descriptions.Item>
                <Descriptions.Item label="Версия"><Tag color="blue">{sysInfo.version}</Tag></Descriptions.Item>
                <Descriptions.Item label="Uptime">{Math.floor(sysInfo.uptime_sec / 3600)}ч {Math.floor((sysInfo.uptime_sec % 3600) / 60)}м</Descriptions.Item>
                <Descriptions.Item label="Go">{sysInfo.go_version}</Descriptions.Item>
                <Descriptions.Item label="Arch">{sysInfo.arch} / {sysInfo.os}</Descriptions.Item>
                <Descriptions.Item label="CPU">{sysInfo.num_cpu} ядер</Descriptions.Item>
              </Descriptions>
            )}
            <div style={{ marginTop: 12 }}>
              <Button onClick={verifyChain}>Проверить hash-chain</Button>
              {chainValid !== null && (
                <span style={{ marginLeft: 8 }}>
                  {chainValid ? (
                    <><CheckCircleOutlined style={{ color: '#52C41A' }} /> OK ({chainCount} записей)</>
                  ) : (
                    <><CloseCircleOutlined style={{ color: '#FF4D4F' }} /> НАРУШЕНА</>
                  )}
                </span>
              )}
            </div>
          </Card>
        </Col>

        <Col xs={24} lg={12}>
          <Card
            title={<><GlobalOutlined /> Сетевая диагностика</>}
            size="small"
          >
            <Space.Compact style={{ width: '100%', marginBottom: 8 }}>
              <Select
                value={toolType}
                onChange={setToolType}
                style={{ width: 140 }}
                options={[
                  { value: 'ping', label: 'Ping' },
                  { value: 'traceroute', label: 'Traceroute' },
                  { value: 'dns', label: 'DNS Lookup' },
                ]}
              />
              <Input
                placeholder="Хост или IP"
                value={toolHost}
                onChange={(e) => setToolHost(e.target.value)}
                onPressEnter={runTool}
              />
              <Button
                type="primary"
                icon={toolType === 'ping' ? <SendOutlined /> : toolType === 'traceroute' ? <NodeIndexOutlined /> : <GlobalOutlined />}
                loading={toolRunning}
                onClick={runTool}
              >
                Выполнить
              </Button>
            </Space.Compact>
            <TextArea
              value={toolOutput}
              readOnly
              rows={8}
              style={{ fontFamily: 'monospace', fontSize: 11 }}
              placeholder="Результат будет отображён здесь..."
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={12}>
          <Card title="Слушающие порты" size="small">
            <Table
              dataSource={ports}
              columns={portColumns}
              rowKey={(r) => `${r.protocol}-${r.local_addr}-${r.port}`}
              pagination={false}
              size="small"
              locale={{ emptyText: 'Нет данных' }}
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="Активные соединения" size="small">
            <Table
              dataSource={conns}
              columns={connColumns}
              rowKey={(_, i) => `conn-${i}`}
              pagination={{ pageSize: 10, size: 'small' }}
              size="small"
              locale={{ emptyText: 'Нет данных' }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
