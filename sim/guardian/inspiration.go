package guardian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Inspiration: Ballads in place of Pulverize and Broad Sweep, and the Sounds of War that they and much else bring.
type inspiration struct {
	rhythm   *core.Aura
	sounding *core.Spell
	// taste is Harrowing Melody's, for the next Ballads.
	taste     *core.Aura
	marching  *core.Aura
	lively    *core.Aura
	piped     *core.Aura
	elegant   *core.Aura
	rung      *core.Aura
	ring      *core.Spell
	dissonant core.AuraArray

	// echoing is Echoes of War, for the next cast, and echoed the one whose hits echo, at echoedAt.
	echoing  *core.Aura
	echo     *core.Spell
	echoed   *core.Spell
	echoedAt time.Duration
	// warAgain is when War Drums can next echo a Sound of War.
	warAgain time.Duration

	// drumming is Battle Drums' buff. beats is how many more hits bring a Sound of War before the drums renew it,
	// from beatsAgain on.
	drumming   *core.Aura
	beats      int
	beatsAgain time.Duration

	bannered map[int]*core.Aura
	presence *core.Aura
	holy     *core.Spell
	champion *core.Aura
}

func (p *Guardian) registerInspiration() {
	p.OnReset(func() { p.echoed, p.warAgain, p.beats, p.beatsAgain = nil, 0, 0, 0 })
	if p.Has(inUnison) {
		// 1% for each ally near, to 20%. Everyone in the raid is.
		allies := -1
		for _, party := range p.G.Party.Raid.Parties {
			allies += len(party.Players)
		}
		p.G.PseudoStats.MeleeSpeedMultiplier *= 1 + float64(min(mostAllies, max(0, allies)))/100
	}
	if p.Has(tempo) {
		p.rhythm = p.Gives(p.Buff(tempoStacks), classkit.CritChance(p.Value(tempoStacks, 0)))
	}
	a := p.Ability(soundOfWar)
	p.sounding = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if p.dissonant != nil && hit.Dealt > 0 {
				p.dissonant.Get(hit.Target).Activate(sim)
			}
		}})
	if p.Has(dissonanceTalent) {
		p.dissonant = p.Debuffs(dissonanceUp, nil)
	}
	if p.Has(minstrel) {
		p.lively = p.Hasted(p.Buff(minstrelHaste), classkit.SpeedAll, p.Value(minstrelHaste, 0))
	}
	if p.Has(piedPiper) {
		p.piped = p.Buff(piedPiperUp)
	}
	if p.Has(elegantCombat) {
		p.elegant = p.Buff(elegantUp)
	}
	if p.Has(reverberations) {
		p.rung = p.Buff(reverberating)
		p.rung.MaxStacks = ringingHits
		p.ring = p.Copy(reverberating)
	}
	if p.Has(echoesOfWar) {
		p.echoing = p.Buff(echoUp)
		p.echo = p.Copy(echoHit)
	}
	p.registerBanners()
}

const (
	// mostAllies is how many allies Strength In Unison counts.
	mostAllies = 20
	// ringingHits is how many melee attacks Reverberations strengthens, with ringingPower of attack power each.
	ringingHits  = 3
	ringingPower = 0.1
	// dissonance is what Dissonance adds to the Magic damage its target takes, as the server has it.
	dissonance = 0.02
)

// The Ballads' ranks, as the server goes through them for the best the character's level allows (BestBallad).
var (
	conquerorRanks = []int{801776, 501068, 501069, 501070, 501071, 501072, 501073, 501074, 574340}
	slayerRanks    = []int{801772, 501066, 501067, 572717, 572718, 572719, 574341, 574363, 574364}
)

func (p *Guardian) best(ranks []int) *coac.Ability {
	best := ranks[0]
	for _, id := range ranks {
		if s := p.Spells.Spell(id); s != nil && s.SpellLevel <= p.G.Coac.Level {
			best = id
		}
	}
	return p.Ability(best)
}

