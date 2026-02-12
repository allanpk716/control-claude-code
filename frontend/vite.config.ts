import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { resolve } from 'node:path'

// Root vite config for development server
// Proxy configuration avoids CORS issues during development
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      // Proxy REST API requests to gateway
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      // Proxy WebSocket connections to gateway
      '/ws': {
        target: 'ws://127.0.0.1:8080',
        ws: true,
      },
    },
  },
  // Point to UI package for development
  root: 'packages/ui',
  // Resolve workspace packages
  resolve: {
    alias: {
      '@control-claude-code/core': resolve(__dirname, 'packages/core/src'),
    },
  },
})
