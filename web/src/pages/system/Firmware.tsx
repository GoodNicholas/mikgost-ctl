import { useState, useEffect } from 'react';
import { Card, Descriptions, Button, message, Tag, Upload, Space } from 'antd';
import { Typography } from 'antd';
import {
  CloudUploadOutlined,
  InfoCircleOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface FirmwareData {
  current_version: string;
  build_date: string;
  go_version: string;
  arch: string;
  uptime_sec: number;
  binary_path: string;
  binary_size: number;
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1048576).toFixed(1)} MB`;
}

function formatUptime(sec: number): string {
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}д ${h}ч ${m}м`;
  if (h > 0) return `${h}ч ${m}м`;
  return `${m}м`;
}

export default function Firmware() {
  const [info, setInfo] = useState<FirmwareData | null>(null);
  const [loading, setLoading] = useState(false);

  const fetchInfo = async () => {
    setLoading(true);
    try {
      const data = await api.get('system/firmware').json<FirmwareData>();
      setInfo(data);
    } catch {
      message.error('Ошибка загрузки информации о прошивке');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchInfo(); }, []);

  return (
    <div>
      <Card
        title={<><InfoCircleOutlined /> Текущая прошивка</>}
        extra={
          <Button icon={<ReloadOutlined />} loading={loading} onClick={fetchInfo}>
            Обновить
          </Button>
        }
      >
        {info && (
          <Descriptions column={{ xs: 1, sm: 2 }} bordered size="small">
            <Descriptions.Item label="Версия">
              <Tag color="blue">{info.current_version}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Дата сборки">{info.build_date}</Descriptions.Item>
            <Descriptions.Item label="Go">{info.go_version}</Descriptions.Item>
            <Descriptions.Item label="Архитектура">
              <Tag>{info.arch}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Uptime">{formatUptime(info.uptime_sec)}</Descriptions.Item>
            <Descriptions.Item label="Бинарный файл">
              <Text code style={{ fontSize: 11 }}>{info.binary_path}</Text>
            </Descriptions.Item>
            <Descriptions.Item label="Размер бинарника">{formatBytes(info.binary_size)}</Descriptions.Item>
          </Descriptions>
        )}
      </Card>

      <Card
        title={<><CloudUploadOutlined /> Обновление ПО</>}
        style={{ marginTop: 16 }}
      >
        <Space direction="vertical" style={{ width: '100%' }}>
          <Upload.Dragger
            accept=".bin,.img,.tar.gz"
            showUploadList={false}
            customRequest={async ({ onSuccess }) => {
              message.warning('Обновление ПО: требуется подключение IPC к криптоядру для проверки подписи Ed25519');
              onSuccess?.('ok');
            }}
          >
            <p style={{ fontSize: 48, color: '#888' }}><CloudUploadOutlined /></p>
            <p>Перетащите файл прошивки или нажмите для выбора</p>
            <p style={{ color: '#888', fontSize: 12 }}>
              Поддерживаемые форматы: .bin, .img, .tar.gz (подпись Ed25519)
            </p>
          </Upload.Dragger>
        </Space>
      </Card>
    </div>
  );
}
