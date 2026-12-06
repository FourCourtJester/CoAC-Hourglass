package coac

import "testing"

// What the server's `.rotation` command casts (CoARotationAssist.cpp's Allowed) at a level 60
// Grovekeeper's ranks: the spells that damage, aren't positive and take an enemy as their target.
func TestAssistCasts(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	for _, c := range []struct {
		name string
		id   int
		want bool
	}{
		{"Geode Barrage", 502776, true},
		{"Seismic Crash", 503264, true},
		{"Wildclaw", 520566, true},
		{"Seismic Spike", 582532, true},
		{"Stoneshard", 681536, true},
		{"Therazane's Rage", 503736, false}, // No damage.
		{"Neptulon's Wrath", 503721, false}, // Cast on the player.
		{"Seismic Wave", 572878, false},     // Cast at a location.
		{"Earthquake", 520745, false},       // Cast at a location.
		{"Primal Rush", 502724, false},      // A charge.
	} {
		s := spells.Spell(c.id)
		if s == nil {
			t.Errorf("%s: no spell %d", c.name, c.id)
			continue
		}
		if got := spells.AssistCasts(s); got != c.want {
			t.Errorf("%s (%d): AssistCasts %v, want %v", c.name, c.id, got, c.want)
		}
	}
}
