package classkit

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// attr1AllowWhileStealthed is the attribute of the spells that leave the caster stealthed (SPELL_ATTR1_ALLOW_WHILE_STEALTHED).
const attr1AllowWhileStealthed = 0x20

// longestWait is how long a character that begins the fight in stealth holds its swings for the rotation to attack first:
// room for an opener that doesn't end the stealth, like Reaper's Sinister Litany, and what follows it.
const longestWait = 3 * time.Second

// Stealth is a class's stealth. A character that begins the fight in it doesn't swing until something of its own has hit,
// or the stealth is over. The player's setting says whether it does (generic.StartsInStealth).
type Stealth struct {
	*core.Aura
	k *Kit
	// waits is true while the swings wait, which were melee or ranged ones.
	waits, melee, ranged bool
}

// NewStealth is the stealth whose aura that is. The class says what ends it, unless it's EndsWithAttacks.
func (k *Kit) NewStealth(aura *core.Aura) *Stealth {
	s := &Stealth{Aura: aura, k: k}
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { s.swings(sim) })
	core.MakePermanent(k.G.RegisterAura(core.Aura{
		Label: aura.Label + " Opener",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if result.Target != &k.G.Unit {
				s.swings(sim)
			}
		},
	}))
	return s
}

// EndsWithAttacks has the stealth end as the server's do (Spell::prepare and AttackerStateUpdate): with a swing, and as
// the character casts a spell that isn't allowed in stealth, whose hit is out of it already.
func (s *Stealth) EndsWithAttacks() *Stealth {
	s.k.stealths = append(s.k.stealths, s)
	core.MakePermanent(s.k.G.RegisterAura(core.Aura{
		Label: s.Label + " Swings",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskWhiteHit) {
				s.Deactivate(sim)
			}
		},
	}))
	return s
}

// Begin starts the fight in the stealth when the player has the character do so. A class's Reset calls it, after the
// Kit's. It says whether it did.
func (s *Stealth) Begin(sim *core.Simulation) bool {
	if !s.k.G.StartsInStealth(false) {
		return false
	}
	aa := &s.k.G.AutoAttacks
	s.melee, s.ranged = s.melee || aa.AutoSwingMelee, s.ranged || aa.AutoSwingRanged
	s.waits, aa.AutoSwingMelee, aa.AutoSwingRanged = true, false, false
	s.Activate(sim)
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: longestWait, OnAction: s.swings})
	return true
}

// swings has the character swing from now on, if it was waiting.
func (s *Stealth) swings(sim *core.Simulation) {
	if !s.waits {
		return
	}
	aa := &s.k.G.AutoAttacks
	s.waits, aa.AutoSwingMelee, aa.AutoSwingRanged = false, s.melee, s.ranged
	aa.EnableAutoSwing(sim)
}

// leaveStealth ends what a cast of the spell ends.
func (k *Kit) leaveStealth(sim *core.Simulation, a *coac.Ability) {
	if a.AttributesEx&attr1AllowWhileStealthed != 0 {
		return
	}
	for _, s := range k.stealths {
		s.Deactivate(sim)
	}
}
