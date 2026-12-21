package runemaster

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// riftblade is Riftblade: Smolder, Hurricane and Hoarfrost between Runeblades, every third of which brings something.
type riftblade struct {
	// genesisCopy is what Genesis's brand releases, which rolls no engraving.
	genesisCopy *core.Spell
	// omens and rifts are the Runeblades cast since Runic Omen and Riftblade's mana each last counted three.
	omens, rifts int
	slashing     *core.Aura
	slash        *core.Spell
	foreseen     *core.Aura
	winds        *core.Aura
	windHits     *core.Spell
	ignited      *core.Aura

	stormHits *core.Spell
	waves     *core.Aura
	swifts    *core.Aura
	frostDots *classkit.Periodic
	frosts    *core.Aura
	codices   *core.Aura
	exposed   core.AuraArray
	furies    *core.Aura
	gusted    *core.Spell
	spirals   *core.Spell
}

const (
	// everyThird is how many Runeblades Riftblade's talents count to.
	everyThird     = 3
	hurricaneEvery = 500 * time.Millisecond
	// hurricaneRolls is the percent of a weapon's damage that a strike of Hurricane deals, whole, as the server has it
	// for the level.
	hurricaneRolls  = 150.0
	turbulenceEvery = 500 * time.Millisecond
	spiralEvery     = time.Second
	// cinderAt is the share of health that Cinderstorm Runes counts under.
	cinderAt     = 0.20
	codexHits    = 3
	windHitsMost = 3
)

func (p *Runemaster) registerRiftblade() {
	p.OnReset(func() { p.omens, p.rifts = 0, 0 })
	if p.Has(omen) {
		p.foreseen = p.Buff(omenBuff)
	}
	if p.Has(surgingTalent) {
		p.slashing = p.Buff(surgingReady)
		a := p.Ability(surging)
		p.slash = p.Turned(classkit.Strike{A: a, Base: p.Weapon(a, false), Nth: func(n int) float64 {
			share := 1.0
			for ; n > 0; n-- {
				share *= slashFades
			}
			return share
		}})
	}
	if p.Has(windsageTalent) {
		p.winds, p.windHits = p.Buff(windsage), p.copyOf(windsageCopy)
		p.winds.MaxStacks = windHitsMost
	}
	if p.Has(spellfire) {
		p.ignited = p.Buff(spellfireReady)
	}
	if p.Has(leyfrost) {
		p.frosts = p.Buff(leyfrosted)
	}
	if p.Has(waveforged) {
		p.waves = p.Buff(waveWindow)
	}
	if p.Has(swiftTalent) {
		p.swifts = p.Hasted(p.Gives(p.Buff(swiftEtching), classkit.CritChance(p.Value(swiftEtching, 1))), classkit.SpeedMelee, p.Value(swiftEtching, 0))
	}
	if p.Has(earthenCodex) {
		p.registerCodex()
	}
	if p.Has(runicPower) {
		p.exposed = p.Debuffs(runicPowerCrit, nil)
	}
	if p.Has(genesis) {
		p.registerBranding()
	}
}

// slashFades is what Surging Slash deals to each enemy after the one before.
const slashFades = 0.95

// registerCodex is Earthen Codex: three sure crits, each harder, after a Palm Sigil.
func (p *Runemaster) registerCodex() {
	aura := p.G.GetOrRegisterAura(core.Aura{
		Label: "Earthen Codex", ActionID: core.ActionID{SpellID: codex}, Duration: p.Duration(codex), MaxStacks: codexHits,
	})
	crit, up := classkit.CritChance(p.Value(codex, 0)), false
	p.Harder(classkit.AllSchools, p.Value(codex, 1), func() bool { return up })
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		up = true
		p.Sharpen()
		p.G.AddStatsDynamic(sim, crit)
	})
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		up = false
		p.Sharpen()
		p.G.AddStatsDynamic(sim, crit.Multiply(-1))
	})
	p.codices = aura
}

