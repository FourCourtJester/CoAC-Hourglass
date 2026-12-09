/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { existsSync, readFileSync } from 'node:fs'
import type { Plugin } from 'vite'
import { slugOf } from './src/spec/slug.ts'

// In a container (the dev container, a Codespace) the dev server has to listen on every address,
// or the editor's port forward can't reach it. Elsewhere it stays on this machine alone.
const inContainer =
  existsSync('/.dockerenv') || existsSync('/run/.containerenv') || !!process.env.REMOTE_CONTAINERS || !!process.env.CODESPACES

/**
 * A page at <slug>/ for every spec, which sends the browser on to the spec's page in the app
 * (#/<slug>) with Masterwork's ?masterwork= link. Masterwork's Sim button opens these.
 */
function specPages(): Plugin {
  const data = JSON.parse(readFileSync(new URL('./src/data/classes.json', import.meta.url), 'utf8')) as {
    classes: { specs: { name: string }[] }[]
  }
  const page = (slug: string, name: string) => `<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <title>Hourglass: ${name}</title>
    <script>
      location.replace('../' + location.search + '#/${slug}')
    </script>
  </head>
  <body>
    <a href="../#/${slug}">Hourglass: ${name}</a>
  </body>
</html>
`
  return {
    name: 'hourglass-spec-pages',
    apply: 'build',
    generateBundle() {
      for (const s of data.classes.flatMap((c) => c.specs))
        this.emitFile({ type: 'asset', fileName: `${slugOf(s.name)}/index.html`, source: page(slugOf(s.name), s.name) })
    },
  }
}

export default defineConfig({
  // Relative asset paths, so the build works from any GitHub Pages path.
  base: './',
  plugins: [react(), specPages()],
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
