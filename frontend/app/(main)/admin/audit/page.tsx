'use client';

import { useEffect, useState } from 'react';
import { Table, Tag, Space, Typography } from 'antd';
import dayjs from 'dayjs';
import { api } from '@/lib/api';

const { Text } = Typography;

const ACTION_COLOR: Record<string, string> = {
  create: 'green', update: 'blue', delete: 'red',
  login: 'cyan', import: 'orange', upload: 'geekblue',
};

export default function AuditPage() {
  const [list, setList] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);

  const fetch = async () => {
    setLoading(true);
    try {
      const r = await api.get('/audit-logs', { params: { page, page_size: 20 } });
      setList(r.data.data.list || []); setTotal(r.data.data.total || 0);
    } finally { setLoading(false); }
  };
  useEffect(() => { fetch(); }, [page]);

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '时间', dataIndex: 'created_at', width: 160, render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm:ss') },
    { title: '用户', dataIndex: 'username', width: 120 },
    {
      title: '操作', dataIndex: 'action', width: 100,
      render: (a: string) => <Tag color={ACTION_COLOR[a] || 'default'}>{a}</Tag>,
    },
    { title: '对象', dataIndex: 'resource', width: 100 },
    { title: '对象ID', dataIndex: 'resource_id', width: 80 },
    { title: '详情', dataIndex: 'detail' },
    { title: 'IP', dataIndex: 'ip', width: 140 },
  ];

  return (
    <div>
      <h2 style={{ marginTop: 0 }}>审计日志</h2>
      <Table rowKey="id" columns={columns as any} dataSource={list} loading={loading}
        pagination={{ current: page, total, pageSize: 20, onChange: setPage }} />
    </div>
  );
}
