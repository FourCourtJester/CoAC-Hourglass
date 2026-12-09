package grovekeeper

import "testing"

// Shadowhide Claw's use in a 180 sec fight: the default rotation uses it as it's ready (0 and 120
// sec), and each of her abilities that lands in its 15 sec strikes once. In the 12/5 dummy log her
// 2 uses gave 40 strikes, 35 of which landed (it was fought from the front), 599 on average; the sim
// gets about 45, and 496 on average, short of the log's attack power as her other hits are.
func TestShadowhideInfusion(t *testing.T) {
	_, get := simAddon(t)

	if casts := get(312915).casts; casts != 2 {
		t.Errorf("Shadowhide Infusion used %.1f times, want 2", casts)
	}
	strike := get(312916)
	t.Logf("Shadowhide Strike: %.1f hits, %.0f avg", strike.landed, strike.damage/strike.landed)
	if strike.landed < 30 || strike.landed > 55 {
		t.Errorf("Shadowhide Strike hit %.1f times for 2 uses, want about 45", strike.landed)
	}
	if avg := strike.damage / strike.landed; avg < 400 || avg > 700 {
		t.Errorf("Shadowhide Strike averaged %.0f, want about 500", avg)
	}
}
