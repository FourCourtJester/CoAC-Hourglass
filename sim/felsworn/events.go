package felsworn

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the character's damage brings (AscensionFelswornEvents.cpp, and felsworn_casts::OnSpellHitResult). The hits of
// the spells another triggers bring as much as those it casts, but for those derived leaves out.

// Names from the core that the package uses in a few places.
const (
	mobDemon         = proto.MobType_MobTypeDemon
	mobElemental     = proto.MobType_MobTypeElemental
	armorPenetration = stats.ArmorPenetration
	spellHit         = stats.SpellHit
	spellPower       = stats.SpellPower
	spellPenetration = stats.SpellPenetration
)

type mobType = proto.MobType

// derived says whether the spell is one the scripts have bring no procs (AscensionFelsworn::Derived).
func derived(a *coac.Ability) bool {
	if a == nil {
		return false
	}
	switch a.ID {
	case felcakedHit, straightHit, smiteAgain, ruinBurn, machinedBleed, hatredHit, heraldHit, spilled, dancingHit, doomscar:
		return true
	}
	return false
}

func (p *Felsworn) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Felsworn",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit)
			if result.Damage > 0 && (swing || a != nil) {
				p.struck(sim, a, result.Target, swing, result.DidCrit(), result.Damage)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil && result.Damage > 0 {
				p.ticked(sim, a, result.Target, result.DidCrit(), result.Damage)
			}
		},
	}))
}

// struck is what a direct hit brings: one of an ability's, or a swing's, which has none.
func (p *Felsworn) struck(sim *core.Simulation, a *coac.Ability, target *core.Unit, swing, crit bool, dealt float64) {
	if derived(a) {
		if a.ID == spilled {
			p.spilt(sim, crit)
		}
		return
	}
	if crit && classkit.On(p.preyed, target) {
		p.preyed.Get(target).RemoveStack(sim)
	}
	if classkit.Up(p.sure) {
		classkit.Spend(sim, p.sure)
	}
	if crit && p.twin(a) && p.Has(twinFury) {
		p.gain(sim, 1)
	}
	if p.inProc {
		return
	}
	p.proc(func() {
		p.hit(sim, a, target, crit, dealt)
		if swing || a.DmgClass == coac.DmgClassMelee {
			p.melee(sim, a, target, crit, dealt)
		} else {
			p.magic(sim, a, target, crit, dealt)
		}
	})
}

// spilt is what a hit of Felspill brings, which brings nothing else: Chaotic, and Oblivion and Focused Hatred if it
// crits, even in what another hit brings.
func (p *Felsworn) spilt(sim *core.Simulation, crit bool) {
	if p.Rolls(sim, chaoticTalent) {
		classkit.Stack(sim, p.chaotic)
	}
	if !crit {
		return
	}
	classkit.Stack(sim, p.oblivion)
	if p.Has(focusedHatred) {
		p.restore(sim, p.Value(hatredEnergy, 0))
	}
}

// hit is what any direct hit brings.
func (p *Felsworn) hit(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool, dealt float64) {
	if p.Casts[infernal] != nil && p.Rolls(sim, summoner) {
		classkit.Ready(sim, p.Casts[infernal])
	}
	if p.Rolls(sim, chaoticTalent) {
		classkit.Stack(sim, p.chaotic)
	}
	if p.leech != nil && p.inner() && p.is(a, smite, carveHit) {
		classkit.CopyHit(sim, p.leech, target, dealt*straightShare)
	}
	if !crit {
		return
	}
	classkit.Stack(sim, p.oblivion)
	if p.shock != nil && p.impact(a) {
		p.extend(sim, felshockExtends)
		p.shock.Get(target).Activate(sim)
	}
	if p.Rolls(sim, malice) {
		p.felburn(sim, target)
		p.shards.Activate(sim)
		p.restore(sim, p.Value(fragment, 1))
	}
	if p.sculpt != nil && a != nil {
		classkit.Stack(sim, p.sculpt)
		if p.sculpt.GetStacks() >= sculptorCrits {
			p.sculpt.Deactivate(sim)
			p.grant(sim, p.doomed)
		}
	}
}

