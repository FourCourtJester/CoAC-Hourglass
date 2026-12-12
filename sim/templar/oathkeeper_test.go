package templar_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/templar"
)

const (
	reckoning       = 572741
	reckoningTalent = 805421
)

// Reckoning costs nothing and gives 15 Energy, which pays for more Lunges.
func TestReckoningGivesEnergy(t *testing.T) {
	plain := run(t, priority(build(t, templar.SpecOathkeeper, none), nil, line{id: lunge}), 20)
	with := run(t, priority(build(t, templar.SpecOathkeeper, only(reckoningTalent)), nil, line{id: lunge}, line{id: reckoning}), 20)
	if with.casts[reckoning] < 30 || with.casts[lunge] < 1.1*plain.casts[lunge] {
		t.Errorf("%.0f Lunges with %.0f Reckonings, %.0f with none", with.casts[lunge], with.casts[reckoning], plain.casts[lunge])
	}
}

// Eternal Blessing has every Oath Breaker strike around the character.
func TestEternalBlessing(t *testing.T) {
	const eternal, eternalHit = 705300, 707111
	f := run(t, priority(build(t, templar.SpecOathkeeper, only(eternal, 92109)), nil,
		line{id: eternal}, line{id: lunge, aura2: oathChain, belowAura: "1"}, line{id: chastise, aura: eternal}), 10)
	if f.casts[eternalHit] < 30 || !near(f.casts[eternalHit], f.casts[chastise], 0.01) {
		t.Errorf("%.0f strikes for %.0f Chastises", f.casts[eternalHit], f.casts[chastise])
	}
}

// Duty Calls raises every school's damage by 2% for each of five Oaths.
func TestDutyCalls(t *testing.T) {
	swing := func(take ...int) float64 {
		f := run(t, priority(build(t, templar.SpecOathkeeper, only(take...)), nil, line{id: lunge}), 100)
		return f.each(auto)
	}
	if got := swing(705286) / swing(); !near(got, 1.09, 0.03) {
		t.Errorf("swings deal %.3f times as much, want nearly 1.10", got)
	}
}

// Faith Guard answers Chastise only while a Libram is up.
func TestFaithGuard(t *testing.T) {
	const faithGuard, faithLine = 705259, 706466
	lines := []line{{id: consecration}, {id: lunge, aura2: oathChain, belowAura: "1"}, {id: chastise}}
	f := run(t, priority(build(t, templar.SpecOathkeeper, only(faithGuard, 92109)), nil, lines...), 10)
	without := run(t, priority(build(t, templar.SpecOathkeeper, only(faithGuard, 92109)), nil, lines[1:]...), 5)
	if f.casts[faithLine] < 10 || f.casts[faithLine] > 0.4*f.casts[chastise] || without.casts[faithLine] != 0 {
		t.Errorf("%.0f lines for %.0f Chastises, and %.0f with no Libram", f.casts[faithLine], f.casts[chastise], without.casts[faithLine])
	}
}
