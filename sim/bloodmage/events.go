package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionBloodmageTalents.cpp, AscensionBloodmageBloodShards.cpp). The hits that
// come from another hit bring no more, but for a Blood Shard's and those of what goes off by itself.

// damageEvent is some damage of the character's: an ability's, or a swing's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
}

// school is the mask of the damage's schools.
func (e damageEvent) school() int {
	if e.a == nil {
		return classkit.Physical
	}
	return e.a.SchoolMask
}

// melee says whether the damage is a melee attack's, a swing's or a spell's.
func (e damageEvent) melee() bool { return e.a == nil || e.a.DmgClass == coac.DmgClassMelee }

func (p *Bloodmage) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt <= 0 {
			return
		}
		p.gathers(e.target, e.dealt)
		if !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Bloodmage",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				a = nil
			}
			if swing || a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), false})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), true})
			}
		},
	}))
}

// struck is what any damage of the character's brings.
func (p *Bloodmage) struck(sim *core.Simulation, e damageEvent) {
	if e.periodic {
		p.ticked(sim, e)
		return
	}
	if e.a != nil {
		if classkit.Up(p.trans) && e.a.DmgClass == coac.DmgClassMagic {
			p.resolves(sim, p.feasts, e.target, e.dealt*p.Value(transgression, 2)/100)
		}
		if p.Has(shardTalent) && e.school()&classkit.Shadow != 0 && !suppresses(e.a) && !p.is(e.a, shard, veinburst) {
			n := 1
			if e.crit {
				n++
			}
			p.gains(sim, n)
		}
	}
	if e.crit {
		p.critted(sim, e)
	}
	if e.school()&classkit.Physical != 0 && p.Has(petrified) && p.Rolls(sim, petrified) {
		p.calls(sim, e.target)
	}
	if e.a == nil && p.infections != nil && p.bleeding(e.target) {
		classkit.Stack(sim, p.infections)
	}
}

const (
	// relentCut is what Relentless takes off Aortic Assault's cooldown for a crit.
	relentCut = time.Second
	// ruptureChance is the chance of Cursed Blood.
	ruptureChance = 0.20
)

// critted is what a direct crit of the character's brings.
func (p *Bloodmage) critted(sim *core.Simulation, e damageEvent) {
	if p.hungers != nil {
		p.hungers.Activate(sim)
	}
	if p.lacerates != nil {
		p.lacerates.Get(e.target).Activate(sim)
	}
	if p.twists != nil {
		classkit.Stack(sim, p.twists.Get(e.target))
	}
	if e.a != nil {
		if p.wounds != nil && p.Rolls(sim, mortalWounds) {
			p.wounds.Apply(sim, e.target)
		}
		if p.ultras != nil {
			p.sharper(sim)
		}
		if p.Has(grimOmen) && p.is(e.a, ravenous, bloodfang) {
			p.calls(sim, e.target)
		}
	}
	if e.melee() {
		if p.relents != nil {
			p.sooner(sim, aortic, relentCut)
			classkit.Stack(sim, p.relents)
		}
		if p.woundings != nil {
			p.woundings.Cast(sim, e.target)
		}
	}
}

// suppressesProcs is SPELL_ATTR3_SUPPRESS_CASTER_PROCS: damage that brings its caster nothing.
const suppressesProcs = 0x00010000

// suppresses says whether the ability's damage brings its caster nothing.
func suppresses(a *coac.Ability) bool { return a.AttributesEx3&suppressesProcs != 0 }

// shadowTicked is what a Shadow tick of the character's brings (AscensionBloodmageSecondary.cpp,
// AscensionBloodmageBloodShards.cpp, ADR 0043): Vampyr's Kiss deals a quarter of a single-target one again, but for
// its own and Cursed Ground's, and Blood Shards come of each, two for a crit.
func (p *Bloodmage) shadowTicked(sim *core.Simulation, a *coac.Ability, target *core.Unit, dealt float64, crit bool) {
	if a.SchoolMask&classkit.Shadow == 0 || suppresses(a) {
		return
	}
	if p.kisses != nil && p.kisses.Spell != nil && p.kisses.Up(target) && !a.IsAffectingArea() &&
		!p.is(a, kiss, kissed, groundBleed) {
		p.resolves(sim, p.kissing, target, dealt*kissShare)
	}
	if p.Has(shardTalent) && !p.is(a, shard) {
		n := 1
		if crit {
			n++
		}
		p.gains(sim, n)
	}
}

// ticked is what a tick of the character's brings.
func (p *Bloodmage) ticked(sim *core.Simulation, e damageEvent) {
	if p.rushes != nil && sim.CurrentTime >= p.rushAt && p.Rolls(sim, bloodRush) {
		p.rushAt = sim.CurrentTime + rushEvery
		p.rushes.Activate(sim)
	}
	p.shadowTicked(sim, e.a, e.target, e.dealt, e.crit)
	if p.soring != nil && p.Rolls(sim, soresTalent) {
		classkit.Stack(sim, p.soring.Get(e.target))
	}
	if p.ruptures != nil && p.is(e.a, torment) && sim.RandomFloat("Cursed Blood") < ruptureChance {
		for _, enemy := range p.Enemies(e.target, 0) {
			p.copies(sim, p.ruptures, enemy, e.dealt)
		}
	}
	if p.sovereigns != nil && p.is(e.a, tide) {
		classkit.Stack(sim, p.sovereigns)
	}
	if p.Has(lingering) && p.Rolls(sim, lingering) {
		p.sooner(sim, kiss, p.Cut(lingerCut, 0))
	}
	if p.Has(spice) && p.Rolls(sim, spice) {
		p.pool(sim, 1)
	}
}
