import axios, { AxiosInstance, InternalAxiosRequestConfig } from 'axios';

const TOKEN_KEY = 'vulnmgr_token';

export const getToken = () => (typeof window !== 'undefined' ? localStorage.getItem(TOKEN_KEY) : '');
export const setToken = (t: string) => localStorage.setItem(TOKEN_KEY, t);
export const clearToken = () => localStorage.removeItem(TOKEN_KEY);

export const api: AxiosInstance = axios.create({
  // 永远走相对路径，通过 Next.js 的 rewrite 代理到后端容器。
  // 这样无论用户从哪台机器访问，浏览器只会请求当前页所在的 host:3000，
  // 避免跨机访问 localhost:8080 失败。
  baseURL: '/api',
  timeout: 60000,
});

api.interceptors.request.use((cfg: InternalAxiosRequestConfig) => {
  const t = getToken();
  if (t) {
    cfg.headers = cfg.headers || ({} as any);
    (cfg.headers as any).Authorization = `Bearer ${t}`;
  }
  return cfg;
});

api.interceptors.response.use(
  (r) => r,
  (err) => {
    if (err?.response?.status === 401 && typeof window !== 'undefined') {
      clearToken();
      if (!window.location.pathname.startsWith('/login')) {
        window.location.href = '/login';
      }
    }
    return Promise.reject(err);
  },
);

export function uploadFile(file: File | Blob, filename?: string): Promise<any> {
  const fd = new FormData();
  fd.append('file', file, filename || (file as any).name || 'pasted');
  return api.post('/uploads', fd, { headers: { 'Content-Type': 'multipart/form-data' } });
}

export function uploadRaw(blob: Blob, mime: string): Promise<any> {
  return api.post('/uploads', blob, { headers: { 'Content-Type': mime } });
}

// 调试用：导出当前 baseURL
export const API_BASE = '/api';
