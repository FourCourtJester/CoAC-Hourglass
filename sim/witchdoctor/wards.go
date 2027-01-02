package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// wards are the Serpent Wards, the Viper Ward and the Mimic Wards. Serpent and Viper Wards use creature
// combat rolls; Mimic Wards cast with their owner as the original caster.
type wards struct {
	bites, burns, blasts *core.Spell
	// frenzy is Berserking, which hastens the wards.
	frenzy *core.Aura
	// placed counts the Serpent Wards the character has put down by hand: a new one takes the old one's place.
	placed int
	// standing are auras of the Serpent Ward and the Viper Ward put down by hand, up while the ward is there, which a
	// rotation can wait for. The game has none.
	standing []*core.Aura
	// mimicked is until when the Mimic Wards are there, and mimics how many.
	mimicked time.Duration
	mimics   int
	copies   map[int]*core.Spell
}

const (
	wardEvery  = 2 * time.Second
	viperEvery = time.Second
	// fireEnemies is how many enemies a Serpent Ward's Voodoo Fire reaches, and massTime how long the wards that
	// spells bring stay.
	fireEnemies = 3
	massTime    = 10 * time.Second
	// sseratusWards is how many Serpent Wards Call of Sseratus brings, and handlerWards how many more Serpent Handler has
	// it bring.
	sseratusWards = 5
	handlerWards  = 2
)

func (p *WitchDoctor) registerWards() {
	p.bites = p.Creature(wardAttack, 1, core.SpellSchoolFire)
	p.burns = p.Creature(voodooFire, 1, core.SpellSchoolFire)
	p.blasts = p.Creature(viperFire, 1, core.SpellSchoolFire)
	if p.Has(berserking) {
		p.frenzy = p.Buff(berserk)
	}
	p.copies = map[int]*core.Spell{}
	p.OnReset(func() { p.placed, p.mimicked, p.mimics = 0, 0, 0 })
}

// fireChance is the chance of Voodoo Fire with a ward's attack.
func (p *WitchDoctor) fireChance() float64 {
	chance := 0.0
	switch p.Rank(fire2, fire1) {
	case fire2:
		chance = 0.40
	case fire1:
		chance = 0.20
	default:
		return 0
	}
	if p.Has(spiritStriker) {
		chance += p.Value(spiritStriker, 0) / 100
	}
	return chance
}

// ward has a ward fight the target until it ends, or until gone says it's been replaced. It attacks as it comes.
func (p *WitchDoctor) ward(sim *core.Simulation, target *core.Unit, every, long time.Duration, gone func() bool, more func(*core.Simulation)) {
	p.Give(sim, p.truth)
	ends := sim.CurrentTime + long
	bite, fire, chance := p.Ability(wardAttack), p.Ability(voodooFire), p.fireChance()
	damage, flames := p.Rolled(bite, 0), p.Rolled(fire, 0)
	var attack func(*core.Simulation)
	attack = func(sim *core.Simulation) {
		if gone != nil && gone() {
			return
		}
		classkit.CreatureHit(sim, p.bites, target, damage(sim, p.bites, target))
		if chance > 0 && sim.RandomFloat("Voodoo Fire") < chance {
			for _, enemy := range p.Enemies(target, fireEnemies) {
				classkit.CreatureHit(sim, p.burns, enemy, flames(sim, p.burns, enemy))
			}
		}
		if more != nil {
			more(sim)
		}
		if next := p.wardPace(every); sim.CurrentTime+next < ends {
			classkit.After(sim, next, attack)
		}
	}
	classkit.After(sim, 0, attack)
}

// wardPace is the time between a ward's attacks, with Berserking.
func (p *WitchDoctor) wardPace(every time.Duration) time.Duration {
	return time.Duration(float64(every) / (1 + p.Value(berserk, 0)/100*classkit.Stacks(p.frenzy)))
}

// stands registers the aura of a ward put down by hand.
func (p *WitchDoctor) stands(id int) *core.Aura {
	up := p.Buff(id)
	p.standing = append(p.standing, up)
	return up
}

// place puts down a ward by hand, in place of the one there, and gives its number.
func (p *WitchDoctor) place(sim *core.Simulation, up *core.Aura) int {
	for _, other := range p.standing {
		other.Deactivate(sim)
	}
	up.Activate(sim)
	p.placed++
	return p.placed
}

// registerWard is Serpent Ward, one at a time.
func (p *WitchDoctor) registerWard(a *coac.Ability) *core.Spell {
	up := p.stands(a.ID)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		mine := p.place(sim, up)
		p.ward(sim, target, wardEvery, classkit.Length(a), func() bool { return p.placed != mine }, nil)
	})
}

