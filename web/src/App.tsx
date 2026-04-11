import { useMemo } from 'react';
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
  SunOutlined,
  MoonOutlined,
} from '@ant-design/icons';
import { Button, Dropdown, Tooltip } from 'antd';
import { useTranslation } from 'react-i18next';
import { useAuthStore } from './stores/authStore';
import { useConfigStore } from './stores/configStore';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import KemProfiles from './pages/crypto/KemProfiles';
import Benchmark from './pages/crypto/Benchmark';
import OperatingModes from './pages/tunnels/TunnelList';
import Certificates from './pages/certs/Certificates';
import Interfaces from './pages/network/Interfaces';
import RoutesPage from './pages/network/Routes';
import Firewall from './pages/network/Firewall';
import Logs from './pages/monitoring/Logs';
import ExportSettings from './pages/monitoring/ExportSettings';
import TunnelDetail from './pages/tunnels/TunnelDetail';
import AnomalyDetection from './pages/security/AnomalyDetection';
import HwRootOfTrust from './pages/security/HwRootOfTrust';
import Users from './pages/system/Users';
import Backup from './pages/system/Backup';
import Firmware from './pages/system/Firmware';
import Licenses from './pages/system/Licenses';
import Diagnostics from './pages/system/Diagnostics';

export default function App() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const { isAuthenticated, user, logout } = useAuthStore();
  const { themeMode, toggleTheme } = useConfigStore();
  const isDark = themeMode === 'dark';

  const menuRoutes = useMemo(
    () => ({
      routes: [
        { path: '/dashboard', name: t('nav.dashboard'), icon: <DashboardOutlined /> },
        {
          path: '/crypto',
          name: t('nav.crypto'),
          icon: <LockOutlined />,
          routes: [
            { path: '/crypto/profiles', name: t('nav.kemProfiles') },
            { path: '/crypto/benchmark', name: t('nav.benchmark') },
          ],
        },
        {
          path: '/modes',
          name: t('nav.modes'),
          icon: <ApiOutlined />,
          routes: [{ path: '/modes', name: t('nav.modesList') }],
        },
        { path: '/certs', name: t('nav.certs'), icon: <SafetyCertificateOutlined /> },
        {
          path: '/network',
          name: t('nav.network'),
          icon: <GlobalOutlined />,
          routes: [
            { path: '/network/interfaces', name: t('nav.interfaces') },
            { path: '/network/routes', name: t('nav.routes') },
            { path: '/network/firewall', name: t('nav.firewall') },
          ],
        },
        {
          path: '/security',
          name: t('nav.security'),
          icon: <SafetyOutlined />,
          routes: [
            { path: '/security/anomaly', name: t('nav.anomaly') },
            { path: '/security/hwrot', name: t('nav.hwrot') },
          ],
        },
        {
          path: '/monitoring',
          name: t('nav.monitoring'),
          icon: <MonitorOutlined />,
          routes: [
            { path: '/monitoring/logs', name: t('nav.logs') },
            { path: '/monitoring/export', name: t('nav.export') },
          ],
        },
        {
          path: '/system',
          name: t('nav.system'),
          icon: <SettingOutlined />,
          routes: [
            { path: '/system/users', name: t('nav.users') },
            { path: '/system/backup', name: t('nav.backup') },
            { path: '/system/firmware', name: t('nav.firmware') },
            { path: '/system/licenses', name: t('nav.licenses') },
            { path: '/system/diagnostics', name: t('nav.diagnostics') },
          ],
        },
      ],
    }),
    [t]
  );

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
      navTheme={isDark ? 'realDark' : 'light'}
      fixSiderbar
      fixedHeader
      route={menuRoutes}
      location={{ pathname: location.pathname }}
      menuItemRender={(item, dom) => (
        <div onClick={() => item.path && navigate(item.path)}>{dom}</div>
      )}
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
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <span style={{ color: '#52C41A', fontSize: 12 }}>● Online</span>
          <Tooltip title={isDark ? 'Светлая тема' : 'Тёмная тема'}>
            <Button
              type="text"
              size="small"
              icon={isDark ? <SunOutlined /> : <MoonOutlined />}
              onClick={toggleTheme}
            />
          </Tooltip>
        </div>
      )}
    >
      <Routes>
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/crypto/profiles" element={<KemProfiles />} />
        <Route path="/crypto/benchmark" element={<Benchmark />} />
        <Route path="/modes" element={<OperatingModes />} />
        <Route path="/modes/:id" element={<TunnelDetail />} />
        <Route path="/tunnels" element={<Navigate to="/modes" replace />} />
        <Route path="/certs" element={<Certificates />} />
        <Route path="/network/interfaces" element={<Interfaces />} />
        <Route path="/network/routes" element={<RoutesPage />} />
        <Route path="/network/firewall" element={<Firewall />} />
        <Route path="/security/anomaly" element={<AnomalyDetection />} />
        <Route path="/security/hwrot" element={<HwRootOfTrust />} />
        <Route path="/monitoring/logs" element={<Logs />} />
        <Route path="/monitoring/export" element={<ExportSettings />} />
        <Route path="/system/users" element={<Users />} />
        <Route path="/system/backup" element={<Backup />} />
        <Route path="/system/firmware" element={<Firmware />} />
        <Route path="/system/licenses" element={<Licenses />} />
        <Route path="/system/diagnostics" element={<Diagnostics />} />
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </ProLayout>
  );
}
