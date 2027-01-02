import { useEffect, useRef, useState } from 'react'
import type { APLRotation } from '../../sim/types.ts'
import { Icon } from '../../ui/icons.tsx'
import { readShared, shareFileName, shareRotation } from './share.ts'

export type ShareMode = 'export' | 'import'

/** Export the rotation in use as JSON to share, or import one someone shared. */
export function SharePanel({
  mode,
  spec,
  name,
  rotation,
  onImport,
  onClose,
}: {
  mode: ShareMode
  spec: string
  name: string
  rotation: () => APLRotation
  onImport: (name: string, rotation: APLRotation) => void
  onClose: () => void
}) {
  const [text] = useState(() => (mode === 'export' ? shareRotation(spec, name, rotation()) : ''))
  const [pasted, setPasted] = useState('')
  const [copied, setCopied] = useState(false)
  const [error, setError] = useState<string>()
  const file = useRef<HTMLInputElement>(null)
  const panel = useRef<HTMLDivElement>(null)
  // It opens under its button, which can be at the bottom of a small window: without this, nothing seems to happen.
  // The braces matter: newer Chromes return a promise here, which React would call as the effect's clean-up when the box closes.
  useEffect(() => {
    panel.current?.scrollIntoView({ block: 'nearest' })
  }, [])

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
    } catch {
      setError('The browser wouldn’t copy it. Select the text and copy it yourself.')
    }
  }
  const download = () => {
    const url = URL.createObjectURL(new Blob([text], { type: 'application/json' }))
    const a = document.createElement('a')
    a.href = url
    a.download = shareFileName(spec, name)
    a.click()
    URL.revokeObjectURL(url)
  }
  const take = (raw: string) => {
    const read = readShared(raw, spec)
    if ('error' in read) setError(read.error)
    else {
      onImport(read.name, read.rotation)
      onClose()
    }
  }

  return (
    <div ref={panel} className="share-panel" role="region" aria-label={mode === 'export' ? 'Export this rotation' : 'Import a rotation'}>
      <div className="share-head">
        <strong>{mode === 'export' ? `Export ${name}` : 'Import a rotation'}</strong>
        <span className="muted">
          {mode === 'export'
            ? 'Share this with other players. It holds the rotation only; their character comes from their own Masterwork link.'
            : 'Paste a rotation someone exported, or choose its file. It’s saved as a rotation of your own.'}
        </span>
        <button type="button" className="icon-button share-close" aria-label="Close" onClick={onClose}>
          <Icon name="x" />
        </button>
      </div>
      {mode === 'export' ? (
        <>
          <textarea className="share-text" readOnly value={text} rows={8} aria-label="The rotation as JSON" onFocus={(e) => e.target.select()} />
          <div className="share-actions">
            <button type="button" className="button-secondary" onClick={() => void copy()}>
              <Icon name={copied ? 'check' : 'copy'} /> {copied ? 'Copied' : 'Copy'}
            </button>
            <button type="button" className="button-secondary" onClick={download}>
              <Icon name="download" /> Download file
            </button>
          </div>
        </>
      ) : (
        <>
          <textarea
            className="share-text"
            value={pasted}
            rows={8}
            placeholder='{ "hourglass": "rotation", … }'
            aria-label="Paste a rotation"
            onChange={(e) => {
              setPasted(e.target.value)
              setError(undefined)
            }}
          />
          <div className="share-actions">
            <button type="button" className="button-primary" disabled={!pasted.trim()} onClick={() => take(pasted)}>
              Import
            </button>
            <button type="button" className="button-secondary" onClick={() => file.current?.click()}>
              <Icon name="upload" /> Choose a file
            </button>
            <input
              ref={file}
              type="file"
              accept=".json,application/json"
              hidden
              onChange={(e) => {
                const f = e.target.files?.[0]
                e.target.value = ''
                if (f) f.text().then(take, () => setError('The browser couldn’t read that file. Try pasting what’s in it instead.'))
              }}
            />
          </div>
        </>
      )}
      {error && (
        <p className="share-error" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}
