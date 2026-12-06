import { fileURLToPath, URL } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import Components from 'unplugin-vue-components/vite'
import { AntDesignVueResolver } from 'unplugin-vue-components/resolvers'
import viteCompression from 'vite-plugin-compression'

// 三环境：development / test / production，各自一份 .env.*。
// 代理目标 VITE_API_TARGET 只在 Node 侧（这里）读，业务代码不碰。
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiTarget = env.VITE_API_TARGET || 'http://127.0.0.1:8080'
  const sourcemap = env.VITE_SOURCEMAP === 'true'

  return {
    plugins: [
      vue(),
      tailwindcss(),
      // AntDV 按需引入：模板里的 <a-*> 自动解析为 ant-design-vue/es 的具名导出。
      // importStyle:false —— AntD v4 用 CSS-in-JS 运行时注入样式，不需要再引组件 CSS。
      Components({
        resolvers: [AntDesignVueResolver({ importStyle: false })],
        dts: 'src/components.d.ts',
      }),
      // 预生成 gzip，上线用 nginx gzip_static 直接吐 .gz（开发期无感）
      viteCompression({ algorithm: 'gzip', ext: '.gz', threshold: 1024 }),
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      port: 5173,
      strictPort: true,
      proxy: {
        '/api': { target: apiTarget, changeOrigin: false },
        '/ownblog-public': { target: 'http://127.0.0.1:9000', changeOrigin: true },
      },
    },
    preview: {
      port: 4173,
      proxy: {
        '/api': { target: apiTarget, changeOrigin: false },
        '/ownblog-public': { target: 'http://127.0.0.1:9000', changeOrigin: true },
      },
    },
    build: {
      target: 'es2022',
      sourcemap,
      // Vite 8 已换 Rolldown：对象形式的 manualChunks 会直接构建失败，
      // 必须用 codeSplitting.groups，且每组务必写 minSize:0（否则小组被合并）。
      rolldownOptions: {
        output: {
          codeSplitting: {
            groups: [
              { name: 'vendor-vue', test: /node_modules[\\/](vue|vue-router|pinia|@vue)[\\/]/, minSize: 0 },
              { name: 'vendor-antd', test: /node_modules[\\/]ant-design-vue[\\/]/, minSize: 0 },
              { name: 'vendor-misc', test: /node_modules[\\/]/, minSize: 0 },
            ],
          },
        },
      },
    },
  }
})
