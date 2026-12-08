/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  // Relative asset paths, so the build works from any GitHub Pages path.
  base: './',
  plugins: [react()],
  // Not Vite's default (5173), which Masterwork's dev server uses: both can run at once.
  server: { port: 5180, strictPort: true },
  preview: { port: 4180, strictPort: true },
  define: {
    __BUILD_ID__: JSON.stringify(Date.now().toString(36)),
  },
  test: {
    include: ['src/**/*.test.ts'],
  },
})
