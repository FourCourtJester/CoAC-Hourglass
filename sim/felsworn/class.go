package felsworn

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Felsworn has, and what its casts and hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// Buffs the next cast of some spells uses up, with how many times each has come: one that comes again during the
	// cast stays for the next (Aura::SetScriptValue in the scripts).
	came map[*core.Aura]int
	seen map[*core.Aura]int

	// sure is Annihilation, and spenderCrit the crit chance the cast being made has from Archimonde's Wrath.
	sure        *core.Aura
	spenderCrit float64

	burning core.AuraArray
	preyed  core.AuraArray
	frail   core.AuraArray

	reckons   *core.Aura
	reckoned  *core.Aura
	wracked   *core.Aura
	strides   *core.Aura
	chaotic   *core.Aura
	nextHit   *core.Aura
	bloodied  *core.Aura
	rushes    *classkit.Charges
	torpedoes *core.Spell

	smitten *core.Spell
	waves   *core.Spell
	ground  *classkit.Periodic
}

func (p *Felsworn) registerClass() {
	p.came, p.seen = map[*core.Aura]int{}, map[*core.Aura]int{}
	p.OnReset(func() { clear(p.came); clear(p.seen); p.spenderCrit = 0 })

	if p.Has(annihilation) {
		p.sure = p.Buff(annihilation)
		p.sure.MaxStacks = int32(p.Ability(annihilation).Mods.Apply(coac.SpellModCharges, annihilations))
		p.swingsCrit(p.sure, 100)
	}
	p.burning = p.Debuffs(baneOfFire, nil)
	p.frail = p.Debuffs(baneOfFrailty, nil)
	p.preyed = p.Debuffs(baneOfPower, func(_ *core.Unit, aura *core.Aura) {
		aura.MaxStacks = baneCrits
		p.swingsCrit(aura, p.Value(baneOfPower, 0))
	})
	if p.Has(reckoning) {
		p.reckons = p.Buff(reckoning)
		p.reckoned = p.Raised(p.Buff(reckonedBuff), classkit.AllSchools, p.Value(reckonedBuff, 1))
	}
	if p.Has(felwracked) {
		p.wracked = p.Buff(felwrackCount)
		p.wracked.MaxStacks = felwrackCasts
	}
	if p.Has(felstrider) {
		p.strides = p.flowing(p.Buff(striding), p.Value(striding, 0))
	}
	if p.Has(chaoticTalent) {
		p.chaotic = p.Raised(p.Buff(chaoticBuff), classkit.AllSchools, p.Value(chaoticBuff, 0))
	}
	if p.Has(markOfChaos) {
		p.nextHit = p.Buff(marked)
	}
	p.bloodied = p.flowing(p.Buff(blood), p.Value(blood, 1))
	if id := p.Rank(cruelty2, cruelty1); id != 0 {
		p.G.AddStats(classkit.CritChance(p.against(mobDemon, p.Value(id, 1))))
	}
	if p.Has(elementalBane) {
		p.G.AddStats(classkit.CritChance(p.against(mobElemental, p.Value(elementalBane, 0))))
	}
	p.smitten = p.Copy(smiteAgain)
}

const (
	// annihilations is how many attacks Annihilation makes sure of, and baneCrits how many crits end Bane of Power.
	annihilations = 5
	baneCrits     = 3
	// felwrackCasts is how many casts bring Felwracked's Felfury.
	felwrackCasts = 3
)

// swingsCrit has auto attacks crit pct more often while the aura is up.
func (p *Felsworn) swingsCrit(aura *core.Aura, pct float64) {
	more := func(by float64) {
		for _, swing := range []*core.Spell{p.G.AutoAttacks.MHAuto(), p.G.AutoAttacks.OHAuto()} {
			if swing != nil {
				swing.BonusCritRating += by * core.CritRatingPerCritChance
			}
		}
	}
	aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { more(pct) })
	aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { more(-pct) })
}

