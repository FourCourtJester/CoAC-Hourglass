package tinker_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/tinker"
)

const (
	aether     = 653130
	aetherHit  = 653274
	pierced    = 653268
	brilliance = 653273
	detonation = 801798
	shrapnel   = 706648
	nanobots   = 801709
	nanobotHit = 573054
	symbiosis  = 805305
)

// Aether Augmentation takes Piercing's place for the fight, and has Innate Brilliance come from every fourth Scrap Shot.
func TestAetherAugmentation(t *testing.T) {
	fight := func(talents ...int) Fight {
		return Run(t, Priority(class.Build(t, tinker.SpecMechanics, Only(talents...)), Cast(aether), Cast(shot)), 50)
	}
	plain, bright := fight(), fight(572545)
	if plain.Casts[aether] != 1 || plain.Casts[aetherHit] < plain.Landed(shot) || plain.Casts[pierced] > 2 {
		t.Errorf("%.1f augments, %.1f Aether hits and %.1f Piercing ones", plain.Casts[aether], plain.Casts[aetherHit], plain.Casts[pierced])
	}
	if bright.Uptime[brilliance] == 0 || bright.Each(shot) <= plain.Each(shot)*1.02 {
		t.Errorf("%.0f sec of Innate Brilliance, and %.0f for a Scrap Shot of %.0f", bright.Uptime[brilliance], bright.Each(shot), plain.Each(shot))
	}
}

// Every Sticky Bomb leaves two mines, which Remote Detonation sets off.
func TestShrapnelMines(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(803074)), Cast(detonation), Cast(sticky)), 20)
	if f.Casts[detonation] < 3 || f.Casts[shrapnel] < f.Casts[detonation]*2 || f.Casts[shrapnel] > f.Casts[sticky]*2 {
		t.Errorf("%.1f mines from %.1f Sticky Bombs and %.1f detonations", f.Casts[shrapnel], f.Casts[sticky], f.Casts[detonation])
	}
	if each := f.Each(shrapnel); each < 150 || each > 500 {
		t.Errorf("a mine deals %.0f, want its 264 and the stats' share, less armor", each)
	}
	if none := Run(t, Priority(class.Build(t, tinker.SpecDemolition, None), Cast(detonation), Cast(sticky)), 5); none.Casts[detonation] != 0 {
		t.Error("Remote Detonation without the mines")
	}
}

// The Nanobot Swarm deals its damage every four seconds, and Combat Symbiosis lasts for twenty attacks at most.
func TestAllysGadgets(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecInvention, Only(nanobots, symbiosis)), Cast(nanobots), Cast(symbiosis), Cast(shot)), 20)
	if per := f.Casts[nanobotHit] / f.Casts[nanobots]; per < 13 || per > 15.01 {
		t.Errorf("%.1f hits for each Nanobot Swarm, want fifteen", per)
	}
	if per := f.Uptime[symbiosis] / f.Casts[symbiosis]; per <= 3 || per > 15 {
		t.Errorf("%.1f sec of each Combat Symbiosis, want fifteen at most", per)
	}
}
