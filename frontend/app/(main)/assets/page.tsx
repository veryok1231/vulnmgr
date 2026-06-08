'use client';

import { useEffect, useState } from 'react';
import {
  Table, Button, Space, Tag, Input, Select, Modal, Form, message, Popconfirm, Drawer, Card, Row, Col, Tabs, Empty, Upload,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined, SearchOutlined, EyeOutlined, ImportOutlined, AppstoreOutlined, BugOutlined, UploadOutlined } from '@ant-design/icons';
import Link from 'next/link';
import { api } from '@/lib/api';
import type { Asset, Component, Vulnerability } from '@/lib/types';

const TYPES = ['host', 'domain', 'web', 'app', 'db', 'iot', 'other'];
const ENVS = ['dev', 'staging', 'prod'];

const SEV_COLOR: Record<string, string> = {
  critical: 'red', high: 'orange', medium: 'gold', low: 'blue', info: 'default',
};

export default function AssetsPage() {
  const [list, setList] = useState<Asset[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [filters, setFilters] = useState<any>({});
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<Asset | null>(null);
  const [form] = Form.useForm();
  const [importOpen, setImportOpen] = useState(false);
  const [viewing, setViewing] = useState<Asset | null>(null);
  const [detail, setDetail] = useState<{ components: Component[]; vulns: Vulnerability[] }>({ components: [], vulns: [] });

  const fetch = async () => {
    setLoading(true);
    try {
      const r = await api.get('/assets', { params: { page, page_size: pageSize, ...filters } });
      setList(r.data.data.list || []);
      setTotal(r.data.data.total || 0);
    } finally { setLoading(false); }
  };
  useEffect(() => { fetch(); }, [page, pageSize, filters.type, filters.environment]);

  const onSearch = () => { setPage(1); fetch(); };

  const onSubmit = async () => {
    const v = await form.validateFields();
    try {
      if (editing) await api.put(`/assets/${editing.id}`, v);
      else await api.post('/assets', v);
      message.success('已保存');
      setDrawerOpen(false);
      fetch();
    } catch (e: any) { message.error(e?.response?.data?.message || '保存失败'); }
  };

  const onDelete = async (id: number) => {
    await api.delete(`/assets/${id}`);
    message.success('已删除');
    fetch();
  };

  const openView = async (a: Asset) => {
    setViewing(a);
    try {
      const r = await api.get(`/assets/${a.id}`);
      const d = r.data.data || {};
      setDetail({
        components: d.components || [],
        vulns: d.vulnerabilities || [],
      });
    } catch (e: any) {
      message.error(e?.response?.data?.message || '加载详情失败');
    }
  };

  const onImport = async (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    try {
      const r = await api.post('/assets/import', fd, { headers: { 'Content-Type': 'multipart/form-data' } });
      const d = r.data.data;
      message.success(`导入完成：新建 ${d.created}, 更新 ${d.updated}, 失败 ${d.failed}`);
      setImportOpen(false);
      fetch();
      if (d.errors && d.errors.length) {
        Modal.warning({ title: '部分行导入失败', content: d.errors.join('\n') });
      }
    } catch (e: any) { message.error(e?.response?.data?.message || '导入失败'); }
    return false;
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '名称', dataIndex: 'name', render: (n: string, r: Asset) => <a onClick={() => openView(r)}>{n}</a> },
    { title: '类型', dataIndex: 'type', width: 100, render: (t: string) => <Tag>{t || '-'}</Tag> },
    { title: 'IP', dataIndex: 'ip', width: 140 },
    { title: 'URL', dataIndex: 'url', ellipsis: true },
    { title: '负责人', dataIndex: 'owner', width: 100 },
    { title: '环境', dataIndex: 'environment', width: 90,
      render: (e: string) => e ? <Tag color={e === 'prod' ? 'red' : e === 'staging' ? 'orange' : 'blue'}>{e}</Tag> : '-' },
    { title: '组件', dataIndex: 'components', width: 80, render: (cs: any) => (cs?.length || 0) },
    {
      title: '操作', width: 160, fixed: 'right' as const,
      render: (_: any, r: Asset) => (
        <Space>
          <Button size="small" icon={<EyeOutlined />} onClick={() => openView(r)} />
          <Button size="small" icon={<EditOutlined />} onClick={() => {
            setEditing(r); form.setFieldsValue(r); setDrawerOpen(true);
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
        <Col><h2 style={{ margin: 0 }}>资产管理</h2></Col>
        <Col>
          <Space>
            <Button icon={<ImportOutlined />} onClick={() => setImportOpen(true)}>批量导入</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditing(null); form.resetFields(); setDrawerOpen(true);
            }}>新增资产</Button>
          </Space>
        </Col>
      </Row>

      <Card size="small" style={{ marginBottom: 12 }}>
        <Space wrap>
          <Input placeholder="搜索名称/IP/URL/负责人" allowClear style={{ width: 240 }}
            value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })}
            onPressEnter={onSearch} />
          <Select placeholder="类型" allowClear style={{ width: 120 }} value={filters.type}
            onChange={(v) => setFilters({ ...filters, type: v })}
            options={TYPES.map((t) => ({ value: t, label: t }))} />
          <Select placeholder="环境" allowClear style={{ width: 120 }} value={filters.environment}
            onChange={(v) => setFilters({ ...filters, environment: v })}
            options={ENVS.map((t) => ({ value: t, label: t }))} />
          <Button type="primary" icon={<SearchOutlined />} onClick={onSearch}>搜索</Button>
          <Button icon={<ReloadOutlined />} onClick={() => { setFilters({}); setPage(1); }}>重置</Button>
        </Space>
      </Card>

      <Table rowKey="id" columns={columns as any} dataSource={list} loading={loading} scroll={{ x: 1100 }}
        pagination={{
          current: page, total, pageSize,
          onChange: (p, ps) => { setPage(p); setPageSize(ps); },
        }} />

      {/* 编辑/新增抽屉 */}
      <Drawer title={editing ? '编辑资产' : '新增资产'} open={drawerOpen} onClose={() => setDrawerOpen(false)}
        width={620} extra={<Button type="primary" onClick={onSubmit}>保存</Button>}>
        <Form form={form} layout="vertical">
          <Row gutter={12}>
            <Col span={12}><Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item></Col>
            <Col span={12}><Form.Item name="type" label="类型">
              <Select options={TYPES.map((t) => ({ value: t, label: t }))} allowClear />
            </Form.Item></Col>
          </Row>
          <Row gutter={12}>
            <Col span={12}><Form.Item name="ip" label="IP"><Input /></Form.Item></Col>
            <Col span={12}><Form.Item name="url" label="URL"><Input /></Form.Item></Col>
          </Row>
          <Row gutter={12}>
            <Col span={8}><Form.Item name="owner" label="负责人"><Input /></Form.Item></Col>
            <Col span={8}><Form.Item name="department" label="部门"><Input /></Form.Item></Col>
            <Col span={8}><Form.Item name="environment" label="环境">
              <Select options={ENVS.map((t) => ({ value: t, label: t }))} allowClear />
            </Form.Item></Col>
          </Row>
          <Form.Item name="tags" label="标签"><Input placeholder="逗号分隔" /></Form.Item>
          <Form.Item name="description" label="描述"><Input.TextArea rows={4} /></Form.Item>
        </Form>
      </Drawer>

      {/* 资产详情抽屉 */}
      <Drawer
        title={viewing ? viewing.name : ''}
        open={!!viewing}
        onClose={() => { setViewing(null); setDetail({ components: [], vulns: [] }); }}
        width={820}
        extra={viewing && <Button icon={<EditOutlined />} onClick={() => { setEditing(viewing); form.setFieldsValue(viewing); setDrawerOpen(true); }}>编辑</Button>}
      >
        {viewing && (
          <>
            <Card size="small" style={{ marginBottom: 12 }}>
              <Space wrap>
                <Tag>{viewing.type || '未分类'}</Tag>
                {viewing.ip && <Tag color="blue">IP: {viewing.ip}</Tag>}
                {viewing.url && <Tag color="cyan">URL: {viewing.url}</Tag>}
                {viewing.owner && <Tag color="geekblue">@ {viewing.owner}</Tag>}
                {viewing.environment && <Tag color={viewing.environment === 'prod' ? 'red' : 'orange'}>{viewing.environment}</Tag>}
                {viewing.department && <Tag>{viewing.department}</Tag>}
              </Space>
              {viewing.description && <div style={{ marginTop: 8, color: '#666' }}>{viewing.description}</div>}
            </Card>

            <Tabs
              items={[
                {
                  key: 'comps',
                  label: <span><AppstoreOutlined /> 组件 ({detail.components.length})</span>,
                  children: detail.components.length === 0 ? <Empty description="该资产暂无组件" /> : (
                    <Table
                      size="small" rowKey="id" pagination={false}
                      dataSource={detail.components}
                      columns={[
                        { title: '名称', dataIndex: 'name' },
                        { title: '版本', dataIndex: 'version', width: 100 },
                        { title: '厂商', dataIndex: 'vendor' },
                        { title: 'CPE', dataIndex: 'cpe', ellipsis: true },
                        { title: '来源', dataIndex: 'source', width: 100, render: (s: string) => <Tag>{s || '-'}</Tag> },
                      ]}
                    />
                  ),
                },
                {
                  key: 'vulns',
                  label: <span><BugOutlined /> 漏洞 ({detail.vulns.length})</span>,
                  children: detail.vulns.length === 0 ? <Empty description="该资产暂无漏洞" /> : (
                    <Table
                      size="small" rowKey="id" pagination={false}
                      dataSource={detail.vulns}
                      columns={[
                        { title: 'ID', dataIndex: 'id', width: 60 },
                        { title: '标题', dataIndex: 'title', render: (t: string) => (
                          <Link href={`/vulns?q=${encodeURIComponent(t)}`}>{t}</Link>
                        ) },
                        { title: '严重度', dataIndex: 'severity', width: 100, render: (s: string) => <Tag color={SEV_COLOR[s] || 'default'}>{s}</Tag> },
                        { title: 'CVE', dataIndex: 'cve', width: 140 },
                        { title: '状态', dataIndex: 'status', width: 100 },
                      ]}
                    />
                  ),
                },
              ]}
            />
          </>
        )}
      </Drawer>

      {/* CSV 导入 */}
      <Modal title="批量导入资产" open={importOpen} onCancel={() => setImportOpen(false)} footer={null}>
        <p>CSV 表头（可省略，UTF-8/GBK 自动识别）：</p>
        <pre style={{ background: '#f5f5f5', padding: 8, borderRadius: 4, fontSize: 12 }}>
{`name,type,ip,url,owner,department,environment,tags,description
Web-Prod-01,web,10.0.1.10,https://example.com,zhangsan,研发,prod,核心系统,主站
DB-Mysql-02,db,10.0.1.20,,lisi,运维,prod,数据库,MySQL 主库`}
        </pre>
        <Upload accept=".csv" beforeUpload={onImport} showUploadList={false}>
          <Button icon={<UploadOutlined />}>选择 CSV 文件</Button>
        </Upload>
      </Modal>
    </div>
  );
}