// builders are how each spell is registered, by its first rank.
func (p *Felsworn) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		twinSlice:     p.registerTwin,
		smite:         p.registerSmite,
		fireball:      p.registerFireball,
		innerDemon:    p.registerDemon,
		chaosRush:     p.registerRush,
		torpedo:       p.registerRush,
		sunder:        p.registerSunder,
		baneOfFire:    p.registerBane,
		baneOfPower:   p.registerBane,
		baneOfFrailty: p.registerBane,
		blood:         p.registerBlood,
		annihilation:  p.registerAnnihilation,
		reckoning:     p.registerReckoning,

		assault:       p.registerAssault,
		annihilan:     p.registerAnnihilan,
		immolation:    p.registerImmolation,
		felhoof:       p.registerFelhoof,
		furyUnleashed: p.registerUnleashed,
		illidari:      p.registerIllidari,

		ruin:        p.registerRuin,
		felwrath:    p.registerFelwrath,
		baneOfChaos: p.registerChaos,
		infernal:    p.registerInfernalFall,
		sargeras:    p.registerEmbrace,

		carve:         p.registerCarve,
		felrend:       p.registerFelrend,
		demonicWill:   p.registerWill,
		burningHatred: p.registerHatred,
		tyrantsGaze:   p.registerGaze,
		whipcrack:     p.registerWhipcrack,

		// These guard, heal, hinder or burn mana, which raid bosses don't mind or don't have, and Bane of Betrayal
		// counts what its target casts.
		baneOfBetray: p.Nothing, consumeMagic: p.Nothing, cripple: p.Nothing, felbane: p.Nothing, manaburn: p.Nothing,
		whispers: p.Nothing, skull: p.Nothing, guile: p.Nothing, barrier: p.Nothing, betray: p.Nothing,
		felBargain: p.Nothing, manafeed: p.Nothing, enslave: p.Nothing, felbreak: p.Nothing, resolve: p.Nothing,
	}
}

// What the server has for a spell: spender takes Felfury, twin is Twin Slice or Annihilan Strike by any of their
// hits, and impact is a hit of a spender's.
func (p *Felsworn) spender(a *coac.Ability) bool {
	return p.is(a, assault, smite, ruin, felwrath, carve, sunder)
}
func (p *Felsworn) impact(a *coac.Ability) bool {
	return p.is(a, smite, ruin, felwrath, assaultMain, assaultOff, carveHit, sunderHit)
}
func (p *Felsworn) twin(a *coac.Ability) bool {
	return p.is(a, twinSlice, twinMain, twinOff, annihilan, annihilanMain, annihilanOff)
}

// gate is what a spell asks for besides its cost and cooldown.
func (p *Felsworn) gate(a *coac.Ability) core.CanCastCondition {
	switch {
	case p.is(a, illidari):
		return func(*core.Simulation, *core.Unit) bool { return p.inner() }
	case p.is(a, tyrantsGaze):
		return func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase35() }
	}
	return nil
}

// costShare is what the buffs on the character leave of a spell's Energy.
func (p *Felsworn) costShare(a *coac.Ability) float64 {
	switch {
	case p.is(a, fireball) && (classkit.Up(p.reckons) || classkit.Up(p.beam)), p.is(a, ruin) && classkit.Up(p.beam):
		return 0
	case p.is(a, annihilan) && classkit.Up(p.fallen):
		return 1 + p.Value(legionfallen, 0)/100
	}
	return 1
}

