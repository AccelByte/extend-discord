import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'
import fs from 'fs'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    react(),
    // Rename index.admin.html to index.html in output
    {
      name: 'rename-index',
      closeBundle() {
        const outDir = path.resolve(__dirname, '../pkg/web/dist-admin')
        const oldPath = path.join(outDir, 'index.admin.html')
        const newPath = path.join(outDir, 'index.html')
        if (fs.existsSync(oldPath)) {
          fs.renameSync(oldPath, newPath)
        }
      }
    }
  ],
  base: './',
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  build: {
    outDir: '../pkg/web/dist-admin',
    emptyOutDir: true,
    rollupOptions: {
      input: path.resolve(__dirname, 'index.admin.html'),
    },
  },
})
