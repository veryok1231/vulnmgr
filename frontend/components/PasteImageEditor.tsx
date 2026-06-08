'use client';

import { useState, useRef, useCallback } from 'react';
import { Button, Space, message, Image as AntImage, Tooltip } from 'antd';
import { PictureOutlined, DeleteOutlined, EyeOutlined, LoadingOutlined } from '@ant-design/icons';
import { uploadRaw, uploadFile } from '@/lib/api';

export interface PastedImage {
  id?: number;
  url: string;
  name: string;
  size: number;
}

/**
 * PasteImageEditor
 * - 支持 Ctrl+V 粘贴图片（剪贴板图片）
 * - 支持点击/拖拽上传
 * - 上传后返回 url 供 Markdown 编辑器插入 ![](url)
 * - 已上传列表可视化展示
 */
export default function PasteImageEditor(props: {
  value?: string;
  onChange?: (md: string) => void;
  placeholder?: string;
  rows?: number;
}) {
  const { value, onChange, placeholder, rows = 6 } = props;
  const [uploading, setUploading] = useState(false);
  const [images, setImages] = useState<PastedImage[]>([]);
  const fileRef = useRef<HTMLInputElement>(null);
  const taRef = useRef<HTMLTextAreaElement>(null);

  const insertText = useCallback((text: string) => {
    const ta = taRef.current;
    if (!ta) {
      onChange?.((value || '') + text);
      return;
    }
    const start = ta.selectionStart || 0;
    const end = ta.selectionEnd || 0;
    const v = value || '';
    const next = v.slice(0, start) + text + v.slice(end);
    onChange?.(next);
    // restore cursor
    requestAnimationFrame(() => {
      ta.focus();
      const pos = start + text.length;
      ta.setSelectionRange(pos, pos);
    });
  }, [value, onChange]);

  const handleUpload = useCallback(async (file: File | Blob, name?: string) => {
    setUploading(true);
    try {
      const r = await uploadFile(file, name);
      const d = r.data?.data || r.data;
      const url: string = d.url;
      const att = { id: d.id, url, name: d.name || name || 'pasted', size: d.size || file.size };
      setImages((arr) => [...arr, att]);
      insertText(`\n![${att.name}](${url})\n`);
      message.success('图片已上传并插入');
      return att;
    } catch (e: any) {
      message.error(e?.response?.data?.message || '上传失败');
    } finally {
      setUploading(false);
    }
  }, [insertText]);

  const onPaste = useCallback(async (e: React.ClipboardEvent<HTMLTextAreaElement>) => {
    const items = e.clipboardData?.items;
    if (!items) return;
    let handled = false;
    for (let i = 0; i < items.length; i++) {
      const it = items[i];
      if (it.kind === 'file') {
        const blob = it.getAsFile();
        if (blob && blob.type.startsWith('image/')) {
          handled = true;
          e.preventDefault();
          await handleUpload(blob, `pasted-${Date.now()}.${blob.type.split('/')[1] || 'png'}`);
        }
      }
    }
    // 不阻止默认粘贴行为，让非图片内容照常插入
    if (!handled) {
      // do nothing — let the textarea handle it
    }
  }, [handleUpload]);

  const onFilePick = () => fileRef.current?.click();

  const onFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (f) await handleUpload(f, f.name);
    e.target.value = '';
  };

  const onDrop = async (e: React.DragEvent) => {
    e.preventDefault();
    const f = e.dataTransfer.files?.[0];
    if (f) await handleUpload(f, f.name);
  };

  const removeImage = async (img: PastedImage) => {
    setImages((arr) => arr.filter((x) => x.url !== img.url));
    // 从 markdown 中移除该图片
    const v = value || '';
    const re = new RegExp(`!\\[[^\\]]*\\]\\(${img.url.replace(/[.*+?^${}()|[\\]\\\\]/g, '\\\\$&')}\\)`, 'g');
    onChange?.(v.replace(re, ''));
  };

  return (
    <div>
      <div style={{ marginBottom: 6, display: 'flex', gap: 8, alignItems: 'center' }}>
        <Space>
          <Tooltip title="支持 Ctrl+V 粘贴图片，或点击/拖拽上传">
            <Button size="small" icon={uploading ? <LoadingOutlined /> : <PictureOutlined />} onClick={onFilePick} loading={uploading}>
              上传/粘贴图片
            </Button>
          </Tooltip>
          <span style={{ color: '#999', fontSize: 12 }}>提示：可直接 Ctrl+V 把截图粘进来</span>
        </Space>
        <input ref={fileRef} type="file" accept="image/*" hidden onChange={onFileChange} />
      </div>
      <textarea
        ref={taRef}
        value={value || ''}
        onChange={(e) => onChange?.(e.target.value)}
        onPaste={onPaste}
        onDrop={onDrop}
        onDragOver={(e) => e.preventDefault()}
        placeholder={placeholder || '支持 Markdown 语法；可直接 Ctrl+V 粘贴图片'}
        rows={rows}
        style={{
          width: '100%', padding: 10, border: '1px solid #d9d9d9', borderRadius: 6,
          fontFamily: 'Menlo, monospace', fontSize: 13, resize: 'vertical', outline: 'none',
        }}
      />
      {images.length > 0 && (
        <div style={{ marginTop: 8, padding: 8, background: '#fafafa', borderRadius: 6 }}>
          <div style={{ fontSize: 12, color: '#666', marginBottom: 6 }}>已上传图片（{images.length}）：</div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            {images.map((img) => (
              <div key={img.url} style={{ position: 'relative', width: 100, height: 100, border: '1px solid #eee', borderRadius: 4, overflow: 'hidden', background: '#fff' }}>
                <AntImage src={img.url} width={100} height={100} style={{ objectFit: 'cover' }} preview={{ mask: <EyeOutlined /> }} />
                <Button
                  size="small" danger icon={<DeleteOutlined />}
                  style={{ position: 'absolute', top: 2, right: 2, padding: '0 4px', height: 18 }}
                  onClick={() => removeImage(img)}
                />
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
