package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// cursed is Accursed: claws and fangs in Accursed Form, blood magic out of it, and the Blood Shards that go between.
type cursed struct {
	// form is Accursed Form, and embraced Final Embrace.
	form, embraced *core.Aura
	// gore is Gore Tome's opening, scriptures Sanguine Scripture's end, and longer Hemoturgy, for the next form.
	gore, scriptures, longer *core.Aura
	gales                    *core.Spell

	// shards are the Blood Shards, and launched what each deals.
	shards   *core.Aura
	launched *core.Spell
	// empowered is whether the shard being launched is one of the stronger ones.
	empowered bool

	surging, chasing *core.Aura
	corrupts         core.AuraArray
	relents, ultras  *core.Aura
	reaves           *core.Spell
	ruptures         *core.Spell
	claws, clots     *core.Spell
	hematomas        *core.Spell
	hematoma         core.AuraArray
	maws, bites      *core.Spell
	mawed            *core.Aura
}

const (
	mostShards = 8
	// shardApart is the time between two shards of a Veinburst.
	shardApart = 100 * time.Millisecond
	// strongAP and strongSP are the shares of a stronger Blood Shard.
	strongAP, strongSP = 0.15, 0.35
	// veinBleeds is what a bleeding target multiplies Veinburst by.
	veinBleeds = 1.25
	// hunterChance is Night Hunter's, for Veinburst's cooldown and half of Bloodbolt's Rage.
	hunterChance = 0.40
	// aorticLonger is how much an Aortic Assault adds to the form.
	aorticLonger = 3 * time.Second
	// feastEvery is how often Crimson Feast counts.
	feastEvery = 5 * time.Second
	// ultraCut is what another Ultra Instinct takes off its time.
	ultraCut = time.Second
	// ultraHarder is what each raises the damage of crits by: the server has 3, where the data has 5.
	ultraHarder = 3.0
	hemaEvery   = time.Second
	// mawAP is the share of attack power in both parts of Crimson Maw.
	mawAP = 0.30
)

func (p *Bloodmage) registerCursed() {
	p.OnReset(func() { p.empowered = false })
	if p.Has(accursedTalent) {
		p.registerForm()
	}
	if p.Has(shardTalent) || p.Has(battleweaver) {
		p.shards = p.Buff(shardCount)
		p.shards.MaxStacks, p.shards.Duration = mostShards, core.NeverExpires
		h := p.Ability(shard)
		p.launched = p.Free(classkit.Strike{A: h, Targets: one, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			if p.empowered {
				return h.Roll(sim, 0) + strongAP*p.AP() + strongSP*p.SpellPower(h, spell)
			}
			return h.Roll(sim, 0) + p.Power(h, 0, false, spell)
		}, Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt > 0 && p.Has(everlasting) {
				p.sooner(sim, veinburst, p.Cut(everlastingCut, 0))
				p.sooner(sim, reave, p.Cut(everlastingCut, 1))
			}
		}})
	}
	if p.Has(surge) {
		p.surging = p.Hasted(p.Raised(p.Buff(surge), classkit.Shadow, p.Value(surge, 0)), classkit.SpeedCasts, p.Value(surge, 2))
		p.chasing = p.Raised(p.Buff(chaser), classkit.Physical, p.Value(chaser, 0))
		p.surging.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			if sim.CurrentTime < sim.Duration {
				p.chasing.Activate(sim)
			}
		})
	}
	if p.Has(corrupted) {
		p.corrupts = p.Debuffs(corruption, func(_ *core.Unit, aura *core.Aura) { aura.Duration = core.NeverExpires })
	}
	if p.Has(relentless) {
		p.relents = p.Buff(relented)
	}
	if p.Has(ultra) {
		p.ultras = p.HarderWith(p.Gives(p.Buff(ultraInstinct), classkit.CritChance(p.Value(ultraInstinct, 0))), classkit.AllSchools, ultraHarder)
	}
	if p.Has(cursedBlood) {
		p.ruptures = p.Copy(cursedRupture)
	}
	p.reaves = p.Copy(reaveBleed)
	p.registerMaw()
}

// registerForm is Accursed Form's aura, and what starts and ends with it.
func (p *Bloodmage) registerForm() {
	p.form = p.GivesNow(p.Buff(accursed), func() stats.Stats {
		return stats.Stats{stats.AttackPower: p.Value(accursedPower, 1) / 100 * p.Stat(stats.Agility)}
	})
	if p.Has(hemoburst) {
		p.longer = p.Buff(hemoturgy)
	}
	if p.Has(goreTome) {
		p.gore = p.Buff(goreWindow)
	}
	if p.Has(scripture) {
		p.scriptures = p.Hasted(p.Buff(scriptured), classkit.SpeedCasts, p.Value(scriptured, 1))
	}
	if p.Has(hunted) {
		h := p.Ability(bloodgale)
		p.gales = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	}
	p.form.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		if sim.CurrentTime >= sim.Duration {
			return
		}
		// The cooldown starts as the form ends.
		if button := p.Casts[accursed]; button != nil {
			button.CD.Set(sim.CurrentTime + button.CD.Duration)
		}
		if p.scriptures != nil {
			p.scriptures.Activate(sim)
		}
		if p.gales != nil {
			classkit.After(sim, 0, func(sim *core.Simulation) { p.gales.Cast(sim, p.G.CurrentTarget) })
		}
	})
}

