import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// Vite configuration for the admin console. The dev server proxies API calls to
// the Go backend so the browser talks to a same-origin path (avoiding CORS and
// keeping the backend host out of the bundle during development).
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5174,
    proxy: {
      // REST + WebSocket share the /api/v1 prefix. ws:true upgrades the proxy
      // for the /api/v1/ws endpoint so real-time updates work in dev too.
      '/api': {
        target: process.env.VITE_PROXY_TARGET ?? 'http://localhost:3000',
        changeOrigin: true,
        ws: true,
      },
    },
  },
})
