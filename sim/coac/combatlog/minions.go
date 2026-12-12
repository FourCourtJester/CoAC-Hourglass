package combatlog

import "time"

// owned are the GUIDs of the player's pets and minions: what the player, or one of them, summoned in the log, and, when
// the log is the player's own, what its flags say is the logger's. A pet that was there before the log began has only
// its flags.
func owned(events []Event, player Unit) map[string]bool {
	mine := map[string]bool{}
	for _, e := range events {
		if e.Type == "SPELL_SUMMON" && e.Dst.GUID != "" && (e.Src.GUID == player.GUID || mine[e.Src.GUID]) {
			mine[e.Dst.GUID] = true
		}
		if player.Flags&flagMine == 0 {
			continue
		}
		for _, u := range []Unit{e.Src, e.Dst} {
			if u.GUID != "" && u.GUID != player.GUID && u.Flags&flagMine != 0 && u.Flags&flagPlayer == 0 && u.Flags&flagMinion != 0 {
				mine[u.GUID] = true
			}
		}
	}
	return mine
}

// casts are what the player cast from shortly before the fight's first damage to its last. A spell with a cast time
// counts from when it began.
func casts(events []Event, player Unit, start, end time.Time) []Cast {
	var out []Cast
	began := map[int32]time.Time{}
	for _, e := range events {
		if e.Src.GUID != player.GUID || e.Time.Before(start.Add(-leadIn-longestCast)) || e.Time.After(end) {
			continue
		}
		_, suffix, spell, _ := split(e)
		if spell == nil {
			continue
		}
		switch suffix {
		case "_CAST_START":
			began[spell.ID] = e.Time
		case "_CAST_FAILED":
			delete(began, spell.ID)
		case "_CAST_SUCCESS":
			at := e.Time
			if from, ok := began[spell.ID]; ok && at.Sub(from) <= longestCast {
				at = from
			}
			delete(began, spell.ID)
			if !e.Time.Before(start.Add(-leadIn)) {
				out = append(out, Cast{SpellID: spell.ID, Name: spell.Name, At: at.Sub(start)})
			}
		}
	}
	return out
}

// addMinion counts what one of the player's pets or minions did. units are the GUIDs seen of each name.
func (f *Fight) addMinion(e Event, units map[string]map[string]bool, targets map[string]Unit) {
	prefix, suffix, spell, rest := split(e)
	if suffix != "_DAMAGE" && suffix != "_MISSED" && suffix != "_CAST_SUCCESS" || e.Dst.GUID == f.Player.GUID {
		return
	}
	m := f.Minions[e.Src.Name]
	if m == nil {
		m = &Minion{Name: e.Src.Name, Spells: map[int32]*Spell{}}
		f.Minions[e.Src.Name], units[e.Src.Name] = m, map[string]bool{}
	}
	if !units[e.Src.Name][e.Src.GUID] {
		units[e.Src.Name][e.Src.GUID] = true
		m.Units++
	}
	s := spellIn(m.Spells, spell)
	if suffix == "_CAST_SUCCESS" {
		s.Casts++
		return
	}
	f.strike(s, e, prefix, suffix, rest, targets)
}

// spellIn is the spell's totals among these, or the auto attacks' for no spell.
func spellIn(spells map[int32]*Spell, sp *Spell) *Spell {
	if sp == nil {
		sp = &Spell{ID: MeleeID, Name: "Melee", School: 1}
	}
	s := spells[sp.ID]
	if s == nil {
		s = &Spell{ID: sp.ID, Name: sp.Name, School: sp.School}
		spells[sp.ID] = s
	}
	return s
}

// strike counts a hit, a tick or a miss of the spell's.
func (f *Fight) strike(s *Spell, e Event, prefix, suffix string, rest []string, targets map[string]Unit) {
	if suffix == "_MISSED" {
		if len(rest) < 1 {
			return
		}
		if s.Misses == nil {
			s.Misses = map[string]int{}
		}
		s.Misses[rest[0]]++
		return
	}
	if len(rest) < 6 {
		return
	}
	amount := num(rest[0])
	s.Damage += amount
	s.Resisted += num(rest[3])
	s.Blocked += num(rest[4])
	s.Absorbed += num(rest[5])
	crit, glancing, crushing := flag(rest, 6), flag(rest, 7), flag(rest, 8)
	switch {
	case prefix == "SPELL_PERIODIC":
		s.Ticks++
		if crit {
			s.TickCrits++
		}
	case crit:
		s.Crits++
	case glancing:
		s.Glances++
	case crushing:
		s.Crushes++
	default:
		s.Hits++
	}
	f.DamageTo[e.Dst.Name] += amount
	targets[e.Dst.Name] = e.Dst
}