// counts is what a Runeblade counts towards: each third one gives mana, has the next deal more, and puts Surging Slash
// in its place.
func (p *Runemaster) counts(sim *core.Simulation) {
	if p.Has(riftTalent) {
		if p.rifts++; p.rifts == everyThird {
			p.rifts = 0
			mana := p.Value(riftMana, 0) + 0.3*p.AP()
			if p.tattoo(tattooWater) {
				mana *= p.pct(riftWater, 2)
			}
			p.restore(sim, mana)
		}
	}
	if p.foreseen != nil {
		// The third one isn't raised itself: the next is.
		if p.foreseen.IsActive() {
			p.foreseen.Deactivate(sim)
		}
		if p.omens++; p.omens == everyThird {
			p.omens = 0
			p.foreseen.Activate(sim)
		}
	}
	if p.slashing != nil {
		classkit.Stack(sim, p.slashing)
	}
	if p.Has(spellfire) && sim.Proc(p.Chance(spellfireChance), "Spellfire Runes") {
		p.ignite(sim)
	}
}

// slashes says whether Surging Slash has Runeblade's place.
func (p *Runemaster) slashes() bool { return classkit.Stacks(p.slashing) >= everyThird }

// surges has Runeblade's button be Surging Slash once three have been cast. It takes no charge.
func (p *Runemaster) surges(button *core.Spell) {
	if p.slash == nil {
		return
	}
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !p.slashes() {
			plain(sim, target, spell)
			return
		}
		p.blades.Use(sim)
		p.blades.Give(sim)
		p.slashing.Deactivate(sim)
		classkit.Becomes(sim, target, button, p.slash)
	}
}

// blows is Windsage: most of a Runeblade's hit again, for the next three.
func (p *Runemaster) blows(sim *core.Simulation, hit classkit.Blow) {
	if classkit.Up(p.winds) {
		classkit.Spend(sim, p.winds)
		p.copies(sim, p.windHits, hit.Target, hit.Dealt*p.Value(windsage, 0)/100)
	}
}

// ignite is Spellfire Runes: Smolder at once, and harder.
func (p *Runemaster) ignite(sim *core.Simulation) {
	p.ignited.Activate(sim)
	classkit.Ready(sim, p.Casts[smolder])
}

// riftedMore is what Riftblade's talents multiply a spell's damage by.
func (p *Runemaster) riftedMore(sim *core.Simulation, a *coac.Ability) float64 {
	mult := 1.0
	switch {
	case p.is(a, runeblade) && classkit.Up(p.foreseen):
		mult *= p.pct(omenBuff, 0)
	case p.is(a, smolder) && classkit.Up(p.ignited):
		mult *= p.pct(spellfireReady, 0)
	case p.is(a, hurricaneHit) && p.on(engraveAir) > 0:
		mult *= p.pct(airHaste, 1)
	}
	if p.Has(cinderstorm) && p.is(a, smolder, hurricaneHit) && !classkit.Above(sim, cinderAt) {
		mult *= p.pct(cinderstorm, 0)
	}
	return mult
}

// freezes says whether the spell is cast as if its target were frozen, for a talent that counts that. Raid bosses can't
// be, but Leyfrost has the next spell count them as if they were.
func (p *Runemaster) freezes(a *coac.Ability) bool {
	return classkit.Up(p.frosts) && p.Rank(frostSpectre2, frostSpectre1) != 0 && p.is(a, smolder, primordial)
}

// registerSmolder is Smolder: the wind it wraps the character in, and what it takes off cooldowns.
func (p *Runemaster) registerSmolder(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one, Done: func(sim *core.Simulation, _ *core.Unit) {
		if classkit.Up(p.ignited) {
			p.ignited.Deactivate(sim)
		}
		p.UseUp(sim, p.frosts)
		if p.Has(riftTalent) {
			p.blades.Give(sim)
		}
		if p.winds != nil {
			p.winds.Activate(sim)
			p.winds.SetStacks(sim, windHitsMost)
		}
		if p.Has(inscription) {
			p.sooner(sim, zenith, p.Cut(inscriptionCut, 0))
			p.sooner(sim, primordialFury, p.Cut(inscriptionCut, 1))
		}
	}})
}

