package coac

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

const (
	attr1Channeled1           = 0x00000004 // SPELL_ATTR1_IS_CHANNELED
	attr1Channeled2           = 0x00000040 // SPELL_ATTR1_IS_SELF_CHANNELED
	attr2KeepsCombatTimers    = 0x00020000 // SPELL_ATTR2_DO_NOT_RESET_COMBAT_TIMERS
	attr6InstantKeepsSwings   = 0x02000000 // SPELL_ATTR6_DOESNT_RESET_SWING_TIMER_IF_INSTANT
	interruptFlagResetsSwings = 0x08       // SPELL_INTERRUPT_FLAG_INTERRUPT
)

// IsChanneled is SpellInfo::IsChanneled.
func (s *Spell) IsChanneled() bool {
	return s.AttributesEx&(attr1Channeled1|attr1Channeled2) != 0
}

// Swings is what casting the spell does to the caster's swing timers (Spell::IsAutoActionResetSpell,
// Spell::_cast and Unit::Update). A triggered cast does nothing to them.
func (s *Spell) Swings() core.SwingEffect {
	keeps := s.AttributesEx2&attr2KeepsCombatTimers != 0
	swings := core.SwingEffect{
		Reset:     s.InterruptFlags&interruptFlagResetsSwings != 0 && !keeps,
		CastTime:  s.CastTimeMs() > 0 || s.AttributesEx6&attr6InstantKeepsSwings != 0,
		Pause:     keeps && (s.IsChanneled() || s.CastTimeMs() > 0),
		StopsWand: true,
	}
	if s.IsChanneled() && s.DurationMs() > 0 {
		swings.Channel = time.Duration(s.DurationMs()) * time.Millisecond
	}
	return swings
}
