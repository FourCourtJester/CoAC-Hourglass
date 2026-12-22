package bloodmage_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/bloodmage"
	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	blast    = 501614
	torment  = 802580
	bolt     = 578305
	rupture  = 572907
	ruptured = 800775
	blood    = 573357
	strike   = 589023
	tap      = 707900

	fang     = 553272
	thirst   = 706613
	starved  = 706663
	valanar  = 572795
	cardiac  = 806946
	trans    = 801076
	feast    = 804934
	plague   = 680680
	exploded = 680681

	form     = 562572
	reave    = 802469
	reaved   = 805612
	vein     = 504819
	shard    = 504115
	aortic   = 807785
	claws    = 806502
	clot     = 806214
	hemo     = 572855
	embrace  = 524865
	hematoma = 803392
	maw      = 803388
	bite     = 572551
	ravenous = 501679

	rotclaw   = 503484
	bats      = 802358
	monstrous = 804811

	kiss    = 504281
	kissed  = 504785
	infuse  = 681403
	infused = 681404
	tide    = 504134
	essence = 681399
	broken  = 572895
	power   = 807563
	extra   = 807687
)

// per is what a hit of the spell deals.
func per(f Fight, id int32) float64 { return f.Damage[id] / f.Landed(id) }

// Thirst builds up to ten, where Insatiable starts to take its toll, and Vampiric Fang drinks it all.
func TestThirst(t *testing.T) {
	build := class.Build(t, bloodmage.SpecSanguine, Only(804726))
	parched := Run(t, Priority(build, Cast(blast)), 10)
	if parched.Uptime[starved] < 200 {
		t.Errorf("%.0f sec of Insatiable with nothing to drink, want nearly all the fight", parched.Uptime[starved])
	}
	drunk := Run(t, Priority(build, Line{ID: fang, Stacked: thirst, AtLeast: 10}, Cast(blast)), 10)
	if drunk.Uptime[starved] > 60 || drunk.Casts[fang] < 8 {
		t.Errorf("%.0f sec of Insatiable for %.1f Vampiric Fangs", drunk.Uptime[starved], drunk.Casts[fang])
	}
	if parched.DPS >= drunk.DPS {
		t.Errorf("%.0f damage a second with Insatiable and %.0f without", parched.DPS, drunk.DPS)
	}
	// Cast as soon as it's back, the fang finds the four or five Thirst of eight seconds.
	early := Run(t, Priority(build, Cast(fang), Cast(blast)), 100)
	if more := per(drunk, fang) / per(early, fang); more < 1.15 || more > 1.6 {
		t.Errorf("a fang at ten Thirst deals %.2f times one at four or five, want 2.0 / 1.45", more)
	}
}

// sip keeps Insatiable away, whose toll would blur what the tests compare.
var sip = Line{ID: fang, Stacked: thirst, AtLeast: 6}

// Each Thirst has Valanar's Vengeance come faster and hit harder, and Cardiac Arrest deals half of it again, which PvE
// Power doesn't scale once more (ADR 0043).
func TestValanar(t *testing.T) {
	build := class.Build(t, bloodmage.SpecSanguine, Only(560315, 806944))
	f := Run(t, Priority(build, Cast(valanar)), 20)
	if f.Casts[valanar] < 70 {
		t.Errorf("%.1f casts of six seconds in five minutes, want many more with Thirst", f.Casts[valanar])
	}
	if share := f.Damage[cardiac] / f.Damage[valanar]; share < 0.48 || share > 0.505 {
		t.Errorf("Cardiac Arrest deals %.2f of it, want half", share)
	}
}

// Transgression deals a fifth of each direct spell again for its fifteen seconds.
func TestTransgression(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecSanguine, Only(804726)), Cast(trans), sip, Cast(blast)), 100)
	if f.Uptime[trans] < 60 || f.Uptime[trans] > 76 {
		t.Errorf("%.0f sec of it, want fifteen a minute", f.Uptime[trans])
	}
	if share := per(f, feast) / per(f, blast); share < 0.19 || share > 0.21 {
		t.Errorf("a feast is %.2f of a blast, want a fifth", share)
	}
}

// Atherann's Anguish gathers three tenths of what the character deals for ten seconds.
func TestAnguish(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecSanguine, Only(680680, 804726)), Cast(plague), sip, Cast(blast)), 100)
	gathered := f.DPS * 300 * f.Casts[plague] * 10 / 300 * 0.30
	if share := f.Damage[exploded] / gathered; share < 0.7 || share > 1.6 {
		t.Errorf("it explodes for %.2f of what it would gather", share)
	}
}

// Sanguine Rupture strikes every enemy.
func TestRupture(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, bloodmage.SpecSanguine, None), Cast(rupture)), 10, Enemies(3, proto.MobType_MobTypeHumanoid))
	if n := (f.Landed(ruptured) + f.Misses[ruptured]) / f.Casts[ruptured]; n < 2.9 || n > 3.1 {
		t.Errorf("%.2f enemies for each, want three", n)
	}
}

// Animated Blood strikes after two seconds and then every three, for fifteen.
func TestAnimatedBlood(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecSanguine, None), Cast(tap), Cast(blood), Cast(blast)), 10)
	if n := f.Casts[strike] / f.Casts[blood]; n < 4.3 || n > 5 {
		t.Errorf("%.2f Blood Strikes for each, want five", n)
	}
}

// Accursed Form lasts thirty seconds and its cooldown of thirty starts as it ends. Claws need it, and blood magic needs
// the character out of it.
func TestAccursedForm(t *testing.T) {
	build := class.Build(t, bloodmage.SpecAccursed, Only(800490, 504260))
	f := Run(t, Priority(build, Cast(tap), Cast(form), Cast(reave), Cast(ravenous), Cast(vein), Cast(blast)), 20)
	if f.Uptime[form] < 140 || f.Uptime[form] > 160 {
		t.Errorf("%.0f sec in the form, want half the fight", f.Uptime[form])
	}
	if f.Casts[reave] == 0 || f.Casts[vein] == 0 || f.Casts[blast] == 0 {
		t.Errorf("%.1f Reaves, %.1f Veinbursts and %.1f blasts", f.Casts[reave], f.Casts[vein], f.Casts[blast])
	}
	without := Run(t, Priority(build, Cast(tap), Cast(reave), Cast(ravenous), Cast(blast)), 10)
	if without.Casts[reave] != 0 || without.Casts[ravenous] != 0 {
		t.Errorf("%.1f Reaves without the form", without.Casts[reave])
	}
}

// Reave deals the same again from behind, and once more on a dying or a bleeding target.
func TestReave(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(800490)), Cast(tap), Cast(form), Cast(reave), Cast(ravenous), Cast(blast)), 50)
	if n := f.Casts[reaved] / f.Landed(reave); n < 1.2 || n > 1.8 {
		t.Errorf("%.2f copies for each, want one and a third of the fight one more", n)
	}
	if share := per(f, reaved) / per(f, reave); share < 0.97 || share > 1.03 {
		t.Errorf("a copy deals %.3f of a Reave, want the same, which PvE Power doesn't scale again", share)
	}
}

// Veinburst launches every Blood Shard there is.
func TestBloodShards(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(504260)), Cast(vein), Cast(blast)), 20)
	if n := f.Casts[shard] / f.Landed(vein); n < 5 || n > 8 {
		t.Errorf("%.2f shards for each Veinburst, want nearly eight", n)
	}
	// Inhumane's are Blood Shards like any other (ADR 0043).
	in := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(804849, 807488, 806212)), Cast(tap), Cast(form), Cast(aortic), Cast(blast)), 20)
	if share := per(in, shard) / per(f, shard); share < 0.8 || share > 1.3 {
		t.Errorf("an Inhumane shard deals %.2f of another, want the same", share)
	}
}

// Shadow ticks give Blood Shards, and two on a crit (ADR 0043).
func TestTickedShards(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(804849, 504260)), Cast(tap), Cast(form), Line{ID: torment, Missing: true}, Cast(vein)), 50)
	if n := f.Casts[shard] / f.Landed(torment); n < 0.7 {
		t.Errorf("%.2f shards for each tick of Torment, want one or two", n)
	}
}

