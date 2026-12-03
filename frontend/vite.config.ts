// File: frontend/vite.config.ts
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte()],
  base: '/', // Dùng đường dẫn tương đối để khi nhúng vào Go (.exe) không bị lỗi đường dẫn CSS/JS
  build: {
    target: 'edge92',
    cssTarget: 'edge92',
    outDir: 'dist',      // Xuất ra frontend/dist -> Trùng khớp 100% với //go:embed all:frontend/dist
    emptyOutDir: true,   // Tự động dọn dẹp bản build cũ trước khi đóng gói bản mới
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
})
