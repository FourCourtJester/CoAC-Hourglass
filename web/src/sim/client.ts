import type { CoacWeightsRequest, CoacWeightsResult, ComputeStatsRequest, ComputeStatsResult, ProgressMetrics, RaidSimRequest, RaidSimResult } from './types.ts'
import type { SimFn } from './worker.ts'
import type { WorkerRequest, WorkerResponse } from './worker.ts'

interface Pending {
  resolve: (output: string) => void
  reject: (err: Error) => void
  progress?: (output: string) => void
}

/** The sim's worker: one, made on first use, which runs one request at a time in order. */
class SimClient {
  private worker: Worker
  private pending = new Map<number, Pending>()
  private nextId = 1
  readonly ready: Promise<void>

  constructor() {
    this.worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
    const files = (name: string) => new URL(`sim/${name}?v=${__BUILD_ID__}`, document.baseURI).href
    this.ready = new Promise((resolve, reject) => {
      this.worker.addEventListener('message', (e: MessageEvent<WorkerResponse>) => {
        const msg = e.data
        if (msg.type === 'ready') return resolve()
        if (msg.type === 'error' && msg.id === undefined) return reject(new Error(msg.message))
        const job = this.pending.get(msg.id!)
        if (!job) return
        if (msg.type === 'progress') return job.progress?.(msg.output)
        this.pending.delete(msg.id!)
        if (msg.type === 'done') job.resolve(msg.output)
        else if (msg.type === 'error') job.reject(new Error(msg.message))
      })
      this.worker.addEventListener('error', (e) => reject(new Error(e.message || "The sim's worker failed to start.")))
    })
    this.post({ type: 'init', execUrl: files('wasm_exec.js'), wasmUrl: files('lib.wasm') })
  }

  private post(req: WorkerRequest) {
    this.worker.postMessage(req)
  }

  private async run(fn: SimFn, input: unknown, progress?: (output: string) => void): Promise<string> {
    await this.ready
    const id = this.nextId++
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject, ...(progress && { progress }) })
      this.post({ type: 'run', id, fn, input: JSON.stringify(input) })
    })
  }

  /** The character's stats, and the spells and auras its rotation can name. */
  async computeStats(req: ComputeStatsRequest): Promise<ComputeStatsResult> {
    return JSON.parse(await this.run('computeStatsJson', req)) as ComputeStatsResult
  }

  /** Runs the sim, telling `onProgress` how far along it is. */
  async raidSim(req: RaidSimRequest, onProgress?: (p: ProgressMetrics) => void): Promise<RaidSimResult> {
    const last = JSON.parse(
      await this.run('raidSimAsyncJson', req, onProgress && ((out) => onProgress(JSON.parse(out) as ProgressMetrics))),
    ) as ProgressMetrics
    if (!last.finalRaidResult) throw new Error('The sim stopped without a result.')
    if (last.finalRaidResult.errorResult) throw new Error(last.finalRaidResult.errorResult)
    return last.finalRaidResult
  }

  /** Measures Masterwork's weights, telling `onProgress` how far along it is. */
  async coacWeights(req: CoacWeightsRequest, onProgress?: (p: ProgressMetrics) => void): Promise<CoacWeightsResult> {
    const last = JSON.parse(
      await this.run('coacWeightsAsyncJson', req, onProgress && ((out) => onProgress(JSON.parse(out) as ProgressMetrics))),
    ) as ProgressMetrics
    if (!last.finalCoacWeights) throw new Error('The weights stopped without a result.')
    if (last.finalCoacWeights.error) throw new Error(last.finalCoacWeights.error)
    return last.finalCoacWeights
  }
}

let client: SimClient | undefined

/** The sim, loading it on first use. */
export function sim(): SimClient {
  return (client ??= new SimClient())
}
