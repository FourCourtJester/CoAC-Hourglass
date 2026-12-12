package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Crusader: Argent Blade, Scourgebane and Righteous Tempest (AscensionTemplarAbilities.cpp).
type crusader struct {
	scourge *core.Spell
	// argent is the button; echo strikes again for Light's Echo, and hammer in its place.
	argent *core.Spell
	echo   *core.Spell
	hammer *core.Spell
	// When Argent Blade itself would be ready, while Scarlet Hammer has its place.
	argentAt time.Duration
	// argents counts its casts, for Scarlet Secrets.
	argents int

	// dawn is Warrior of Dawn, and dawned how often it has come, to tell a new one from the one a cast uses.
	dawn   *core.Aura
	dawned int
	// scarlet is up while the next Argent Blade is a Scarlet Hammer.
	scarlet *core.Aura
	// hammered is Scarlet Hammer's armor debuff, and marked Divine Strikes'.
	hammered core.AuraArray
	marked   core.AuraArray
	// sure is Legacy of the Silver Hand: Scourgebanes left to surely crit.
	sure *core.Aura

	strong   *core.Aura
	whirling *core.Aura
	rituals  *core.Spell

	championed *core.Aura
	generalled *core.Aura
	// When Scarlet Champion can stack again.
	championAgain time.Duration

	retributed *core.Spell
}

func (t *Templar) registerCrusader() {
	if t.has(divineStrikes) {
		t.marked = t.targetAuras("Divine Strikes", divineStrikesMark, nil)
	}
	if t.has(silverHandLegacy) {
		t.sure = t.g.RegisterAura(core.Aura{
			Label: "Legacy of the Silver Hand", ActionID: core.ActionID{SpellID: silverHandBuff},
			Duration: t.duration(silverHandBuff), MaxStacks: silverHandStrikes,
		})
	}
	t.registerScourgebane()
	if t.has(warriorOfDawn) {
		t.dawn = t.buff("Warrior of Dawn", dawnBuff)
	}
	if t.has(retribution) {
		t.retributed = t.copySpell(retributionHit)
	}
	if t.has(scarletChampion) {
		t.registerChampion()
	}
}

// silverHandStrikes is how many Scourgebanes Legacy of the Silver Hand has surely crit.
const silverHandStrikes = 2

func (t *Templar) resetCrusader() {
	t.argentAt, t.argents, t.dawned, t.championAgain = 0, 0, 0, 0
}

// registerChampion is Scarlet Champion: more Holy damage for each stack, and High General at five.
func (t *Templar) registerChampion() {
	t.championed = t.buff("Scarlet Champion", championBuff)
	holy := &t.g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexHoly]
	each := t.value(championBuff, 0) / 100
	t.championed.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, from, to int32) {
		*holy *= (1 + each*float64(to)) / (1 + each*float64(from))
	}
	t.generalled = t.buff("High General", highGeneral)
}

// champion is a crit bringing Scarlet Champion, once a second.
func (t *Templar) champion(sim *core.Simulation) {
	if t.championed == nil || sim.CurrentTime < t.championAgain {
		return
	}
	t.championAgain = sim.CurrentTime + time.Second
	stack(sim, t.championed)
	if t.championed.GetStacks() >= championMost && !t.generalled.IsActive() {
		t.generalled.Activate(sim)
	}
}

// championMost is how many stacks of Scarlet Champion bring High General.
const championMost = 5

// general says whether the next Chastise is High General's.
func (t *Templar) general() bool { return up(t.generalled) && up(t.championed) }

// spendChampion has a Chastise use High General up, with every stack of Scarlet Champion.
func (t *Templar) spendChampion(sim *core.Simulation) {
	if up(t.generalled) {
		t.generalled.Deactivate(sim)
		t.championed.Deactivate(sim)
	}
}

// registerScourgebane is Scourgebane, which strikes with the main hand for half its weapon's damage besides
// its own. It surely crits the undead.
func (t *Templar) registerScourgebane() {
	if !t.has(argentBlade) && !t.has(scourgebaneTalent) && !t.has(righteousness) {
		return
	}
	a := t.ability(scourgebane)
	rolled := t.rolled(a, 0)
	t.scourge = t.free(strike{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return rolled(sim, spell, target) + a.Value(1)/100*t.mainHand(sim, spell, false)
		},
		crit: func(_ *core.Simulation, target *core.Unit) float64 {
			if up(t.sure) || target.MobType == proto.MobType_MobTypeUndead {
				return 100
			}
			return 0
		},
		each: func(sim *core.Simulation, hit blow) {
			if hit.landed && t.marked != nil {
				stack(sim, t.marked.Get(hit.target))
			}
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			if up(t.sure) {
				t.sure.RemoveStack(sim)
			}
		},
	})
}

