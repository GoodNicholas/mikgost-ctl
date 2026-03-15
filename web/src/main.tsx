import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { ConfigProvider, theme, App as AntApp } from 'antd';
import ruRU from 'antd/locale/ru_RU';
import enUS from 'antd/locale/en_US';
import { darkTheme, lightTheme } from './theme/tokens';
import { useConfigStore } from './stores/configStore';
import ErrorBoundary from './components/ErrorBoundary';
import App from './App';
import './i18n';

function Root() {
  const { themeMode, language } = useConfigStore();
  const isDark = themeMode === 'dark';

  return (
    <ConfigProvider
      locale={language === 'ru' ? ruRU : enUS}
      theme={{
        algorithm: isDark ? theme.darkAlgorithm : theme.defaultAlgorithm,
        token: isDark ? darkTheme : lightTheme,
      }}
    >
      <AntApp>
        <ErrorBoundary>
          <BrowserRouter>
            <App />
          </BrowserRouter>
        </ErrorBoundary>
      </AntApp>
    </ConfigProvider>
  );
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <Root />
  </React.StrictMode>
);
