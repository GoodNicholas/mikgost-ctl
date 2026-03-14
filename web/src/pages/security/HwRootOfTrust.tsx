import { useState, useEffect } from 'react';
import { Card, Descriptions, Table, Tag, Button, Row, Col, message, Space } from 'antd';
import { Typography } from 'antd';
import {
  UsbOutlined,
  SafetyCertificateOutlined,
  ReloadOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface HWRoTStatusData {
  connected: boolean;
  device_path: string;
  firmware_version: string;
  serial_number: string;
  last_check: string;
  integrity_ok: boolean;
  tamper_detected: boolean;
  secure_boot: boolean;
  keys_stored: number;
  max_keys: number;
  temperature_c: number;
  uptime_sec: number;
}

interface IntegrityCheck {
  component: string;
  expected_hash: string;
  actual_hash: string;
  status: string;
  checked_at: string;
}

export default function HwRootOfTrust() {
  const [status, setStatus] = useState<HWRoTStatusData | null>(null);
  const [checks, setChecks] = useState<IntegrityCheck[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchData = async () => {
    setLoading(true);
    try {
      const data = await api.get('security/hwrot').json<{
        status: HWRoTStatusData;
        integrity_checks: IntegrityCheck[];
      }>();
      setStatus(data.status);
      setChecks(data.integrity_checks);
    } catch {
      message.error('Ошибка загрузки статуса HW RoT');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchData(); }, []);

  const columns = [
    {
      title: 'Компонент',
      dataIndex: 'component',
      key: 'component',
      render: (v: string) => <Text strong>{v}</Text>,
    },
    {
      title: 'Хэш',
      dataIndex: 'actual_hash',
      key: 'hash',
      render: (v: string) => <Text code style={{ fontSize: 11 }}>{v}</Text>,
    },
    {
      title: 'Статус',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (v: string) => (
        <Tag color={v === 'pass' ? 'green' : v === 'missing' ? 'orange' : 'red'}>
          {v === 'pass' ? 'OK' : v === 'missing' ? 'Нет файла' : 'ОШИБКА'}
        </Tag>
      ),
    },
    {
      title: 'Проверено',
      dataIndex: 'checked_at',
      key: 'checked_at',
      width: 180,
      render: (v: string) => new Date(v).toLocaleString('ru'),
    },
  ];

  const BoolIcon = ({ value }: { value?: boolean }) =>
    value ? (
      <CheckCircleOutlined style={{ color: '#52C41A', fontSize: 16 }} />
    ) : (
      <CloseCircleOutlined style={{ color: '#FF4D4F', fontSize: 16 }} />
    );

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <Card
            title={<><UsbOutlined /> Статус STM32 HW RoT</>}
            extra={
              <Button icon={<ReloadOutlined />} loading={loading} onClick={fetchData}>
                Обновить
              </Button>
            }
          >
            {status && (
              <Descriptions column={1} size="small" bordered>
                <Descriptions.Item label="Подключение">
                  <Space>
                    <BoolIcon value={status.connected} />
                    {status.connected ? 'Подключён' : 'Не подключён'}
                  </Space>
                </Descriptions.Item>
                <Descriptions.Item label="Устройство">
                  <Text code>{status.device_path || '—'}</Text>
                </Descriptions.Item>
                <Descriptions.Item label="Прошивка">{status.firmware_version}</Descriptions.Item>
                <Descriptions.Item label="Серийный номер">{status.serial_number}</Descriptions.Item>
                <Descriptions.Item label="Secure Boot">
                  <BoolIcon value={status.secure_boot} />
                </Descriptions.Item>
                <Descriptions.Item label="Tamper Detection">
                  <Space>
                    {status.tamper_detected ? (
                      <Tag color="red">ОБНАРУЖЕНО ВМЕШАТЕЛЬСТВО</Tag>
                    ) : (
                      <Tag color="green">Нет</Tag>
                    )}
                  </Space>
                </Descriptions.Item>
                <Descriptions.Item label="Ключей хранится">
                  {status.keys_stored} / {status.max_keys}
                </Descriptions.Item>
                <Descriptions.Item label="Температура">
                  {status.temperature_c > 0 ? `${status.temperature_c.toFixed(1)}°C` : '—'}
                </Descriptions.Item>
                <Descriptions.Item label="Последняя проверка">
                  {new Date(status.last_check).toLocaleString('ru')}
                </Descriptions.Item>
              </Descriptions>
            )}
          </Card>
        </Col>

        <Col xs={24} lg={12}>
          <Card title={<><SafetyCertificateOutlined /> Целостность компонентов</>}>
            <Table
              dataSource={checks}
              columns={columns}
              rowKey="component"
              pagination={false}
              size="small"
              locale={{ emptyText: 'Нет данных' }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
