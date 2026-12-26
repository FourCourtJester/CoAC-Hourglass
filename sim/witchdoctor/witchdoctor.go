// Package witchdoctor is the Witch Doctor's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionWitchDoctor*.cpp; see each spec's notes in docs, voodoo-notes.md first).
package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Witch Doctor's class and its specs, by ID.
const (
	ClassWitchDoctor  = 13
	SpecShadowhunting = 4
	SpecVoodoo        = 5
	SpecBrewing       = 6

	familyWitchDoctor = 19
)

func RegisterAll() {
	for _, spec := range []int{SpecShadowhunting, SpecVoodoo, SpecBrewing} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newWitchDoctor(g, spec) })
	}
}

// WitchDoctor is a Witch Doctor of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type WitchDoctor struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more.
	inProc bool

	spirits
	class
	wards
	voodoo
	hunter
	stalking
}

// newWitchDoctor puts what the generic player doesn't read onto the character, before its stats are worked out.
func newWitchDoctor(g *generic.Generic, spec int) *WitchDoctor {
	p := &WitchDoctor{Kit: classkit.New(g, spec, familyWitchDoctor)}
	p.Coefficients = p.coefficients()
	p.MoreDamage, p.MoreCrit = p.moreDamage, p.moreCrit
	p.CostShare, p.Modify, p.AfterCast = p.costShare, p.modify, p.afterCast

	if p.Has(jujuSpirits) {
		p.Harder(classkit.MagicSchools, p.Value(jujuSpirits, 1), nil)
	}
	if p.Has(spirituals) {
		g.PseudoStats.SpiritRegenRateCasting += p.Value(spirituals, 1) / 100
	}
	_, spells := coac.SimData()
	if p.Has(shadowhunter) && g.HasRangedWeapon() && spells.Spell(autoShot).FitsWeapon(coac.WieldedIn(g.Coac.Gear).Ranged) {
		// The talent teaches Auto Shot, which takes the place of melee swings. It can't shoot a wand.
		g.EnableAutoAttacks(g, core.AutoAttackOptions{
			Ranged: g.WeaponFromRanged(g.DefaultMeleeCritMultiplier()), AutoSwingRanged: true,
		})
	}
	return p
}

// Initialize registers the auras the Witch Doctor's spells read, the spells, then what its hits do.
func (p *WitchDoctor) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: spirit})
	p.registerSpirits()
	p.registerWards()
	p.registerClass()
	p.registerVoodoo()
	p.registerHunter()
	p.registerStalking()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *WitchDoctor) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	p.stalkingFromStart(sim)
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *WitchDoctor) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *WitchDoctor) is(a *coac.Ability, roots ...int) bool {
	if a == nil {
		return false
	}
	first := p.First(a)
	for _, root := range roots {
		if first == root || a.ID == root {
			return true
		}
	}
	return false
}

// restore gives the character mana.
func (p *WitchDoctor) restore(sim *core.Simulation, amount float64) {
	if amount > 0 {
		p.G.AddMana(sim, amount, p.mana)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *WitchDoctor) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *WitchDoctor) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *WitchDoctor) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}
