package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// What the server's Necromancer scripts answer (AscensionNecromancerEvents.cpp and AscensionNecromancerAbilities.cpp): the
// Necromancer's casts and damage, and their minions' damage. A talent adds its answer with one of the when functions.

// hit is damage that the Necromancer or a minion dealt.
type hit struct {
	spell  *core.Spell
	target *core.Unit
	damage float64
	crit   bool
	// periodic is damage over time, and what the server counts as it: the hits of Crypt Swarm, Blight and Ice Barrage.
	periodic bool
	// dot is damage over time alone.
	dot bool
	// swing is a melee auto attack.
	swing bool
}

// periodicHits are the direct hits that the server's scripts count as periodic.
var periodicHits = map[int32]bool{cryptSwarmHit: true, blightTick: true, iceBarrageTick: true}

// answers are what the talents do on each event.
type answers struct {
	// commands are for each Command spell, and animates for those and each Animate.
	commands []func(*core.Simulation, *core.Unit)
	animates []func(*core.Simulation)
	// casts are for any of the Necromancer's spells.
	casts []func(*core.Simulation)
	// hits are for the Necromancer's own damage, and minionHits for their minions'.
	hits       []func(*core.Simulation, hit)
	minionHits []func(*core.Simulation, *minion, hit)
	// derived are the spells that the answers deal damage with, which nothing answers.
	derived map[*core.Spell]bool
	// answering is whether an event is being answered: the damage dealt meanwhile starts no other.
	answering bool
	// readied are the buffs that the next cast of a spell uses up.
	readied []*readyBuff
}

func (n *necro) whenCommanded(do func(*core.Simulation, *core.Unit)) {
	n.commands = append(n.commands, do)
}

func (n *necro) whenAnimated(do func(*core.Simulation)) { n.animates = append(n.animates, do) }

func (n *necro) whenCast(do func(*core.Simulation)) { n.casts = append(n.casts, do) }

func (n *necro) whenHit(do func(*core.Simulation, hit)) { n.hits = append(n.hits, do) }

func (n *necro) whenMinionHits(do func(*core.Simulation, *minion, hit)) {
	n.minionHits = append(n.minionHits, do)
}

// derive marks a spell that an answer deals damage with.
func (n *necro) derive(spell *core.Spell) *core.Spell {
	if n.derived == nil {
		n.derived = map[*core.Spell]bool{}
	}
	n.derived[spell] = true
	return spell
}

// answer runs the answers to an event, unless it came from one.
func (n *necro) answer(run func()) {
	if n.answering {
		return
	}
	n.answering = true
	run()
	n.answering = false
}

// dealt is the hit of a result, false for one that nothing answers.
func (n *necro) dealt(spell *core.Spell, result *core.SpellResult, dot bool) (hit, bool) {
	if !result.Landed() || result.Damage <= 0 || n.derived[spell] {
		return hit{}, false
	}
	return hit{
		spell: spell, target: result.Target, damage: result.Damage, crit: result.DidCrit(),
		periodic: dot || periodicHits[spell.ActionID.SpellID], dot: dot,
		swing: spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit),
	}, true
}

// Family masks of the Necromancer's spells (AscensionNecromancer.h).
func isCommand(s *coac.Spell) bool { return s.SpellFamilyFlags[2]&0x1000000 != 0 }
func isRaise(s *coac.Spell) bool   { return s.SpellFamilyFlags[2]&0x2 != 0 }

// summoning is a spell that puts up minions itself (SPELL_EFFECT_SUMMON).
func summoning(s *coac.Spell) bool {
	for _, e := range s.Effects() {
		if e.Type == effectSummon {
			return true
		}
	}
	return false
}

const effectSummon = 28

// necromancerFamily is the class's SpellFamilyName.
const necromancerFamily = 29

// animates is Animate: Skeletal Archer or Animate: Zombies, which raise minions and are Animates all the same.
func animates(s *coac.Spell) bool {
	_, spells := coac.SimData()
	first := spells.FirstRank(s.ID)
	return first == animateArchers || first == animateZombies
}

// listen has the answers run. The spec calls it once its spells are registered.
func (n *necro) listen() {
	_, spells := coac.SimData()
	n.g.RegisterResetEffect(func(*core.Simulation) { n.answering = false })
	own := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, dot bool) {
		h, ok := n.dealt(spell, result, dot)
		if !ok {
			return
		}
		n.answer(func() {
			for _, do := range n.hits {
				do(sim, h)
			}
		})
	}
	core.MakePermanent(n.g.RegisterAura(core.Aura{
		Label: "Necromancer Events",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			own(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			own(sim, spell, result, true)
		},
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if !spell.Flags.Matches(core.SpellFlagAPL) {
				return
			}
			s := spells.Spell(int(spell.ActionID.SpellID))
			if s == nil || s.SpellFamilyName != familyNecromancer {
				return
			}
			n.casted(sim, spell, s)
		},
	}))
}

