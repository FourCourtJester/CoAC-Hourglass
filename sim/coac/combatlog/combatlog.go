// Package combatlog reads a WoWCombatLog.txt from the CoAC client (the 3.3.5 combat log format)
// and sums up one player's fights: damage, hits, crits and misses by spell, the Rage and mana their
// spells gave, and the auras they put up. It's for checking the sim against a real fight on a
// training dummy.
//
// A 3.3.5 line is
//
//	M/D HH:MM:SS.mmm  EVENT,srcGUID,"srcName",srcFlags,dstGUID,"dstName",dstFlags,params...
//
// and the params depend on the event's prefix (SWING, SPELL, SPELL_PERIODIC, RANGE, ...) and
// suffix (_DAMAGE, _MISSED, _ENERGIZE, _AURA_APPLIED, ...).
package combatlog

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MeleeID is the ID the summary files auto attacks under (SWING_DAMAGE and SWING_MISSED carry no
// spell).
const MeleeID = 0

// Combat log unit flags.
const (
	flagMine   = 0x1
	flagPlayer = 0x400
	// flagMinion is a pet, a guardian or a totem and the like.
	flagMinion = 0x1000 | 0x2000 | 0x4000
)

// leadIn is how long before the first damage a cast still counts as the fight's opener.
const leadIn = 4 * time.Second

// longestCast is the longest that a cast can have taken, to tell its start from an older one that was interrupted.
const longestCast = 12 * time.Second

// Power types in SPELL_ENERGIZE.
const (
	PowerMana   = 0
	PowerRage   = 1
	PowerEnergy = 3
)

// Event is one line of the log.
type Event struct {
	Time     time.Time
	Type     string
	Src, Dst Unit
	Params   []string
}

// Unit is an event's source or destination.
type Unit struct {
	GUID  string
	Name  string
	Flags int64
}

// Spell is one spell's (or the auto attacks') totals in a fight.
type Spell struct {
	ID     int32
	Name   string
	School int64
	// Casts counts SPELL_CAST_SUCCESS.
	Casts int
	// Hits, Crits and Glances count the direct hits; Ticks the periodic ones (crits included).
	Hits, Crits, Glances, Crushes int
	Ticks, TickCrits              int
	Damage                        float64
	// Resisted, Blocked and Absorbed are the parts of hits that didn't land.
	Resisted, Blocked, Absorbed float64
	// Misses are the attacks that didn't land at all, by miss type (MISS, DODGE, PARRY, RESIST, ...).
	Misses map[string]int
}

// Landed is the direct hits that landed: hits, crits and glancing blows.
func (s *Spell) Landed() int { return s.Hits + s.Crits + s.Glances + s.Crushes }

// Attempts is the direct hits and the misses.
func (s *Spell) Attempts() int {
	n := s.Landed()
	for _, m := range s.Misses {
		n += m
	}
	return n
}

// Energize is what one spell gave the player of one power.
type Energize struct {
	SpellID int32
	Name    string
	Power   int
	Count   int
	Amount  float64
}

// Aura is one aura's applications on one unit.
type Aura struct {
	SpellID int32
	Name    string
	// On is the unit the aura is on: the player or the target.
	On string
	// Applied counts SPELL_AURA_APPLIED, Refreshed SPELL_AURA_REFRESH, Doses SPELL_AURA_APPLIED_DOSE.
	Applied, Refreshed, Doses int
	// Uptime is the time it was up within the fight.
	Uptime   time.Duration
	upSince  time.Time
	up       bool
	maxDoses int
}

// MaxStacks is the most stacks the aura reached.
func (a *Aura) MaxStacks() int {
	if a.maxDoses == 0 && a.Applied > 0 {
		return 1
	}
	return a.maxDoses
}

// Fight is one stretch of the player fighting, split from the next by a gap with no damage.
type Fight struct {
	Player Unit
	// Target is the unit that took the most of the player's damage.
	Target     Unit
	Start, End time.Time
	Spells     map[int32]*Spell
	Energizes  []*Energize
	Auras      []*Aura
	// DamageTo is the player's damage by target name.
	DamageTo map[string]float64
	// Casts are what the player cast, in order, from shortly before the first damage.
	Casts []Cast
	// Minions are the player's pets and minions that dealt or missed anything, by name.
	Minions map[string]*Minion
}

// Cast is one spell that the player cast.
type Cast struct {
	SpellID int32
	Name    string
	// At is when the cast began, from the fight's start: before 0 for an opener that took time or flew.
	At time.Duration
}

// Minion is all the player's pets or minions of one name.
type Minion struct {
	Name string
	// Units is how many of them there were.
	Units  int
	Spells map[int32]*Spell
}

// Damage is what the minions of the name dealt.
func (m *Minion) Damage() float64 { return total(m.Spells) }

func total(spells map[int32]*Spell) float64 {
	d := 0.0
	for _, s := range spells {
		d += s.Damage
	}
	return d
}

// Duration is the time from the player's first damage to their last.
func (f *Fight) Duration() time.Duration { return f.End.Sub(f.Start) }

// Damage is the player's own damage to everything, without the minions'.
func (f *Fight) Damage() float64 { return total(f.Spells) }

// MinionDamage is all the player's pets' and minions' damage.
func (f *Fight) MinionDamage() float64 {
	d := 0.0
	for _, m := range f.Minions {
		d += m.Damage()
	}
	return d
}

// DPS is the player's damage a second, with the minions'.
func (f *Fight) DPS() float64 {
	if secs := f.Duration().Seconds(); secs > 0 {
		return (f.Damage() + f.MinionDamage()) / secs
	}
	return 0
}

// SortedSpells is the spells, the most damage first.
func (f *Fight) SortedSpells() []*Spell {
	out := make([]*Spell, 0, len(f.Spells))
	for _, s := range f.Spells {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Damage != out[j].Damage {
			return out[i].Damage > out[j].Damage
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Options picks the player and how fights split.
type Options struct {
	// Player is the player's name, as the log has it (a realm suffix is fine to leave off). Empty
	// picks the player the log marks as the logger's own ("mine") who dealt the most damage.
	Player string
	// Gap is how long with no damage from the player ends a fight. Zero means 15 sec.
	Gap time.Duration
}

// ReadEvents parses every line of a log. Lines it can't read are skipped and counted.
func ReadEvents(r io.Reader) (events []Event, skipped int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	year := time.Now().Year()
	for sc.Scan() {
		e, ok := parseLine(sc.Text(), year)
		if !ok {
			if strings.TrimSpace(sc.Text()) != "" {
				skipped++
			}
			continue
		}
		events = append(events, e)
	}
	return events, skipped, sc.Err()
}

// Read reads a log and sums up the player's fights in it, in order.
func Read(r io.Reader, opts Options) ([]*Fight, error) {
	events, _, err := ReadEvents(r)
	if err != nil {
		return nil, err
	}
	return Fights(events, opts)
}

// Fights sums up the player's fights from a log's events.
func Fights(events []Event, opts Options) ([]*Fight, error) {
	if opts.Gap == 0 {
		opts.Gap = 15 * time.Second
	}
	player, err := findPlayer(events, opts.Player)
	if err != nil {
		return nil, err
	}

	mine := owned(events, player)

	// The fights are the stretches of the damage that the player and the minions deal to others.
	type span struct{ start, end time.Time }
	var spans []span
	for _, e := range events {
		if e.Src.GUID != player.GUID && !mine[e.Src.GUID] || e.Dst.GUID == player.GUID || mine[e.Dst.GUID] || !isDamage(e.Type) {
			continue
		}
		if n := len(spans); n > 0 && e.Time.Sub(spans[n-1].end) <= opts.Gap {
			spans[n-1].end = e.Time
		} else {
			spans = append(spans, span{e.Time, e.Time})
		}
	}

	var fights []*Fight
	for _, sp := range spans {
		f := &Fight{Player: player, Start: sp.start, End: sp.end, Spells: map[int32]*Spell{}, DamageTo: map[string]float64{}, Minions: map[string]*Minion{}}
		f.Casts = casts(events, player, sp.start, sp.end)
		units := map[string]map[string]bool{}
		energizes := map[[2]int32]*Energize{}
		auras := map[string]*Aura{}
		targets := map[string]Unit{}
		for _, e := range events {
			if e.Time.Before(sp.start) {
				continue
			}
			if e.Time.After(sp.end) {
				break
			}
			if mine[e.Src.GUID] && e.Dst.GUID != player.GUID {
				f.addMinion(e, units, targets)
				continue
			}
			f.add(e, energizes, auras, targets)
		}
		for _, a := range auras {
			if a.up {
				a.Uptime += sp.end.Sub(a.upSince)
			}
			f.Auras = append(f.Auras, a)
		}
		sort.Slice(f.Auras, func(i, j int) bool {
			if f.Auras[i].On != f.Auras[j].On {
				return f.Auras[i].On < f.Auras[j].On
			}
			return f.Auras[i].SpellID < f.Auras[j].SpellID
		})
		for _, en := range energizes {
			f.Energizes = append(f.Energizes, en)
		}
		sort.Slice(f.Energizes, func(i, j int) bool {
			if f.Energizes[i].Power != f.Energizes[j].Power {
				return f.Energizes[i].Power < f.Energizes[j].Power
			}
			return f.Energizes[i].Amount > f.Energizes[j].Amount
		})
		best := 0.0
		for name, d := range f.DamageTo {
			if d > best {
				best, f.Target = d, targets[name]
			}
		}
		fights = append(fights, f)
	}
	return fights, nil
}

// Longest is the longest of the fights, or nil.
func Longest(fights []*Fight) *Fight {
	var best *Fight
	for _, f := range fights {
		if best == nil || f.Duration() > best.Duration() {
			best = f
		}
	}
	return best
}

func (f *Fight) add(e Event, energizes map[[2]int32]*Energize, auras map[string]*Aura, targets map[string]Unit) {
	fromPlayer, toPlayer := e.Src.GUID == f.Player.GUID, e.Dst.GUID == f.Player.GUID
	prefix, suffix, spell, rest := split(e)

	switch {
	case fromPlayer && suffix == "_CAST_SUCCESS" && spell != nil:
		spellIn(f.Spells, spell).Casts++

	case fromPlayer && !toPlayer && (suffix == "_DAMAGE" || suffix == "_MISSED"):
		f.strike(spellIn(f.Spells, spell), e, prefix, suffix, rest, targets)

	case toPlayer && suffix == "_ENERGIZE" && spell != nil:
		if len(rest) < 2 {
			return
		}
		power := int(num(rest[1]))
		key := [2]int32{spell.ID, int32(power)}
		en := energizes[key]
		if en == nil {
			en = &Energize{SpellID: spell.ID, Name: spell.Name, Power: power}
			energizes[key] = en
		}
		en.Count++
		en.Amount += num(rest[0])

	case strings.HasPrefix(suffix, "_AURA_") && spell != nil && (toPlayer || fromPlayer):
		on := "target"
		if toPlayer {
			on = "player"
		} else if e.Dst.GUID == "" {
			return
		}
		key := fmt.Sprintf("%s/%d", on, spell.ID)
		a := auras[key]
		if a == nil {
			a = &Aura{SpellID: spell.ID, Name: spell.Name, On: on}
			auras[key] = a
		}
		switch suffix {
		case "_AURA_APPLIED":
			a.Applied++
			if !a.up {
				a.up, a.upSince = true, e.Time
			}
		case "_AURA_REFRESH":
			a.Refreshed++
		case "_AURA_APPLIED_DOSE":
			a.Doses++
			if len(rest) >= 2 {
				if n := int(num(rest[1])); n > a.maxDoses {
					a.maxDoses = n
				}
			}
		case "_AURA_REMOVED":
			if a.up {
				a.Uptime += e.Time.Sub(a.upSince)
				a.up = false
			}
		}
	}
}

// split breaks an event into its prefix, its suffix, the spell it names (nil for SWING and
// events without one), and the params after the spell.
func split(e Event) (prefix, suffix string, spell *Spell, rest []string) {
	for _, p := range []string{"SPELL_PERIODIC", "SPELL_BUILDING", "SPELL", "RANGE", "SWING", "DAMAGE_SHIELD", "DAMAGE_SPLIT"} {
		if strings.HasPrefix(e.Type, p+"_") || e.Type == p {
			prefix = p
			break
		}
	}
	if prefix == "" {
		return "", "", nil, nil
	}
	suffix = strings.TrimPrefix(e.Type, prefix)
	switch prefix {
	case "DAMAGE_SHIELD", "DAMAGE_SPLIT":
		// These are spell damage with no prefix of their own.
		if suffix == "" {
			suffix = "_DAMAGE"
		}
	}
	if prefix == "SWING" {
		return prefix, suffix, nil, e.Params
	}
	if len(e.Params) < 3 {
		return prefix, suffix, nil, nil
	}
	id, err := strconv.ParseInt(e.Params[0], 0, 32)
	if err != nil {
		return prefix, suffix, nil, nil
	}
	return prefix, suffix, &Spell{ID: int32(id), Name: e.Params[1], School: int64(num(e.Params[2]))}, e.Params[3:]
}

func isDamage(t string) bool {
	return strings.HasSuffix(t, "_DAMAGE") || t == "DAMAGE_SHIELD" || t == "DAMAGE_SPLIT"
}

// findPlayer finds the named player, or else the logger's own player with the most damage.
func findPlayer(events []Event, name string) (Unit, error) {
	damage := map[string]float64{}
	units := map[string]Unit{}
	for _, e := range events {
		u := e.Src
		if u.GUID == "" || u.Flags&flagPlayer == 0 {
			continue
		}
		if name != "" {
			if strings.EqualFold(u.Name, name) || strings.EqualFold(strings.SplitN(u.Name, "-", 2)[0], name) {
				return u, nil
			}
			continue
		}
		if u.Flags&flagMine == 0 || !isDamage(e.Type) || len(e.Params) == 0 {
			continue
		}
		units[u.GUID] = u
		_, _, sp, rest := split(e)
		if sp == nil {
			rest = e.Params
		}
		if len(rest) > 0 {
			damage[u.GUID] += num(rest[0])
		}
	}
	if name != "" {
		return Unit{}, fmt.Errorf("combatlog: no player %q in the log", name)
	}
	best, guid := -1.0, ""
	for g, d := range damage {
		if d > best || d == best && g < guid {
			best, guid = d, g
		}
	}
	if guid == "" {
		return Unit{}, fmt.Errorf("combatlog: no damage from the logger's own player in the log")
	}
	return units[guid], nil
}

// parseLine reads one line, or reports false.
func parseLine(line string, year int) (Event, bool) {
	line = strings.TrimRight(line, "\r\n")
	i := strings.Index(line, "  ")
	if i < 0 {
		return Event{}, false
	}
	t, err := parseTime(line[:i], year)
	if err != nil {
		return Event{}, false
	}
	fields := splitFields(strings.TrimLeft(line[i:], " "))
	if len(fields) < 7 {
		return Event{}, false
	}
	return Event{
		Time:   t,
		Type:   fields[0],
		Src:    unit(fields[1:4]),
		Dst:    unit(fields[4:7]),
		Params: fields[7:],
	}, true
}

func unit(f []string) Unit {
	g := f[0]
	if g == "0x0000000000000000" || g == "0000000000000000" {
		g = ""
	}
	name := f[1]
	if name == "nil" {
		name = ""
	}
	flags, _ := strconv.ParseInt(f[2], 0, 64)
	return Unit{GUID: g, Name: name, Flags: flags}
}

// parseTime reads "M/D HH:MM:SS.mmm".
func parseTime(s string, year int) (time.Time, error) {
	var mo, d, h, mi int
	var sec float64
	if _, err := fmt.Sscanf(s, "%d/%d %d:%d:%f", &mo, &d, &h, &mi, &sec); err != nil {
		return time.Time{}, err
	}
	whole := int(sec)
	ns := int((sec - float64(whole)) * 1e9)
	return time.Date(year, time.Month(mo), d, h, mi, whole, ns, time.UTC).Round(time.Millisecond), nil
}

// splitFields splits on commas outside double quotes and drops the quotes.
func splitFields(s string) []string {
	var out []string
	var b strings.Builder
	quoted := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	return append(out, b.String())
}

func num(s string) float64 {
	if s == "nil" || s == "" {
		return 0
	}
	if strings.HasPrefix(s, "0x") {
		v, _ := strconv.ParseInt(s, 0, 64)
		return float64(v)
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func flag(f []string, i int) bool {
	return i < len(f) && f[i] != "nil" && f[i] != "" && f[i] != "0"
}
