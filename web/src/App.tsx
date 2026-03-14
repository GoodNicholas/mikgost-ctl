import { Routes, Route, Navigate, useNavigate, useLocation } from 'react-router-dom';
import { ProLayout } from '@ant-design/pro-components';
import {
  DashboardOutlined,
  LockOutlined,
  ApiOutlined,
  SafetyCertificateOutlined,
  GlobalOutlined,
  SafetyOutlined,
  MonitorOutlined,
  SettingOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { Dropdown } from 'antd';
import { useTranslation } from 'react-i18next';
import { useAuthStore } from './stores/authStore';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import KemProfiles from './pages/crypto/KemProfiles';

const menuRoutes = {
  routes: [
    { path: '/dashboard', name: 'nav.dashboard', icon: <DashboardOutlined /> },
    {
      path: '/crypto',
      name: 'nav.crypto',
      icon: <LockOutlined />,
      routes: [
        { path: '/crypto/profiles', name: 'nav.kemProfiles' },
        { path: '/crypto/benchmark', name: 'nav.benchmark' },
      ],
    },
    {
      path: '/tunnels',
      name: 'nav.tunnels',
      icon: <ApiOutlined />,
      routes: [
        { path: '/tunnels', name: 'nav.tunnelList' },
      ],
    },
    { path: '/certs', name: 'nav.certs', icon: <SafetyCertificateOutlined /> },
    {
      path: '/network',
      name: 'nav.network',
      icon: <GlobalOutlined />,
      routes: [
        { path: '/network/interfaces', name: 'nav.interfaces' },
        { path: '/network/routes', name: 'nav.routes' },
        { path: '/network/firewall', name: 'nav.firewall' },
      ],
    },
    {
      path: '/security',
      name: 'nav.security',
      icon: <SafetyOutlined />,
      routes: [
        { path: '/security/anomaly', name: 'nav.anomaly' },
        { path: '/security/hwrot', name: 'nav.hwrot' },
      ],
    },
    {
      path: '/monitoring',
      name: 'nav.monitoring',
      icon: <MonitorOutlined />,
      routes: [
        { path: '/monitoring/logs', name: 'nav.logs' },
      ],
    },
    {
      path: '/system',
      name: 'nav.system',
      icon: <SettingOutlined />,
      routes: [
        { path: '/system/users', name: 'nav.users' },
        { path: '/system/backup', name: 'nav.backup' },
        { path: '/system/firmware', name: 'nav.firmware' },
        { path: '/system/diagnostics', name: 'nav.diagnostics' },
      ],
    },
  ],
};

function Placeholder({ title }: { title: string }) {
  return (
    <div style={{ padding: 24, textAlign: 'center', color: '#888' }}>
      <h2>{title}</h2>
      <p>Раздел в разработке</p>
    </div>
  );
}

export default function App() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const { isAuthenticated, user, logout } = useAuthStore();

  if (!isAuthenticated) {
    return (
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="*" element={<Navigate to="/login" replace />} />
      </Routes>
    );
  }

  return (
    <ProLayout
      title="МИК-ГОСТ"
      logo={false}
      layout="side"
      navTheme="realDark"
      fixSiderbar
      fixedHeader
      route={menuRoutes}
      location={{ pathname: location.pathname }}
      menuItemRender={(item, dom) => (
        <div onClick={() => item.path && navigate(item.path)}>{dom}</div>
      )}
      menuDataRender={(menuData: any[]) =>
        menuData.map((item: any) => ({
          ...item,
          name: t(item.name || ''),
          routes: item.routes?.map((sub: any) => ({ ...sub, name: t(sub.name || '') })),
        }))
      }
      avatarProps={{
        size: 'small',
        title: user?.username,
        render: (_, dom) => (
          <Dropdown
            menu={{
              items: [
                {
                  key: 'logout',
                  icon: <LogoutOutlined />,
                  label: 'Выйти',
                  onClick: () => {
                    logout();
                    navigate('/login');
                  },
                },
              ],
            }}
          >
            {dom}
          </Dropdown>
        ),
      }}
      headerContentRender={() => (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <span style={{ color: '#52C41A', fontSize: 12 }}>● Online</span>
        </div>
      )}
    >
      <Routes>
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/crypto/profiles" element={<KemProfiles />} />
        <Route path="/crypto/benchmark" element={<Placeholder title="Бенчмарк" />} />
        <Route path="/tunnels" element={<Placeholder title="Туннели" />} />
        <Route path="/certs" element={<Placeholder title="Сертификаты" />} />
        <Route path="/network/interfaces" element={<Placeholder title="Интерфейсы" />} />
        <Route path="/network/routes" element={<Placeholder title="Маршрутизация" />} />
        <Route path="/network/firewall" element={<Placeholder title="Межсетевой экран" />} />
        <Route path="/security/anomaly" element={<Placeholder title="NPU Anomaly" />} />
        <Route path="/security/hwrot" element={<Placeholder title="HW Root of Trust" />} />
        <Route path="/monitoring/logs" element={<Placeholder title="Журналы" />} />
        <Route path="/system/users" element={<Placeholder title="Пользователи" />} />
        <Route path="/system/backup" element={<Placeholder title="Backup / Restore" />} />
        <Route path="/system/firmware" element={<Placeholder title="Обновление ПО" />} />
        <Route path="/system/diagnostics" element={<Placeholder title="Диагностика" />} />
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </ProLayout>
  );
}
