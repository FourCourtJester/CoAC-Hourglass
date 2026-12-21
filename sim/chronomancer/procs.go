package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the Chronomancer's damage procs for every spec: the class tree's talents. Each spec's own
// follow in its file.
type procs struct {
	hasty *core.Spell

	ahead          *core.Aura
	aheadInstances int
	aheadReady     time.Duration
}

// An instance of damage counts for Ahead of the Game at most this often (its spell_proc row), and
// this many of them give its spell power.
const (
	aheadCooldown = 500 * time.Millisecond
	aheadNeeds    = 10
)

func (c *Chronomancer) registerProcs() {
	if c.has(impeccableTiming) {
		c.crits = &c.spells.Spell(impeccableTiming).Effects()[0]
	}
	if c.has(unmakerOfRealities) {
		c.hasty = c.copySpell(hastyStrike)
	}
	if c.has(aheadOfTheGame) {
		power := stats.Stats{stats.SpellPower: c.value(aheadPower, 0)}
		c.ahead = c.buff("Ahead of the Game", aheadPower)
		c.ahead.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, power) })
		c.ahead.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, power.Multiply(-1)) })
	}
}

func (c *Chronomancer) resetProcs() {
	c.aheadInstances, c.aheadReady = 0, 0
}

// registerEvents has the character's damage proc what it procs.
func (c *Chronomancer) registerEvents() {
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Chronomancer",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, true)
		},
	}))
}

// dealt is the event of damage the character deals. The server's copies of a hit don't come here.
func (c *Chronomancer) dealt(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, isPeriodic bool) {
	if result.Damage <= 0 {
		return
	}
	// The procs read these after the result is given back.
	target, amount, crit := result.Target, result.Damage, result.DidCrit()
	c.countInstance(sim)
	if !isPeriodic && c.hasty != nil && up(c.hastened) && sim.Proc(c.chance(hasten), "Unmaker of Realities") {
		resolvedHit(sim, c.hasty, amount*c.value(hastenStrikes, 0)/100, target)
	}
	c.infiniteProcs(sim, spell, target, amount, crit, isPeriodic)
	c.artificerProcs(sim, spell, target, amount, crit, isPeriodic)
	c.timeProcs(sim, spell, crit, isPeriodic)
}

// countInstance is Ahead of the Game: every tenth instance of damage gives spell power.
func (c *Chronomancer) countInstance(sim *core.Simulation) {
	if c.ahead == nil || sim.CurrentTime < c.aheadReady {
		return
	}
	c.aheadReady = sim.CurrentTime + aheadCooldown
	c.aheadInstances++
	if c.aheadInstances >= aheadNeeds {
		c.aheadInstances = 0
		c.ahead.Activate(sim)
	}
}
