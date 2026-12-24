/// <reference types="vitest/config" />
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { VitePWA } from 'vite-plugin-pwa';

// Cấu hình Vite + React + PWA.
// - API base URL lấy từ biến môi trường (KHÔNG gán cứng): xem src/api/client.ts.
// - Khi dev, proxy /auth, /xac-thuc, /api, /healthz sang backend để chạy same-origin
//   (giữ cookie __Host- hoạt động). Đích proxy đọc từ EDMS_API_PROXY (mặc định localhost:8080).
export default defineConfig(() => {
  const proxyTarget = process.env.EDMS_API_PROXY || 'http://localhost:8080';
  const apiPaths = ['/auth', '/xac-thuc', '/api', '/healthz'];
  const proxy = Object.fromEntries(
    apiPaths.map((p) => [p, { target: proxyTarget, changeOrigin: true }]),
  );

  return {
    plugins: [
      react(),
      VitePWA({
        registerType: 'prompt',
        includeAssets: ['favicon.svg', 'offline.html'],
        manifest: {
          name: 'EDMS — Hệ thống quản lý tài liệu',
          short_name: 'EDMS',
          description: 'Hệ thống quản lý tài liệu kỹ thuật (EDMS/Platform)',
          lang: 'vi',
          dir: 'ltr',
          theme_color: '#005BAB',
          background_color: '#ffffff',
          display: 'standalone',
          start_url: '/',
          scope: '/',
          icons: [
            { src: 'pwa-192x192.png', sizes: '192x192', type: 'image/png' },
            { src: 'pwa-512x512.png', sizes: '512x512', type: 'image/png' },
            {
              src: 'pwa-maskable-512x512.png',
              sizes: '512x512',
              type: 'image/png',
              purpose: 'maskable',
            },
          ],
        },
        workbox: {
          globPatterns: ['**/*.{js,css,html,svg,png,woff2}'],
          navigateFallback: '/index.html',
          // Trang ngoại tuyến cho điều hướng khi mất mạng.
          navigateFallbackDenylist: [/^\/(auth|xac-thuc|api|healthz)\//],
          runtimeCaching: [
            {
              // KHÔNG cache phản hồi API (dữ liệu nhạy cảm; backend đặt no-store).
              urlPattern: ({ url }) =>
                ['/auth', '/xac-thuc', '/api'].some((p) => url.pathname.startsWith(p)),
              handler: 'NetworkOnly',
            },
          ],
        },
        devOptions: { enabled: false },
      }),
    ],
    server: { port: 5173, proxy },
    preview: { port: 4173 },
    build: {
      // KHÔNG phát hành source map (ADR-003 Hệ quả: tránh lộ mã nguồn).
      sourcemap: false,
    },
    test: {
      globals: true,
      environment: 'jsdom',
      setupFiles: ['./vitest.setup.ts'],
      css: false,
      include: ['src/**/*.test.{ts,tsx}'],
    },
  };
});
