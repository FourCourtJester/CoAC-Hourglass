package starcaller_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/starcaller"
)

const (
	starsunder, fan, umbral, astral = 802473, 681545, 681565, 805563
	blade, precision, celestial     = 806816, 680214, 502292
	echoOfWarden, mandate           = 801129, 805439
	maiev                           = 807672
)

// Warden swings its weapon, though its main stat is Intellect, and never its bow.
func TestWardenFightsWithItsBlade(t *testing.T) {
	f := run(t, build(t, starcaller.SpecWarden, every), 20)
	if f.hits[auto] == 0 || f.casts[3018] != 0 {
		t.Errorf("%.0f auto attacks, %.0f shots", f.hits[auto], f.casts[3018])
	}
}

// Lunar Combatant puts spell power into every swing.
func TestLunarCombatantStrikesWithSpellPower(t *testing.T) {
	// The passive comes with the level, so the other melee spec is what it's held against.
	with := run(t, priority(build(t, starcaller.SpecWarden, none), nil), 100)
	without := run(t, priority(build(t, starcaller.SpecMoonGuard, none), nil), 100)
	// Warden's weapon is a 3.6 speed two-hander: twice the other's damage at most by itself.
	if with.damage[auto]/with.casts[auto] < 2.2*without.damage[auto]/without.casts[auto] {
		t.Errorf("%.0f a swing, %.0f without", with.damage[auto]/with.casts[auto], without.damage[auto]/without.casts[auto])
	}
}

// Aspect of the Warden strikes three times more on a tenth of the auto attacks, a fifth with Aspect
// Mastery, and nothing is added while another Aspect is up.
func TestAspectOfTheWarden(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecWarden, none), nil), 200)
	mastered := run(t, priority(build(t, starcaller.SpecWarden, only(704389)), nil), 200)
	if !near(mastered.casts[echoOfWarden]/plain.casts[echoOfWarden], 2, 0.15) {
		t.Errorf("%.1f strikes with Aspect Mastery, %.1f without", mastered.casts[echoOfWarden], plain.casts[echoOfWarden])
	}
	stars := run(t, priority(build(t, starcaller.SpecWarden, none), []int32{803888}), 20)
	if stars.casts[echoOfWarden] != 0 || stars.casts[800507] == 0 {
		t.Errorf("under Aspect of the Stars: %.1f of the Warden's strikes, %.1f flares", stars.casts[echoOfWarden], stars.casts[800507])
	}
}

// Warden's Precision launches two blades for each Warden's Blade.
func TestWardensPrecision(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(680212)), nil, line{id: blade}), 20)
	if !near(f.casts[precision], 2*f.casts[blade], 0.1) {
		t.Errorf("%.1f blades from %.1f casts", f.casts[precision], f.casts[blade])
	}
}

// Shadowsong's Mandate has crits bring Warden's Blade, free of its cooldown.
func TestMandateBringsWardensBlade(t *testing.T) {
	lines := []line{{id: blade}, {id: celestial}}
	plain := run(t, priority(build(t, starcaller.SpecWarden, only(805439)), nil, lines...), 50)
	with := run(t, priority(build(t, starcaller.SpecWarden, only(805439)), nil, append([]line{{id: mandate}}, lines...)...), 50)
	if with.casts[blade] <= plain.casts[blade] {
		t.Errorf("%.1f Warden's Blades with the Mandate, %.1f without", with.casts[blade], plain.casts[blade])
	}
}

// Umbral Blade strikes the target once and consumes its stars.
func TestUmbralBlade(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(680703, 680704)), nil, line{id: umbral}, line{id: fan}, line{id: starsunder}, line{id: celestial}), 50)
	if f.casts[umbral] < 10 || f.casts[star] < f.casts[umbral]*0.8 {
		t.Errorf("%.1f Umbral Blades, %.1f stars", f.casts[umbral], f.casts[star])
	}
}

