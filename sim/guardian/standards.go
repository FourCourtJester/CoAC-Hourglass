package guardian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// standards are the Standards, of which one stands at a time, and the Banners on the character's back.
type standards struct {
	// rallied is Standard of Supremacy's aura.
	rallied *core.Aura
	// volley is what the Standard of Valiance standing deals, until it's replaced.
	volley  *core.PendingAction
	pounded *core.Spell
	wrecked *core.Aura

	cut    core.AuraArray
	marked core.AuraArray
}

func (p *Guardian) registerStandards() {
	if p.Has(supremacy) {
		p.rallied = p.harder(p.Buff(supremacyCrits), p.Value(supremacyCrits, 0))
		p.rallied.Duration = 5 * time.Minute
		p.physical = append(p.physical, p.rallied)
	}
	p.pounded = p.Creature(valianceHit, 0, core.SpellSchoolPhysical)
	if p.Has(wreck) {
		p.wrecked = p.Grows(p.Buff(wreckPower), stats.AttackPower, p.Value(wreckPower, 0))
	}
	if p.Has(fieldCommander) {
		p.cut = p.ArmorCut(mightCut, p.Value(mightCut, 0))
		more := p.Value(supremacyMark, 0) * core.CritRatingPerCritChance
		p.marked = p.Debuffs(supremacyMark, func(t *core.Unit, aura *core.Aura) {
			aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusCritRatingTaken += more })
			aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusCritRatingTaken -= more })
		})
	}
}

// plant takes the Standard that stands away, for another.
func (p *Guardian) plant(sim *core.Simulation) {
	if classkit.Up(p.rallied) {
		p.rallied.Deactivate(sim)
	}
	if p.volley != nil {
		p.volley.Cancel(sim)
		p.volley = nil
	}
}

// command is Field Commander: a Standard's mark on every enemy near.
func (p *Guardian) command(sim *core.Simulation, target *core.Unit, marks core.AuraArray) {
	if marks == nil {
		return
	}
	for _, t := range p.Enemies(target, 0) {
		marks.Get(t).Activate(sim)
	}
}

// registerValiance is Standard of Valiance: damage around it as it lands and every 2 sec, which the Standard deals
// itself with a share of the character's attack power (aura_ascension_guardian_valiance).
func (p *Guardian) registerValiance(a *coac.Ability) *core.Spell {
	field := p.Ability(valianceField(a.ID))
	base, every := p.Value(field.ID, 2), time.Duration(field.Effect(2).Amplitude)*time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.plant(sim)
		if p.wrecked != nil {
			p.wrecked.Activate(sim)
		}
		first := true
		p.volley = classkit.Every(sim, every, int(classkit.Length(a)/every), true, func(sim *core.Simulation) {
			amount := base + float64(int(p.AP()*valiancePower))
			if first && p.Has(bannerman) && (p.Has(conquest) && p.bannered[conquest].IsActive() || p.Has(swiftness) && p.bannered[swiftness].IsActive()) {
				amount *= 1 + p.Value(bannerman, 0)/100
			}
			first = false
			for _, t := range p.Enemies(target, 0) {
				classkit.CreatureHit(sim, p.pounded, t, amount)
			}
		})
	})
}

// valiancePower is the share of attack power a blow of Standard of Valiance has.
const valiancePower = 0.04

// valianceField is the aura of the Standard that a rank of Standard of Valiance plants (GuardianStandards::Contracts).
func valianceField(id int) int {
	const first, firstField, second, secondField = 800319, 800315, 803931, 501538
	if id == first {
		return firstField
	}
	return id - second + secondField
}

// registerSupremacy is Standard of Supremacy: more damage from the party's Physical crits.
func (p *Guardian) registerSupremacy(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.plant(sim)
		p.rallied.Activate(sim)
		p.command(sim, target, p.marked)
	})
}

// registerMight is Standard of Might, which is for health but for Field Commander's armor.
func (p *Guardian) registerMight(a *coac.Ability) *core.Spell {
	if !p.Has(fieldCommander) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.plant(sim)
		p.command(sim, target, p.cut)
	})
}
