import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { ConfigProvider, App as AntApp } from 'antd';
import viVN from 'antd/locale/vi_VN';
import App from './App';
import { CapNhatPWA } from './components/CapNhatPWA';
import { theme } from './theme';
import './index.css';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ConfigProvider locale={viVN} theme={theme}>
      <AntApp>
        <CapNhatPWA />
        <App />
      </AntApp>
    </ConfigProvider>
  </StrictMode>,
);
