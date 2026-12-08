// Runs before `npm run dev`: installs the site's packages if they're missing, then builds the sim
// (Go compiled to wasm) into public/sim, or rebuilds it when the Go code has changed since. Make
// does nothing when it's up to date.
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'

const runs = (cmd, arg) => spawnSync(cmd, [arg], { stdio: 'ignore' }).status === 0
const built = existsSync(new URL('../public/sim/lib.wasm', import.meta.url))

if (!existsSync(new URL('../node_modules/vite', import.meta.url))) {
  const npm = spawnSync('npm', ['ci'], { stdio: 'inherit', shell: process.platform === 'win32' })
  if (npm.status !== 0) process.exit(npm.status ?? 1)
}

if (runs('go', 'version')) {
  if (!runs('make', '--version')) fail('make is missing.')
  const make = spawnSync('make', ['-C', '..', 'web-sim'], { stdio: 'inherit' })
  if (make.status !== 0) process.exit(make.status ?? 1)
} else if (built) {
  console.warn('Go isn\'t installed, so the sim in public/sim may be older than the Go code.')
} else {
  fail('Go isn\'t installed, so the sim can\'t be built.')
}

function fail(why) {
  console.error(`${why}\nOpen the repo in its dev container (.devcontainer), or install Go 1.24, then run npm run dev\nagain.`)
  process.exit(1)
}
