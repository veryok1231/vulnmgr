/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  output: 'standalone',
  poweredByHeader: false,
  // 关闭生产构建的客户端/路由缓存，确保用户拿到的是最新代码
  experimental: {
    serverActions: { allowedOrigins: ['*'] },
  },
  async rewrites() {
    const apiBase = process.env.API_TARGET || 'http://localhost:8080';
    return [
      {
        source: '/api/:path*',
        destination: `${apiBase}/api/:path*`,
      },
      {
        source: '/uploads/:path*',
        destination: `${apiBase}/uploads/:path*`,
      },
    ];
  },
  async headers() {
    // 强制无缓存，方便修复后立即生效（生产环境可改为合理缓存策略）
    return [
      {
        source: '/:path*',
        headers: [
          { key: 'Cache-Control', value: 'no-cache, no-store, must-revalidate' },
          { key: 'Pragma', value: 'no-cache' },
          { key: 'Expires', value: '0' },
        ],
      },
    ];
  },
};

module.exports = nextConfig;
