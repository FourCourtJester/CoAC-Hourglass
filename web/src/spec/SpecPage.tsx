import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router'
import { classBySpecId, specById } from '../data/classes.ts'
import { sim } from '../sim/client.ts'
import { defaultSettings, statsRequest, type SimSettings } from '../sim/request.ts'
import type { APLRotation, AuraStats, PlayerStats } from '../sim/types.ts'
import { Icon } from '../ui/icons.tsx'
import { ImportScreen } from './ImportScreen.tsx'
import { readLink } from './link.ts'
import { isBlank, simSpecBySlug, type SimSpec } from './specs.ts'
import type { SavedCharacter } from './characters.ts'
import { saveCharacter, useStored } from './storage.ts'
import { Workspace } from './Workspace.tsx'

/** A loaded character: its link, the stats and spells the sim found for it, and the auras its spells put on the target. */
export interface LoadedCharacter {
  saved: SavedCharacter
  stats: PlayerStats
  targetAuras: AuraStats[]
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
      <h1>No such spec</h1>
      <p className="muted">Hourglass has no page at “{slug}”. The class index lists every spec.</p>
    </div>
  )
}

/**
 * A spec with no presets of its own (one Hourglass doesn't sim yet) starts from the server's
 * priority list, which the sim builds from the character's rotation rules.
 */
function withServerPreset(spec: SimSpec, stats: PlayerStats): SimSpec {
  if (spec.presets.length) return spec
  const name = specById.get(spec.specId)?.name ?? 'this spec'
  const rotation: APLRotation = stats.coacDefaultRotation ?? { type: 'TypeAPL', priorityList: [] }
  const empty = !rotation.priorityList?.length
  return {
    ...spec,
    presets: [
      {
        id: 'server',
        name: 'Default',
        description: empty
          ? `The server has no priority list for ${name} yet: build one from its spells.`
          : `The server's own priority list for ${name}, from its rotation rules.`,
        rotation: { ...rotation, type: 'TypeAPL' },
      },
    ],
  }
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
            ? `That character is ${other.name} (${classBySpecId.get(info.specId)?.name}). This page is for ${specById.get(spec.specId)?.name}.`
            : `That link has no spec. Pick ${specById.get(spec.specId)?.name} in Masterwork and copy the link again.`,
        )
      }
      setLoading(info.name || 'your character')
      try {
        const result = await sim().computeStats(statsRequest(spec, link, { ...defaultSettings(spec), ...settings }))
        const stats = result.raidStats?.parties[0]?.players[0]
        if (result.errorResult || !stats) throw new Error(result.errorResult || 'The sim found no character in that link.')
        const saved: SavedCharacter = { link, ...(info.id && { id: info.id }), name: info.name, specId: info.specId, race: info.race, ...(info.note && { note: info.note }), fromAddon: info.fromAddon, usedAt: Date.now() }
        // The blank character is always a click away: it isn't kept with yours.
        if (!isBlank(spec, link)) saveCharacter(saved)
        setCharacter({ saved, stats, targetAuras: result.encounterStats?.targets[0]?.metadata?.auras ?? [] })
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err))
      } finally {
        setLoading(undefined)
      }
    },
    [spec, settings],
  )

  // A link that came along, from Masterwork's Sim button or a character picked on the front page: load it, once.
  const location = useLocation()
  const navigate = useNavigate()
  useEffect(() => {
    const picked = (location.state as { link?: string } | null)?.link
    if (picked) void navigate(location.pathname, { replace: true, state: null })
    const link = takeMasterworkParam() ?? picked
    if (link) void load(link)
    // Only on arrival.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const ready = useMemo(() => character && withServerPreset(spec, character.stats), [spec, character])

  if (!character || !ready)
    return <ImportScreen spec={spec} onLoad={load} loading={loading} error={error} />
  return (
    <Workspace
      spec={ready}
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