func (p *Guardian) conquering() *coac.Ability { return p.best(conquerorRanks) }
func (p *Guardian) slaying() *coac.Ability    { return p.best(slayerRanks) }

// conqueror says whether the ability is the Ballad of the Conqueror, and ballad whether it's either.
func (p *Guardian) conqueror(a *coac.Ability) bool { return a != nil && contains(conquerorRanks, a.ID) }
func (p *Guardian) ballad(a *coac.Ability) bool {
	return p.conqueror(a) || a != nil && contains(slayerRanks, a.ID)
}

func contains(ids []int, id int) bool {
	for _, other := range ids {
		if other == id {
			return true
		}
	}
	return false
}

// registerBallad is a Ballad on the button of the spell it takes the place of.
func (p *Guardian) registerBallad(button, a *coac.Ability) *core.Spell {
	base := p.Rolled(a, 0)
	if p.conqueror(a) {
		base = plus(base, func() float64 {
			more := 0.0
			for id, banner := range p.bannered {
				if banner.IsActive() {
					more += p.Value(id, 2)
				}
			}
			return more
		})
	}
	song := p.Turned(classkit.Strike{A: a, Base: base, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if p.conqueror(a) {
			p.goring(sim, hit)
		}
	}})
	song.Flags |= core.SpellFlagIgnoreResists
	config := p.Utility(button)
	config.EnergyCost = p.Utility(a).EnergyCost
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		classkit.Becomes(sim, target, spell, song)
	}
	return p.Register(config, classkit.Strike{A: button})
}

// sung is what a Ballad brings: Tempo, whose third stack is a Sound of War, and the talents'.
func (p *Guardian) sung(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	classkit.Spend(sim, p.taste)
	if a != nil && !p.conqueror(a) {
		classkit.Spend(sim, p.freely)
	}
	classkit.Stack(sim, p.lively)
	if p.elegant != nil && sim.Proc(p.Chance(elegantCombat), "Elegant Combat") {
		p.elegant.Activate(sim)
	}
	if p.rhythm == nil {
		return
	}
	classkit.Stack(sim, p.rhythm)
	if p.rhythm.GetStacks() >= p.rhythm.MaxStacks {
		p.rhythm.Deactivate(sim)
		p.sound(sim, target, true)
	}
}

// sound is a Sound of War, and what performing one brings. fray says whether it brings Into the Fray, which those of
// Hero's March, Song of Battle and Battle Drums don't.
func (p *Guardian) sound(sim *core.Simulation, target *core.Unit, fray bool) {
	p.sounding.Cast(sim, target)
	if fray && p.Has(intoTheFray) {
		p.swing(sim, target, 1)
	}
	if p.piped != nil {
		p.piped.Activate(sim)
	}
	if p.echoing != nil {
		p.echoing.Activate(sim)
	}
	if p.Has(warDrums) && sim.CurrentTime >= p.warAgain && sim.Proc(warDrumsChance, "War Drums") {
		p.warAgain = sim.CurrentTime + time.Second
		classkit.After(sim, 500*time.Millisecond, func(sim *core.Simulation) { p.sounding.Cast(sim, target) })
	}
}

// warDrumsChance is how often War Drums echoes a Sound of War.
const warDrumsChance = 0.40

// registerMelody is Harrowing Melody, in Line Formation: the next Ballads are free and hit harder.
func (p *Guardian) registerMelody(a *coac.Ability) *core.Spell {
	taste := p.Ability(harrowingTaste)
	p.taste = p.Buff(harrowingTaste)
	p.taste.MaxStacks = int32(taste.Mods.Apply(coac.SpellModCharges, 1))
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: func() int { return 0 },
		Done: func(sim *core.Simulation, _ *core.Unit) { fill(sim, p.taste) }})
}

// registerMarch is Hero's March: faster swings, each with a Sound of War.
func (p *Guardian) registerMarch(a *coac.Ability) *core.Spell {
	p.marching = p.Hasted(p.Buff(a.ID), classkit.SpeedMelee, a.Value(1))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.marching.Activate(sim) })
}

