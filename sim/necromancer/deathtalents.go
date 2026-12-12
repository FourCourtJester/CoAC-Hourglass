package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Death's talents that answer commands, damage over time and the minions' damage, and Mutation and Infest.

const (
	// bileEach is what a Gargoyle's bile deals more for each disease on the enemy.
	bileEach = 0.5
	// putricideMost is how many enemies Putricide's Formula blasts.
	putricideMost = 3
)

// plagues are the auras and shares that Death's talents put on the enemies and the minions.
type plagues struct {
	expunged core.AuraArray
	// expunges is what each stack of Expunge has each disease deal more, by each of its effects: they multiply.
	expunges map[*core.Spell][]float64
	rotting  *core.Aura
	mutated  *core.Aura
	// freshTicks are how each disease ticks when Mutation isn't up.
	freshTicks map[*core.Spell]ticking
	// mutates are the diseases that Mutation has tick faster, and by what share of the time.
	mutates  map[*core.Spell]float64
	minionOf map[*core.Unit]*minion
	// creeping is Creeping Crypt's crit chance.
	creeping float64
	// virulent is what Virulency brings besides.
	virulent []func(*core.Simulation, *core.Unit)
}

// whenVirulent has do run as Virulency refreshes the diseases on an enemy.
func (d *Death) whenVirulent(do func(*core.Simulation, *core.Unit)) {
	d.virulent = append(d.virulent, do)
}

// ticking is how often and how many times a disease ticks.
type ticking struct {
	period time.Duration
	count  int32
}

func (d *Death) registerTalents() {
	d.minionOf = map[*core.Unit]*minion{}
	for _, m := range d.minions.all {
		d.minionOf[&m.Unit] = m
	}
	d.registerExpunge()
	d.registerRottingFlesh()
	d.registerCryptExplosion()
	d.registerMutation()
	d.registerInfest()
	d.registerParasites()
	d.registerCommander()
	d.registerRotlings()
	d.registerFiend()
	d.registerCuts()
	if d.has(creepingCrypt) {
		_, spells := coac.SimData()
		d.creeping = d.g.AbilityOf(spells.Spell(creepingCrypt)).Value(0) / 100
	}
	if id := d.rankOf(putricide2, putricide1); id != 0 {
		odds := d.chanceOf(id)
		d.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
			if sim.Proc(odds, "Putricide's Formula") {
				m.derived(putricideHit, putricideMost).Cast(sim, h.target)
			}
		})
	}
}

// registerExpunge is Expunge: a Command on a diseased enemy has it take 10% more from the diseases for 10 sec, twice, or
// three times with Touch of Death. Expediting Death has it take 5% more from Plague of Undeath for each, on top.
func (d *Death) registerExpunge() {
	if !d.has(expungeTalent) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(expungeDebuff)
	a := d.g.AbilityOf(s)
	d.expunges = map[*core.Spell][]float64{}
	for _, disease := range d.diseases {
		data := spells.Spell(int(disease.ActionID.SpellID))
		for _, e := range s.Effects()[:2] {
			if data.Affects(familyNecromancer, e.ClassMask) {
				d.expunges[disease] = append(d.expunges[disease], a.Value(e.Index)/100)
			}
		}
	}
	d.expunged = d.g.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label: "Expunge", ActionID: core.ActionID{SpellID: expungeDebuff},
			Duration:  time.Duration(s.DurationMs()) * time.Millisecond,
			MaxStacks: int32(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(s.StackAmount))),
		})
	})
	d.whenCommanded(func(sim *core.Simulation, target *core.Unit) {
		if d.diseasesOn(target) > 0 {
			stack(sim, d.expunged.Get(target))
		}
	})
}

// registerRottingFlesh is Rotting Flesh: each Crypt Plague has the minions deal 2% more for 5 sec, up to ten times.
func (d *Death) registerRottingFlesh() {
	if !d.has(rottingFlesh) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(rottingFleshBuff)
	a := d.g.AbilityOf(s)
	each := a.Value(0) / 100
	lasts := time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(max(0, s.DurationMs())))) * time.Millisecond
	d.rotting = d.minions.armyBuff(rottingFleshBuff, "Rotting Flesh", lasts, int32(s.StackAmount),
		func(b *boons, stacks float64) { b.damage *= 1 + each*stacks })
}

// registerCryptExplosion is Crypt Explosion: a Command puts Crypt Plague on three enemies, its target among them.
func (d *Death) registerCryptExplosion() {
	if !d.has(cryptExplosion) {
		return
	}
	_, spells := coac.SimData()
	most := max(1, spells.Spell(cryptExplosionHit).MaxAffectedTargets)
	d.whenCommanded(func(sim *core.Simulation, target *core.Unit) {
		for _, enemy := range among(sim, target, most) {
			d.addPlague(sim, enemy, 1)
		}
	})
}

