package chronomancer

import (
	"slices"
	"testing"
	"time"
)

// schedule is when the spell ticks on a target, in milliseconds after it's applied once, by a caster
// with that much spell haste.
func schedule(spec, id int, haste float64, rule func(*periodic)) []int {
	c := bare(spec)
	c.g.CastSpeed = 1 / haste
	a := c.ability(c.spells.Spell(id))
	p := &periodic{
		c: c, a: a,
		period: time.Duration(a.Effect(0).Amplitude) * time.Millisecond,
		length: func() time.Duration { return length(a) },
	}
	rule(p)
	st := &ticks{ends: p.length()}
	var out []int
	for at := p.start(st, 0, false); at <= st.ends; at += p.next(st, at) {
		out = append(out, int(at/time.Millisecond))
	}
	return out
}

// Decomposition's ticks, as the server's conformance run read them: they come faster as it runs, and
// haste gives more of them in the same time.
func TestDecompositionAccelerates(t *testing.T) {
	plain := schedule(SpecInfinite, 802597, 1, (*periodic).accelerating)
	if want := []int{4000, 7200, 9600, 11200, 12800, 14400, 16000, 17333, 18666, 19999}; !slices.Equal(plain, want) {
		t.Errorf("Decomposition ticks at %v, want %v", plain, want)
	}
	hasted := schedule(SpecInfinite, 802597, 1.4, (*periodic).accelerating)
	if len(hasted) != 17 || !slices.Equal(hasted[:5], []int{2857, 5306, 7347, 8980, 10205}) {
		t.Errorf("Decomposition with 40%% haste ticks at %v, want 17 ticks from 2857, 5306, 7347, 8980, 10205", hasted)
	}
}

// Haste gives Timerend and Melt Reality more ticks in the same time. Unmake ticks as it lands, and
// haste changes nothing but how soon it's done, and that only with Gift of the Timeways.
func TestHastedPeriods(t *testing.T) {
	bursting := func(gift bool) func(*periodic) {
		return func(p *periodic) { p.bursting(func() bool { return gift }) }
	}
	for _, want := range []struct {
		name        string
		id          int
		haste       float64
		rule        func(*periodic)
		ticks       int
		first, last int
	}{
		{"Timerend", 572578, 1, (*periodic).steady, 6, 1000, 6000},
		{"Timerend with 50% haste", 572578, 1.5, (*periodic).steady, 9, 666, 5994},
		{"Melt Reality", 572835, 1, (*periodic).steady, 9, 4000, 36000},
		{"Melt Reality with 50% haste", 572835, 1.5, (*periodic).steady, 13, 2666, 34658},
		{"Unmake", 574345, 1, bursting(false), 7, 0, 1500},
		{"Unmake with 50% haste", 574345, 1.5, bursting(false), 7, 0, 1500},
		{"Unmake with 50% haste and the Gift", 574345, 1.5, bursting(true), 7, 0, 996},
		{"Arc Collision with no fragments", arcCollision, 1, bursting(false), 3, 0, 4000},
	} {
		got := schedule(SpecInfinite, want.id, want.haste, want.rule)
		if len(got) != want.ticks || got[0] != want.first || got[len(got)-1] != want.last {
			t.Errorf("%s ticks at %v, want %d ticks from %d to %d", want.name, got, want.ticks, want.first, want.last)
		}
	}
}

// A rank learned early keeps less of its spell power: Timerend's last rank is level 52.
func TestLevelPenalty(t *testing.T) {
	c := bare(SpecInfinite)
	for id, want := range map[int]float64{572578: 0.19 * 58 / 60, 574345: 0.12, 567544: 2, 582760: 0.250505} {
		a := c.ability(c.spells.Spell(id))
		sp := a.Bonus.DotBonus + a.Bonus.DirectBonus
		if diff := sp - want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("%s takes %.4f of spell power, want %.4f", a.SpellName, sp, want)
		}
	}
}
