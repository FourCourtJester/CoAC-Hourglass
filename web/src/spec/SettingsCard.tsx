import { TARGET_LEVELS, type SimSettings } from '../sim/request.ts'
import { Help } from '../ui/Help.tsx'
import type { SimSpec } from './specs.ts'

/** A number setting: label, then the (?) at the input's left edge, so every (?) lines up. */
function NumberField({
  id,
  label,
  help,
  value,
  min,
  max,
  step = 1,
  unit,
  disabled,
  onChange,
}: {
  id: string
  label: string
  help: string
  value: number
  min: number
  max: number
  step?: number
  unit?: string
  disabled?: boolean
  onChange: (v: number) => void
}) {
  return (
    <div className="field">
      <label htmlFor={id} className="field-label">
        {label}
      </label>
      <Help tip={help} />
      <div className="field-input">
        <input
          id={id}
          type="number"
          inputMode="decimal"
          min={min}
          max={max}
          step={step}
          value={value}
          disabled={disabled}
          onChange={(e) => {
            const v = e.target.valueAsNumber
            if (Number.isFinite(v)) onChange(Math.min(max, Math.max(min, v)))
          }}
        />
        {unit && <span className="field-unit">{unit}</span>}
      </div>
    </div>
  )
}

/** What the page does, in plain words: the blue (?) in the Settings title. */
const PAGE_HELP = [
  'How this page works',
  'Hourglass plays your character through a fight over and over, many times, and shows how much damage per second you do on average.',
  '',
  'Your gear, talents and buffs come from your Masterwork link. The Rotation tab is the order your abilities are used in. Change a setting or the rotation, press Run, and see how the result moves: each run shows its change from the one before.',
].join('\n')

/** The fight and the spec's own options. */
export function SettingsCard({
  spec,
  settings,
  onSettings,
  disabled,
}: {
  spec: SimSpec
  settings: SimSettings
  onSettings: (s: SimSettings) => void
  disabled?: boolean
}) {
  const set = (patch: Partial<SimSettings>) => onSettings({ ...settings, ...patch })
  return (
    <section className="card settings-card" aria-labelledby="settings-title">
      <h2 className="card-title" id="settings-title">
        Settings
        <Help info tip={PAGE_HELP} />
      </h2>
      <div className="card-body settings-grid">
        <h3 className="settings-group">Fight</h3>
        <NumberField
          id="duration"
          label="Fight length"
          help={'Fight length\nHow long each fight lasts, in seconds, before variation.'}
          value={settings.duration}
          min={10}
          max={1200}
          unit="s"
          disabled={disabled}
          onChange={(duration) => set({ duration })}
        />
        <NumberField
          id="variation"
          label="Variation"
          help={'Variation\nEach fight runs up to this many seconds longer or shorter, at random, so the result doesn’t hang on one exact length.'}
          value={settings.durationVariation}
          min={0}
          max={120}
          unit="± s"
          disabled={disabled}
          onChange={(durationVariation) => set({ durationVariation })}
        />
        <div className="field">
          <label htmlFor="target-level" className="field-label">
            Target level
          </label>
          <Help tip={'Target level\nThe boss’s level. Each level above yours lowers your chance to hit and crit and raises its dodge and parry. 63 is a raid boss.'} />
          <div className="field-input">
            <select
              id="target-level"
              value={settings.targetLevel}
              disabled={disabled}
              onChange={(e) => set({ targetLevel: Number(e.target.value) })}
            >
              {TARGET_LEVELS.map((l) => (
                <option key={l} value={l}>
                  {l}
                  {l === 63 ? ' (boss)' : ''}
                </option>
              ))}
            </select>
          </div>
        </div>

        <h3 className="settings-group">Sim</h3>
        <NumberField
          id="iterations"
          label="Iterations"
          help={'Iterations\nHow many fights to sim. More fights give a steadier average but take longer; 1,000 is plenty to compare gear.'}
          value={settings.iterations}
          min={1}
          max={100000}
          step={100}
          disabled={disabled}
          onChange={(iterations) => set({ iterations: Math.round(iterations) })}
        />

        {spec.options.length > 0 && <h3 className="settings-group">Spec</h3>}
        {spec.options.map((o) => (
          <NumberField
            key={o.key}
            id={`opt-${o.key}`}
            label={o.label}
            help={o.help}
            value={settings.options[o.key] ?? o.default}
            min={o.min}
            max={o.max}
            step={o.step}
            {...(o.unit && { unit: o.unit })}
            disabled={disabled}
            onChange={(v) => set({ options: { ...settings.options, [o.key]: v } })}
          />
        ))}
      </div>
    </section>
  )
}
