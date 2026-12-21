package xoroth

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// demons are the Greater Imp, the Hellfire Imps and the Hellfire Abyssal.
type demons struct {
	// imps is how many Hellfire Imps there are, and guards the Strength they give.
	imps    int
	guards  *core.Aura
	present *core.Aura

	impSwing, impBolt, fiendSwing, fiendBolt *core.Spell

	// The Greater Imp's attacks, and what hastens and strengthens it.
	bigSwing, slap, rush *core.Spell
	impBlast, impPlague  *core.Spell
	guarded              *core.Aura
	impHaste             *core.Aura
	follow               *core.Spell
	ignite               *core.Spell
	// ignites are what the last six swings as a Doomguard add to each tick of their burn, until igniteEnds.
	ignites    []float64
	igniteEnds time.Duration
	// plagueEnds is when the Greater Imp's Unleash Apocalypse ends on each target, and plagueTick what it deals a tick.
	plagueEnds map[*core.Unit]time.Duration
	plagueTick float64
	// impTuned is what Hellfire's tuning makes of all the Greater Imp deals.
	impTuned float64
}

const (
	// demonSwing is how often each of them swings.
	demonSwing = 2 * time.Second
	// slapEvery and rushEvery are the Greater Imp's Burning Slap's and Imp Rush's cooldowns.
	slapEvery = 3 * time.Second
	rushEvery = 30 * time.Second
	// slapLevel is what the server's script leaves of Burning Slap's damage at level 60.
	slapLevel = 0.0267291844060354 + 0.0048541098014737*60 + 0.0001859597762293*60*60
	// The shares of spell power and attack power in its blows.
	slapPower, slapAttack = 0.60, 0.30
	rushPower, rushAttack = 0.25, 0.10
	// mostImps is how many Hellfire Imps Imp Guards counts.
	mostImps = 30
)

func (p *Knight) registerDemons() {
	p.plagueEnds = map[*core.Unit]time.Duration{}
	p.OnReset(func() {
		p.imps, p.ignites, p.igniteEnds = 0, nil, 0
		clear(p.plagueEnds)
	})
	p.impSwing = p.Creature(impSummon, 1, core.SpellSchoolPhysical)
	p.impBolt = p.Creature(firebolt, 1, core.SpellSchoolFire)
	p.fiendSwing = p.Creature(abyssal, 1, core.SpellSchoolPhysical)
	p.fiendBolt = p.Creature(firebolt, 2, core.SpellSchoolFire)
	if p.Has(impGuards) {
		p.guards = p.Grows(p.Buff(impStrength), stats.Strength, p.Value(impStrength, 0))
		p.guards.MaxStacks = mostImps
		p.guards.Duration = core.NeverExpires
	}
	if p.Has(greaterImp) {
		p.registerGreaterImp()
	}
}

// demonRoll is a swing of a Hellfire Imp, or of the Abyssal at abyssalSwing times as much (npc_ascension_xoroth_summon's
// Scale). Neither has attack power or a weapon of its own: a swing is all the character's level and attack power,
// which its weapon rolls from 80% to 120% of.
func (p *Knight) demonRoll(sim *core.Simulation) float64 {
	return (0.25*float64(p.G.Level) + 0.105*p.AP()) * (0.8 + 0.4*sim.RandomFloat("Demon's swing"))
}

// abyssalSwing is how much more the Abyssal's swings deal than an imp's, and abyssalBolt how much more its Firebolts.
const abyssalSwing, abyssalBolt = 3.25, 2.4

// owned is what the character gives its demons' blows (spell_pet_hit_expertise_scalling, 61017, for an owner of Rage):
// its chance to hit, as much over 8 to 17 of it for spells, and over 8 to 26 of it in expertise, each in whole points.
func (p *Knight) owned(magic bool) classkit.Handled {
	hit := p.Stat(stats.MeleeHit) / core.MeleeHitRatingPerHitChance
	if magic {
		return classkit.Handled{Hit: math.Trunc(hit/8*17) / 100}
	}
	return classkit.Handled{Hit: math.Trunc(hit) / 100, Expertise: math.Trunc(hit/8*26) / 400}
}

// beckon brings Hellfire Imps to fight for so long.
func (p *Knight) beckon(sim *core.Simulation, target *core.Unit, n int, long time.Duration) {
	p.count(sim, n)
	classkit.After(sim, long, func(sim *core.Simulation) { p.count(sim, -n) })
	for i := 0; i < n; i++ {
		classkit.Every(sim, demonSwing, int(long/demonSwing), false, func(sim *core.Simulation) {
			landed, _ := p.owned(false).Strike(sim, p.impSwing, target, p.demonRoll(sim))
			if landed {
				p.firebolt(sim, p.impBolt, target, 1)
			}
		})
	}
}

