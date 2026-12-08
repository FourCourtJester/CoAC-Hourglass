# Hourglass: CoA Hourglass Raid Sim

A combat sim for Conquest of AzerothCore (CoAC) characters. Paste a link from the
[Masterwork Gear Planner](https://github.com/FourCourtJester/CoAC-Masterwork), pick a rotation and
a fight, and run. The sim is Go compiled to WebAssembly, so it runs in the browser with no backend.

Hourglass is a fork of [wowsims](https://github.com/wowsims/wotlk) by way of
oomshroom/wowsims335, under the MIT license (`LICENSE`). Its sim core is wowsims', rescaled to
CoAC's level 60 rules; its classes, data and site are CoAC's.

## Status

Primalist / Grovekeeper is the first spec with its own sim code (Alpha). The site lists every CoAC
class and spec; the others follow.

## Running it locally

The repo has a dev container with everything it needs (Go, protoc, Node). In VS Code, with Docker
running, open the repo and pick **Reopen in Container** (or open it in a GitHub Codespace). Then:

```bash
cd web
npm run dev
```

`npm run dev` builds the sim first, and rebuilds it whenever the Go code has changed, so a
`git pull` and another `npm run dev` is all an update takes. Vite opens the site on port 5173.

Without the container you need Go 1.24, Node 22, `protoc` and `protoc-gen-go` v1.31.0; then
`npm install` in `web/` and the same `npm run dev`. `make web` builds the site into `web/dist`, and
`make test` runs the Go and web tests.

## Layout

- `web/`: the site (React, TypeScript, Vite).
- `sim/`: the sim. `sim/coac` reads Masterwork's data and links; `sim/primalist` is the
  Primalist class; `sim/wasm` is the browser entry point.
- `proto/`: the messages between the site and the sim.
- `tools/coac_webdata.py`: cuts the sim's and the site's data from a Masterwork checkout.
- `docs/`: how the import, the combat rules and each spec's spells work.

## Support

If Hourglass helps you, you can support it through
[GitHub Sponsors](https://github.com/sponsors/FourCourtJester) or
[Ko-fi](https://ko-fi.com/fourcourtjester).
