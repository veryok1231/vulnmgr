'use client';

import { useEffect, useState, useMemo } from 'react';
import {
  Table, Button, Space, Tag, Input, Select, Modal, Form, message, Popconfirm, Drawer,
  DatePicker, Tooltip, Upload, Card, Row, Col, Divider, AutoComplete,
} from 'antd';
import {
  PlusOutlined, EditOutlined, DeleteOutlined, DownloadOutlined, UploadOutlined,
  ReloadOutlined, SearchOutlined, EyeOutlined, ImportOutlined, DatabaseOutlined,
} from '@ant-design/icons';
import { marked } from 'marked';
import dayjs from 'dayjs';
import { api } from '@/lib/api';
import PasteImageEditor from '@/components/PasteImageEditor';
import type { Vulnerability, Severity, VulnStatus, Asset } from '@/lib/types';

const SEVERITY_META: Record<Severity, { color: string; label: string }> = {
  critical: { color: 'red', label: '严重' },
  high: { color: 'orange', label: '高危' },
  medium: { color: 'gold', label: '中危' },
  low: { color: 'blue', label: '低危' },
  info: { color: 'default', label: '信息' },
};

const STATUS_META: Record<VulnStatus, { color: string; label: string }> = {
  open: { color: 'red', label: '待修' },
  fixing: { color: 'orange', label: '修复中' },
  fixed: { color: 'blue', label: '已修复' },
  verified: { color: 'green', label: '已验证' },
  ignored: { color: 'default', label: '已忽略' },
};

