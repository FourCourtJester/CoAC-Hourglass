/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { existsSync } from 'node:fs'

// In a container (the dev container, a Codespace) the dev server has to listen on every address,
// or the editor's port forward can't reach it. Elsewhere it stays on this machine alone.
const inContainer =
  existsSync('/.dockerenv') || existsSync('/run/.containerenv') || !!process.env.REMOTE_CONTAINERS || !!process.env.CODESPACES

export default defineConfig({
  // Relative asset paths, so the build works from any GitHub Pages path.
  base: './',
  plugins: [react()],
  // Not Vite's default (5173), which Masterwork's dev server uses: both can run at once.
  server: { port: 5180, strictPort: true, host: inContainer || 'localhost' },
  preview: { port: 4180, strictPort: true, host: inContainer || 'localhost' },
  define: {
    __BUILD_ID__: JSON.stringify(Date.now().toString(36)),
  },
  test: {
    include: ['src/**/*.test.ts'],
  },
})