// crusade is what a direct hit brings a Crusader.
func (t *Templar) crusade(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit, melee bool, dealt float64) {
	if t.has(scourgebaneTalent) && (a == nil || t.first(a) != argentBlade) && sim.Proc(t.chance(scourgebaneChance), "Scourgebane") {
		t.proc(func() { t.scourge.Cast(sim, target) })
	}
	if melee && t.rolls(sim, warriorOfDawn) {
		t.dawned++
		t.argentAt = 0
		ready(sim, t.argent)
		t.dawn.Activate(sim)
	}
	if melee && t.rolls(sim, retribution) {
		for i := 0; i < retributionStrikes; i++ {
			copyHit(sim, t.retributed, target, dealt*t.value(retribution, 0)/100)
		}
	}
	if crit {
		t.champion(sim)
	}
}

// retributionStrikes is how many more times Retribution strikes.
const retributionStrikes = 2

// registerArgentBlade is Argent Blade, which brings down Scourgebane. While Scarlet Training has it become
// Scarlet Hammer, the button is that spell.
func (t *Templar) registerArgentBlade(a *coac.Ability) *core.Spell {
	s := strike{
		a:    a,
		base: t.weapon(a),
		mult: func(_ *core.Simulation, target *core.Unit) float64 {
			mult := 1.0
			if up(t.dawn) {
				mult += t.value(dawnBuff, 1) / 100
			}
			if on(t.marked, target) {
				mult *= 1 + t.value(divineStrikesMark, 1)/100*stacksOf(t.marked.Get(target))
			}
			return mult
		},
		crit: func(*core.Simulation, *core.Unit) float64 {
			if up(t.dawn) {
				return t.value(dawnBuff, 2)
			}
			return 0
		},
		cost: func() float64 {
			switch {
			case up(t.scarlet):
				return 0
			case up(t.dawn):
				return 1 + t.value(dawnBuff, 0)/100
			}
			return 1
		},
	}
	echoes := s
	echoes.each = func(sim *core.Simulation, hit blow) { t.scourge.Cast(sim, hit.target) }
	t.echo = t.free(echoes)
	s.each = func(sim *core.Simulation, hit blow) {
		t.scourge.Cast(sim, hit.target)
		if id := t.rank(lightsEcho2, lightsEcho1); hit.dealt > 0 && id != 0 && t.rolls(sim, id) {
			t.echo.Cast(sim, hit.target)
		}
	}
	t.registerHammer()

	config := t.hitSpell(a)
	config.ExtraCastCondition = t.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(t.scarlet) {
			t.becomes(sim, target, spell, t.hammer)
			t.scarlet.Deactivate(sim)
			return
		}
		oaths, dawning, dawned := t.chain.GetStacks(), up(t.dawn), t.dawned
		t.strike(sim, target, spell, s, true)
		t.cast(sim, target, a, oaths)
		// A Warrior of Dawn that this very strike brought stays for the next one.
		if dawning && dawned == t.dawned {
			t.dawn.Deactivate(sim)
		}
		if dawning && t.scarlet != nil {
			t.scarlet.Activate(sim)
		}
		t.argents++
		if t.has(scarletSecrets) && t.argents%2 == 0 {
			t.grant(sim, oathRetribution)
		}
		t.silverHand(sim)
	}
	t.argent = t.register(config, s)
	return t.argent
}

// becomes has a button's cast be another spell's.
func (t *Templar) becomes(sim *core.Simulation, target *core.Unit, button, other *core.Spell) {
	button.SpellMetrics[target.UnitIndex].Casts--
	other.Cast(sim, target)
}

// silverHand is Legacy of the Silver Hand: the next Scourgebanes surely crit.
func (t *Templar) silverHand(sim *core.Simulation) {
	if t.sure != nil {
		t.sure.Activate(sim)
		t.sure.SetStacks(sim, silverHandStrikes)
	}
}

