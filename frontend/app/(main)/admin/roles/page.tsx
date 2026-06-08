'use client';

import { useEffect, useState } from 'react';
import {
  Table, Button, Space, Form, Input, Modal, Popconfirm, message, Select, Tag, Card, Row, Col,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined } from '@ant-design/icons';
import { api } from '@/lib/api';

export default function RolesPage() {
  const [list, setList] = useState<any[]>([]);
  const [perms, setPerms] = useState<any[]>([]);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [form] = Form.useForm();

  const fetch = async () => {
    const r = await api.get('/roles');
    setList(r.data.data || []);
  };
  const fetchPerms = async () => {
    const r = await api.get('/permissions');
    setPerms(r.data.data || []);
  };
  useEffect(() => { fetch(); fetchPerms(); }, []);

  const onSubmit = async () => {
    const v = await form.validateFields();
    try {
      if (editing) await api.put(`/roles/${editing.id}`, v);
      else await api.post('/roles', v);
      message.success('已保存');
      setOpen(false);
      fetch();
    } catch (e: any) { message.error(e?.response?.data?.message || '保存失败'); }
  };

  const onDelete = async (id: number) => {
    await api.delete(`/roles/${id}`);
    message.success('已删除');
    fetch();
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '角色标识', dataIndex: 'name' },
    { title: '显示名', dataIndex: 'display_name' },
    { title: '描述', dataIndex: 'description' },
    {
      title: '权限', dataIndex: 'permissions',
      render: (ps: any[]) => <Space wrap>{ps?.map((p) => <Tag key={p.id} color="blue">{p.code}</Tag>)}</Space>,
    },
    {
      title: '操作', width: 140,
      render: (_: any, r: any) => (
        <Space>
          <Button size="small" icon={<EditOutlined />} onClick={() => {
            setEditing(r);
            form.setFieldsValue({ ...r, permission_ids: r.permissions?.map((p: any) => p.id) || [] });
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
        <Col><h2 style={{ margin: 0 }}>角色与权限</h2></Col>
        <Col>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={fetch}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditing(null); form.resetFields(); setOpen(true);
            }}>新增角色</Button>
          </Space>
        </Col>
      </Row>
      <Table rowKey="id" columns={columns as any} dataSource={list} />
      <Modal title={editing ? '编辑角色' : '新增角色'} open={open} onCancel={() => setOpen(false)} onOk={onSubmit} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="角色标识（英文，唯一）" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="display_name" label="显示名"><Input /></Form.Item>
          <Form.Item name="description" label="描述"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="permission_ids" label="权限">
            <Select mode="multiple" placeholder="选择权限"
              options={perms.map((p) => ({ value: p.id, label: `${p.code} (${p.description || ''})` }))} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