// registerHurricane is Hurricane: a strike at once and one every half second, with nothing else cast between.
func (p *Runemaster) registerHurricane(a *coac.Ability) *core.Spell {
	h := p.Ability(hurricaneHit)
	p.stormHits = p.Free(classkit.Strike{A: h, Targets: one,
		Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return (p.MainHand(sim, spell, true) + h.Value(0)) * hurricaneRolls / 100
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed && p.Has(waterRunes) && p.on(engraveIce) > 0 {
				p.ices.Cast(sim, hit.Target)
			}
		}})
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, hurricaneEvery, 1+int(long/hurricaneEvery), true, func(sim *core.Simulation) { p.stormHits.Cast(sim, target) })
		classkit.After(sim, long, func(sim *core.Simulation) {
			for _, aura := range []*core.Aura{p.waves, p.swifts} {
				if aura != nil {
					aura.Activate(sim)
				}
			}
		})
	})
}

// registerHoarfrost is Hoarfrost, whose ticks can crit with Runic Invocation. It deals a tick's damage as it's cast.
func (p *Runemaster) registerHoarfrost(a *coac.Ability) *core.Spell {
	p.frostDots = p.NewPeriodic(a)
	p.frostDots.Crits = p.Has(runicInvocation)
	return p.Afflict(p.frostDots, classkit.Strike{Targets: func() int { return a.MaxAffectedTargets }})
}

// registerFury is Primordial Fury: Runeblade on five more enemies, and the tattoos twice over.
func (p *Runemaster) registerFury(a *coac.Ability) *core.Spell {
	p.furies = p.Buff(a.ID)
	if p.tattoo(tattooFire) {
		// Fire's is the only tattoo whose double deals more damage.
		p.Harder(classkit.AllSchools, p.heat()*p.Value(primordialFury, 0)/100, func() bool { return p.furies.IsActive() })
		classkit.PerStack(p.furies, func(*core.Simulation, float64) { p.Sharpen() })
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.furies.Activate(sim) })
}

// registerFracture is Fracture, after Hurricane, or as Runeshroud lets it. Leyfrost has it crit, as it would on a frozen
// target, and goes with it (runemaster_fracture_frozen_critical, AscensionRunemasterTalentEffects.cpp).
func (p *Runemaster) registerFracture(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one,
		When: func(*core.Simulation, *core.Unit) bool {
			return classkit.Up(p.shrouds) || classkit.Up(p.breaks) || classkit.Up(p.waves)
		},
		Crit: func(*core.Simulation, *core.Unit) float64 {
			if classkit.Up(p.frosts) {
				return 100
			}
			return 0
		},
		Done: func(sim *core.Simulation, _ *core.Unit) { p.UseUp(sim, p.frosts) }})
}

// registerBranding registers Genesis's brand, whose release sets the engravings off.
func (p *Runemaster) registerBranding() {
	released := p.copyOf(genesisRelease)
	p.genesisCopy = released
	p.brandings = p.newGatherer(genesis, genesisShare, func(sim *core.Simulation, target *core.Unit, amount float64) {
		if amount > 0 {
			p.copies(sim, released, target, amount)
			p.unleashes(sim, target)
		}
	})
}

// genesisShare is the share of the character's damage that Genesis stores.
const genesisShare = 0.50

// registerGenesis is Genesis.
func (p *Runemaster) registerGenesis(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) { p.brandings.starts(sim, target) })
}

// registerTurbulence is Turbulence: a gust every half second on every enemy near, each of which leaves a spiral behind.
func (p *Runemaster) registerTurbulence(a *coac.Ability) *core.Spell {
	h, s := p.Ability(turbulenceHit), p.Ability(spiral)
	p.gusted = p.Free(classkit.Strike{A: h, Base: p.Weapon(h, false), Targets: all})
	p.spirals = p.Free(classkit.Strike{A: s, Targets: all, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return s.Roll(sim, 0) + p.Power(s, 0, true, spell)
	}})
	ticks := int(classkit.Length(s) / spiralEvery)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, turbulenceEvery, int(classkit.Length(a)/turbulenceEvery), false, func(sim *core.Simulation) {
			p.gusted.Cast(sim, target)
			classkit.Every(sim, spiralEvery, ticks, false, func(sim *core.Simulation) { p.spirals.Cast(sim, target) })
		})
	})
}
