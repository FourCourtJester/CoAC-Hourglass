package primalist

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Ekawa's weights: spell power and her ratings are worth damage, what she doesn't use (ranged attack
// power) or has capped (PvE Power) is worth nothing, and the link that comes back carries them in w.
func TestEkawaWeights(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 120
	encounter.Targets = []*proto.Target{dynamicDummy()}
	req := &proto.CoacWeightsRequest{
		Sim: &proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(ekawaAddon(t), nil, nil, nil),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{Iterations: 4000, RandomSeed: 7},
		},
		Stats: []string{"spellPower", "crit", "haste", "rangedAttackPower", "pvePower", "mainHandDps", "offHandDps"},
	}
	progress := make(chan *proto.ProgressMetrics, 1000)
	result := coac.Weights(req, progress)
	if result.Error != "" {
		t.Fatal(result.Error)
	}
	var final *proto.CoacWeightsResult
	sims := int32(0)
	for p := range progress {
		if p.FinalCoacWeights != nil {
			final = p.FinalCoacWeights
		}
		sims = max(sims, p.CompletedSims)
	}
	// She has under a step of spell power (17) and haste (17), so they are measured upward only:
	// the baseline, spell power 1, crit 2, haste 1, ranged attack power 2, PvE Power 2, main hand 2,
	// off hand 2.
	if final != result || sims != 13 {
		t.Errorf("progress ended with %v after %d sims, want the result after 13", final, sims)
	}

	got := map[string]*proto.CoacWeight{}
	for _, w := range result.Weights {
		got[w.Stat] = w
	}
	for _, stat := range []string{"spellPower", "crit", "haste", "mainHandDps", "offHandDps"} {
		if w := got[stat]; w.Weight <= 0 || w.Stderr >= w.Weight {
			t.Errorf("%s: %.4f ± %.4f DPS a point, want clearly above 0", stat, w.Weight, w.Stderr)
		}
	}
	if w := got["rangedAttackPower"]; w.Weight != 0 {
		t.Errorf("ranged attack power is worth %.4f DPS a point, want 0", w.Weight)
	}
	// Her gear has 495 PvE Power, the cap: more is worth nothing, though less would cost damage.
	if w := got["pvePower"]; w.Weight != 0 {
		t.Errorf("PvE Power at the cap is worth %.4f DPS a point, want 0", w.Weight)
	}
	// Her strikes use the main hand, and the off hand's white hits do half damage: a point of DPS is
	// worth more on the main hand.
	if mh, oh := got["mainHandDps"], got["offHandDps"]; mh.Weight <= oh.Weight || mh.Step != coac.WeightStepWeapon {
		t.Errorf("main hand %.3f a point (step %v), off hand %.3f: want the main hand worth more", mh.Weight, mh.Step, oh.Weight)
	}
	if result.Dps <= 0 {
		t.Errorf("baseline DPS %.1f", result.Dps)
	}
	if !strings.Contains(result.Link, "w=mhd") || !strings.Contains(result.Link, "_ohd") || !strings.Contains(result.Link, "_crit") {
		t.Errorf("return link has no weights: %s", result.Link)
	}
	t.Logf("off hand %.3f±%.3f", got["offHandDps"].Weight, got["offHandDps"].Stderr)
	t.Logf("%.1f DPS; sp %.3f±%.3f crit %.3f±%.3f haste %.3f±%.3f", result.Dps,
		got["spellPower"].Weight, got["spellPower"].Stderr, got["crit"].Weight, got["crit"].Stderr,
		got["haste"].Weight, got["haste"].Stderr)
}
