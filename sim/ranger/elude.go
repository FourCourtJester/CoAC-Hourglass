package ranger

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Elude: stealth, which a Ranger starts a fight from and Woodland Adept brings back. Its first attack
// ends it. Some spells need it, or Onslaught or Marked for Death, which stand in for it.
type elusion struct {
	elude     *core.Aura
	elusive   *core.Aura
	onslaught *core.Aura
	marked    *core.Aura
	cunning   *core.PendingAction
	// mastery is Masterful Archery's count of the time in Elude.
	mastery   *core.PendingAction
	cunningOf *core.ResourceMetrics
}

func (r *Ranger) registerElusion() {
	r.elude = r.g.RegisterAura(core.Aura{Label: "Elude", ActionID: core.ActionID{SpellID: elude}, Duration: core.NeverExpires})
	if r.has(elusiveCharacter) {
		mult := 1 + r.value(elusiveBuff, 0)/100
		r.elusive = r.buff("Elusive Character", elusiveBuff)
		r.elusive.ApplyOnGain(func(*core.Aura, *core.Simulation) { r.g.PseudoStats.DamageDealtMultiplier *= mult })
		r.elusive.ApplyOnExpire(func(*core.Aura, *core.Simulation) { r.g.PseudoStats.DamageDealtMultiplier /= mult })
	}
	if r.has(markedForDeath) {
		r.marked = r.buff("Marked for Death", markedBuff)
	}
	r.cunningOf = r.g.NewEnergyMetrics(core.ActionID{SpellID: lethalCunningBuff})
}

// masteryEvery is how often Masterful Archery gives a stack in Elude (680469).
const masteryEvery = 2 * time.Second

// resetElusion starts the fight in Elude, unless the player has it start without.
func (r *Ranger) resetElusion(sim *core.Simulation) {
	r.cunning, r.mastery = nil, nil
	if !r.g.StartsInStealth(true) {
		return
	}
	r.enterElude(sim)
	// Whoever waits in Elude for the pull has every stack of Masterful Archery by then.
	if r.masterful != nil {
		r.masterful.Activate(sim)
		r.masterful.SetStacks(sim, r.masterful.MaxStacks)
	}
}

// enterElude puts Elude up. Lethal Cunning gives Advantage at once and, with Focus, every 5 sec.
func (r *Ranger) enterElude(sim *core.Simulation) {
	r.elude.Activate(sim)
	if r.masterful != nil {
		r.mastery = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   masteryEvery,
			OnAction: func(sim *core.Simulation) { stack(sim, r.masterful) },
		})
	}
	if !r.has(lethalCunning) {
		return
	}
	r.gainAdvantage(sim, 1)
	if r.cunning != nil {
		r.cunning.Cancel(sim)
	}
	r.cunning = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period:   5 * time.Second,
		NumTicks: 6,
		OnAction: func(sim *core.Simulation) {
			r.gainAdvantage(sim, 1)
			r.gainFocus(sim, r.value(lethalCunningBuff, 1), r.cunningOf)
		},
	})
}

// leaveElude ends Elude, as an attack does.
func (r *Ranger) leaveElude(sim *core.Simulation) {
	if !up(r.elude) {
		return
	}
	r.elude.Deactivate(sim)
	if r.mastery != nil {
		r.mastery.Cancel(sim)
		r.mastery = nil
	}
	if r.elusive != nil {
		r.elusive.Activate(sim)
	}
}

// hidden says whether the character can cast what needs Elude.
func (r *Ranger) hidden() bool { return up(r.elude) || up(r.onslaught) || up(r.marked) }

// eludeCrit is the crit chance Woodland Stalker gives what's cast from Elude, in percent.
func (r *Ranger) eludeCrit() float64 { return r.value(woodlandStalker, 0) }

// registerWoodlandAdept is Woodland Adept, which hides the character in the middle of a fight. Sly makes
// it ready sooner for the Advantage there is.
func (r *Ranger) registerWoodlandAdept(a *coac.Ability) *core.Spell {
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		if r.has(sly) {
			share := 0.10 * r.spent()
			cooldowns(sim, spell, func(left time.Duration) time.Duration { return time.Duration(float64(left) * (1 - share)) })
		}
		r.enterElude(sim)
	}
	return r.g.RegisterSpell(config)
}

// registerOnslaught is Onslaught: all the Advantage there is, and what Elude allows without hiding.
func (r *Ranger) registerOnslaught(a *coac.Ability) *core.Spell {
	r.onslaught = r.buff("Onslaught", a.ID)
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		r.onslaught.Activate(sim)
		r.gainAdvantage(sim, mostAdvantage)
	}
	return r.g.RegisterSpell(config)
}

// registerGuise is Guise: all the Advantage there is.
func (r *Ranger) registerGuise(a *coac.Ability) *core.Spell {
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { r.gainAdvantage(sim, mostAdvantage) }
	return r.g.RegisterSpell(config)
}
