package felsworn

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// fury is Felfury, and Inner Demon, which takes it all. The generic player keeps the Felfury, by the server's rules
// for each spell.
type fury struct {
	felfury *core.Aura
	demon   *core.Aura
	// arch is how much Felfury has gone toward Archimonde's Fury.
	arch int32
}

const (
	// mostFury is how much Felfury a character holds, and demonPerFury how long Inner Demon lasts for each.
	mostFury     = 6
	demonPerFury = 5 * time.Second
)

func (p *Felsworn) registerFury() {
	p.felfury = p.G.Resource.Aura
	p.felfury.MaxStacks = mostFury
	if p.Has(felheart) {
		p.Hasted(p.felfury, classkit.SpeedAll, p.Value(felheart, 0))
	}
	stacked := p.felfury.OnStacksChange
	p.felfury.OnStacksChange = func(aura *core.Aura, sim *core.Simulation, from, to int32) {
		if stacked != nil {
			stacked(aura, sim, from, to)
		}
		if to > from {
			p.generated(sim, int(to-from))
		}
	}
	// The resource's rules ask for these talents by their auras.
	for _, id := range []int{vengeance, azzinothsBattery, infernalDoom} {
		if p.Has(id) {
			core.MakePermanent(p.G.RegisterAura(core.Aura{
				Label: p.Spells.Spell(id).SpellName, ActionID: core.ActionID{SpellID: int32(id)}, Duration: core.NeverExpires,
			}))
		}
	}
	p.OnReset(func() { p.arch = 0 })

	p.demon = p.Raised(p.Buff(innerDemon), classkit.AllSchools, p.Value(innerDemon, 1))
	if p.Has(trueSelf) {
		p.HarderWith(p.demon, classkit.AllSchools, p.Value(slayingForm, 0))
	}
	if p.Has(hiddenPower) {
		p.GivesNow(p.demon, func() stats.Stats {
			return stats.Stats{
				stats.SpellCrit:  float64(int(p.Stat(stats.Spirit) * p.Value(felbloodForm, 0) / 100)),
				stats.SpellPower: float64(int(p.Stat(stats.Spirit) * p.Value(felbloodForm, 1) / 100)),
			}
		})
	}
	if p.Has(folly) {
		p.Hasted(p.demon, classkit.SpeedMelee, follyHaste)
	}
}

// follyHaste is Grommash's Folly's melee haste.
const follyHaste = 15

// inner says whether Inner Demon is up.
func (p *Felsworn) inner() bool { return p.demon.IsActive() }

// gain gives the character Felfury. What there's no room for still counts for what generating it brings.
func (p *Felsworn) gain(sim *core.Simulation, n int) {
	over := int(p.G.Resource.Stacks()) + n - mostFury
	p.G.Resource.Add(sim, int32(n))
	if over > 0 {
		p.generated(sim, over)
	}
}

// generated is what generating Felfury brings (AscensionFelsworn::Generated).
func (p *Felsworn) generated(sim *core.Simulation, n int) {
	if p.archfury != nil {
		p.arch += int32(n)
		for p.arch >= archFuryCount {
			p.arch -= archFuryCount
			p.grant(sim, p.archfury)
		}
	}
	if p.Has(demonicBlood) {
		p.extend(sim, time.Duration(n)*bloodExtends)
	}
	if p.spill != nil {
		p.proc(func() {
			for i := 0; i < n; i++ {
				p.spill.Cast(sim, p.G.CurrentTarget)
			}
		})
	}
}

const (
	// archFuryCount is how much Felfury brings Archimonde's Fury, and bloodExtends what each adds to Inner Demon with
	// Demonic Blood.
	archFuryCount = 10
	bloodExtends  = 500 * time.Millisecond
)

// extend adds to what's left of Inner Demon.
func (p *Felsworn) extend(sim *core.Simulation, by time.Duration) {
	classkit.Lengthen(sim, p.demon, by, 0)
}

// registerDemon is Inner Demon: it takes all the Felfury, for 5 sec each. Cast again while it's up, it adds to what's
// left, up to 30 sec.
func (p *Felsworn) registerDemon(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.G.Resource.Stacks() > 0 }, func(sim *core.Simulation, _ *core.Unit) {
		spent := p.G.Resource.Stacks()
		lasts := time.Duration(spent) * demonPerFury
		if p.demon.IsActive() {
			left := p.demon.RemainingDuration(sim)
			lasts = max(left, min(left+lasts, mostFury*demonPerFury))
		}
		p.demon.Duration = lasts
		p.demon.Activate(sim)
		p.G.Resource.Add(sim, -spent)
		if spent >= mostFury && p.Has(embrace) {
			p.restore(sim, p.Value(embraceEnergy, 0))
		}
	})
}