// modify is what the buffs on the character leave of a spell's cast time.
func (p *Felsworn) modify(a *coac.Ability, cast *core.Cast) {
	switch {
	case p.is(a, fireball):
		if classkit.Up(p.reckons) || classkit.Up(p.beam) || classkit.Up(p.carved) {
			cast.CastTime = 0
		} else if classkit.Up(p.forging) {
			cast.CastTime = time.Duration(float64(cast.CastTime) * (1 + p.Value(forged, 0)/100))
		}
	case p.is(a, ruin) && (classkit.Up(p.doomed) || classkit.Up(p.beam)):
		cast.CastTime = 0
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by.
func (p *Felsworn) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if a.SchoolMask&classkit.Fire != 0 && classkit.On(p.burning, target) {
		mult *= 1 + baneFire
	}
	if classkit.On(p.exposing, target) {
		mult *= 1 + p.Value(exposed, 0)/100
	}
	if ticks {
		if p.is(a, baneOfChaos) && classkit.On(p.argued, target) {
			mult *= 1 + p.Value(argus, 0)/100*classkit.Stacks(p.argued.Get(target))
		}
		return mult
	}
	if classkit.Up(p.nextHit) && p.Masks(marked, 0, a) {
		mult *= 1 + p.Value(marked, 0)/100
	}
	switch {
	case p.is(a, smite):
		mult *= 1 + p.Value(champion, 0)/100*classkit.Stacks(p.champions)
		if classkit.Up(p.archfury) {
			mult *= 1 + p.Value(archFury, 1)/100
		}
		if p.Has(doomsayer) && classkit.Above(sim, healthy) {
			mult *= 1 + doomsayerDamage
		}
	case p.is(a, fireball):
		if classkit.Up(p.forging) {
			mult *= 1 + p.Value(forged, 1)/100
		}
	case p.is(a, annihilanMain, annihilanOff, sunderHit, sunderGround):
		if classkit.On(p.whirled, target) {
			mult *= 1 + p.Value(whirlingHit, 1)/100
		}
	}
	return mult
}

const (
	// baneFire is what Bane of Fire adds to the Fire damage its target takes.
	baneFire = 0.20
	// healthy is the share of health above which some talents do more, and doomsayerDamage what Doomsayer adds.
	healthy         = 0.75
	doomsayerDamage = 0.25
)

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Felsworn) moreCrit(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if classkit.Up(p.sure) && !derived(a) {
		crit += 100
	}
	if classkit.On(p.preyed, target) {
		crit += p.Value(baneOfPower, 0)
	}
	if a.SchoolMask&classkit.Fire != 0 && classkit.On(p.burning, target) {
		crit += p.Value(baneOfFire, 1)
	}
	if p.impact(a) {
		crit += p.spenderCrit
	}
	switch {
	case p.is(a, annihilanMain, annihilanOff):
		if classkit.Above(sim, healthy) {
			crit += 100
		}
	case p.is(a, smite):
		if classkit.Up(p.archfury) {
			crit += p.Value(archFury, 0)
		}
	case p.is(a, fireball, ruin):
		if p.Has(felCannon) && classkit.Above(sim, healthy) {
			crit += p.Value(felCannon, 0)
		}
		if p.is(a, fireball) && classkit.Up(p.curse) {
			crit += p.Value(cursed, 0)
		}
	}
	return crit
}

// moreCritDamage is Grommash's Folly's: a whole Carve's crits deal more by each of 807427's stacks, all of them for
// a whole channel.
func (p *Felsworn) moreCritDamage(a *coac.Ability, _ *core.Unit) float64 {
	if !p.is(a, carveHit) || !p.Has(folly) {
		return 0
	}
	stacks := p.Ability(follyStacks)
	more := p.Value(follyStacks, 0) / 100 * float64(stacks.StackAmount)
	bonus := 1 + p.CritBonus(a.SchoolMask)
	return ((1+bonus)*(1+more)-1)/bonus - 1
}

// armorLeft is the share of the target's armor that counts against a spell.
func (p *Felsworn) armorLeft(_ *coac.Ability, target *core.Unit) float64 {
	if p.Has(felHaze) && p.bloodied.IsActive() {
		return 0
	}
	if classkit.On(p.frail, target) {
		return 1 - p.Value(baneOfFrailty, 0)/100
	}
	return 1
}

// grant gives a buff that the next cast of a spell uses up.
func (p *Felsworn) grant(sim *core.Simulation, aura *core.Aura) {
	classkit.Stack(sim, aura)
	p.came[aura]++
}

// use has the cast that's done use the buff up, unless it came again during it.
func (p *Felsworn) use(sim *core.Simulation, aura *core.Aura) {
	if classkit.Up(aura) && p.came[aura] == p.seen[aura] {
		aura.Deactivate(sim)
	}
}

// begin keeps what the scripts ask as a cast begins: which buffs were there, and the Energy Archimonde's Wrath reads.
func (p *Felsworn) begin(a *coac.Ability) {
	for aura, times := range p.came {
		p.seen[aura] = times
	}
	p.spenderCrit = 0
	if p.Has(archimonde) && p.spender(a) {
		if button := p.Casts[p.First(a)]; button != nil {
			energy := p.G.CurrentEnergy() + button.CurCast.Cost
			p.spenderCrit = float64(int(energy / 10))
		}
	}
}