// registerAccursed is Accursed Form, longer for each Hemoturgy.
func (p *Bloodmage) registerAccursed(a *coac.Ability) *core.Spell {
	turn := 0
	p.OnReset(func() { turn = 0 })
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.mortalNow() }, func(sim *core.Simulation, _ *core.Unit) {
		p.form.Duration = classkit.Length(a) + time.Duration(classkit.Stacks(p.longer))*millis(p.Value(hemoturgy, 0))
		if classkit.Up(p.longer) {
			p.longer.Deactivate(sim)
		}
		p.form.Activate(sim)
		if p.gore != nil {
			p.gore.Activate(sim)
		}
		if classkit.Up(p.surging) {
			p.surging.Deactivate(sim)
		}
		turn++
		mine := turn
		if p.Has(crimsonFeast) {
			var feast func(*core.Simulation)
			feast = func(sim *core.Simulation) {
				if turn == mine && classkit.Up(p.form) {
					p.sooner(sim, surge, p.Cut(feastCut, 0))
					classkit.After(sim, feastEvery, feast)
				}
			}
			classkit.After(sim, feastEvery, feast)
		}
	})
}

// fiercer is what the moment multiplies a direct spell of the other specs by.
func (p *Bloodmage) fiercer(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	mult := 1.0
	low := !classkit.Above(sim, dying)
	if p.Has(terrorizer) && low && p.is(a, veinburst, bloodfang, crimsonMaw, clawSweep) {
		mult *= 1 + p.Value(terrorizer, 0)/100
	}
	switch {
	case p.is(a, veinburst) && p.bleeding(target):
		mult *= veinBleeds
	case p.is(a, clotHit) && p.bleeding(target):
		mult *= 1 + p.Value(clotting, 1)/100
	case p.is(a, hematoma):
		mult *= 1 + p.Value(hematoma, 1)/100*classkit.Stacks(p.hematoma.Get(target))
	case p.is(a, bloodfang, clawSweep, crimsonMaw) && p.Has(appetite) && isPrey(target):
		mult *= 1 + p.Value(appetite, 0)/100
	}
	return mult
}

// gains gives the character so many Blood Shards.
func (p *Bloodmage) gains(sim *core.Simulation, n int) {
	if p.shards == nil {
		return
	}
	p.shards.Activate(sim)
	p.shards.SetStacks(sim, int32(min(mostShards, int(classkit.Stacks(p.shards))+n)))
}

// launches sends up to so many of the character's Blood Shards at the target, one after the other.
func (p *Bloodmage) launches(sim *core.Simulation, target *core.Unit, n int, strong bool) {
	have := int(classkit.Stacks(p.shards))
	n = min(n, have)
	if n == 0 {
		return
	}
	if have == n {
		p.shards.Deactivate(sim)
	} else {
		p.shards.SetStacks(sim, int32(have-n))
	}
	classkit.Every(sim, shardApart, n, true, func(sim *core.Simulation) {
		p.empowered = strong
		p.launched.Cast(sim, target)
		p.empowered = false
	})
}

// registerReave is Reave: the same again as Shadow damage from behind, on a bleeding target and on a dying one.
func (p *Bloodmage) registerReave(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, true), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		again := 1
		if p.bleeding(hit.Target) {
			again++
		}
		if !classkit.Above(sim, dying) {
			again++
		}
		for i := 0; i < again; i++ {
			p.copies(sim, p.reaves, hit.Target, hit.Dealt)
			if p.Has(shardTalent) {
				p.gains(sim, 1)
			}
		}
	}})
}

// registerVeinburst is Veinburst, which sends every Blood Shard after it.
func (p *Bloodmage) registerVeinburst(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.enrage(sim, p.Value(veinRage, 0))
		}
		if hit.Dealt > 0 && p.shards != nil {
			p.launches(sim, hit.Target, mostShards, false)
		}
	}, Done: func(sim *core.Simulation, _ *core.Unit) {
		if p.Has(nightHunter) && sim.RandomFloat("Night Hunter") < hunterChance {
			classkit.Ready(sim, p.Casts[veinburst])
		}
	}})
}