// registerMutation is Mutation: for 15 sec, the diseases put on an enemy tick twice as fast, for as long as they last.
func (d *Death) registerMutation() {
	if !d.knows(mutation) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(mutation)
	a := d.g.AbilityOf(s)
	d.freshTicks, d.mutates = map[*core.Spell]ticking{}, map[*core.Spell]float64{}
	for _, disease := range d.diseases {
		dot := disease.Dot(d.g.CurrentTarget)
		d.freshTicks[disease] = ticking{dot.TickLength, dot.NumberOfTicks}
		if spells.Spell(int(disease.ActionID.SpellID)).Affects(familyNecromancer, a.Effect(0).ClassMask) {
			d.mutates[disease] = 1 + a.Value(0)/100
		}
	}
	d.mutated = d.g.RegisterAura(core.Aura{
		Label: "Mutation", ActionID: a.ActionID(), Duration: time.Duration(s.DurationMs()) * time.Millisecond,
	})
	config := d.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { d.mutated.Activate(sim) }
	d.g.RegisterSpell(config)
}

// pace sets how fast a disease that is about to be put on the target ticks there.
func (d *Death) pace(disease *core.Spell, target *core.Unit) {
	fresh, ok := d.freshTicks[disease]
	if !ok {
		return
	}
	dot := disease.Dot(target)
	dot.TickLength, dot.NumberOfTicks = fresh.period, fresh.count
	if share := d.mutates[disease]; share > 0 && d.mutated.IsActive() {
		dot.TickLength = time.Duration(float64(fresh.period) * share)
		dot.NumberOfTicks = int32(float64(fresh.count) / share)
	}
}

// registerInfest is Infest, which Virulency's button turns into: the diseases it refreshed go on another enemy too, two with
// Creeping Plagues.
func (d *Death) registerInfest() {
	_, spells := coac.SimData()
	s := spells.Spell(infest)
	if s == nil || spells.Spell(infestation) == nil || d.spellOf(virulency) == nil || len(d.g.Env.Encounter.TargetUnits) < 2 {
		return
	}
	charges := int32(1)
	if d.has(creepingPlagues) {
		charges++
	}
	var from *core.Unit
	ready := d.g.RegisterAura(core.Aura{
		Label: "Infestation", ActionID: core.ActionID{SpellID: infestation},
		Duration: time.Duration(spells.Spell(infestation).DurationMs()) * time.Millisecond, MaxStacks: charges,
	})
	d.whenVirulent(func(sim *core.Simulation, target *core.Unit) {
		from = target
		ready.Activate(sim)
		ready.SetStacks(sim, charges)
	})
	// next is an enemy that has none of the diseases.
	next := func() *core.Unit {
		for _, enemy := range d.g.Env.Encounter.TargetUnits {
			if d.diseasesOn(enemy) == 0 {
				return enemy
			}
		}
		return nil
	}
	config := d.g.SpellConfig(d.g.AbilityOf(s))
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return ready.IsActive() && next() != nil }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		d.spread(sim, from, next())
		ready.RemoveStack(sim)
		if ready.GetStacks() == 0 {
			ready.Deactivate(sim)
		}
	}
	d.g.RegisterSpell(config)
}

// spread puts the diseases on one enemy on another, as strong and for as long. They tick as new ones do.
func (d *Death) spread(sim *core.Simulation, from, to *core.Unit) {
	for _, disease := range d.diseases {
		source := disease.Dot(from)
		if !source.IsActive() {
			continue
		}
		copied := disease.Dot(to)
		d.pace(disease, to)
		copied.Apply(sim)
		copied.SnapshotBaseDamage, copied.SnapshotCritChance = source.SnapshotBaseDamage, source.SnapshotCritChance
		copied.SnapshotAttackerMultiplier = source.SnapshotAttackerMultiplier
		copied.UpdateExpires(source.ExpiresAt())
		if copied.MaxStacks > 0 {
			copied.SetStacks(sim, source.GetStacks())
		}
	}
}