// firebolt is Hellfire Reprimand's Firebolt from a demon's swing that landed, so many times as much. It can't crit.
func (p *Knight) firebolt(sim *core.Simulation, spell *core.Spell, target *core.Unit, times float64) {
	if !p.Has(reprimand) || !p.Rolls(sim, reprimand) {
		return
	}
	bolt := fireboltStrength * p.Stat(stats.Strength) * times
	if classkit.Up(p.present) {
		bolt *= 1 + p.Value(presence, 1)/100
	}
	h := p.owned(true)
	h.Crit = -0.05
	h.Bolt(sim, spell, target, bolt)
}

// fireboltStrength is the share of the character's Strength in an imp's Firebolt, which has no other damage.
const fireboltStrength = 0.40

// count has so many more Hellfire Imps be there, or fewer.
func (p *Knight) count(sim *core.Simulation, n int) {
	p.imps += n
	if p.guards == nil {
		return
	}
	if p.imps <= 0 {
		p.guards.Deactivate(sim)
		return
	}
	p.guards.Activate(sim)
	p.guards.SetStacks(sim, int32(min(p.imps, mostImps)))
}

// crash has a Hellfire Abyssal fight the target, with Firebolts as the imps have.
func (p *Knight) crash(sim *core.Simulation, target *core.Unit) {
	classkit.Every(sim, demonSwing, int(abyssalTime/demonSwing), false, func(sim *core.Simulation) {
		if landed, _ := p.owned(false).Strike(sim, p.fiendSwing, target, abyssalSwing*p.demonRoll(sim)); landed {
			p.firebolt(sim, p.fiendBolt, target, abyssalBolt)
		}
	})
}

const abyssalTime = 15 * time.Second

// registerGreaterImp has the Greater Imp fight beside the character all along.
func (p *Knight) registerGreaterImp() {
	p.bigSwing = p.Creature(greaterImp, 1, core.SpellSchoolPhysical)
	p.slap = p.Creature(impSlap, 1, core.SpellSchoolFire)
	p.rush = p.Creature(impRush, 1, core.SpellSchoolFire)
	p.impBlast = p.Creature(impUnleash, 1, core.SpellSchoolFire)
	p.impPlague = p.Creature(impUnleash, 2, core.SpellSchoolFire)
	p.follow = p.CopyAs(stoked, 1)
	p.ignite = p.Copy(doomBurn)
	p.impTuned = 1
	if p.Spec == SpecHellfire {
		p.impTuned += p.Value(hellfireTuning, 0) / 100
	}
	p.guarded = p.Buff(doom)
	if p.Has(rituals) {
		p.impHaste = p.Buff(ritualHaste)
	}
	p.G.RegisterResetEffect(func(sim *core.Simulation) {
		p.impSwings(sim)
		classkit.Every(sim, slapEvery, 0, true, func(sim *core.Simulation) {
			base := p.Spells.Spell(impSlap)
			p.impFire(sim, p.slap, false, p.G.CurrentTarget, base.ValueAt(base.Effects()[0], p.G.Coac.Level)*slapLevel+slapPower*p.Stat(stats.SpellPower)+slapAttack*p.AP())
		})
		classkit.Every(sim, rushEvery, 0, true, func(sim *core.Simulation) {
			base := p.Spells.Spell(impRush)
			p.impFire(sim, p.rush, true, p.G.CurrentTarget, base.ValueAt(base.Effects()[0], p.G.Coac.Level)+rushPower*p.Stat(stats.SpellPower)+rushAttack*p.AP())
		})
	})
}

// impSwings has the Greater Imp swing, with the character's attack power on top of a creature's own, and again after.
func (p *Knight) impSwings(sim *core.Simulation) {
	every := demonSwing
	if classkit.Up(p.impHaste) {
		every = time.Duration(float64(every) / (1 + p.Value(ritualHaste, 0)/100))
	}
	classkit.After(sim, every, func(sim *core.Simulation) {
		target := p.G.CurrentTarget
		dealt := (classkit.CreatureDamage*(1+0.5*sim.RandomFloat("Greater Imp")) + (classkit.CreatureAttackPower+p.AP())/14) * demonSwing.Seconds()
		dealt *= p.impTuned
		if p.guarded.IsActive() {
			dealt *= 1 + p.Value(doom, 1)/100
		}
		if landed, _ := p.owned(false).Strike(sim, p.bigSwing, target, dealt); landed && p.guarded.IsActive() {
			p.ignited(sim, target, dealt)
		}
		p.impSwings(sim)
	})
}