// registerAortic is Aortic Assault: a strike every half second on every enemy near, and Clotting as it ends. The form
// lasts longer for it.
func (p *Bloodmage) registerAortic(a *coac.Ability) *core.Spell {
	h, c := p.Ability(aorticHit), p.Ability(clotHit)
	p.claws = p.Free(classkit.Strike{A: h, Targets: func() int { return h.MaxAffectedTargets }, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		if p.Has(inhumane) {
			p.launches(sim, hit.Target, 1, true)
		}
		if classkit.Up(p.relents) && p.torments.Spell != nil && p.torments.Up(hit.Target) {
			p.torments.Extend(sim, hit.Target, millis(p.Value(relentLonger, 0)))
		}
	}})
	if p.Has(clotting) {
		p.clots = p.Free(classkit.Strike{A: c, Base: p.Rolled(c, 0), Targets: all})
	}
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if classkit.Up(p.form) {
			classkit.Lengthen(sim, p.form, aorticLonger, 0)
		}
		stacks := classkit.Stacks(p.relents)
		long := time.Duration(float64(classkit.Length(a)) * (1 + p.Value(relented, 1)/100*stacks))
		pace := time.Duration(float64(every) * (1 + p.Value(relented, 0)/100*stacks))
		classkit.Every(sim, pace, int(long/pace), false, func(sim *core.Simulation) { p.claws.Cast(sim, target) })
		if p.clots != nil {
			classkit.After(sim, long, func(sim *core.Simulation) { p.clots.Cast(sim, target) })
		}
	})
}

// registerSurge is Bloodsurge, which Bloodchaser follows.
func (p *Bloodmage) registerSurge(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.surging.Activate(sim) })
}

// registerHemoburst is Hemoburst, for a longer form.
func (p *Bloodmage) registerHemoburst(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			classkit.Stack(sim, p.longer)
		}
	}})
}

// registerBloodfang is Bloodfang Bite, or Crimson Maw on its button in Final Embrace.
func (p *Bloodmage) registerBloodfang(a *coac.Ability) *core.Spell {
	button := p.Fire(classkit.Strike{A: a, Base: p.dodgy(p.Rolled(a, 0)), Targets: one, Each: p.fangs})
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if classkit.Up(p.embraced) {
			classkit.Becomes(sim, target, button, p.maws)
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// fangs is what a Bloodfang Bite brings besides its damage.
func (p *Bloodmage) fangs(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && classkit.Up(p.chasing) {
		p.launches(sim, hit.Target, 1, true)
	}
}

// registerMaw is Crimson Maw: a charge, a bite, and more damage from the character for a while.
func (p *Bloodmage) registerMaw() {
	if !p.Has(embrace) {
		return
	}
	p.embraced = p.Buff(embrace)
	p.mawed = p.Raised(p.Buff(mawCurse), classkit.AllSchools, p.Value(mawCurse, 0))
	b, m := p.Ability(mawBite), p.Ability(crimsonMaw)
	p.bites = p.Free(classkit.Strike{A: b, Targets: one, Base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
		return b.Roll(sim, 0) + mawAP*p.AP()
	}})
	p.maws = p.Turned(classkit.Strike{A: m, Targets: one, Base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
		return m.Roll(sim, 0) + mawAP*p.AP()
	}, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.bites.Cast(sim, hit.Target)
			p.mawed.Activate(sim)
		}
	}})
	h := p.Ability(hematoma)
	p.hematoma = p.Debuffs(hematoma, nil)
	p.hematomas = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: all, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			classkit.Stack(sim, p.hematoma.Get(hit.Target))
		}
	}})
}

// registerEmbrace is Final Embrace, which curses every enemy near each second.
func (p *Bloodmage) registerEmbrace(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.mortalNow() }, func(sim *core.Simulation, target *core.Unit) {
		p.embraced.Activate(sim)
		classkit.Every(sim, hemaEvery, int(classkit.Length(a)/hemaEvery), false, func(sim *core.Simulation) { p.hematomas.Cast(sim, target) })
	})
}

// savaged is what Accursed's talents bring for a cast.
func (p *Bloodmage) savaged(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	if p.Has(battleweaver) && (a.CasterAuraSpell == cursedAtoms || a.CasterAuraSpell == cursedAtoms2) && p.Rolls(sim, battleweaver) {
		p.gains(sim, 1)
	}
	if p.is(a, bloodfang) && p.Has(fangOver) && p.Rolls(sim, fangOver) {
		classkit.Ready(sim, p.Casts[reave])
	}
	if p.is(a, bloodbolt) && p.Has(nightHunter) && sim.RandomFloat("Night Hunter") < hunterChance {
		p.enrage(sim, float64(a.ManaCost)*p.costShare(a)/2)
	}
}

// sharper is Ultra Instinct, from a direct crit of an ability's: each makes it stronger and a second shorter.
func (p *Bloodmage) sharper(sim *core.Simulation) {
	if !classkit.Up(p.ultras) {
		classkit.Stack(sim, p.ultras)
		return
	}
	left := p.ultras.RemainingDuration(sim) - ultraCut
	if left <= 0 {
		p.ultras.Deactivate(sim)
		return
	}
	p.ultras.AddStack(sim)
	p.ultras.UpdateExpires(sim.CurrentTime + left)
}
