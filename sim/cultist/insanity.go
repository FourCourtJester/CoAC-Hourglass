package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Insanity (500706), the class's resource, as AscensionCultist::Resource and Refresh keep it: 0 to
// 100 stacks. The spells' gains are the resource table's (coac.Resource); what they spend is their
// scripts', which the spells here call spend for.
const (
	insane         = 803060 // At 100 Insanity: +30% spell haste while Total Madness lasts.
	totalMadness   = 803061 // At 100 Insanity: 10 sec in which nothing is spent, then all of it goes.
	embraceTheVoid = 573285 // Reaching 60 Insanity with the Corruption talent: +10% magic damage.
	rapidHaste     = 572859 // Over 60 Insanity with Rapid Incantations: +5% haste.
)

// insanityGates are the marker auras a spell's CasterAuraSpell asks for, and the Insanity each needs.
var insanityGates = map[int]int32{680601: 20, 680602: 40, 680603: 60, 680604: 80}

// Over this much Insanity, the "While above 60" effects are up.
const highInsanity = 60

type insanity struct {
	// Dreadnought and Heretic keep their heads at 100 Insanity.
	sane bool
	// The spells Deep Secrets makes cheaper for each point of Insanity, and by how much.
	secret                        []*core.Spell
	perSecret                     float64
	madness, insane, voidEmbraced *core.Aura
	rapid                         *core.Aura
}

func (c *Cultist) registerInsanity() {
	g := c.g
	c.sane = c.has(dreadnoughtPassive) || c.has(hereticPassive)
	haste := 1 + c.value(insane, 0)/100
	c.insane = g.RegisterAura(core.Aura{
		Label:    "Insane",
		ActionID: core.ActionID{SpellID: insane},
		Duration: core.NeverExpires,
		OnGain:   func(_ *core.Aura, _ *core.Simulation) { g.MultiplyCastSpeed(haste) },
		OnExpire: func(_ *core.Aura, _ *core.Simulation) { g.MultiplyCastSpeed(1 / haste) },
	})
	c.madness = g.RegisterAura(core.Aura{
		Label:    "Total Madness",
		ActionID: core.ActionID{SpellID: totalMadness},
		Duration: c.duration(totalMadness),
		OnGain:   func(_ *core.Aura, sim *core.Simulation) { c.insane.Activate(sim) },
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			c.insane.Deactivate(sim)
			g.Resource.Add(sim, -g.Resource.Stacks())
		},
	})
	if c.has(embraceTheVoidTalent) {
		c.voidEmbraced = c.magicDamageAura("Embrace the Void", embraceTheVoid)
	}
	if c.has(rapidIncantations) {
		rapid := 1 + c.value(rapidHaste, 0)/100
		c.rapid = g.RegisterAura(core.Aura{
			Label:    "Rapid Incantations",
			ActionID: core.ActionID{SpellID: rapidHaste},
			Duration: core.NeverExpires,
			OnGain: func(_ *core.Aura, sim *core.Simulation) {
				g.MultiplyCastSpeed(rapid)
				g.MultiplyMeleeSpeed(sim, rapid)
			},
			OnExpire: func(_ *core.Aura, sim *core.Simulation) {
				g.MultiplyCastSpeed(1 / rapid)
				g.MultiplyMeleeSpeed(sim, 1/rapid)
			},
		})
	}
	g.Resource.Aura.OnStacksChange = func(_ *core.Aura, sim *core.Simulation, before, after int32) {
		c.insanityChanged(sim, before, after)
	}
	// The resource table's gains with a talent (Gaze of C'Thun's with Whispers of C'Thun, Hammer of
	// Twilight's crits with Twilight's Call, Twilight Shieldtoss's hits with Twilight Incarnate) look
	// for the talent's aura.
	for _, id := range []int{whispersOfCthun, twilightsCall, twilightIncarnate} {
		if c.has(id) {
			core.MakePermanent(g.RegisterAura(core.Aura{
				Label:    c.spells.Spell(id).SpellName + " (talent)",
				ActionID: core.ActionID{SpellID: int32(id)},
			}))
		}
	}
}

// insanityChanged puts up what the amount of Insanity brings.
func (c *Cultist) insanityChanged(sim *core.Simulation, before, after int32) {
	if c.rapid != nil {
		if after > highInsanity {
			c.rapid.Activate(sim)
		} else {
			c.rapid.Deactivate(sim)
		}
	}
	if c.voidEmbraced != nil && before < highInsanity && after >= highInsanity {
		c.voidEmbraced.Activate(sim)
	}
	for _, spell := range c.secret {
		spell.CostMultiplier -= c.perSecret * float64(after-before)
	}
	if !c.sane && before < c.g.Resource.Aura.MaxStacks && after == c.g.Resource.Aura.MaxStacks {
		c.madness.Activate(sim)
	}
}

// registerDeepSecrets has each point of Insanity take 1% off the mana of the Cultist's instant spells,
// the channels left out (SpellInfo::CalcPowerCost). It comes after the spells.
func (c *Cultist) registerDeepSecrets() {
	if !c.has(deepSecrets) {
		return
	}
	c.perSecret = c.value(deepSecrets, 0) / 100
	for _, spell := range c.registered {
		s := c.spells.Spell(int(spell.ActionID.SpellID))
		if s != nil && s.SpellFamilyName == familyCultist && s.CastTimeMs() == 0 &&
			spell.Flags.Matches(core.SpellFlagAPL) && !spell.Flags.Matches(core.SpellFlagChanneled) {
			c.secret = append(c.secret, spell)
		}
	}
}

// stacks is how much Insanity the character has.
func (c *Cultist) stacks() int32 { return c.g.Resource.Stacks() }

// spend takes Insanity for a spell, unless Total Madness keeps it.
func (c *Cultist) spend(sim *core.Simulation, n int32) {
	if !c.madness.IsActive() {
		c.g.Resource.Add(sim, -n)
	}
}

// gate is the cast condition of a spell: the Insanity its CasterAuraSpell asks for, and its own.
func (c *Cultist) gate(s *coac.Spell, cond core.CanCastCondition) core.CanCastCondition {
	need := insanityGates[s.CasterAuraSpell]
	if need == 0 {
		return cond
	}
	return func(sim *core.Simulation, target *core.Unit) bool {
		return c.stacks() >= need && (cond == nil || cond(sim, target))
	}
}

// magicDamageAura is a buff of the spell's first effect: MOD_DAMAGE_PERCENT_DONE of the schools of
// magic.
func (c *Cultist) magicDamageAura(label string, id int) *core.Aura {
	g := c.g
	mult := 1 + c.value(id, 0)/100
	school := &g.PseudoStats.SchoolDamageDealtMultiplier
	all := func(by float64) {
		for i := stats.SchoolIndexArcane; i <= stats.SchoolIndexShadow; i++ {
			if i != stats.SchoolIndexPhysical {
				school[i] *= by
			}
		}
	}
	return g.RegisterAura(core.Aura{
		Label:    label,
		ActionID: core.ActionID{SpellID: int32(id)},
		Duration: c.duration(id),
		OnGain:   func(_ *core.Aura, _ *core.Simulation) { all(mult) },
		OnExpire: func(_ *core.Aura, _ *core.Simulation) { all(1 / mult) },
	})
}

// scheduled is the action of a thing that happens once, d from now.
func scheduled(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) {
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, OnAction: do})
}
