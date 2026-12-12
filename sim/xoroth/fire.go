package xoroth

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// fire is Demonfire, which spenders take all of, and Demon's Blood. The generic player keeps what the server's rules
// give for each spell.
type fire struct {
	burning *core.Aura
	bloods  *core.Aura
	// spent is the Demonfire the cast being made took, landed whether any of its hits has, and hurt whether one dealt
	// damage.
	spent  int32
	landed bool
	hurt   bool
}

const (
	mostFire  = 6
	mostBlood = 10
)

func (p *Knight) registerFire() {
	p.burning = p.G.Resource.Aura
	p.burning.MaxStacks = mostFire
	p.bloods = p.Buff(blood)
	p.bloods.MaxStacks = int32(p.Ability(blood).Mods.Apply(coac.SpellModMaxAuraStacks, mostBlood))
	if p.Has(carver) {
		// The resource's rules ask for it by its aura.
		core.MakePermanent(p.G.RegisterAura(core.Aura{
			Label: p.Spells.Spell(carver).SpellName, ActionID: core.ActionID{SpellID: carver}, Duration: core.NeverExpires,
		}))
	}
	p.OnReset(func() { p.spent, p.landed, p.hurt = 0, false, false })
}

// spender says whether the spell takes the character's Demonfire (AscensionXoroth::Spender).
func (p *Knight) spender(a *coac.Ability) bool {
	return p.is(a, bellows, implosion, burningBlade, hellmaw, flames, skulltaker, suffuse, hellstorm, stormHit, warbringer, melt, hellrider)
}

// gain gives the character Demonfire.
func (p *Knight) gain(sim *core.Simulation, n int32) { p.G.Resource.Add(sim, n) }

// fires is how much Demonfire the character has.
func (p *Knight) fires() float64 { return classkit.Stacks(p.burning) }

// beforeCast has a spender take the Demonfire (BeginResources).
func (p *Knight) beforeCast(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.spent, p.landed, p.hurt = 0, false, false
	if p.spender(a) {
		p.spent = int32(p.fires())
		p.gain(sim, -p.spent)
	}
}

// bleed is a stack of Demon's Blood, and the Rage that comes with it.
func (p *Knight) bleed(sim *core.Simulation) {
	p.enrage(sim, p.Value(bloodRage, 0))
	classkit.Stack(sim, p.bloods)
	if p.rebukes != nil && p.Rolls(sim, rebuke) {
		p.rebukes.Cast(sim, p.G.CurrentTarget)
	}
	if id := p.Rank(hellborn2, hellborn1); id != 0 && p.Rolls(sim, id) {
		p.unleashed(sim, 0.5)
	}
}