// registerSseratus is Call of Sseratus, or the Viper Ward that a talent turns it into.
func (p *WitchDoctor) registerSseratus(a *coac.Ability) *core.Spell {
	if p.Has(viperTalent) {
		return p.registerViper(a)
	}
	n := sseratusWards
	if p.Has(handler) {
		n += handlerWards
	}
	long := p.Duration(sseratusCall)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for i := 0; i < n; i++ {
			p.ward(sim, target, wardEvery, long, nil, nil)
		}
	})
}

// registerViper is Viper Ward on Call of Sseratus' button: it attacks twice as often, and half its attacks or more
// bring a Hexfire Blast.
func (p *WitchDoctor) registerViper(button *coac.Ability) *core.Spell {
	a, blast := p.Ability(viperWard), p.Ability(viperFire)
	damage, up := p.Rolled(blast, 0), p.stands(a.ID)
	spell := p.Use(button, nil, func(sim *core.Simulation, target *core.Unit) {
		mine := p.place(sim, up)
		p.ward(sim, target, viperEvery, classkit.Length(a), func() bool { return p.placed != mine }, func(sim *core.Simulation) {
			if sim.RandomFloat("Hexfire Blast") < viperChance+p.critRating() {
				classkit.CreatureHit(sim, p.blasts, target, damage(sim, p.blasts, target))
			}
		})
	})
	spell.CD.Duration = a.Cooldown()
	return spell
}

// viperChance is the chance of a Hexfire Blast, before the character's crit rating.
const viperChance = 0.50

// critRating is the ranged crit chance that the character's gear has as rating, as a share.
func (p *WitchDoctor) critRating() float64 {
	return p.G.Equipment.Stats()[stats.MeleeCrit] / core.CritRatingPerCritChance / 100
}

// registerMimic is Mimic Ward, whose wards cast some of the character's spells after it.
func (p *WitchDoctor) registerMimic(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.mimics = 1
		for _, talent := range []int{chosenOne, mojoHigh} {
			if p.Has(talent) {
				p.mimics++
			}
		}
		p.mimicked = sim.CurrentTime + classkit.Length(a)
		if p.quickened != nil {
			p.quickened.Duration = classkit.Length(a)
			p.quickened.Activate(sim)
		}
	})
}

// mimicking says whether a Mimic Ward is there.
func (p *WitchDoctor) mimicking(sim *core.Simulation) bool { return sim.CurrentTime < p.mimicked }

// mirror has the Mimic Wards cast the spell too, if they do (AscensionWitchDoctor::Mirror). base is its damage, and
// targets how many enemies it strikes.
func (p *WitchDoctor) mirror(sim *core.Simulation, target *core.Unit, a *coac.Ability, base func(*core.Simulation, *core.Spell, *core.Unit) float64, targets int) {
	if !p.mimicking(sim) {
		return
	}
	spell, mult := p.copies[a.ID], 1.0
	// AscensionWitchDoctorAbilities::OnSpellCalculatedTarget applies Gift to the owner
	// and Mimic Wards, but other scripted damage bonuses only to the player's casts.
	if p.is(a, volley) && p.Has(gift) {
		mult *= 1 + giftEach*p.count()
	}
	// These mirrors are magic or ranged attacks, not the creature's melee swings.
	// Spell::AddUnitTarget and Spell::DoAllEffectOnTarget resolve hit and crit using
	// the original caster; Unit::MeleeSpellHitResult excludes dodge/parry for ranged.
	outcome := spell.OutcomeMagicHitAndCrit
	if a.DmgClass == coac.DmgClassRanged {
		outcome = spell.OutcomeRangedHitAndCritNoBlock
	}
	for i := 0; i < p.mimics; i++ {
		for _, enemy := range p.Enemies(target, targets) {
			spell.SpellMetrics[enemy.UnitIndex].Casts++
			crits := spell.CritMultiplier
			spell.CritMultiplier = p.CritMultiplier(a, enemy, crits)
			spell.CalcAndDealDamage(sim, enemy, base(sim, spell, enemy)*mult, outcome)
			spell.CritMultiplier = crits
		}
	}
}

// mirrored registers the spell for the Mimic Wards. In AscensionWitchDoctorSummons::ActionMirror
// the ward passes its owner's GUID as the original caster. Spell::EffectSchoolDMG applies that
// caster's damage bonuses; the normal owner's spell config applies the data modifiers once.
func (p *WitchDoctor) mirrored(a *coac.Ability) {
	if p.copies[a.ID] == nil {
		config := classkit.Triggered(p.HitSpell(a))
		config.ActionID.Tag = mimicTag
		// Do not treat a ward's triggered copy as a new spell cast by the player.
		config.Flags |= core.SpellFlagNoOnDamageDealt
		p.copies[a.ID] = p.G.RegisterSpell(config)
	}
}

// mimicTag tells the Mimic Wards' casts from the character's.
const mimicTag = 2