// impFire is one of the Greater Imp's Fire blows, a spell's if magic and a weapon's if not, with what Hellfire's tuning,
// Pestilence of Apocalypse, Doom and Hellfire Embers give it, and what Partners in Flames gives the character.
func (p *Knight) impFire(sim *core.Simulation, spell *core.Spell, magic bool, target *core.Unit, dealt float64) {
	dealt *= p.impTuned
	if p.emanates(pestApocalypse) {
		if p.Has(impPestilence) {
			dealt *= 1 + lesserFire
		}
	}
	if p.guarded.IsActive() {
		dealt *= 1 + p.Value(doom, 1)/100
	}
	if p.Has(hellfireEmbers) && classkit.Above(sim, emberHealth) {
		dealt *= 1 + p.Value(hellfireEmbers, 0)/100
	}
	var landed bool
	if magic {
		landed, _ = p.owned(true).Bolt(sim, spell, target, dealt)
	} else {
		landed, _ = p.owned(false).Strike(sim, spell, target, dealt)
	}
	if landed && p.partner != nil && p.Rolls(sim, partners) {
		p.partner.Activate(sim)
	}
}

// emberHealth is how much health the target has above which Hellfire Embers adds to the Greater Imp's Fire.
const emberHealth = 0.80

// lesserFire is what the Greater Imp's own Pestilence of Apocalypse adds to its Fire damage.
const lesserFire = 0.10

const (
	// A swing as a Doomguard burns for a share of its damage each tick, for igniteTicks ticks, and the last
	// igniteSwings swings' burns add up.
	igniteTicks  = 4
	igniteEvery  = 1500 * time.Millisecond
	igniteSwings = 6
)

// ignited is the burn that each of a Doomguard's swings leaves.
func (p *Knight) ignited(sim *core.Simulation, target *core.Unit, dealt float64) {
	burning := sim.CurrentTime < p.igniteEnds
	if !burning {
		p.ignites = nil
	}
	p.ignites = append(p.ignites, dealt*p.Spells.Spell(doomBurn).EffectDamageMultiplier[0])
	if len(p.ignites) > igniteSwings {
		p.ignites = p.ignites[1:]
	}
	p.igniteEnds = sim.CurrentTime + igniteTicks*igniteEvery
	if burning {
		return
	}
	var tick func(*core.Simulation)
	tick = func(sim *core.Simulation) {
		if sim.CurrentTime > p.igniteEnds {
			return
		}
		all := 0.0
		for _, each := range p.ignites {
			all += each
		}
		classkit.ResolvedHit(sim, p.ignite, target, all)
		classkit.After(sim, igniteEvery, tick)
	}
	classkit.After(sim, igniteEvery, tick)
}

// impBurns says whether a Fire debuff of the Greater Imp's burns the target.
func (p *Knight) impBurns(target *core.Unit) bool { return p.plagueEnds[target] > 0 }

// registerDoom is Doom: the Greater Imp is a Doomguard for a while.
func (p *Knight) registerDoom(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		if p.guarded != nil {
			p.guarded.Activate(sim)
		}
	})
}

// impFollows is what Skulltaker's hits bring from the Greater Imp: haste for a crit, and half the blow again as a
// Doomguard.
func (p *Knight) impFollows(sim *core.Simulation, hit classkit.Blow) {
	if hit.Crit && p.impHaste != nil {
		p.impHaste.Activate(sim)
	}
	if p.Has(ascended) && classkit.Up(p.guarded) {
		classkit.ResolvedHit(sim, p.follow, hit.Target, hit.Dealt*followShare)
	}
}

// followShare is what a Doomguard's copy of Skulltaker deals of it.
const followShare = 0.50

// impUnleashes is Evil Duo: the Greater Imp unleashes the Apocalypse too.
func (p *Knight) impUnleashes(sim *core.Simulation) {
	if p.bigSwing == nil {
		return
	}
	a := p.Ability(impUnleash)
	p.plagueTick = p.Rolled(a, 1)(sim, p.impPlague, p.G.CurrentTarget)
	roll := p.Rolled(a, 0)
	for _, enemy := range p.Enemies(p.G.CurrentTarget, a.MaxAffectedTargets) {
		p.impFire(sim, p.impBlast, true, enemy, roll(sim, p.impBlast, enemy))
		burning := p.plagueEnds[enemy] > 0
		p.plagueEnds[enemy] = sim.CurrentTime + classkit.Length(a)
		if !burning {
			p.plagueTicks(sim, enemy)
		}
	}
}

// plagueTicks has the Greater Imp's Unleash Apocalypse burn the target every second, until it ends.
func (p *Knight) plagueTicks(sim *core.Simulation, enemy *core.Unit) {
	classkit.After(sim, time.Second, func(sim *core.Simulation) {
		p.impFire(sim, p.impPlague, true, enemy, p.plagueTick)
		if sim.CurrentTime+time.Second <= p.plagueEnds[enemy] {
			p.plagueTicks(sim, enemy)
			return
		}
		p.plagueEnds[enemy] = 0
	})
}

// impPlagues has the Greater Imp's Unleash Apocalypse last its whole time again, for Claws of Hell.
func (p *Knight) impPlagues(sim *core.Simulation) {
	for enemy, ends := range p.plagueEnds {
		if ends > 0 {
			p.plagueEnds[enemy] = sim.CurrentTime + p.Duration(impUnleash)
		}
	}
}