const (
	// straightShare is what Straight to the Nether leeches of Carve and Sargeron Smite, and felshockExtends what
	// Felshock adds to Inner Demon.
	straightShare   = 0.20
	felshockExtends = time.Second
)

// melee is what a swing that lands, or a melee ability's hit, brings.
func (p *Felsworn) melee(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool, dealt float64) {
	if classkit.Up(p.hatred) {
		classkit.CopyHit(sim, p.siphon, target, dealt*hatredShare)
	}
	if a == nil {
		if crit && p.caked != nil {
			classkit.CopyHit(sim, p.caked, target, dealt*p.Value(felcaked, 1)/100)
		}
		return
	}
	if p.fallen != nil && p.Rolls(sim, legionfall) {
		classkit.Ready(sim, p.Casts[annihilan])
		p.grant(sim, p.fallen)
	}
	if p.scar != nil && p.is(a, twinMain, twinOff) {
		p.scar.Cast(sim, target)
	}
	if p.is(a, assaultMain, assaultOff) {
		if p.armor != nil {
			classkit.Stack(sim, p.armor.Get(target))
		}
		if p.scarred != nil {
			p.scarred.Get(target).Activate(sim)
		}
		if p.armed {
			p.armed = false
			if p.Rolls(sim, thousandCuts) {
				p.extraCut.Cast(sim, target)
			}
		}
	}
	if !crit {
		return
	}
	if p.dance != nil && a.ID != immolationHit {
		p.dance.Cast(sim, target)
		if p.champions != nil {
			p.grant(sim, p.champions)
		}
	}
	if p.Has(chaoticRefund) && p.inner() {
		p.restore(sim, p.Value(refunded, 0))
	}
}

// hatredShare is what Burning Hatred deals again of melee damage.
const hatredShare = 0.50

// magic is what a spell's direct hit brings.
func (p *Felsworn) magic(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool, dealt float64) {
	if p.exposing != nil && a.SchoolMask&(classkit.Fire|classkit.Shadow) != 0 {
		p.exposing.Get(target).Activate(sim)
	}
	if !crit {
		return
	}
	if p.Has(focusedHatred) {
		p.restore(sim, p.Value(hatredEnergy, 0))
	}
	switch {
	case p.is(a, fireball):
		if p.Has(smiter) {
			p.gain(sim, 1)
		}
		if p.curse != nil && sim.CurrentTime >= p.curseAgain {
			p.curseAgain = sim.CurrentTime + curseEvery
			p.grant(sim, p.curse)
		}
	case p.is(a, smite):
		if p.Has(doomsayer) {
			p.gain(sim, 1)
		}
		if p.machined != nil {
			afresh(sim, p.machined, target, dealt)
		}
	}
}

// curseEvery is how often Cursed Flames comes at most.
const curseEvery = 5 * time.Second

// ticked is what a tick of damage over time brings.
func (p *Felsworn) ticked(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool, dealt float64) {
	if p.inProc || derived(a) {
		return
	}
	p.proc(func() {
		if p.Rolls(sim, chaoticTalent) {
			classkit.Stack(sim, p.chaotic)
		}
		if p.Rolls(sim, illidariMagi) {
			p.gain(sim, 1)
		}
		if p.Rolls(sim, felforged) {
			fill(sim, p.forging)
		}
		if a.ID == felstrike {
			classkit.Stack(sim, p.insight)
		}
		if p.is(a, baneOfChaos) {
			p.worsen(sim, target, dealt)
		}
		if crit {
			classkit.Stack(sim, p.oblivion)
		}
	})
}

// fill gives the aura all its stacks.
func fill(sim *core.Simulation, aura *core.Aura) {
	aura.Activate(sim)
	aura.SetStacks(sim, aura.MaxStacks)
}
