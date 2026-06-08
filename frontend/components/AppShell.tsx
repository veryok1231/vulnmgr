'use client';

import { useEffect, useState } from 'react';
import { Layout, Menu, Button, Avatar, Dropdown, Space, Typography } from 'antd';
import {
  DashboardOutlined, BugOutlined, DatabaseOutlined, AppstoreOutlined,
  TeamOutlined, SafetyOutlined, AuditOutlined, LogoutOutlined, UserOutlined,
} from '@ant-design/icons';
import { useRouter, usePathname } from 'next/navigation';
import Link from 'next/link';
import { api, clearToken, getToken } from '@/lib/api';

const { Sider, Header, Content } = Layout;
const { Text } = Typography;

export default function AppShell({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [collapsed, setCollapsed] = useState(false);
  const [user, setUser] = useState<any>(null);

  useEffect(() => {
    if (!getToken()) {
      router.replace('/login');
      return;
    }
    api.get('/auth/me').then((r) => setUser(r.data.data)).catch(() => {});
  }, [router]);

  const logout = () => {
    clearToken();
    router.push('/login');
  };

  const menus = [
    { key: '/dashboard', icon: <DashboardOutlined />, label: <Link href="/dashboard">仪表盘</Link> },
    { key: '/vulns', icon: <BugOutlined />, label: <Link href="/vulns">漏洞管理</Link> },
    { key: '/assets', icon: <DatabaseOutlined />, label: <Link href="/assets">资产管理</Link> },
    { key: '/components', icon: <AppstoreOutlined />, label: <Link href="/components">组件管理</Link> },
    { key: '/admin/users', icon: <TeamOutlined />, label: <Link href="/admin/users">用户管理</Link> },
    { key: '/admin/roles', icon: <SafetyOutlined />, label: <Link href="/admin/roles">角色权限</Link> },
    { key: '/admin/audit', icon: <AuditOutlined />, label: <Link href="/admin/audit">审计日志</Link> },
  ];

  // 找到当前选中 key（最长前缀匹配）
  const selected = (() => {
    const keys = menus.map((m) => m.key).sort((a, b) => b.length - a.length);
    return keys.find((k) => pathname === k || pathname.startsWith(k + '/')) || '/dashboard';
  })();

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed} theme="dark" width={220}>
        <div style={{ height: 56, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#fff', fontWeight: 700, fontSize: collapsed ? 16 : 18, letterSpacing: 1 }}>
          {collapsed ? 'VM' : 'VulnMgr'}
        </div>
        <Menu theme="dark" mode="inline" selectedKeys={[selected]} items={menus} />
      </Sider>
      <Layout>
        <Header style={{ background: '#fff', padding: '0 24px', display: 'flex', justifyContent: 'space-between', alignItems: 'center', boxShadow: '0 1px 4px rgba(0,21,41,0.08)' }}>
          <div />
          <Dropdown
            menu={{
              items: [
                { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: logout },
              ],
            }}
          >
            <Space style={{ cursor: 'pointer' }}>
              <Avatar size="small" icon={<UserOutlined />} />
              <Text>{user?.display_name || user?.username || '加载中...'}</Text>
            </Space>
          </Dropdown>
        </Header>
        <Content style={{ margin: 16, padding: 16, background: '#fff', borderRadius: 8, minHeight: 280 }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}
