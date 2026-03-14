import { useEffect, useState } from 'react';
import { Card, Col, Row, Tag, Button, Modal, message, Spin } from 'antd';
import { LockOutlined, ThunderboltOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import api from '../../api/client';

interface KemProfile {
  id: string;
  name: string;
  type: string;
  standard: string;
  state: string;
  key_size: number;
  security_level: number;
  latency_ms: number;
}

const typeColors: Record<string, string> = {
  pqc_lattice: 'blue',
  pqc_code: 'purple',
  classical: 'orange',
};

const typeLabels: Record<string, string> = {
  pqc_lattice: 'PQC Решётки',
  pqc_code: 'PQC Коды',
  classical: 'Классический',
};

export default function KemProfiles() {
  const { t } = useTranslation();
  const [profiles, setProfiles] = useState<KemProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [activating, setActivating] = useState<string | null>(null);

  const fetchProfiles = async () => {
    try {
      const data = await api.get('crypto/profiles').json<{ profiles: KemProfile[] }>();
      setProfiles(data.profiles);
    } catch {
      message.error('Не удалось загрузить профили');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchProfiles();
  }, []);

  const handleActivate = (profile: KemProfile) => {
    Modal.confirm({
      title: 'Переключение KEM',
      content: `Переключить активный KEM на ${profile.name}? Это вызовет SIGHUP у криптоядра.`,
      okText: 'Подтвердить',
      cancelText: 'Отмена',
      onOk: async () => {
        setActivating(profile.id);
        try {
          await api.post(`crypto/profiles/${profile.id}/activate`);
          message.success(`KEM переключён на ${profile.name}`);
          fetchProfiles();
        } catch {
          message.error('Ошибка переключения');
        } finally {
          setActivating(null);
        }
      },
    });
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />;

  return (
    <div>
      <Row gutter={[16, 16]}>
        {profiles.map((p) => (
          <Col key={p.id} xs={24} sm={12} lg={8}>
            <Card
              hoverable
              style={{
                border: p.state === 'active' ? '2px solid #52C41A' : '1px solid #303030',
              }}
              actions={[
                p.state === 'active' ? (
                  <Tag key="active" color="success" icon={<CheckCircleOutlined />}>
                    {t('crypto.active')}
                  </Tag>
                ) : (
                  <Button
                    key="activate"
                    type="primary"
                    size="small"
                    loading={activating === p.id}
                    onClick={() => handleActivate(p)}
                  >
                    {t('crypto.activate')}
                  </Button>
                ),
              ]}
            >
              <Card.Meta
                avatar={<LockOutlined style={{ fontSize: 28, color: typeColors[p.type] || '#888' }} />}
                title={p.name}
                description={
                  <div>
                    <Tag color={typeColors[p.type]}>{typeLabels[p.type] || p.type}</Tag>
                    <Tag>{p.standard}</Tag>
                    <div style={{ marginTop: 8 }}>
                      <span style={{ color: '#888', fontSize: 12 }}>
                        Ключ: {p.key_size} бит • Уровень: {p.security_level} •{' '}
                        <ThunderboltOutlined /> {p.latency_ms} мс
                      </span>
                    </div>
                  </div>
                }
              />
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
}
