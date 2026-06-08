'use client';

import { useEffect, useState } from 'react';
import {
  Table, Button, Space, Form, Input, Select, Modal, Popconfirm, message, Card, Row, Col, Tag, AutoComplete, Upload,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined, ImportOutlined, UploadOutlined } from '@ant-design/icons';
import { api } from '@/lib/api';
import type { Asset, Component } from '@/lib/types';

export default function ComponentsPage() {
  const [list, setList] = useState<Component[]>([]);
  const [assets, setAssets] = useState<Asset[]>([]);
  const [loading, setLoading] = useState(false);
  const [assetFilter, setAssetFilter] = useState<number | undefined>();
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Component | null>(null);
  const [importOpen, setImportOpen] = useState(false);
  const [form] = Form.useForm();
  const [assetNameInput, setAssetNameInput] = useState<string>('');
  const [assetOptions, setAssetOptions] = useState<{ value: string }[]>([]);

  const fetch = async () => {
    setLoading(true);
    try {
      const r = await api.get('/components', { params: { asset_id: assetFilter } });
      setList(r.data.data || []);
    } finally { setLoading(false); }
  };
  const fetchAssets = async () => {
    const r = await api.get('/assets', { params: { page: 1, page_size: 500 } });
    setAssets(r.data.data.list || []);
    setAssetOptions((r.data.data.list || []).map((a: Asset) => ({ value: a.name })));
  };
  useEffect(() => { fetchAssets(); }, []);
  useEffect(() => { fetch(); }, [assetFilter]);

  const onSubmit = async () => {
    const v = await form.validateFields();
    // 优先使用 asset_name（自动创建）
    if (v.asset_name && !v.asset_id) {
      // 尝试按名查 id
      const found = assets.find((a) => a.name === v.asset_name);
      if (found) v.asset_id = found.id;
      // 否则后端会自动创建
    }
    try {
      if (editing) await api.put(`/components/${editing.id}`, v);
      else await api.post('/components', v);
      message.success('已保存');
      setOpen(false);
      fetch();
      fetchAssets();
    } catch (e: any) { message.error(e?.response?.data?.message || '保存失败'); }
  };

  const onDelete = async (id: number) => {
    await api.delete(`/components/${id}`);
    message.success('已删除');
    fetch();
  };

  const onImport = async (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    try {
      const r = await api.post('/components/import', fd, { headers: { 'Content-Type': 'multipart/form-data' } });
      const d = r.data.data;
      message.success(`导入完成：成功 ${d.created} 条，失败 ${d.failed} 条`);
      setImportOpen(false);
      fetch();
      fetchAssets();
      if (d.errors && d.errors.length) {
        Modal.warning({ title: '部分行导入失败', content: d.errors.join('\n') });
      }
    } catch (e: any) {
      message.error(e?.response?.data?.message || '导入失败');
    }
    return false;
  };

  const assetName = (id: number) => assets.find((a) => a.id === id)?.name || `#${id}`;

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '所属资产', dataIndex: 'asset_id', width: 200, ellipsis: true,
      render: (id: number) => <Tag color="blue">{assetName(id)}</Tag> },
    { title: '名称', dataIndex: 'name' },
    { title: '版本', dataIndex: 'version', width: 100 },
    { title: '厂商', dataIndex: 'vendor' },
    { title: 'CPE', dataIndex: 'cpe', ellipsis: true },
    { title: '来源', dataIndex: 'source', width: 100, render: (s: string) => <Tag>{s || '-'}</Tag> },
    {
      title: '操作', width: 120,
      render: (_: any, r: Component) => (
        <Space>
          <Button size="small" icon={<EditOutlined />} onClick={() => {
            setEditing(r);
            form.setFieldsValue({ ...r, asset_name: assetName(r.asset_id) });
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
        <Col><h2 style={{ margin: 0 }}>组件管理</h2></Col>
        <Col>
          <Space>
            <Select
              placeholder="按资产筛选" allowClear style={{ width: 220 }}
              value={assetFilter} onChange={setAssetFilter}
              options={assets.map((a) => ({ value: a.id, label: `#${a.id} ${a.name}` }))}
            />
            <Button icon={<ImportOutlined />} onClick={() => setImportOpen(true)}>批量导入</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditing(null); form.resetFields(); setOpen(true);
            }}>新增组件</Button>
          </Space>
        </Col>
      </Row>

      <Table rowKey="id" columns={columns as any} dataSource={list} loading={loading} />

      <Modal title={editing ? '编辑组件' : '新增组件'} open={open} onCancel={() => setOpen(false)} onOk={onSubmit} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="asset_name" label="所属资产" rules={[{ required: true }]}
            extra="选择已有资产名，或输入新名（后端自动创建）">
            <AutoComplete
              placeholder="如 Web-Prod-01"
              options={assetOptions}
              allowClear
              filterOption={(input, opt) => (opt?.value as string).toLowerCase().includes(input.toLowerCase())}
              onChange={setAssetNameInput}
            />
          </Form.Item>
          {/* 保留 asset_id 字段以兼容编辑场景 */}
          <Form.Item name="asset_id" hidden><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input placeholder="如 nginx" /></Form.Item>
          <Form.Item name="version" label="版本"><Input placeholder="如 1.24.0" /></Form.Item>
          <Form.Item name="vendor" label="厂商"><Input placeholder="如 F5" /></Form.Item>
          <Form.Item name="cpe" label="CPE"><Input placeholder="cpe:/a:..." /></Form.Item>
          <Form.Item name="source" label="来源"><Input placeholder="手动 / 扫描器名" /></Form.Item>
        </Form>
      </Modal>

      <Modal title="批量导入组件" open={importOpen} onCancel={() => setImportOpen(false)} footer={null}>
        <p>CSV 表头（可省略，自动识别 UTF-8/GBK）：</p>
        <pre style={{ background: '#f5f5f5', padding: 8, borderRadius: 4, fontSize: 12 }}>
{`asset,name,version,vendor,cpe,source
Web-Prod-01,nginx,1.24.0,F5,cpe:/a:f5:nginx,扫描器A
Web-Prod-01,openssl,3.0.1,OpenSSL,cpe:/a:openssl:openssl,扫描器A
DB-Mysql-02,mysql,8.0.32,Oracle,cpe:/a:oracle:mysql,扫描器A`}
        </pre>
        <p style={{ color: '#888', fontSize: 12 }}>说明：<code>asset</code> 是不存在则自动创建的资产名。</p>
        <Upload accept=".csv" beforeUpload={onImport} showUploadList={false}>
          <Button icon={<UploadOutlined />}>选择 CSV 文件</Button>
        </Upload>
      </Modal>
    </div>
  );
}
