'use client';

import { useEffect, useState } from 'react';
import {
  Table, Button, Space, Form, Input, Modal, Popconfirm, message, Select, Tag, Card, Row, Col, Switch,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined } from '@ant-design/icons';
import { api } from '@/lib/api';

export default function UsersPage() {
  const [list, setList] = useState<any[]>([]);
  const [roles, setRoles] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [form] = Form.useForm();

  const fetch = async () => {
    setLoading(true);
    try {
      const r = await api.get('/users', { params: { page, page_size: 20 } });
      setList(r.data.data.list || []); setTotal(r.data.data.total || 0);
    } finally { setLoading(false); }
  };
  const fetchRoles = async () => {
    const r = await api.get('/roles');
    setRoles(r.data.data || []);
  };
  useEffect(() => { fetchRoles(); }, []);
  useEffect(() => { fetch(); }, [page]);

  const onSubmit = async () => {
    const v = await form.validateFields();
    try {
      if (editing) {
        const payload: any = { email: v.email, display_name: v.display_name, active: v.active, role_ids: v.role_ids };
        if (v.password) payload.password = v.password;
        await api.put(`/users/${editing.id}`, payload);
      } else {
        await api.post('/users', v);
      }
      message.success('已保存');
      setOpen(false);
      fetch();
    } catch (e: any) { message.error(e?.response?.data?.message || '保存失败'); }
  };

  const onDelete = async (id: number) => {
    await api.delete(`/users/${id}`);
    message.success('已删除');
    fetch();
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '用户名', dataIndex: 'username' },
    { title: '昵称', dataIndex: 'display_name' },
    { title: '邮箱', dataIndex: 'email' },
    {
      title: '角色', dataIndex: 'roles',
      render: (rs: string[]) => <Space>{rs?.map((r) => <Tag key={r} color="blue">{r}</Tag>)}</Space>,
    },
    {
      title: '最后登录', dataIndex: 'last_login_at', width: 160,
      render: (t: string) => t || '-',
    },
    {
      title: '操作', width: 140,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" icon={<EditOutlined />} onClick={() => {
            setEditing(r);
            form.setFieldsValue({
              ...r, password: '',
              role_ids: roles.filter((x) => r.roles?.includes(x.name)).map((x) => x.id),
              active: r.active ?? true,
            });
            setOpen(true);
          }} />
          <Popconfirm title="确认删除?" onConfirm={() => onDelete(r.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Row justify="space-between" align="middle" style={{ marginBottom: 12 }}>
        <Col><h2 style={{ margin: 0 }}>用户管理</h2></Col>
        <Col>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={fetch}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditing(null); form.resetFields();
              form.setFieldsValue({ active: true });
              setOpen(true);
            }}>新增用户</Button>
          </Space>
        </Col>
      </Row>
      <Table rowKey="id" columns={columns as any} dataSource={list} loading={loading}
        pagination={{ current: page, total, pageSize: 20, onChange: setPage }} />

      <Modal title={editing ? '编辑用户' : '新增用户'} open={open} onCancel={() => setOpen(false)} onOk={onSubmit} destroyOnClose width={560}>
        <Form form={form} layout="vertical">
          {!editing && (
            <>
              <Form.Item name="username" label="用户名" rules={[{ required: true }]}><Input /></Form.Item>
              <Form.Item name="password" label="密码" rules={[{ required: true, min: 6 }]}><Input.Password /></Form.Item>
            </>
          )}
          <Form.Item name="display_name" label="昵称"><Input /></Form.Item>
          <Form.Item name="email" label="邮箱"><Input /></Form.Item>
          <Form.Item name="role_ids" label="角色">
            <Select mode="multiple" placeholder="分配角色"
              options={roles.map((r) => ({ value: r.id, label: r.display_name || r.name }))} />
          </Form.Item>
          <Form.Item name="active" label="启用" valuePropName="checked"><Switch /></Form.Item>
          {editing && <Form.Item name="password" label="重置密码（留空不修改）"><Input.Password /></Form.Item>}
        </Form>
      </Modal>
    </div>
  );
}
