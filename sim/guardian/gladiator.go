package guardian

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Gladiator: Centurion Strike, Glory for Ram, and Favor for crits.
type gladiator struct {
	glory     *core.Aura
	executing *core.Aura
	freely    *core.Aura
	fighting  *core.Aura
	splitting *core.Aura

	favored *core.Aura
	favor   *core.Spell

	bleeding *classkit.Rolling
	stabbed  *core.Spell

	counted *core.Spell
	// spare is the Energy the character had as it cast what Calculated Strike follows.
	spare float64
}

func (p *Guardian) registerGladiator() {
	if p.Has(gloryTalent) || p.Has(heroicEffort) {
		p.glory = p.Buff(gloryStacks)
		p.executing = p.Buff(executioner)
	}
	if p.Has(heroism) {
		p.freely = p.Buff(heroismBuff)
		p.freely.MaxStacks = heroismCasts
	}
	if p.Has(shieldCombat) {
		p.fighting = p.GivesNow(p.Buff(shieldCombatant), func() stats.Stats {
			return stats.Stats{stats.AttackPower: float64(int(p.blockRating()))}
		})
	}
	if p.Has(earthsplitter) {
		p.splitting = p.Buff(earthsplitterUp)
	}
	if p.Has(deadlyBlow) {
		ticks := float64(classkit.Length(p.Ability(deadlyBleed)).Milliseconds()) / float64(p.Ability(deadlyBleed).Effect(0).Amplitude)
		p.bleeding = p.NewRolling(deadlyBleed, p.Value(deadlyBlow, 0)/100*ticks)
	}
	if p.Has(calculated) {
		p.counted = p.Free(classkit.Strike{A: p.Ability(calculatedHit), Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return p.MainHand(sim, spell, false) * calculatedShare * float64(int(p.spare))
		}})
	}
	if p.Has(favorTalent) {
		p.favored = p.Buff(favorStacks)
		a := p.Ability(favorHit)
		p.favor = p.Free(classkit.Strike{A: a, Base: p.Weapon(a, false)})
	}
}

const (
	// heroismCasts is how many casts of Pulverize or Broad Sweep are free with Heroism.
	heroismCasts = 2
	// calculatedShare is the share of the weapon's damage Calculated Strike deals for each Energy.
	calculatedShare = 0.02
)

// glorify gives a stack of Glory. The third is for the next Ram.
func (p *Guardian) glorify(sim *core.Simulation) {
	classkit.Stack(sim, p.glory)
	if p.glory.GetStacks() < p.glory.MaxStacks {
		return
	}
	p.glory.Deactivate(sim)
	p.executing.Activate(sim)
	fill(sim, p.freely)
}

// calculate keeps the Energy the character had before the cast for Calculated Strike.
func (p *Guardian) calculate(spell *core.Spell) { p.spare = p.G.CurrentEnergy() + spell.CurCast.Cost }

// calculatedStrike has a hit strike again for the Energy the character had.
func (p *Guardian) calculatedStrike(sim *core.Simulation, hit classkit.Blow) {
	if p.counted != nil && hit.Dealt > 0 && p.spare >= 1 {
		p.counted.Cast(sim, hit.Target)
	}
}

// bleed is Deadly Blow, for Centurion Strike and Broad Sweep.
func (p *Guardian) bleed(sim *core.Simulation, hit classkit.Blow) {
	if p.bleeding != nil && hit.Dealt > 0 {
		p.bleeding.Add(sim, hit.Target, hit.Dealt)
	}
}

// registerCenturion is Centurion Strike, which does more for the weapon in hand: three swings with a sword, a sure
// crit with an axe, half the armor with a mace, and the blow again with a polearm.
func (p *Guardian) registerCenturion(a *coac.Ability) *core.Spell {
	if p.wields(proto.WeaponType_WeaponTypePolearm) {
		p.stabbed = p.Copy(a.ID)
	}
	return p.Fire(classkit.Strike{
		A: a, Base: p.Weapon(a, false),
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			p.bleed(sim, hit)
			if hit.Landed && p.sword() {
				p.swing(sim, hit.Target, centurionSwings)
			}
			if p.stabbed != nil && hit.Dealt > 0 {
				classkit.CopyHit(sim, p.stabbed, hit.Target, hit.Dealt)
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if p.Has(heroicEffort) {
				p.glorify(sim)
			}
			if p.Has(battleForSupremacy) {
				p.answers.Give(sim)
				p.opening.Activate(sim)
			}
		},
	})
}

// centurionSwings is how many auto attacks Centurion Strike brings with a sword.
const centurionSwings = 3

func (p *Guardian) registerVerdict(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0)})
}

// favors is what a swing or a crit does for Favor: the twentieth crit has the next swing deal five times the
// weapon's damage more (aura_ascension_guardian_favor_gain).
func (p *Guardian) favors(sim *core.Simulation, target *core.Unit, swing, crit bool) {
	if p.favored == nil {
		return
	}
	if swing && p.favored.GetStacks() >= p.favored.MaxStacks {
		p.favored.Deactivate(sim)
		p.favor.Cast(sim, target)
	}
	if !crit {
		return
	}
	before := p.favored.GetStacks()
	classkit.Stack(sim, p.favored)
	if before < p.favored.MaxStacks && p.favored.GetStacks() >= p.favored.MaxStacks {
		fill(sim, p.freely)
	}
}
