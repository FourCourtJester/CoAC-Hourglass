// Package reaper is the Reaper's code on the generic player (coac/generic): the class tree, which its specs share, and
// the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionReaper*.cpp; see each spec's notes in docs, harvest-notes.md first).
package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Reaper's class and its specs, by ID.
const (
	ClassReaper    = 30
	SpecSoul       = 55
	SpecHarvest    = 56
	SpecDomination = 57

	familyReaper = 36
)

func RegisterAll() {
	for _, spec := range []int{SpecSoul, SpecHarvest, SpecDomination} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newReaper(g, spec) })
	}
}

// Reaper is a Reaper of any spec. Everything is gated on the talents and spells the character has, so the specs share
// one type: a spec's own spells are nil for the others.
type Reaper struct {
	*classkit.Kit
	runic *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more.
	inProc bool

	souls
	class
	harvest
	soulSpec
	domination
	guardians
	underwalking
}

// newReaper puts what the generic player doesn't read onto the character, before its stats are worked out.
func newReaper(g *generic.Generic, spec int) *Reaper {
	p := &Reaper{Kit: classkit.New(g, spec, familyReaper)}
	p.Coefficients, p.OwnChances = coefficients, true
	p.MoreDamage, p.MoreCrit = p.moreDamage, p.moreCrit
	p.CostShare, p.Gate = p.costShare, p.gate
	p.BeforeCast, p.AfterCast = p.beforeCast, p.afterCast

	if id := p.Rank(soulforged2, soulforged1); id != 0 {
		p.OffHandMore(p.Value(id, 0))
	}
	// The character sheet leaves out the damage of crits that this passive gives.
	if id := p.Rank(crimsonWraith2, crimsonWraith1); id != 0 {
		p.Harder(classkit.AllSchools, p.Value(id, 0), nil)
	}
	// The data still has the talent as spell penetration, so a Soul Reaper has Spirit Render's from the sheet.
	if p.Has(soulRender) {
		p.Harder(classkit.AllSchools, soulRenderCrits, nil)
	} else {
		g.AddStat(stats.SpellPenetration, spiritRenderPenetration)
	}
	return p
}

// Since live-2026-12-31 the Soul spec's level 20 passive, which was Spirit Render, is Soul Render: 25% more damage
// from every crit. Every Reaper has Spirit Render instead (570340), 40 spell penetration at level 60. The server's
// spell_dbc rows have both, and the talent's own text neither.
const (
	soulRenderCrits         = 25
	spiritRenderPenetration = 40
)

// Initialize registers the auras the Reaper's spells read, the spells, then what its hits do.
func (p *Reaper) Initialize(_ *generic.Generic) {
	p.runic = p.G.NewRunicPowerMetrics(core.ActionID{SpellID: power7})
	p.registerPassive()
	p.registerSouls()
	p.registerUnderwalk()
	p.registerGuardians()
	p.registerClass()
	p.registerHarvest()
	p.registerSoul()
	p.registerDomination()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

// magicSchools are the schools Reaper Passive gives its chance to hit for: all but Physical.
const magicSchools = 126

// registerPassive is Reaper Passive: 15% more chance to hit with the magic spells of every school but Physical, which the
// server gives as SPELL_AURA_MOD_INCREASES_SPELL_PCT_TO_HIT (AscensionReaperSpellContracts.cpp).
func (p *Reaper) registerPassive() {
	bonus := p.Value(passive, 0) * core.SpellHitRatingPerHitChance
	p.G.OnSpellRegistered(func(spell *core.Spell) {
		if s := p.Spells.Spell(int(spell.ActionID.SpellID)); s != nil && s.DmgClass == coac.DmgClassMagic && s.SchoolMask&magicSchools != 0 {
			spell.BonusHitRating += bonus
		}
	})
}

func (p *Reaper) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	p.hidden.Begin(sim)
	if p.Has(executioner) {
		p.executes(sim)
	}
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Reaper) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Reaper) is(a *coac.Ability, roots ...int) bool {
	if a == nil {
		return false
	}
	first := p.First(a)
	for _, root := range roots {
		if first == root || a.ID == root {
			return true
		}
	}
	return false
}

// empower gives the character Runic Power, which the server's data has in tenths.
func (p *Reaper) empower(sim *core.Simulation, tenths float64) {
	if tenths > 0 {
		p.G.AddRunicPower(sim, tenths/10, p.runic)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *Reaper) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *Reaper) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *Reaper) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }
