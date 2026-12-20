package templar_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/templar"
)

const (
	vindication       = 573324
	vindicationTalent = 801446
	zealotry          = 801450
	zealotryTalent    = 92108
	divineFury        = 500689
	divineFuryTalent  = 504107
	upheaval          = 572027
	upheavalTalent    = 501562
)

// Vindication brings Zealotry, and more now and then for each of its Oaths held.
func TestVindicationTriggersZealotry(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil, line{id: vindication}), 50)
	landed := f.hits[vindication] + f.crits[vindication]
	swings := run(t, priority(build(t, templar.SpecZealot, none), nil, line{id: vindication}), 50).casts[zealotry]
	if more := f.casts[zealotry] - swings; more < 1.1*landed || more > 2*landed {
		t.Errorf("%.0f Zealotries, %.0f of them from swings, for %.0f Vindications that landed, want one each and a fifth more for every Oath", f.casts[zealotry], swings, landed)
	}
}

// Zealotry takes the whole of the off hand's damage, where its swing takes half: 80% of it normalized, and
// Holy, which armor doesn't lessen.
func TestZealotryNeedsTheOffHand(t *testing.T) {
	two := run(t, priority(build(t, templar.SpecZealot, only(zealotryTalent)), nil, line{id: vindication}), 20)
	one := run(t, priority(armed(build(t, templar.SpecZealot, only(zealotryTalent)), heavy), nil, line{id: vindication}), 5)
	if two.casts[zealotry] < 60 || one.casts[zealotry] != 0 {
		t.Errorf("%.0f Zealotries with an off hand and %.0f without", two.casts[zealotry], one.casts[zealotry])
	}
}

// Ten Zealotries have Vindication become Divine Fury, which costs nothing. Those that strike while it's ready
// count toward the next.
func TestDivineFury(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil, line{id: vindication}), 20)
	if turns := f.casts[zealotry] / f.casts[divineFury]; turns < 10 || turns > 11.5 {
		t.Errorf("a Divine Fury for every %.1f Zealotries, want ten or so", turns)
	}
	// At 35 Energy each, Vindications alone use all there is: 3,100 in five minutes.
	if f.casts[vindication] < 85 {
		t.Errorf("%.1f Vindications besides, want as many as the Energy is for", f.casts[vindication])
	}
	four := runOn(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil, line{id: vindication}), 5, enemies(4, proto.MobType_MobTypeHumanoid))
	if got := (four.hits[divineFury] + four.crits[divineFury]) / four.casts[divineFury]; got < 3 {
		t.Errorf("Divine Fury hits %.1f of four enemies", got)
	}
}

// Righteous Upheaval grows with every Oath and every Zealotry of its chain.
func TestUpheavalGrows(t *testing.T) {
	each := func(oaths string) float64 {
		return run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent, upheavalTalent)), nil, line{id: upheaval, aura2: oathChain, n: oaths}, line{id: vindication}), 100).each(upheaval)
	}
	// Four more Oaths of 30% each, and five more Zealotries or so of 20%.
	if got := each("5") / each("1"); got < 2 || got > 4 {
		t.Errorf("five Oaths make it %.2f times as strong as one, want 3 or so", got)
	}
}

// With Blessing of Aggramar, Oath Breakers at ten stacks keep one Blade of Faith up for good.
func TestBlessingOfAggramar(t *testing.T) {
	const blessing = 300502
	f := run(t, priority(build(t, templar.SpecZealot, but(707606)), nil,
		line{id: blade, missing: true, aura2: oathChain, n: "10"}, line{id: upheaval, aura2: oathChain, n: "10"}, line{id: vindication}), 20)
	if f.casts[blade] > 2 {
		t.Errorf("%.1f Blades of Faith, want one or so", f.casts[blade])
	}
	without := run(t, priority(build(t, templar.SpecZealot, but(707606, blessing)), nil,
		line{id: blade, missing: true, aura2: oathChain, n: "10"}, line{id: upheaval, aura2: oathChain, n: "10"}, line{id: vindication}), 20)
	if without.casts[blade] < 4 {
		t.Errorf("%.1f Blades of Faith without the talent", without.casts[blade])
	}
}

// Might of Aggramar has the ticks come up to twice as often.
func TestMightOfAggramar(t *testing.T) {
	const might = 803163
	dealt := func(take ...int) float64 {
		return run(t, priority(build(t, templar.SpecZealot, only(take...)), nil, line{id: condemn}), 20).damage[condemn]
	}
	if got := dealt(might) / dealt(); got < 1.7 || got > 2.05 {
		t.Errorf("Condemn deals %.2f times as much, want nearly twice", got)
	}
}

// Force of Golganneth pulses six times, each with Zealotry.
func TestForceOfGolganneth(t *testing.T) {
	const golganneth, pulse = 500694, 803153
	f := run(t, priority(build(t, templar.SpecZealot, only(golganneth)), nil, line{id: golganneth}), 10)
	if f.casts[golganneth] != 3 || f.casts[pulse] != 18 {
		t.Errorf("%.1f pulses for %.1f casts, want six each", f.casts[pulse], f.casts[golganneth])
	}
}

// Unbroken Creed turns into auto attacks when an Oath Breaker comes.
func TestUnbrokenCreed(t *testing.T) {
	lines := []line{{id: chastise, aura2: oathChain, n: "3"}, {id: vindication}}
	with := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil, lines...), 20)
	without := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil, line{id: lunge}), 20)
	if more := (with.casts[auto] - without.casts[auto]) / (with.casts[chastise] + with.casts[divineFury]); more < 1.2 || more > 3.1 {
		t.Errorf("%.2f more swings for each Chastise and Divine Fury, want three at most and most of them", more)
	}
}

// Oath: Vindication rolls on the ticks of Condemn too: five Oaths held have each tick bring Zealotry.
func TestVindicationOnTicks(t *testing.T) {
	const oathVindication = 805332
	f := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent)), nil,
		line{id: vindication, aura2: oathVindication, belowAura: "5"}, line{id: condemn}), 20)
	if from := f.casts[zealotry] - 2*f.casts[vindication]; from < 50 {
		t.Errorf("%.1f Zealotries for %.1f Vindications, want most of them from Condemn's ticks", f.casts[zealotry], f.casts[vindication])
	}
}

// Deliverance answers the crits of Divine Fury as it does Vindication's.
func TestDeliverance(t *testing.T) {
	const deliverance, delivered = 704116, 801456
	f := run(t, priority(build(t, templar.SpecZealot, only(vindicationTalent, deliverance)), nil, line{id: vindication}), 20)
	crits := f.crits[vindication] + f.crits[divineFury]
	if f.crits[divineFury] == 0 || f.casts[delivered] < 0.95*crits || f.casts[delivered] > 1.05*crits {
		t.Errorf("%.1f Deliverances for %.1f crits of Vindication and %.1f of Divine Fury", f.casts[delivered], f.crits[vindication], f.crits[divineFury])
	}
}

// Condemn's casts bring Heaven's Finest though they deal no damage, and each stack has it last its whole
// time again, so Condemn alone keeps it up.
func TestHeavensFinest(t *testing.T) {
	const finest, stacks = 806516, 805390
	f := run(t, priority(build(t, templar.SpecZealot, only(finest)), nil, line{id: condemn}), 20)
	if f.uptime[stacks] < 290 {
		t.Errorf("Heaven's Finest up %.0f s of 300 with Condemn alone", f.uptime[stacks])
	}
}
