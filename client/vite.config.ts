import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    allowedHosts: ['rocky'],
    // Forward websocket traffic to the Go server during development.
    proxy: {
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
})
