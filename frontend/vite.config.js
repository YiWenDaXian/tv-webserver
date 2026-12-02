import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发代理：与生产环境的 Nginx 配置保持一致。
// 注意：Go 服务端路由已经带 /api、/stream、/scheduler 前缀（Spec 01），
// 所以这里【不做任何 rewrite】，路径原样透传即可。
export default defineConfig({
  plugins: [vue()],

  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },

  server: {
    host: '127.0.0.1',
    port: 5173,
    proxy: {
      '/api':       { target: 'http://127.0.0.1:8888', changeOrigin: true },
      '/stream':    { target: 'http://127.0.0.1:9000', changeOrigin: true },
      '/scheduler': { target: 'http://127.0.0.1:9001', changeOrigin: true }
    }
  },

  build: {
    outDir: 'dist',
    chunkSizeWarningLimit: 1200
  }
})
