import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// 后端地址默认 8080；被别的服务占用时用 VITE_API_TARGET 临时改，
// 不要把端口写死在两处（viper 那侧同样支持 OWNBLOG_APP_PORT 覆盖）
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    strictPort: true,
    // 开发期把 /api 转到后端，浏览器看到的是同源 → 完全不用配 CORS
    proxy: {
      '/api': {
        target: API_TARGET,
        changeOrigin: false,
      },
      // MinIO 图片走这里，避免前端再配一套跨域
      '/ownblog-public': {
        target: 'http://127.0.0.1:9000',
        changeOrigin: true,
      },
    },
  },
  preview: {
    port: 4173,
    proxy: {
      '/api': { target: API_TARGET, changeOrigin: false },
      '/ownblog-public': { target: 'http://127.0.0.1:9000', changeOrigin: true },
    },
  },
  build: {
    target: 'es2022',
    sourcemap: false,
  },
})
