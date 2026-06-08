'use client';

import { useEffect, useState } from 'react';
import { Card, Col, Row, Statistic, Tag } from 'antd';
import {
  BugOutlined, DatabaseOutlined, AppstoreOutlined, TeamOutlined,
  ExclamationCircleOutlined, FireOutlined, WarningOutlined,
} from '@ant-design/icons';
import { api } from '@/lib/api';

export default function DashboardPage() {
  const [stats, setStats] = useState<any>(null);

  useEffect(() => {
    api.get('/dashboard/stats').then((r) => setStats(r.data.data)).catch(() => {});
  }, []);

  if (!stats) return <div>加载中...</div>;
  const sev = stats.vulns_by_severity || {};
  const st = stats.vulns_by_status || {};

  return (
    <div>
      <h2 style={{ marginTop: 0 }}>仪表盘</h2>
      <Row gutter={16}>
        <Col span={6}><Card><Statistic title="漏洞总数" value={stats.vulns_total || 0} prefix={<BugOutlined />} /></Card></Col>
        <Col span={6}><Card><Statistic title="资产总数" value={stats.assets_total || 0} prefix={<DatabaseOutlined />} /></Card></Col>
        <Col span={6}><Card><Statistic title="组件总数" value={stats.components_total || 0} prefix={<AppstoreOutlined />} /></Card></Col>
        <Col span={6}><Card><Statistic title="用户总数" value={stats.users_total || 0} prefix={<TeamOutlined />} /></Card></Col>
      </Row>

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={12}>
          <Card title={<><ExclamationCircleOutlined /> 漏洞严重度分布</>}>
            <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
              <Tag color="red">严重 {sev.critical || 0}</Tag>
              <Tag color="orange">高危 {sev.high || 0}</Tag>
              <Tag color="gold">中危 {sev.medium || 0}</Tag>
              <Tag color="blue">低危 {sev.low || 0}</Tag>
              <Tag color="default">信息 {sev.info || 0}</Tag>
            </div>
          </Card>
        </Col>
        <Col span={12}>
          <Card title={<><FireOutlined /> 漏洞状态分布</>}>
            <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
              <Tag color="red">待修 {st.open || 0}</Tag>
              <Tag color="orange">修复中 {st.fixing || 0}</Tag>
              <Tag color="blue">已修复 {st.fixed || 0}</Tag>
              <Tag color="green">已验证 {st.verified || 0}</Tag>
              <Tag color="default">已忽略 {st.ignored || 0}</Tag>
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={24}>
          <Card title={<><WarningOutlined /> 系统提示</>}>
            <ul style={{ marginBottom: 0, paddingLeft: 20 }}>
              <li>请定期更新漏洞状态、派发修复任务给研发</li>
              <li>录入漏洞时可直接粘贴截图到描述/POC 输入框</li>
              <li>支持表格批量导入：<code>vulns</code> 页 → 导入</li>
              <li>默认账号 <code>admin / admin123</code>，首次登录后请尽快修改密码</li>
            </ul>
          </Card>
        </Col>
      </Row>
    </div>
  );
}