export default function VulnsPage() {
  const [list, setList] = useState<Vulnerability[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [filters, setFilters] = useState<{ q?: string; severity?: string; status?: string }>({});
  const [editing, setEditing] = useState<Vulnerability | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [viewing, setViewing] = useState<Vulnerability | null>(null);
  const [viewingAsset, setViewingAsset] = useState<Asset | null>(null);
  const [importOpen, setImportOpen] = useState(false);
  const [assetOptions, setAssetOptions] = useState<{ value: string; label: string }[]>([]);
  const [form] = Form.useForm();

  const loadList = async () => {
    setLoading(true);
    try {
      const r = await api.get('/vulns', { params: { page, page_size: pageSize, ...filters } });
      setList(r.data.data.list || []);
      setTotal(r.data.data.total || 0);
    } catch (e: any) {
      message.error(e?.response?.data?.message || '加载失败');
    } finally {
      setLoading(false);
    }
  };

  const loadAssetOptions = async (kw?: string) => {
    try {
      const r = await api.get('/assets', { params: { page: 1, page_size: 50, q: kw } });
      const list = r.data.data.list || [];
      setAssetOptions(list.map((a: Asset) => ({ value: a.name, label: a.name + (a.ip ? ` (${a.ip})` : '') })));
    } catch {}
  };

  useEffect(() => { loadList(); loadAssetOptions(); }, [page, pageSize, filters.severity, filters.status]);

  // 同步 URL 上的 q 到过滤器（从资产详情跳过来时）
  useEffect(() => {
    if (typeof window !== 'undefined') {
      const u = new URL(window.location.href);
      const q = u.searchParams.get('q');
      if (q) setFilters((f) => ({ ...f, q }));
    }
  }, []);

  const onSearch = () => { setPage(1); loadList(); };

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({ severity: 'medium', status: 'open' });
    setDrawerOpen(true);
  };

  const openEdit = async (v: Vulnerability) => {
    setEditing(v);
    let assetName = '';
    if (v.asset_id) {
      try {
        const r = await api.get(`/assets/${v.asset_id}`);
        assetName = r.data.data?.asset?.name || '';
      } catch {}
    }
    form.setFieldsValue({
      ...v,
      asset_name: assetName,
      due_date: v.due_date ? dayjs(v.due_date) : undefined,
    });
    setDrawerOpen(true);
  };

  const onSubmit = async () => {
    const v = await form.validateFields();
    const payload: any = {
      ...v,
      due_date: v.due_date ? v.due_date.format('YYYY-MM-DD') : undefined,
    };
    try {
      if (editing) {
        await api.put(`/vulns/${editing.id}`, payload);
        message.success('已更新');
      } else {
        await api.post('/vulns', payload);
        message.success('已创建');
      }
      setDrawerOpen(false);
      loadList();
      loadAssetOptions();
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败');
    }
  };

  const onDelete = async (id: number) => {
    await api.delete(`/vulns/${id}`);
    message.success('已删除');
    loadList();
  };

  const onStatusChange = async (id: number, status: VulnStatus) => {
    await api.put(`/vulns/${id}`, { status });
    message.success('状态已更新');
    loadList();
  };

  const exportCSV = () => {
    const url = (api.defaults.baseURL || '/api') + '/vulns/export';
    const token = localStorage.getItem('vulnmgr_token') || '';
    fetch(url, { headers: { Authorization: `Bearer ${token}` } })
      .then((r) => r.blob())
      .then((b) => {
        const a = document.createElement('a');
        a.href = URL.createObjectURL(b);
        a.download = 'vulns.csv';
        a.click();
      });
  };

  const onImport = async (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    try {
      const r = await api.post('/vulns/import', fd, { headers: { 'Content-Type': 'multipart/form-data' } });
      const d = r.data.data;
      message.success(`导入完成：成功 ${d.created} 条，失败 ${d.failed} 条`);
      setImportOpen(false);
      loadList();
      loadAssetOptions();
      if (d.errors && d.errors.length) {
        Modal.warning({ title: '部分行导入失败', content: d.errors.join('\n') });
      }
    } catch (e: any) {
      message.error(e?.response?.data?.message || '导入失败');
    }
    return false;
  };

  const openView = async (v: Vulnerability) => {
    setViewing(v);
    setViewingAsset(null);
    if (v.asset_id) {
      try {
        const r = await api.get(`/assets/${v.asset_id}`);
        setViewingAsset(r.data.data?.asset || null);
      } catch {}
    }
  };

  const columns = useMemo(() => [
    { title: 'ID', dataIndex: 'id', width: 60 },
    {
      title: '标题', dataIndex: 'title', ellipsis: true,
      render: (t: string, r: Vulnerability) => <a onClick={() => openView(r)}>{t}</a>,
    },
    { title: '资产', dataIndex: 'asset_id', width: 160, ellipsis: true,
      render: (id: number) => id ? <Tag color="blue" icon={<DatabaseOutlined />}>{`#${id}`}</Tag> : '-',
    },
    { title: '严重度', dataIndex: 'severity', width: 90,
      render: (s: Severity) => <Tag color={SEVERITY_META[s]?.color}>{SEVERITY_META[s]?.label || s}</Tag>,
    },
    { title: 'CVE', dataIndex: 'cve', width: 140, ellipsis: true },
    { title: '状态', dataIndex: 'status', width: 110,
      render: (s: VulnStatus, r: Vulnerability) => (
        <Select size="small" value={s} style={{ width: 100 }}
          onChange={(v) => onStatusChange(r.id, v)}
          options={Object.entries(STATUS_META).map(([k, m]) => ({ value: k, label: <Tag color={m.color}>{m.label}</Tag> }))}
        />
      ),
    },
    { title: '指派', dataIndex: 'assignee_name', width: 100 },
    { title: '报告人', dataIndex: 'reporter_name', width: 100 },
    { title: '创建时间', dataIndex: 'created_at', width: 160,
      render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm') },
    { title: '操作', width: 140, fixed: 'right' as const,
      render: (_: any, r: Vulnerability) => (
        <Space>
          <Tooltip title="查看"><Button size="small" icon={<EyeOutlined />} onClick={() => openView(r)} /></Tooltip>
          <Tooltip title="编辑"><Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)} /></Tooltip>
          <Popconfirm title="确认删除?" onConfirm={() => onDelete(r.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ], [list]);

  return (
    <div>
      <Row justify="space-between" align="middle" style={{ marginBottom: 12 }}>
        <Col><h2 style={{ margin: 0 }}>漏洞管理</h2></Col>
        <Col>
          <Space>
            <Button icon={<ImportOutlined />} onClick={() => setImportOpen(true)}>表格导入</Button>
            <Button icon={<DownloadOutlined />} onClick={exportCSV}>导出 CSV</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增漏洞</Button>
          </Space>
        </Col>
      </Row>

      <Card size="small" style={{ marginBottom: 12 }}>
        <Space wrap>
          <Input placeholder="搜索标题/CVE/描述" allowClear style={{ width: 240 }}
            value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })}
            onPressEnter={onSearch} />
          <Select placeholder="严重度" allowClear style={{ width: 120 }}
            value={filters.severity}
            onChange={(v) => setFilters({ ...filters, severity: v })}
            options={Object.entries(SEVERITY_META).map(([k, m]) => ({ value: k, label: m.label }))} />
          <Select placeholder="状态" allowClear style={{ width: 120 }}
            value={filters.status}
            onChange={(v) => setFilters({ ...filters, status: v })}
            options={Object.entries(STATUS_META).map(([k, m]) => ({ value: k, label: m.label }))} />
          <Button type="primary" icon={<SearchOutlined />} onClick={onSearch}>搜索</Button>
          <Button icon={<ReloadOutlined />} onClick={() => { setFilters({}); setPage(1); }}>重置</Button>
        </Space>
      </Card>

      <Table rowKey="id" columns={columns as any} dataSource={list} loading={loading} scroll={{ x: 1400 }}
        pagination={{ current: page, total, pageSize, showSizeChanger: true,
          onChange: (p, ps) => { setPage(p); setPageSize(ps); } }} />

      {/* 新增/编辑抽屉 */}
      <Drawer title={editing ? `编辑漏洞 #${editing.id}` : '新增漏洞'}
        open={drawerOpen} onClose={() => setDrawerOpen(false)} width={780} destroyOnClose
        extra={<Button type="primary" onClick={onSubmit}>保存</Button>}>
        <Form form={form} layout="vertical" size="middle">
          <Row gutter={12}>
            <Col span={16}>
              <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
                <Input placeholder="漏洞标题" />
              </Form.Item>
            </Col>
            <Col span={4}>
              <Form.Item name="severity" label="严重度">
                <Select options={Object.entries(SEVERITY_META).map(([k, m]) => ({ value: k, label: m.label }))} />
              </Form.Item>
            </Col>
            <Col span={4}>
              <Form.Item name="status" label="状态">
                <Select options={Object.entries(STATUS_META).map(([k, m]) => ({ value: k, label: m.label }))} />
              </Form.Item>
            </Col>
          </Row>
          <Row gutter={12}>
            <Col span={8}>
              <Form.Item name="asset_name" label="资产名称"
                extra="输入已存在则关联，不存在则自动创建">
                <AutoComplete
                  placeholder="如 Web-Prod-01"
                  options={assetOptions}
                  allowClear
                  filterOption={(input, opt) => (opt?.value as string).toLowerCase().includes(input.toLowerCase())}
                  onSearch={(kw) => kw && loadAssetOptions(kw)}
                />
              </Form.Item>
            </Col>
            <Col span={8}><Form.Item name="cve" label="CVE"><Input placeholder="CVE-XXXX-XXXX" /></Form.Item></Col>
            <Col span={8}><Form.Item name="cwe" label="CWE"><Input placeholder="CWE-XXX" /></Form.Item></Col>
          </Row>
          <Row gutter={12}>
            <Col span={8}><Form.Item name="cvss" label="CVSS 评分"><Input type="number" step="0.1" min={0} max={10} /></Form.Item></Col>
            <Col span={8}><Form.Item name="assignee_name" label="指派给"><Input placeholder="@研发" /></Form.Item></Col>
            <Col span={8}><Form.Item name="due_date" label="截止日期"><DatePicker style={{ width: '100%' }} /></Form.Item></Col>
          </Row>
          <Form.Item name="tags" label="标签"><Input placeholder="逗号分隔，如 sql注入, 高危" /></Form.Item>

          <Divider style={{ margin: '8px 0' }}>描述（支持 Markdown，可粘贴截图）</Divider>
          <Form.Item name="description">
            <PasteImageEditor rows={6} placeholder="详细描述..." />
          </Form.Item>

          <Divider style={{ margin: '8px 0' }}>POC（支持 Markdown，可粘贴截图）</Divider>
          <Form.Item name="poc">
            <PasteImageEditor rows={6} placeholder="复现步骤 / 截图 / Payload..." />
          </Form.Item>

          <Divider style={{ margin: '8px 0' }}>修复方案</Divider>
          <Form.Item name="solution">
            <PasteImageEditor rows={4} placeholder="修复建议..." />
          </Form.Item>
        </Form>
      </Drawer>

      {/* 详情抽屉 */}
      <Drawer title={viewing ? viewing.title : ''} open={!!viewing}
        onClose={() => { setViewing(null); setViewingAsset(null); }} width={820}
        extra={viewing && <Button icon={<EditOutlined />} onClick={() => { openEdit(viewing); setViewing(null); }}>编辑</Button>}>
        {viewing && (
          <div>
            <Space wrap style={{ marginBottom: 12 }}>
              <Tag color={SEVERITY_META[viewing.severity as Severity]?.color}>{SEVERITY_META[viewing.severity as Severity]?.label}</Tag>
              <Tag color={STATUS_META[viewing.status as VulnStatus]?.color}>{STATUS_META[viewing.status as VulnStatus]?.label}</Tag>
              {viewing.cve && <Tag>CVE: {viewing.cve}</Tag>}
              {viewing.cwe && <Tag>CWE: {viewing.cwe}</Tag>}
              {viewing.cvss > 0 && <Tag color="purple">CVSS: {viewing.cvss}</Tag>}
              {viewing.assignee_name && <Tag color="cyan">@{viewing.assignee_name}</Tag>}
            </Space>
            {viewingAsset && (
              <Card size="small" style={{ marginBottom: 12 }}>
                <Space wrap>
                  <DatabaseOutlined />
                  <b>资产：</b>
                  <Tag>{viewingAsset.name}</Tag>
                  {viewingAsset.type && <Tag color="blue">{viewingAsset.type}</Tag>}
                  {viewingAsset.ip && <Tag>IP: {viewingAsset.ip}</Tag>}
                  {viewingAsset.url && <Tag color="cyan">{viewingAsset.url}</Tag>}
                  {viewingAsset.owner && <Tag color="geekblue">@{viewingAsset.owner}</Tag>}
                  <Button size="small" type="link"
                    onClick={() => { setViewing(null); window.location.href = '/assets'; }}>
                    查看资产详情 →
                  </Button>
                </Space>
              </Card>
            )}
            <Section title="描述" md={viewing.description} />
            <Section title="POC" md={viewing.poc} />
            <Section title="修复方案" md={viewing.solution} />
            {viewing.attachments && viewing.attachments.length > 0 && (
              <div style={{ marginTop: 12 }}>
                <b>附件：</b>
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 8 }}>
                  {viewing.attachments.map((a) => (
                    <a key={a.id} href={a.url} target="_blank" rel="noreferrer">
                      {a.kind === 'image' ? <img src={a.url} alt={a.name} style={{ maxWidth: 200, maxHeight: 150, borderRadius: 4 }} /> : a.name}
                    </a>
                  ))}
                </div>
              </div>
            )}
            <div style={{ marginTop: 16, color: '#999', fontSize: 12 }}>
              报告人: {viewing.reporter_name || '-'} · 创建: {dayjs(viewing.created_at).format('YYYY-MM-DD HH:mm')}
            </div>
          </div>
        )}
      </Drawer>

      {/* 导入 */}
      <Modal title="表格导入漏洞" open={importOpen} onCancel={() => setImportOpen(false)} footer={null}>
        <p>上传 CSV 文件（自动识别 UTF-8 / GBK），表头示例：</p>
        <pre style={{ background: '#f5f5f5', padding: 8, borderRadius: 4, fontSize: 12 }}>
{`title,severity,asset,description,poc,solution,cve,cwe,status,assignee,tags
SQL注入,high,https://example.com,"参数 id 未过滤","1' or '1'='1","使用参数化查询",CVE-2024-xxxx,CWE-89,open,zhangsan,owasp top10`}
        </pre>
        <p style={{ color: '#888', fontSize: 12 }}>说明：<code>asset</code> 是资产名，不存在则自动创建。</p>
        <Upload accept=".csv" beforeUpload={onImport} showUploadList={false}>
          <Button icon={<UploadOutlined />}>选择 CSV 文件</Button>
        </Upload>
      </Modal>
    </div>
  );
}

function Section({ title, md }: { title: string; md?: string }) {
  if (!md) return null;
  const html = marked.parse(md || '', { async: false }) as string;
  return (
    <div style={{ marginBottom: 12 }}>
      <b>{title}</b>
      <div className="vuln-md" dangerouslySetInnerHTML={{ __html: html }} style={{ marginTop: 6 }} />
    </div>
  );
}