// casted runs the answers to a cast, in the server's order: the buffs it uses up go first, so that those it brings stay.
func (n *necro) casted(sim *core.Simulation, spell *core.Spell, s *coac.Spell) {
	for _, buff := range n.readied {
		buff.use(sim, spell)
	}
	for _, do := range n.casts {
		do(sim)
	}
	if s.ID == graveMarch {
		// The minions' order to attack rolls what any cast does, and is no Command.
		return
	}
	command := isCommand(s)
	if command {
		for _, do := range n.commands {
			do(sim, n.g.CurrentTarget)
		}
	}
	// Commands, and the class's summons that aren't Raises, with the Animates of Skeletal Archers and of Zombies.
	if command || s.SpellFamilyName == necromancerFamily && (summoning(s) && !isRaise(s) || animates(s)) {
		for _, do := range n.animates {
			do(sim)
		}
	}
}

// readyBuff is a buff that the next cast of one of its spells uses up.
type readyBuff struct {
	aura  *core.Aura
	takes func(*core.Spell) bool
}

// use takes the buff away if the spell had it as its cast began.
func (b *readyBuff) use(sim *core.Simulation, spell *core.Spell) {
	if b.aura.IsActive() && b.takes(spell) && b.aura.StartedAt() <= sim.CurrentTime-spell.CurCast.CastTime {
		b.aura.Deactivate(sim)
	}
}

// ready registers the buff of the ID, for the next cast of the spells that takes wants. instant and free are whether it
// takes away their cast time and cost, and change, if not nil, what else it does to each.
func (n *necro) ready(id int, takes func(*coac.Spell) bool, instant, free bool, change func(spell *core.Spell, on bool)) *core.Aura {
	_, spells := coac.SimData()
	s := spells.Spell(id)
	var affected []*core.Spell
	isAffected := func(spell *core.Spell) bool {
		for _, a := range affected {
			if a == spell {
				return true
			}
		}
		return false
	}
	each := func(on bool) {
		by := 1.0
		if on {
			by = -1
		}
		for _, spell := range affected {
			if instant {
				spell.CastTimeMultiplier += by
			}
			if free {
				spell.CostMultiplier += by
			}
			if change != nil {
				change(spell, on)
			}
		}
	}
	aura := n.g.RegisterAura(core.Aura{
		Label:    s.SpellName + " (ready)",
		ActionID: core.ActionID{SpellID: int32(id)},
		Duration: time.Duration(s.DurationMs()) * time.Millisecond,
		OnInit: func(*core.Aura, *core.Simulation) {
			for _, spell := range n.g.Spellbook {
				data := spells.Spell(int(spell.ActionID.SpellID))
				if data != nil && data.SpellFamilyName == familyNecromancer && spell.Flags.Matches(core.SpellFlagAPL) && takes(data) {
					affected = append(affected, spell)
				}
			}
		},
		OnGain:   func(*core.Aura, *core.Simulation) { each(true) },
		OnExpire: func(*core.Aura, *core.Simulation) { each(false) },
	})
	n.readied = append(n.readied, &readyBuff{aura: aura, takes: isAffected})
	return aura
}

// spellOf is the character's spell of any rank of the one of the ID, nil for none.
func (n *necro) spellOf(root int) *core.Spell {
	_, spells := coac.SimData()
	for _, spell := range n.g.Spellbook {
		id := int(spell.ActionID.SpellID)
		if id == root || id != 0 && spell.Flags.Matches(core.SpellFlagAPL) && spells.FirstRank(id) == root {
			return spell
		}
	}
	return nil
}

// sooner has the spell be ready that much earlier.
func sooner(sim *core.Simulation, spell *core.Spell, by time.Duration) {
	if spell == nil {
		return
	}
	for _, timer := range []*core.Timer{spell.CD.Timer, spell.SharedCD.Timer} {
		if timer != nil && timer.ReadyAt() > sim.CurrentTime {
			timer.Set(max(sim.CurrentTime, timer.ReadyAt()-by))
		}
	}
}

// milliseconds is an effect of the spell as a time, whatever its sign.
func (n *necro) milliseconds(id, effect int) time.Duration {
	_, spells := coac.SimData()
	value := n.g.AbilityOf(spells.Spell(id)).Value(effect)
	return time.Duration(max(value, -value)) * time.Millisecond
}

// chanceOf is the chance of a talent's proc, with its CHANCE_OF_SUCCESS modifiers.
func (n *necro) chanceOf(id int) float64 {
	_, spells := coac.SimData()
	s := spells.Spell(id)
	if s == nil {
		return 0
	}
	if s.ProcChance <= 0 || s.ProcChance >= 101 {
		return 1
	}
	return n.g.AbilityOf(s).Mods.Apply(coac.SpellModChanceOfSuccess, float64(s.ProcChance)) / 100
}

// rankOf is the first of the talent's ranks that the character has, the highest given first; 0 for none.
func (n *necro) rankOf(ranks ...int) int {
	for _, id := range ranks {
		for _, has := range n.g.Coac.TalentSpells() {
			if has == id {
				return id
			}
		}
	}
	return 0
}