func (p *Guardian) registerSong(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.sound(sim, target, false) })
	})
}

// registerVoice is Voice of an Angel: Harrowing Melody and Hero's March again at once.
func (p *Guardian) registerVoice(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		for _, id := range []int{harrowingMelody, herosMarch} {
			if spell := p.Casts[id]; spell != nil {
				classkit.Ready(sim, spell)
			}
		}
	})
}

// registerDrums is Battle Drums: while they stand, crits, haste and a Sound of War with the character's hits. Their
// buff has five of those, and they give it again once it's gone, every second at most.
func (p *Guardian) registerDrums(a *coac.Ability) *core.Spell {
	p.drumming = p.Gives(p.Buff(drumBuff), classkit.CritChance(p.Value(drumBuff, 0)))
	p.Hasted(p.drumming, classkit.SpeedAttacks, p.Value(drumBuff, 2))
	p.Hasted(p.drumming, classkit.SpeedCasts, p.Value(drumBuff, 1))
	p.drumming.Duration = classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.drumming.Activate(sim)
		p.beats, p.beatsAgain = 0, sim.CurrentTime
	})
}

// drumBeats is how many hits the drums' buff lasts.
const drumBeats = 5

// beat is a hit of the character's with Battle Drums.
func (p *Guardian) beat(sim *core.Simulation, target *core.Unit) {
	if !classkit.Up(p.drumming) {
		return
	}
	if p.beats == 0 {
		if sim.CurrentTime < p.beatsAgain {
			return
		}
		p.beats, p.beatsAgain = drumBeats, sim.CurrentTime+time.Second
	}
	p.beats--
	p.sound(sim, target, false)
}

// registerBanners is the Banners' auras, and those of what the character gives all its allies, itself too.
// A Banner switched on in the planner is up from the start, and the sheet has counted what it gives.
func (p *Guardian) registerBanners() {
	p.bannered = map[int]*core.Aura{}
	planned := map[int]bool{}
	for _, b := range p.G.Coac.ClassBuffs {
		planned[b.ID] = true
	}
	if p.Has(conquest) {
		aura := p.Buff(conquestUp)
		if !planned[conquest] {
			p.Gives(aura, classkit.CritChance(p.Value(conquestUp, 0)))
		}
		p.bannered[conquest] = aura
	}
	if p.Has(swiftness) {
		aura := p.Buff(swiftnessUp)
		if !planned[swiftness] {
			p.Hasted(aura, classkit.SpeedAll, p.Value(swiftnessUp, 0))
		}
		p.bannered[swiftness] = aura
	}
	for id, aura := range p.bannered {
		aura.Duration = core.NeverExpires
		if planned[id] {
			core.MakePermanent(aura)
		}
	}
	if p.Has(inspiring) {
		p.presence = p.Buff(inspiringUp)
		p.holy = p.Free(classkit.Strike{A: p.Ability(inspiringHit), Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 {
			return float64(int(p.AP() * inspiringPower))
		}})
		p.holy.Flags |= core.SpellFlagIgnoreResists
	}
}

// inspiringPower is the share of attack power each hit deals again as Holy damage with Inspiring Presence.
const inspiringPower = 0.28

// registerBanner is a Banner, on the character's back for as long as it fights.
func (p *Guardian) registerBanner(a *coac.Ability) *core.Spell {
	aura := p.bannered[p.First(a)]
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !aura.IsActive() },
		func(sim *core.Simulation, _ *core.Unit) { aura.Activate(sim) })
}

func (p *Guardian) registerInspiring(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.presence.Activate(sim) })
}

// registerChampions is Champion's Presence: haste for all.
func (p *Guardian) registerChampions(a *coac.Ability) *core.Spell {
	p.champion = p.Hasted(p.Buff(a.ID), classkit.SpeedAttacks, a.Value(1))
	p.Hasted(p.champion, classkit.SpeedCasts, a.Value(0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.champion.Activate(sim) })
}