// Stellar Amplification readies Astral Blade, and Pulverizing Blade raises Starsunder.
func TestWardenTalentsAddDamage(t *testing.T) {
	full := run(t, build(t, starcaller.SpecWarden, every), 200)
	for _, talent := range []struct {
		name string
		id   int
	}{
		{"Fury of the Stars", 704603}, {"Stellar Amplification", 801143}, {"Infused Blades", 807160},
		{"Pulverizing Blade", 805437}, {"Warden's Precision", 680212}, {"Avatar of Vengeance", 680822},
		{"Moonlit Impaler", 561222}, {"Wrath of the Moon", 680775}, {"Spirit of Vengeance", 680711},
	} {
		if f := run(t, build(t, starcaller.SpecWarden, but(talent.id)), 200); f.dps >= full.dps {
			t.Errorf("%.0f DPS without %s, %.0f with it", f.dps, talent.name, full.dps)
		}
	}
}

// A crit of Astral Blade strikes twice more with Maiev's Guard.
func TestMaievsGuard(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(astral, 707635)), nil, line{id: astral}), 100)
	if f.crits[astral] == 0 || !near(f.casts[maiev], 2*f.crits[astral], 0.02) {
		t.Errorf("%.2f more strikes from %.2f crits", f.casts[maiev], f.crits[astral])
	}
}

// An Aspect switched on in the planner is the one the fight starts in, before the spec's own.
func TestStartsInTheLinksAspect(t *testing.T) {
	player := build(t, starcaller.SpecWarden, none)
	player.Coac.Link = regexp.MustCompile(`([?&]t=[^&]*)`).ReplaceAllString(player.Coac.Link, "${1}_800510s-1")
	f := run(t, priority(player, nil), 20)
	if f.casts[echoOfWarden] != 0 || f.casts[800507] == 0 {
		t.Errorf("with Aspect of the Stars switched on: %.1f of the Warden's strikes, %.1f flares", f.casts[echoOfWarden], f.casts[800507])
	}
}

// directSim is the player's sim, reset and ready to play, and its Starcaller.
func directSim(t *testing.T, player *proto.Player) (*core.Simulation, *starcaller.Starcaller) {
	t.Helper()
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	sim.Reset()
	return sim, starcaller.Of(sim)
}

// casts are how many times the player cast the spell, on every target.
func casts(c *starcaller.Starcaller, id int32) (n int32) {
	if s := c.Target().Env.Raid.Parties[0].Players[0].GetCharacter().GetSpell(core.ActionID{SpellID: id}); s != nil {
		for _, m := range s.SpellMetrics {
			n += m.Casts
		}
	}
	return n
}

// Warden's Blade cast again while Warden's Precision's debuff is up has it tick twice more, from the tick it
// was waiting for: a cast at 0 and another at 0.7 sec bring three blades, the server's
// wardens-precision-reapply-ticks scenario.
func TestWardensPrecisionRecast(t *testing.T) {
	sim, c := directSim(t, priority(build(t, starcaller.SpecWarden, only(680212)), nil))
	c.WardensBladeAt(sim, 0)
	c.WardensBladeAt(sim, 700*time.Millisecond)
	for sim.CurrentTime < 3*time.Second && !sim.Step() {
	}
	if n := casts(c, precision); n != 3 {
		t.Errorf("%d blades, want 3", n)
	}
}

// Aspect of the Warden's copies are a share of the attack: its first value, 100%, and 135% with Aspect
// Mastery and Moonblessed Aspects (the server's starcaller-aspect-warden-huntress-mastery).
func TestAspectOfTheWardenScales(t *testing.T) {
	each := func(f fight) float64 { return f.damage[echoOfWarden] / f.hits[echoOfWarden] }
	plain := run(t, priority(build(t, starcaller.SpecWarden, none), nil), 300)
	talented := run(t, priority(build(t, starcaller.SpecWarden, only(704389, 706232)), nil), 300)
	if got := each(talented) / each(plain); !near(got, 1.35, 0.05) {
		t.Errorf("a copy hits %.2f times as hard with the talents, want 1.35", got)
	}
}

