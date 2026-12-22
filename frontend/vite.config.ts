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
      '/api': 'http://localhost:8000',
      '/up': 'http://localhost:8000',
    },
  },
  build: {
    // The Go backend serves backend/public/ directly; keep its own files in place.
    outDir: '../backend/public',
    emptyOutDir: false,
  },
})
