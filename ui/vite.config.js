import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import viteCompression from 'vite-plugin-compression'

// https://vitejs.dev/config/
export default defineConfig({
  base: '/static/',
  plugins: [
    react(),
    // Generate .gz assets so Go can serve them via /static/<file> (it appends .gz)
    viteCompression({ algorithm: 'gzip', ext: '.gz', deleteOriginFile: false }),
    // Also precompress with Brotli for modern browsers
    viteCompression({ algorithm: 'brotliCompress', ext: '.br', deleteOriginFile: false })
  ],
ch  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      '/upload': 'http://localhost:8222',
      '/download': 'http://localhost:8222',
      '/exists': 'http://localhost:8222',
    }
  },
  build: {
    outDir: '../static',
    // Preserve existing static assets (icons, gz files)
    emptyOutDir: false,
  }
})
