'use client';

import { useEffect, useState } from 'react';
import { Button, Card, Form, Input, message, Typography, Alert, Space, Tag } from 'antd';
import { LockOutlined, UserOutlined, CheckCircleOutlined, CloseCircleOutlined, LoadingOutlined } from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import { api, setToken, API_BASE } from '@/lib/api';

const { Title, Text } = Typography;

export default function LoginPage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [errMsg, setErrMsg] = useState('');
  const [backendStatus, setBackendStatus] = useState<'checking' | 'ok' | 'fail'>('checking');

  // 进入页面时探测后端健康状态
  useEffect(() => {
    let aborted = false;
    (async () => {
      try {
        // 用一个无需鉴权的接口做探活
        const r = await api.post('/auth/login', { username: '__probe__', password: '__probe__' });
        if (aborted) return;
        // 即便探测账号不存在（返回 401），说明后端可达
        if (r.status === 200 || r.status === 401 || r.status === 400) {
          setBackendStatus('ok');
        } else {
          setBackendStatus('fail');
        }
      } catch (e: any) {
        if (aborted) return;
        // 网络错误/无法连接 -> fail；401/400 视为 OK
        const status = e?.response?.status;
        if (status && status >= 400 && status < 500) {
          setBackendStatus('ok');
        } else {
          setBackendStatus('fail');
        }
      }
    })();
    return () => { aborted = true; };
  }, []);

  const onFinish = async (values: any) => {
    setLoading(true);
    setErrMsg('');
    try {
      const r = await api.post('/auth/login', values);
      const d = r.data?.data;
      if (d?.token) {
        setToken(d.token);
        message.success('登录成功');
        router.push('/dashboard');
        return;
      }
      setErrMsg('登录响应缺少 token: ' + JSON.stringify(r.data).slice(0, 200));
    } catch (e: any) {
      const status = e?.response?.status;
      const serverMsg = e?.response?.data?.message;
      const detail = e?.message || e?.code || String(e);
      console.error('[login] failed', { status, serverMsg, detail, baseURL: API_BASE });
      const msg = status
        ? `登录失败 (HTTP ${status}): ${serverMsg || detail}`
        : `登录失败：${detail}。请确认后端服务正常运行（API 地址：${API_BASE}）`;
      setErrMsg(msg);
    } finally {
      setLoading(false);
    }
  };

  const statusNode = (() => {
    if (backendStatus === 'checking') return <Tag icon={<LoadingOutlined spin />} color="processing">检测后端中…</Tag>;
    if (backendStatus === 'ok') return <Tag icon={<CheckCircleOutlined />} color="success">后端可达</Tag>;
    return <Tag icon={<CloseCircleOutlined />} color="error">后端不可达</Tag>;
  })();

  return (
    <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'linear-gradient(135deg, #1677ff 0%, #69b1ff 100%)' }}>
      <Card style={{ width: 400, boxShadow: '0 8px 32px rgba(0,0,0,0.15)' }}>
        <div style={{ textAlign: 'center', marginBottom: 24 }}>
          <Title level={3} style={{ marginBottom: 4 }}>VulnMgr</Title>
          <Text type="secondary">漏洞与资产管理平台</Text>
          <div style={{ marginTop: 8 }}>{statusNode}</div>
        </div>
        {errMsg && (
          <Alert type="error" message={errMsg} showIcon style={{ marginBottom: 12 }} />
        )}
        {backendStatus === 'fail' && (
          <Alert
            type="warning" showIcon style={{ marginBottom: 12 }}
            message="无法连接后端"
            description={
              <Space direction="vertical" size={4}>
                <div>1. 确认后端容器已启动：<code>docker ps | grep vulnmgr-backend</code></div>
                <div>2. 在主机上测试：<code>curl http://localhost:8080/healthz</code></div>
                <div>3. 查看日志：<code>docker logs vulnmgr-backend</code></div>
              </Space>
            }
          />
        )}
        <Form onFinish={onFinish} size="large" initialValues={{ username: 'admin', password: 'admin123' }}>
          <Form.Item name="username" rules={[{ required: true }]}>
            <Input prefix={<UserOutlined />} placeholder="用户名" />
          </Form.Item>
          <Form.Item name="password" rules={[{ required: true }]}>
            <Input.Password prefix={<LockOutlined />} placeholder="密码" />
          </Form.Item>
          <Button type="primary" htmlType="submit" loading={loading} block disabled={backendStatus === 'fail'}>
            登录
          </Button>
        </Form>
        <div style={{ marginTop: 16, textAlign: 'center', color: '#999', fontSize: 12 }}>
          默认账号 admin / admin123
        </div>
      </Card>
    </div>
  );
}