// registerHammer is Scarlet Hammer, with the weapon strike Martial Training adds. Its debuff has the
// character's attacks ignore a share of the target's armor. While it has Argent Blade's place, Argent
// Blade's own cooldown waits.
func (t *Templar) registerHammer() {
	if !t.has(scarletTraining) {
		return
	}
	t.hammered = t.targetAuras("Scarlet Hammer", hammerDebuff, func(u *core.Unit, aura *core.Aura) {
		kept := 1 - t.value(hammerDebuff, 0)/100
		aura.OnGain = func(*core.Aura, *core.Simulation) { u.PseudoStats.ArmorMultiplier *= kept }
		aura.OnExpire = func(*core.Aura, *core.Simulation) { u.PseudoStats.ArmorMultiplier /= kept }
	})
	a := t.ability(scarletHammer)
	t.hammer = t.turned(strike{
		a:    a,
		base: t.weapon(a),
		each: func(sim *core.Simulation, hit blow) {
			if hit.landed {
				t.hammered.Get(hit.target).Activate(sim)
			}
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			if t.has(hammerEnergyTalent) {
				t.gainEnergy(sim, t.value(hammerEnergy, 0))
			}
			t.silverHand(sim)
		},
	})
	t.scarlet = t.buff("Scarlet Crusader", scarletCrusader)
	t.scarlet.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		t.argentAt = max(t.argent.CD.ReadyAt(), t.argent.SharedCD.ReadyAt())
		t.readyArgent(sim.CurrentTime)
	})
	t.scarlet.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { t.readyArgent(max(sim.CurrentTime, t.argentAt)) })
}

// readyArgent has Argent Blade's button ready at the time.
func (t *Templar) readyArgent(at time.Duration) {
	t.argent.CD.Set(at)
	t.argent.SharedCD.Set(at)
}

// registerTempest is Righteous Tempest: a strike on everyone near at once and every second, during which the
// character casts nothing else. It counts the Oaths held as it starts, and takes them as it ends.
func (t *Templar) registerTempest(a *coac.Ability) *core.Spell {
	h := t.ability(a.Effect(0).Trigger)
	sworn, struck := 1.0, false
	if t.has(templarRituals) {
		t.rituals = t.around(tempestRituals, 0)
	}
	whirl := t.free(strike{
		a:       h,
		targets: func() int { return h.MaxAffectedTargets },
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(h, t.mainHand(sim, spell, true), tempestPower*t.holyPower(spell))
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return sworn },
		each: func(sim *core.Simulation, hit blow) {
			if hit.dealt > 0 {
				struck = true
				t.spread(sim, hit.target)
			}
		},
		done: func(sim *core.Simulation, target *core.Unit) {
			if struck && t.rituals != nil {
				t.rituals.Cast(sim, target)
			}
			struck = false
		},
	})
	t.whirling = t.g.RegisterAura(core.Aura{Label: "Righteous Tempest", ActionID: a.ActionID(), Duration: length(a)})
	t.whirling.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { t.chain.Deactivate(sim) })

	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	config := t.utility(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		oaths := t.chain.GetStacks()
		sworn = 1 + t.broken(oathLunge, oathCondemn, oathRetribution, oathVindication)
		t.whirling.Activate(sim)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: every, NumTicks: 1 + int(length(a)/every), TickImmediately: true,
			OnAction: func(sim *core.Simulation) { whirl.Cast(sim, target) },
		})
		t.cast(sim, target, a, oaths)
	}
	return t.register(config, strike{a: a})
}

// tempestPower is the share of spell power in each of Righteous Tempest's hits, of every rank.
const tempestPower = 0.30

// spread is Holy Tempest: Condemn goes on to the first enemy near that has none, as it is on the one struck.
func (t *Templar) spread(sim *core.Simulation, from *core.Unit) {
	if !t.has(holyTempest) || !t.condemned_.up(from) {
		return
	}
	for _, u := range t.g.Env.Encounter.TargetUnits {
		if !t.condemned_.up(u) {
			t.condemned_.applyStacks(sim, u, t.condemned_.stacks(from))
			return
		}
	}
}

// registerStrength is Testament of Strength: three Titanstrikes on any target, twice as often and harder.
func (t *Templar) registerStrength(a *coac.Ability) *core.Spell {
	t.strong = t.g.RegisterAura(core.Aura{
		Label: "Testament of Strength", ActionID: a.ActionID(), Duration: length(a), MaxStacks: strengthStrikes,
	})
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		t.strong.Activate(sim)
		t.strong.SetStacks(sim, strengthStrikes)
	}
	return t.g.RegisterSpell(config)
}

// strengthStrikes is how many Titanstrikes Testament of Strength is for.
const strengthStrikes = 3
