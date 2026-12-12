package necromancer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Crypt Swarm, which every Necromancer has, with the talents that change it.

// swarmFalloff is how much less each enemy past the first takes from it with Crypt Keeper.
const swarmFalloff = 0.30

// cryptSwarm is the spell and its hit, and what a channel that ran its course brings.
type cryptSwarm struct {
	swarmHit *core.Spell
	channel  []func(*core.Simulation, *core.Unit)
}

// whenChanneled has do run as Crypt Swarm's channel ends in full.
func (n *necro) whenChanneled(do func(*core.Simulation, *core.Unit)) {
	n.channel = append(n.channel, do)
}

// registerCryptSwarm is Crypt Swarm: a channel whose every tick deals its first effect's value in
// Shadow (the server gives its triggered hit the channel's amount) and gives Runic Power.
func (n *necro) registerCryptSwarm(s *coac.Spell) {
	g := n.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	hitA := g.AbilityOf(spells.Spell(cryptSwarmHit))
	energize := g.AbilityOf(spells.Spell(cryptSwarmEnergize))
	ticks, period, atApply := a.Ticks(0)
	most := max(1, int(hitA.Mods.Apply(coac.SpellModJumpTargets, float64(max(1, hitA.EffectChainTarget[0])))))
	hc := n.hitSpell(hitA)
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		share := 1.0
		for _, enemy := range among(sim, target, most) {
			spell.CalcAndDealDamage(sim, enemy, a.Roll(sim, 0)*share, spell.OutcomeMagicHitAndCrit)
			share *= 1 - swarmFalloff
		}
	}
	n.swarmHit = g.RegisterSpell(hc)
	n.rpMetricsFor(int32(s.ID))
	tick := func(sim *core.Simulation, target *core.Unit) {
		n.swarmHit.Cast(sim, target)
		n.gainRP(sim, int32(s.ID), energize.Roll(sim, 1)/10)
	}

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagChanneled
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.Dot = core.DotConfig{
		Aura: core.Aura{
			Label: "Crypt Swarm",
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				if aura.RemainingDuration(sim) > 0 {
					return
				}
				for _, do := range n.channel {
					do(sim, aura.Unit)
				}
			},
		},
		NumberOfTicks:       ticks,
		TickLength:          period,
		AffectedByCastSpeed: s.AttributesEx5&attr5HasteAffectsDuration != 0,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			tick(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		dot.Apply(sim)
		if atApply {
			tick(sim, target)
		}
		g.WaitUntil(sim, dot.ExpiresAt())
	}
	g.RegisterSpell(config)
}
