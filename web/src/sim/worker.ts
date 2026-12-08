/**
 * The sim, in a worker so the page stays responsive while it runs. It loads Go's wasm_exec.js and
 * the sim's lib.wasm (both built by the makefile into public/sim), then runs the sim's JSON
 * functions (sim/wasm/main.go) for the page.
 */

/** The sim's functions the page calls. */
export type SimFn = 'computeStatsJson' | 'raidSimAsyncJson' | 'coacWeightsAsyncJson'

/** What the page sends. */
export type WorkerRequest =
  | { type: 'init'; execUrl: string; wasmUrl: string }
  | { type: 'run'; id: number; fn: SimFn; input: string }

/** What the worker sends back. */
export type WorkerResponse =
  | { type: 'ready' }
  | { type: 'progress'; id: number; output: string }
  | { type: 'done'; id: number; output: string }
  | { type: 'error'; id?: number; message: string }

interface GoRuntime {
  importObject: WebAssembly.Imports
  run(instance: WebAssembly.Instance): Promise<void>
}

/** What wasm_exec.js and the sim put on the worker's global object. */
interface SimGlobals {
  Go: new () => GoRuntime
  wasmready: () => void
  computeStatsJson: (input: string) => string | null
  raidSimAsyncJson: (input: string, progress: (output: string) => void) => string | null | undefined
  coacWeightsAsyncJson: (input: string, progress: (output: string) => void) => string | null | undefined
}

const scope = globalThis as unknown as SimGlobals & { postMessage(message: WorkerResponse): void }
const post = (message: WorkerResponse) => scope.postMessage(message)

let ready: Promise<void> | undefined

async function load(execUrl: string, wasmUrl: string): Promise<void> {
  await import(/* @vite-ignore */ execUrl)
  const go = new scope.Go()
  // The sim calls wasmready once its functions are set, then waits for calls.
  const started = new Promise<void>((resolve) => (scope.wasmready = resolve))
  const { instance } = await WebAssembly.instantiateStreaming(fetch(wasmUrl), go.importObject)
  void go.run(instance)
  await started
}

addEventListener('message', async (e: MessageEvent<WorkerRequest>) => {
  const req = e.data
  if (req.type === 'init') {
    ready ??= load(req.execUrl, req.wasmUrl)
    try {
      await ready
      post({ type: 'ready' })
    } catch (err) {
      post({ type: 'error', message: `The sim didn't load: ${String(err)}` })
    }
    return
  }
  try {
    await ready
    const progress = (output: string) => post({ type: 'progress', id: req.id, output })
    const output = req.fn === 'computeStatsJson' ? scope.computeStatsJson(req.input) : scope[req.fn](req.input, progress)
    if (typeof output !== 'string') throw new Error('The sim could not read the request.')
    post({ type: 'done', id: req.id, output })
  } catch (err) {
    post({ type: 'error', id: req.id, message: String(err instanceof Error ? err.message : err) })
  }
})