// afterCast is what a cast of the character's brings once its hits are dealt (felsworn_casts::OnSpellCast).
func (p *Felsworn) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.spender(a) || a.ID == innerDemon {
		classkit.Stack(sim, p.condition)
		if p.Has(netherStrength) {
			for _, id := range []int{demonicWill, burningHatred} {
				if spell := p.Casts[id]; spell != nil {
					classkit.Sooner(sim, spell, netherCut)
				}
			}
		}
	}
	if p.Has(darkMagician) && p.inner() && p.is(a, ruin, felwrath, sunder) {
		p.restore(sim, p.Value(darkEnergy, 0))
	}
	switch {
	case p.is(a, smite):
		p.use(sim, p.archfury)
		p.use(sim, p.champions)
	case p.is(a, fireball):
		p.use(sim, p.curse)
		p.use(sim, p.carved)
		classkit.Spend(sim, p.forging)
	case p.is(a, ruin):
		p.use(sim, p.doomed)
	case p.is(a, annihilan):
		p.use(sim, p.fallen)
	}
	if !p.is(a, innerDemon, baneOfFire, baneOfPower, baneOfFrailty, baneOfChaos, sunder, chaosRush, torpedo) {
		p.use(sim, p.nextHit)
	}
	if p.is(a, ruin, felwrath) {
		p.ruined(sim)
	}
	if p.wracked != nil && p.is(a, twinSlice, fireball) {
		classkit.Stack(sim, p.wracked)
		if p.wracked.GetStacks() >= felwrackCasts {
			p.wracked.Deactivate(sim)
			p.gain(sim, 1)
		}
	}
}

// netherCut is what Nether Strength takes off the cooldowns.
const netherCut = 500 * time.Millisecond

// registerBane is a Bane, which is worth a Felfury. A target has one at a time.
func (p *Felsworn) registerBane(a *coac.Ability) *core.Spell {
	marks := map[int]core.AuraArray{baneOfFire: p.burning, baneOfPower: p.preyed, baneOfFrailty: p.frail}[a.ID]
	config := p.Utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if classkit.Lands(sim, target, spell, a) {
			p.unbane(sim, target)
			mark := marks.Get(target)
			mark.Activate(sim)
			if mark.MaxStacks > 0 {
				mark.SetStacks(sim, mark.MaxStacks)
			}
			p.gain(sim, 1)
		}
		p.AfterCast(sim, target, a)
	}
	return p.Register(config, classkit.Strike{A: a})
}

// unbane takes the target's Bane off, for another.
func (p *Felsworn) unbane(sim *core.Simulation, target *core.Unit) {
	for _, marks := range []core.AuraArray{p.burning, p.preyed, p.frail} {
		marks.Get(target).Deactivate(sim)
	}
	if p.chaos != nil {
		p.chaos.End(sim, target)
	}
}

// registerSmite is Sargeron Smite, which gives Energy for each hit, and strikes again with Inner Demon.
func (p *Felsworn) registerSmite(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.agile(p.Rolled(a, 0), felbladeSmite, 1), Before: p.begins(a), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		p.restore(sim, p.Value(smiteEnergy, 0))
		if p.inner() {
			classkit.CopyHit(sim, p.smitten, hit.Target, hit.Dealt)
			p.restore(sim, p.Value(smiteEnergy, 0))
		}
	}})
}

// begins is begin for a strike.
func (p *Felsworn) begins(a *coac.Ability) func(*core.Simulation, *core.Unit) {
	return func(*core.Simulation, *core.Unit) { p.begin(a) }
}

// agile adds to the damage the shares of Agility that Felcaked Blades and Felblade (blade, which is the spell's) have
// Twin Slice and Sargeron Smite scale with, so many times.
func (p *Felsworn) agile(base func(*core.Simulation, *core.Spell, *core.Unit) float64, blade, times float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	share := 0.0
	if p.Has(felcaked) {
		share += felcakedAgility
	}
	if p.Has(felblade) {
		share += blade
	}
	if share == 0 {
		return base
	}
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return base(sim, spell, target) + times*share*p.Stat(stats.Agility)
	}
}

// Felblade's shares of Agility, for Fel Fireball, Sargeron Smite and each strike of Twin Slice (felsworn_scaling). Before
// live-2026-12-16 it was 20% for each.
const (
	felcakedAgility  = 0.15
	felbladeFireball = 2.5
	felbladeSmite    = 1.0
	felbladeTwin     = 0.5
)

// registerFireball is Fel Fireball, which is worth a Felfury. It strikes three more with Reckoning, and up to ten
// more after Carve with Hellfire Carver, each for all of its damage.
func (p *Felsworn) registerFireball(a *coac.Ability) *core.Spell {
	base := p.Rolled(a, 0)
	if p.Has(felblade) {
		plain := base
		base = func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return plain(sim, spell, target) + felbladeFireball*p.Stat(stats.Agility)
		}
	}
	return p.Fire(classkit.Strike{
		A: a, Base: base, Before: p.begins(a),
		Targets: func() int {
			switch {
			case classkit.Up(p.carved):
				return 1 + carverEnemies
			case classkit.Up(p.reckons):
				return 1 + reckonedEnemies
			}
			return 1
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed && hit.Target == p.G.CurrentTarget {
				p.gain(sim, 1)
			}
			if hit.Dealt <= 0 {
				return
			}
			if p.inner() && p.Has(apprentice) {
				p.felburn(sim, hit.Target)
			}
			if classkit.Up(p.reckons) {
				classkit.Stack(sim, p.reckoned)
			}
		},
	})
}