// registerParasites is Parasite Plague: the Necromancer's damage has a 5% chance to put Parasites on the enemy for 8 sec, and
// the minions' hits on it deal 15% of their damage again as Plague damage, which nothing raises.
func (d *Death) registerParasites() {
	if !d.has(parasitePlague) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(parasites)
	odds, share := d.chanceOf(parasitePlague), d.g.AbilityOf(spells.Spell(parasitesShare)).Value(0)/100
	debuffs := d.g.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label: "Parasites", ActionID: core.ActionID{SpellID: parasites}, Duration: time.Duration(s.DurationMs()) * time.Millisecond,
		})
	})
	d.whenHit(func(sim *core.Simulation, h hit) {
		if sim.Proc(odds, "Parasite Plague") {
			debuffs.Get(h.target).Activate(sim)
		}
	})
	d.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
		if debuffs.Get(h.target).IsActive() {
			m.copy(sim, parasitesHit, h.target, h.damage*share)
		}
	})
}

// registerCommander is Death Commander: periodic damage has a 10% chance to give 20% spell haste for 8 sec, which the minions
// take as they do all of the Necromancer's.
func (d *Death) registerCommander() {
	if !d.has(deathCommander) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(deathCommanderUp)
	odds := d.chanceOf(deathCommander)
	haste := d.haste(deathCommanderUp, "Death Commander", time.Duration(s.DurationMs())*time.Millisecond, 1, d.g.AbilityOf(s).Value(0), 0)
	d.whenHit(func(sim *core.Simulation, h hit) {
		if h.periodic && sim.Proc(odds, "Death Commander") {
			haste.Activate(sim)
			haste.SetStacks(sim, 1)
		}
	})
}

// registerRotlings are the Rotlings and zombies that damage over time and Crypt Swarm bring: Muck Summoner's two, Unholy
// Erosion's Lesser Zombie, and Wormfood's one after a full channel.
func (d *Death) registerRotlings() {
	if d.has(muckSummoner) {
		odds := d.chanceOf(muckSummoner)
		var count int
		for _, sm := range d.minions.known {
			if sm.cast == muckRotlings {
				count = d.minions.count(sm)
			}
		}
		d.whenHit(func(sim *core.Simulation, h hit) {
			if h.periodic && sim.Proc(odds, "Muck Summoner") {
				d.minions.raise(sim, muckRotlings, count, 0)
			}
		})
	}
	if d.has(unholyErosion) {
		odds := d.chanceOf(unholyErosion)
		d.whenHit(func(sim *core.Simulation, h hit) {
			if h.periodic && sim.Proc(odds, "Unholy Erosion") {
				d.minions.raise(sim, erosionZombies, 1, 0)
			}
		})
	}
	if d.has(wormfood) {
		d.whenChanneled(func(sim *core.Simulation, _ *core.Unit) { d.minions.raise(sim, wormfoodRotling, 1, 0) })
	}
}

// registerFiend is Fiend's crit damage: Lichfrost's crits deal 30% more on a diseased enemy. Its damage is in factor.
func (d *Death) registerFiend() {
	if !d.has(fiend) || d.lichfrost == nil {
		return
	}
	_, spells := coac.SimData()
	more := d.g.AbilityOf(spells.Spell(fiend)).Value(0) / 100
	apply := d.lichfrost.ApplyEffects
	d.lichfrost.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if d.diseasesOn(target) == 0 {
			apply(sim, target, spell)
			return
		}
		was := spell.CritMultiplier
		spell.CritMultiplier = 1 + (was-1)*(1+more)
		apply(sim, target, spell)
		spell.CritMultiplier = was
	}
}

// registerCuts are the cooldowns that the talents have end sooner: Virulency's a second with each of the minions' hits
// (Pandemic), and Unholy Frenzy's with each Command (Fleshcrafting).
func (d *Death) registerCuts() {
	if d.has(pandemic) {
		by, spell := d.milliseconds(pandemicSooner, 0), d.spellOf(virulency)
		d.whenMinionHits(func(sim *core.Simulation, _ *minion, _ hit) { sooner(sim, spell, by) })
	}
	if d.has(fleshcrafting) {
		by, spell := d.milliseconds(fleshcraftSooner, 0), d.spellOf(unholyFrenzy)
		d.whenCommanded(func(sim *core.Simulation, _ *core.Unit) { sooner(sim, spell, by) })
	}
}

// minionFactor is the server's damage factor for a minion's spell: Damnation's on an enemy below 35% health, and a Gargoyle's
// bile for each disease.
func (d *Death) minionFactor(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) float64 {
	factor := 1.0
	if d.damnation > 0 && spell.SpellSchool.Matches(core.SpellSchoolShadow) && sim.IsExecutePhase35() {
		factor *= (1 + 2*d.damnation) / (1 + d.damnation)
	}
	if spell.ActionID.SpellID == gargoyleBile {
		factor *= 1 + bileEach*float64(d.diseasesOn(result.Target))
	}
	return factor
}