// Aortic Assault strikes six times, then Clotting comes, and the form lasts three seconds more for it.
func TestAorticAssault(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(806212, 704115)), Cast(form), Cast(aortic), Cast(blast)), 20)
	if n := f.Casts[claws] / f.Casts[aortic]; n < 5.6 || n > 9 {
		t.Errorf("%.2f strikes for each, want six, or up to nine with Relentless", n)
	}
	if f.Casts[clot] < f.Casts[aortic]-1 || f.Uptime[form] < 155 {
		t.Errorf("%.1f Clottings for %.1f, and %.0f sec in the form", f.Casts[clot], f.Casts[aortic], f.Uptime[form])
	}
}

// Hemoburst always crits on a bleeding target, and Final Embrace curses every second and turns Bloodfang Bite.
func TestCapstones(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecAccursed, Only(572855, 524865)), Cast(tap), Line{ID: torment, Missing: true}, Cast(hemo), Cast(embrace), Cast(bite), Cast(blast)), 20)
	if f.Crits[hemo] < 0.8*f.Landed(hemo) {
		t.Errorf("%.1f of %.1f Hemobursts crit", f.Crits[hemo], f.Landed(hemo))
	}
	if n := f.Casts[hematoma] / f.Casts[embrace]; n < 19 || n > 20 || f.Damage[maw] == 0 {
		t.Errorf("%.1f Hematomas for each Final Embrace, and %.0f damage from Crimson Maw", n, f.Damage[maw])
	}
}

// Rotclaw has two charges that come back every six seconds, and its stacks take armor with Iron Claws.
func TestRotclaw(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, bloodmage.SpecEternal, Only(804197, 300982)), Cast(rotclaw)), 200)
	if plain.Casts[rotclaw] < 48 || plain.Casts[rotclaw] > 52 {
		t.Errorf("%.1f casts, want one every six seconds and the first two", plain.Casts[rotclaw])
	}
	claws := Run(t, Priority(class.Build(t, bloodmage.SpecEternal, Only(804197, 300982, 572783)), Cast(rotclaw)), 200)
	swing := func(f Fight) float64 { return f.Damage[0] / f.Landed(0) }
	if more := swing(claws) / swing(plain); more < 1.02 || more > 1.12 {
		t.Errorf("a swing deals %.3f times as much with Iron Claws, want a little more for the armor", more)
	}
}

// Monstrous Howl has the next six Bloodfang Bites call the Darkwing, and other Howls do with Grim Omen.
func TestDarkwing(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecEternal, Only(804811)), Cast(tap), Cast(monstrous), Cast(bite), Cast(ravenous)), 20)
	if n := f.Casts[bats] / f.Casts[monstrous]; n < 4 || n > 9.5 {
		t.Errorf("%.2f bats for each Monstrous Howl, want one or two for each of six bites", n)
	}
}

// Vampyr's Kiss deals a quarter of the character's single-target Shadow ticks again, and Infuse a tenth of the damage
// of its ten seconds.
func TestFleshweaver(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecFleshweaver, Only(504275, 681403, 504282)), Cast(tap), Line{ID: kiss, Missing: true}, Cast(infuse), Line{ID: tide, Missing: true}, Cast(blast)), 50)
	if f.Damage[kissed] == 0 || f.Damage[infused] == 0 || f.Damage[tide] == 0 {
		t.Errorf("the kiss copies %.0f, Infuse deals %.0f and Crimson Tide %.0f", f.Damage[kissed], f.Damage[infused], f.Damage[tide])
	}
	total := f.DPS * 300
	if share := f.Damage[infused] / total; share < 0.01 || share > 0.06 {
		t.Errorf("Infuse deals %.3f of it all, want a tenth of a third", share)
	}
	if f.Damage[bolt] != 0 {
		t.Error("a spell that isn't in the rotation was cast")
	}
}

// Vampyr's Kiss copies neither itself nor Crimson Tide, which strikes every enemy, but does Sanguine Essence (ADR 0043).
func TestKissed(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecFleshweaver, Only(504275, 504282)), Line{ID: kiss, Missing: true}, Line{ID: tide, Missing: true}, Cast(blast)), 50)
	if share := f.Damage[kissed] / (0.25 * f.Damage[essence]); share < 0.2 || share > 1 {
		t.Errorf("the kiss deals %.2f of a quarter of the essence, want it while the kiss is up and no more", share)
	}
}

