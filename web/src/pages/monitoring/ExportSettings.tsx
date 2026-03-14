import { useState, useEffect } from 'react';
import { Card, Form, Input, InputNumber, Switch, Select, Button, Row, Col, message, Space, Tag } from 'antd';
import { ExportOutlined, SaveOutlined } from '@ant-design/icons';
import api from '../../api/client';

interface ExportConfig {
  syslog_enabled: boolean;
  syslog_server: string;
  syslog_port: number;
  syslog_protocol: string;
  snmp_enabled: boolean;
  snmp_community: string;
  snmp_version: string;
  snmp_port: number;
}

export default function ExportSettings() {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setLoading(true);
    api.get('monitoring/export')
      .json<ExportConfig>()
      .then((data) => form.setFieldsValue(data))
      .catch(() => message.error('Ошибка загрузки конфигурации'))
      .finally(() => setLoading(false));
  }, [form]);

  const onSave = async () => {
    try {
      const values = await form.validateFields();
      setSaving(true);
      await api.post('monitoring/export', { json: values }).json();
      message.success('Конфигурация сохранена');
    } catch {
      message.error('Ошибка сохранения');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <Card
            title={<><ExportOutlined /> Syslog</>}
            extra={<Tag color="blue">RFC 5424</Tag>}
            loading={loading}
          >
            <Form form={form} layout="vertical">
              <Form.Item name="syslog_enabled" label="Включить Syslog" valuePropName="checked">
                <Switch />
              </Form.Item>
              <Form.Item name="syslog_server" label="Сервер">
                <Input placeholder="192.168.1.100" />
              </Form.Item>
              <Form.Item name="syslog_port" label="Порт">
                <InputNumber min={1} max={65535} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="syslog_protocol" label="Протокол">
                <Select options={[
                  { value: 'udp', label: 'UDP' },
                  { value: 'tcp', label: 'TCP' },
                  { value: 'tls', label: 'TLS' },
                ]} />
              </Form.Item>
            </Form>
          </Card>
        </Col>

        <Col xs={24} lg={12}>
          <Card
            title={<><ExportOutlined /> SNMP</>}
            extra={<Tag color="blue">v2c / v3</Tag>}
            loading={loading}
          >
            <Form form={form} layout="vertical">
              <Form.Item name="snmp_enabled" label="Включить SNMP" valuePropName="checked">
                <Switch />
              </Form.Item>
              <Form.Item name="snmp_community" label="Community">
                <Input placeholder="public" />
              </Form.Item>
              <Form.Item name="snmp_version" label="Версия">
                <Select options={[
                  { value: 'v2c', label: 'SNMPv2c' },
                  { value: 'v3', label: 'SNMPv3' },
                ]} />
              </Form.Item>
              <Form.Item name="snmp_port" label="Порт">
                <InputNumber min={1} max={65535} style={{ width: '100%' }} />
              </Form.Item>
            </Form>
          </Card>
        </Col>
      </Row>

      <div style={{ marginTop: 16, textAlign: 'right' }}>
        <Space>
          <Tag>Prometheus: /metrics</Tag>
          <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={onSave}>
            Сохранить
          </Button>
        </Space>
      </div>
    </div>
  );
}
