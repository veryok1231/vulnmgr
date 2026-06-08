import type { Metadata } from 'next';
import { AntdRegistry } from '@ant-design/nextjs-registry';
import { ConfigProvider } from 'antd';
import 'antd/dist/reset.css';
import './globals.css';

export const metadata: Metadata = {
  title: 'VulnMgr - 漏洞管理平台',
  description: '自建漏洞与资产管理平台',
};

const theme = {
  token: {
    colorPrimary: '#1677ff',
    borderRadius: 6,
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="zh-CN">
      <body>
        <AntdRegistry>
          <ConfigProvider theme={theme}>{children}</ConfigProvider>
        </AntdRegistry>
      </body>
    </html>
  );
}
