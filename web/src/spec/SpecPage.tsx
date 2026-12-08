import { useCallback, useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { classBySpecId, specById } from '../data/classes.ts'
import { sim } from '../sim/client.ts'
import { defaultSettings, statsRequest, type SimSettings } from '../sim/request.ts'
import type { PlayerStats } from '../sim/types.ts'
import { Icon } from '../ui/icons.tsx'
import { ImportScreen } from './ImportScreen.tsx'
import { readLink } from './link.ts'
import { simSpecBySlug, type SimSpec } from './specs.ts'
import { saveCharacter, useStored, type SavedCharacter } from './storage.ts'
import { Workspace } from './Workspace.tsx'

/** A loaded character: its link, and the stats and spells the sim found for it. */
export interface LoadedCharacter {
  saved: SavedCharacter
  stats: PlayerStats
}

/** The link Masterwork's Sim button sent (?masterwork=), taken off the address so a reload doesn't load it again. */
function takeMasterworkParam(): string | undefined {
  const params = new URLSearchParams(location.search)
  const link = params.get('masterwork')
  if (!link) return undefined
  params.delete('masterwork')
  const rest = params.toString()
  history.replaceState(history.state, '', `${location.pathname}${rest ? `?${rest}` : ''}${location.hash}`)
  return link
}

export function SpecPage() {
  const { slug = '' } = useParams()
  const spec = simSpecBySlug.get(slug)
  if (!spec) return <NotSimmed slug={slug} />
  return <SpecSim key={spec.slug} spec={spec} />
}

function NotSimmed({ slug }: { slug: string }) {
  return (
    <div className="page-narrow">
      <Link to="/" className="back-link">
        <Icon name="arrow-left" /> All classes
      </Link>
      <h1>Not simmed yet</h1>
      <p className="muted">Hourglass doesn't sim “{slug}” yet. The class index lists the specs it does.</p>
    </div>
  )
}

function SpecSim({ spec }: { spec: SimSpec }) {
  const [settings, setSettings] = useStored<SimSettings>(`${spec.slug}.settings`, () => defaultSettings(spec))
  const [character, setCharacter] = useState<LoadedCharacter>()
  const [loading, setLoading] = useState<string>()
  const [error, setError] = useState<string>()

  const load = useCallback(
    async (link: string) => {
      setError(undefined)
      const info = readLink(link)
      if (!info) return setError("That isn't a Masterwork share link. In Masterwork, use Share or Sim to copy one.")
      if (info.specId !== spec.specId) {
        const other = specById.get(info.specId)
        return setError(
          other
            ? `That character is ${other.name} (${classBySpecId.get(info.specId)?.name}). This page sims ${specById.get(spec.specId)?.name}.`
            : `That link has no spec. Pick ${specById.get(spec.specId)?.name} in Masterwork and copy the link again.`,
        )
      }
      setLoading(info.name || 'your character')
      try {
        const result = await sim().computeStats(statsRequest(spec, link, { ...defaultSettings(spec), ...settings }))
        const stats = result.raidStats?.parties[0]?.players[0]
        if (result.errorResult || !stats) throw new Error(result.errorResult || 'The sim found no character in that link.')
        const saved: SavedCharacter = { link, name: info.name, specId: info.specId, race: info.race, fromAddon: info.fromAddon, usedAt: Date.now() }
        saveCharacter(saved)
        setCharacter({ saved, stats })
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err))
      } finally {
        setLoading(undefined)
      }
    },
    [spec, settings],
  )

  // Masterwork's Sim button: load the link it sent, once.
  useEffect(() => {
    const link = takeMasterworkParam()
    if (link) void load(link)
    // Only on arrival.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (!character)
    return <ImportScreen spec={spec} onLoad={load} loading={loading} error={error} />
  return (
    <Workspace
      spec={spec}
      character={character}
      settings={settings}
      onSettings={setSettings}
      onChange={() => {
        setCharacter(undefined)
        setError(undefined)
      }}
    />
  )
}