const (
	carverEnemies   = 10
	reckonedEnemies = 3
)

// registerRush is Chaos Rush, or Fel Torpedo in its place, for a character that dashes to and fro by its target.
func (p *Felsworn) registerRush(a *coac.Ability) *core.Spell {
	if p.rushes == nil {
		p.rushes = p.NewCharges(rushes, rushRecharge)
	}
	if a.ID == torpedo {
		h := p.Ability(torpedoHit)
		p.torpedoes = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 0 }})
	}
	spell := p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.rushes.Left() > 0 }, func(sim *core.Simulation, target *core.Unit) {
		p.begin(a)
		p.rushes.Use(sim)
		classkit.Stack(sim, p.strides)
		if p.nextHit != nil {
			p.grant(sim, p.nextHit)
		}
		if p.rushed != nil {
			p.rushed.Activate(sim)
		}
		if hoof := p.Casts[felhoof]; hoof != nil && p.Has(reachwalker) {
			classkit.Sooner(sim, hoof, p.Cut(reachCut, 0))
		}
		if a.ID == torpedo {
			p.torpedoes.Cast(sim, target)
			p.gain(sim, 1)
		}
	})
	spell.CD, p.rushes.Spell = p.rushes.Cooldown(p.Kit), spell
	return spell
}

const (
	// rushes are Chaos Rush's charges, each back rushRecharge after the last.
	rushes       = 3
	rushRecharge = 10 * time.Second
)

// registerSunder is Sunder: three blasts sunderWave apart, each of which the enemies it strikes share, and the fire it
// leaves on all of them.
func (p *Felsworn) registerSunder(a *coac.Ability) *core.Spell {
	h := p.Ability(sunderHit)
	p.waves = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 0 },
		Nth: func(int) float64 { return 1 / float64(len(p.G.Env.Encounter.TargetUnits)) }})
	p.ground = p.NewPeriodic(p.Ability(sunderGround)).Triggered()
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.begin(a)
		crit := p.spenderCrit
		p.waves.Cast(sim, target)
		classkit.Every(sim, sunderWave, sunderWaves-1, false, func(sim *core.Simulation) {
			was := p.spenderCrit
			p.spenderCrit = crit
			p.waves.Cast(sim, target)
			p.spenderCrit = was
		})
		for _, t := range p.Enemies(target, 0) {
			p.ground.Apply(sim, t)
		}
		p.explode(sim, target)
	})
}

// Sunder's blasts, one sunderWave after another.
const (
	sunderWaves = 3
	sunderWave  = 300 * time.Millisecond
)

// registerBlood is Blood of Mannoroth: six Felfury, and twice the Energy for a while.
func (p *Felsworn) registerBlood(a *coac.Ability) *core.Spell {
	if p.Has(felHaze) {
		// Auto attacks ignore all armor with it too.
		ignore := func(on bool) {
			for _, swing := range []*core.Spell{p.G.AutoAttacks.MHAuto(), p.G.AutoAttacks.OHAuto()} {
				if swing == nil {
					continue
				}
				if on {
					swing.Flags |= core.SpellFlagIgnoreResists
				} else {
					swing.Flags &^= core.SpellFlagIgnoreResists
				}
			}
		}
		p.bloodied.ApplyOnGain(func(*core.Aura, *core.Simulation) { ignore(true) })
		p.bloodied.ApplyOnExpire(func(*core.Aura, *core.Simulation) { ignore(false) })
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.bloodied.Activate(sim)
		p.gain(sim, mostFury)
	})
}

// registerAnnihilation is Annihilation: the next attacks surely crit.
func (p *Felsworn) registerAnnihilation(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.sure.Activate(sim)
		p.sure.SetStacks(sim, p.sure.MaxStacks)
		if p.Has(trueBlessing) {
			p.grant(sim, p.doomed)
		}
	})
}

func (p *Felsworn) registerReckoning(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.reckons.Activate(sim) })
}

// against is the value if the fight's first enemy is of the type, else nothing.
func (p *Felsworn) against(kind mobType, value float64) float64 {
	if p.G.Env.Encounter.TargetUnits[0].MobType == kind {
		return value
	}
	return 0
}