// Each tick of Sanguine Essence deals its share of the blast again.
func TestSanguineEssence(t *testing.T) {
	f := Run(t, Priority(class.Build(t, bloodmage.SpecFleshweaver, Only(505188)), Line{ID: blast, Unmarked: essence}), 50)
	if share := per(f, essence) / per(f, blast); share < 0.18 || share > 0.22 {
		t.Errorf("a tick deals %.3f of the blast, want a fifth", share)
	}
}

// Rage gives two fifths of attack power as spell power, and Barely Human armor penetration.
func TestAccursedPassives(t *testing.T) {
	build := func(talents ...int) *proto.Player { return class.Build(t, bloodmage.SpecAccursed, Only(talents...)) }
	power := Stat(t, build(), proto.Stat_StatAttackPower)
	if got := Stat(t, build(504241), proto.Stat_StatSpellPower) - Stat(t, build(), proto.Stat_StatSpellPower); !Near(got, 0.4*power, 0.01) {
		t.Errorf("Rage gives %.0f spell power at %.0f attack power, want two fifths", got, power)
	}
	if got := Stat(t, build(504254), proto.Stat_StatArmorPenetration) - Stat(t, build(), proto.Stat_StatArmorPenetration); got < 100 {
		t.Errorf("Barely Human gives %.0f armor penetration rating, want 30%%'s", got)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Blood Mark has the enemies near take 3% more Physical damage.
func TestBloodMark(t *testing.T) {
	swing := func(take Take) float64 {
		f := Run(t, Priority(class.Build(t, bloodmage.SpecEternal, take), Cast(tap)), 400)
		return f.Damage[0] / f.Landed(0)
	}
	if more := swing(Only(707624)) / swing(None); !Near(more, 1.03, 0.005) {
		t.Errorf("a swing deals %.3f times as much with Blood Mark, want 1.03", more)
	}
}

// Red Thirst gives the character its 30% haste for 20 sec every five minutes, and Crimson Tide 5% with Blood-Cursed Weapons.
func TestRaidHaste(t *testing.T) {
	const thirst, cursed, hasted = 520493, 684331, 685029
	f := Run(t, Priority(class.Build(t, bloodmage.SpecFleshweaver, Every), Cast(thirst), Line{ID: tide, Missing: true}, Cast(blast)), 20)
	if f.Casts[thirst] < 1 || f.Casts[thirst] > 2 || !Near(f.Uptime[thirst], 20, 0.02) {
		t.Errorf("%.1f Red Thirsts for %.0f sec, want one of 20", f.Casts[thirst], f.Uptime[thirst])
	}
	if f.Casts[tide] == 0 || f.Uptime[hasted] < 10 {
		t.Errorf("%.0f sec of Blood-Cursed Weapons from %.1f Crimson Tides", f.Uptime[hasted], f.Casts[tide])
	}
}

// Heartbreak gives its attack and spell power only when it takes all ten Pooled Vitality, and its own hit has them.
func TestHeartbreakPower(t *testing.T) {
	const pooled = 680687
	fight := func(heartbreak Line) Fight {
		return Run(t, Priority(class.Build(t, bloodmage.SpecFleshweaver, Only(520314)), heartbreak, Cast(tap), Cast(blast)), 50)
	}
	full := fight(Line{ID: broken, Stacked: pooled, AtLeast: 10})
	if full.Casts[broken] < 5 || full.Uptime[power] < 15*full.Casts[broken] {
		t.Fatalf("%.1f Heartbreaks gave %.0f sec of power, want 20 sec each", full.Casts[broken], full.Uptime[power])
	}
	// The rotation picks the next spell just before the last one's stack comes, so a cast it makes at nine has ten.
	early := fight(Line{ID: broken, Stacked: pooled, Below: 9})
	if early.Casts[broken] == 0 || early.Uptime[power] != 0 {
		t.Errorf("%.1f Heartbreaks without ten Pooled Vitality gave %.0f sec of power, want none", early.Casts[broken], early.Uptime[power])
	}
	if full.Uptime[extra] != full.Uptime[power] || early.Uptime[extra] != 0 {
		t.Errorf("%.0f sec of Visceral Power, want the %.0f of Heartbreak's, and %.0f without, want none", full.Uptime[extra], full.Uptime[power], early.Uptime[extra])
	}
	if more := per(full, broken) - per(early, broken); more < 40 {
		t.Errorf("Heartbreak hits for %.0f with its power and %.0f without", per(full, broken), per(early, broken))
	}
}
