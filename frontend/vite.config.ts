import { tanstackRouter } from '@tanstack/router-plugin/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [
    // Must come before react() or route generation fails silently.
    tanstackRouter({ target: 'react', autoCodeSplitting: true }),
    react(),
  ],
  server: {
    port: 5173,
    proxy: {
      // API paths served by the backend on port 8000. Each app owns its
      // own /up, so only API prefixes proxy.
      '/eve': 'http://localhost:8000',
      '/version': 'http://localhost:8000',
    },
  },
})