// Aspect of the Huntress's copy drains the target's mana, and deals no damage.
func TestAspectOfTheHuntressDealsNoDamage(t *testing.T) {
	const aspectOfTheHuntress, drain = 805356, 805357
	f := run(t, priority(build(t, starcaller.SpecWarden, none), []int32{aspectOfTheHuntress}), 20)
	if f.casts[aspectOfTheHuntress] == 0 {
		t.Fatal("Aspect of the Huntress wasn't taken")
	}
	if f.damage[drain] != 0 {
		t.Errorf("the Huntress's copy dealt %.0f", f.damage[drain])
	}
}

// Shadowsong's Mandate's Warden's Blade flies: its hit procs the rest, but not the Mandate again (the
// server's starcaller-proc-chains-mandate-warden-focus).
func TestMandateBladeProcs(t *testing.T) {
	sim, c := directSim(t, priority(build(t, starcaller.SpecWarden, only(805439)), nil))
	blades, procs := c.MandateBlade(sim)
	if blades != 20 {
		t.Errorf("20 crits brought %d blades", blades)
	}
	if !procs {
		t.Error("the Mandate's blade procs nothing")
	}
}

// Warden's Blade under Aspect of the Warden strikes again with Warden's Strike.
func TestWardensStrike(t *testing.T) {
	const strike = 805511
	f := run(t, priority(build(t, starcaller.SpecWarden, none), nil, line{id: blade}), 20)
	landed := f.hits[blade] + f.crits[blade]
	if landed < 10 || !near(f.casts[strike], landed, 0.02) {
		t.Errorf("%.1f Warden's Strikes from %.1f blades that landed", f.casts[strike], landed)
	}
}

// Astral Blade has its target take more from the character's spells and from Aspect of the Warden's
// strikes, which a player's log has 15% higher, but not from its auto attacks.
func TestAstralBladeRaisesSpellsNotSwings(t *testing.T) {
	const longer = 704789
	each := func(lines ...line) (swing, blades, echo float64) {
		player := priority(build(t, starcaller.SpecWarden, only(astral, longer)), nil, lines...)
		if len(lines) == 2 {
			// Warden's Blade waits for the debuff.
			player.Rotation.PriorityList[1].Action.Condition = &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{
				SourceUnit: &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}, AuraId: spellID(astral)}}}
		}
		f := run(t, player, 400)
		return f.damage[auto] / f.casts[auto], f.damage[blade] / f.casts[blade], f.damage[echoOfWarden] / f.casts[echoOfWarden]
	}
	swing, blades, echo := each(line{id: blade})
	raisedSwing, raisedBlades, raisedEcho := each(line{id: astral}, line{id: blade})
	if !near(raisedSwing, swing, 0.01) {
		t.Errorf("a swing is %.0f with Astral Blade's debuff, %.0f without", raisedSwing, swing)
	}
	if !near(raisedBlades, blades*1.15, 0.02) || raisedEcho < echo*1.02 {
		t.Errorf("with the debuff: %.0f a Warden's Blade and %.0f a strike of the Aspect, %.0f and %.0f without",
			raisedBlades, raisedEcho, blades, echo)
	}
}

// Armor doesn't reduce Warden's Precision's blades, which are physical and Arcane at once.
func TestPrecisionIgnoresArmor(t *testing.T) {
	each := func(armor float64) float64 {
		encounter := enemies(1, proto.MobType_MobTypeHumanoid)
		encounter.Targets[0].Stats[stats.Armor] = armor
		f := runOn(t, priority(build(t, starcaller.SpecWarden, only(680212)), nil, line{id: blade}), 200, encounter)
		return f.damage[precision] / f.casts[precision]
	}
	if bare, armored := each(0), each(5000); !near(bare, armored, 0.02) {
		t.Errorf("%.0f a blade on 5,000 armor, %.0f on none", armored, bare)
	}
}
