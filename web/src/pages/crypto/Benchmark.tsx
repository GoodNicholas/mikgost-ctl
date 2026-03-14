import { useState } from 'react';
import { Card, Button, InputNumber, Space, Table, message, Typography, Tag } from 'antd';
import { ThunderboltOutlined, BarChartOutlined } from '@ant-design/icons';
import api from '../../api/client';

const { Text } = Typography;

interface BenchmarkResult {
  kem_id: string;
  handshake_latency_ms: number;
  throughput_mbps: number;
  keygen_us: number;
  encaps_us: number;
  iterations: number;
  status: string;
  proxy_algorithm: string;
}

export default function Benchmark() {
  const [results, setResults] = useState<BenchmarkResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [iterations, setIterations] = useState(100);
  const [payloadSize, setPayloadSize] = useState(1024);

  const runBenchmark = async () => {
    setLoading(true);
    try {
      const data = await api.post('crypto/benchmark', {
        json: { iterations, payload_size: payloadSize },
      }).json<{ results: BenchmarkResult[] }>();
      setResults(data.results);
      message.success('Бенчмарк завершён');
    } catch {
      message.error('Ошибка запуска бенчмарка');
    } finally {
      setLoading(false);
    }
  };

  const columns = [
    {
      title: 'KEM',
      dataIndex: 'kem_id',
      key: 'kem_id',
      render: (id: string) => <Text strong>{id.toUpperCase()}</Text>,
    },
    {
      title: 'Keygen (мкс)',
      dataIndex: 'keygen_us',
      key: 'keygen',
      sorter: (a: BenchmarkResult, b: BenchmarkResult) => a.keygen_us - b.keygen_us,
      render: (v: number) => v?.toFixed(1) ?? '—',
    },
    {
      title: 'Encaps (мкс)',
      dataIndex: 'encaps_us',
      key: 'encaps',
      sorter: (a: BenchmarkResult, b: BenchmarkResult) => a.encaps_us - b.encaps_us,
      render: (v: number) => v?.toFixed(1) ?? '—',
    },
    {
      title: 'Handshake (мс)',
      dataIndex: 'handshake_latency_ms',
      key: 'latency',
      sorter: (a: BenchmarkResult, b: BenchmarkResult) => a.handshake_latency_ms - b.handshake_latency_ms,
      render: (v: number) => <Text style={{ color: v > 1 ? '#FAAD14' : '#52C41A' }}>{v.toFixed(3)}</Text>,
    },
    {
      title: 'Throughput (Мбит/с)',
      dataIndex: 'throughput_mbps',
      key: 'throughput',
      sorter: (a: BenchmarkResult, b: BenchmarkResult) => a.throughput_mbps - b.throughput_mbps,
      render: (v: number) => <Text style={{ color: v > 500 ? '#52C41A' : '#FAAD14' }}>{v.toFixed(1)}</Text>,
    },
    {
      title: 'Прокси',
      dataIndex: 'proxy_algorithm',
      key: 'proxy',
      render: (v: string) => <Tag>{v}</Tag>,
    },
    {
      title: 'Итерации',
      dataIndex: 'iterations',
      key: 'iterations',
    },
  ];

  const maxThroughput = Math.max(...results.map(r => r.throughput_mbps), 1);

  return (
    <div>
      <Card
        title={<><ThunderboltOutlined /> Бенчмарк KEM-модулей</>}
        extra={
          <Space>
            <Text type="secondary">Итерации:</Text>
            <InputNumber min={10} max={10000} value={iterations} onChange={v => setIterations(v || 100)} />
            <Text type="secondary">Payload (байт):</Text>
            <InputNumber min={64} max={65536} value={payloadSize} onChange={v => setPayloadSize(v || 1024)} />
            <Button type="primary" icon={<ThunderboltOutlined />} loading={loading} onClick={runBenchmark}>
              Запустить
            </Button>
          </Space>
        }
      >
        {results.length > 0 && results[0].status === 'ipc_proxy' && (
          <div style={{ marginBottom: 12 }}>
            <Tag color="orange">IPC прокси</Tag>
            <Text type="secondary" style={{ fontSize: 12 }}>
              Измерено через Go crypto stdlib. Реальные KEM-модули — после подключения IPC к криптоядру.
            </Text>
          </div>
        )}
        <Table
          dataSource={results}
          columns={columns}
          rowKey="kem_id"
          pagination={false}
          size="small"
          locale={{ emptyText: 'Нажмите «Запустить» для начала бенчмарка' }}
        />
      </Card>

      {results.length > 0 && (
        <Card title={<><BarChartOutlined /> Пропускная способность</>} style={{ marginTop: 16 }}>
          <svg width="100%" height={results.length * 40 + 20} viewBox={`0 0 600 ${results.length * 40 + 20}`}>
            {results.map((r, i) => (
              <g key={r.kem_id}>
                <text x={0} y={i * 40 + 25} fill="#888" fontSize={12}>{r.kem_id.toUpperCase()}</text>
                <rect
                  x={130} y={i * 40 + 10} rx={4}
                  width={(r.throughput_mbps / maxThroughput) * 400}
                  height={24}
                  fill={r.throughput_mbps > 700 ? '#52C41A' : r.throughput_mbps > 400 ? '#1890FF' : '#FAAD14'}
                />
                <text x={135 + (r.throughput_mbps / maxThroughput) * 400} y={i * 40 + 27} fill="#ccc" fontSize={11}>
                  {r.throughput_mbps.toFixed(0)} Мбит/с
                </text>
              </g>
            ))}
          </svg>
        </Card>
      )}
    </div>
  );
}
