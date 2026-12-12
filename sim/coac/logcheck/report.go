package logcheck

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/combatlog"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// spellTotals is one spell's totals in a fight, of the log's or of the sim's on average.
type spellTotals struct {
	name                                string
	casts, landed, crits, missed, dealt float64
}

func (s spellTotals) each() float64 { return share(s.dealt, s.landed) }

// share is a of b, 0 with none.
func share(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return a / b
}

const (
	// A spell is worth a look when the log has it land this often, and its average hit is this far from the sim's.
	enoughHits = 15
	farOff     = 0.05
)

// Report is the fight's tables, in Markdown, the log's numbers before the sim's.
func (c *Check) Report() string {
	var b strings.Builder
	own, minions := c.simmed()
	logged, loggedMinions := fromLog(c.Fight.Spells), c.minionSpells()

	c.heading(&b)
	c.worthALook(&b, logged, own, "")
	c.worthALook(&b, loggedMinions, minions, " (minions)")
	fmt.Fprintf(&b, "\n\n## Spells\n\n")
	c.spellTable(&b, logged, own)
	if len(loggedMinions) > 0 || len(minions) > 0 {
		fmt.Fprintf(&b, "\n## Pets and minions\n\n")
		c.minionTable(&b)
		fmt.Fprintln(&b)
		c.spellTable(&b, loggedMinions, minions)
	}
	c.gainTable(&b)
	c.auraTable(&b)
	return b.String()
}

// player is the sim's character in the results.
func (c *Check) player() *proto.UnitMetrics { return c.Result.RaidMetrics.Parties[0].Players[0] }

func (c *Check) seconds() float64 { return c.Fight.Duration().Seconds() }

func (c *Check) heading(b *strings.Builder) {
	fmt.Fprintf(b, "# %s, %s, on %s\n\n", c.Fight.Player.Name, c.Spec, c.Fight.Target.Name)
	fmt.Fprintf(b, "%.1f sec against level %d with %.0f armor, and %d fights in the sim.\n\n| | DPS |\n|---|---|\n| The log | %.0f |\n",
		c.seconds(), c.Options.Level, c.Options.Armor, c.Options.Iterations, c.Fight.DPS())
	if !c.Options.DefaultRotation {
		fmt.Fprintf(b, "| The sim, with the log's casts where it can | %.0f |\n", c.player().Dps.Avg)
	}
	fmt.Fprintf(b, "| The sim, with the default rotation | %.0f |\n", c.DefaultDPS)
	at, of := c.atSimsDamage()
	if of > 0 {
		fmt.Fprintf(b, "\n**Had each of the log's hits dealt what the sim's do on average, the log's damage would be %+.1f%%.** That leaves out what was cast and when, and covers %.0f%% of the log's damage.\n",
			(at/of-1)*100, 100*of/(c.Fight.Damage()+c.Fight.MinionDamage()))
	}
	if len(c.Unplayed) > 0 {
		names := make([]string, len(c.Unplayed))
		for i, u := range c.Unplayed {
			names[i] = fmt.Sprintf("%s %d (%d)", u.Name, u.ID, u.Times)
		}
		fmt.Fprintf(b, "\nCasts in the log that a rotation can't name, so the sim left them out. Some are brought by other spells: %s.\n", strings.Join(names, ", "))
	}
}

// atSimsDamage is what the log's hits would have dealt at the sim's average for each spell, of those that both have, and what
// they did deal.
func (c *Check) atSimsDamage() (at, of float64) {
	own, minions := c.simmed()
	count := func(log, sim map[int32]spellTotals) {
		for id, l := range log {
			if s := sim[id]; s.landed > 0 && s.dealt > 0 && l.landed > 0 {
				at += l.landed * s.each()
				of += l.dealt
			}
		}
	}
	count(fromLog(c.Fight.Spells), own)
	count(c.minionSpells(), minions)
	return at, of
}

// minionSpells are the spells of all the minions in the log.
func (c *Check) minionSpells() map[int32]spellTotals {
	out := map[int32]spellTotals{}
	for _, m := range c.Fight.Minions {
		for id, s := range fromLog(m.Spells) {
			out[id] = add(out[id], s)
		}
	}
	return out
}

// worthALook lists the spells whose average hit is far from the sim's, the most damage first.
func (c *Check) worthALook(b *strings.Builder, log, sim map[int32]spellTotals, whose string) {
	for _, id := range byDamage(log, sim) {
		l, s := log[id], sim[id]
		if l.landed < enoughHits || s.landed == 0 {
			continue
		}
		if off := l.each()/s.each() - 1; math.Abs(off) >= farOff {
			fmt.Fprintf(b, "\n- **%s %d%s:** the log's average hit is %+.0f%% of the sim's, over %.0f hits.", c.name(id), id, whose, off*100, l.landed)
		}
	}
}

func (c *Check) spellTable(b *strings.Builder, log, sim map[int32]spellTotals) {
	fmt.Fprintln(b, "| Spell | ID | Casts log / sim | Landed log / sim | Crit log / sim | Missed log / sim | Average hit log / sim | DPS log / sim |")
	fmt.Fprintln(b, "|---|---|---|---|---|---|---|---|")
	for _, id := range byDamage(log, sim) {
		l, s := log[id], sim[id]
		fmt.Fprintf(b, "| %s | %d | %.0f / %.1f | %.0f / %.1f | %s / %s | %s / %s | %s / %s | %.1f / %.1f |\n",
			c.name(id), id, l.casts, s.casts, l.landed, s.landed,
			percent(l.crits, l.landed), percent(s.crits, s.landed),
			percent(l.missed, l.landed+l.missed), percent(s.missed, s.landed+s.missed),
			average(l), average(s), l.dealt/c.seconds(), s.dealt/c.seconds())
	}
}

// minionTable is what each kind of minion dealt. The sim's names needn't be the game's.
func (c *Check) minionTable(b *strings.Builder) {
	fmt.Fprintln(b, "| Pets and minions | How many | DPS |")
	fmt.Fprintln(b, "|---|---|---|")
	for _, name := range sortedKeys(c.Fight.Minions) {
		m := c.Fight.Minions[name]
		fmt.Fprintf(b, "| %s, in the log | %d | %.1f |\n", name, m.Units, m.Damage()/c.seconds())
	}
	dealt, count := map[string]float64{}, map[string]int{}
	for _, pet := range c.player().Pets {
		for _, s := range fromSim(pet, c.Options.Iterations) {
			dealt[pet.Name] += s.dealt
		}
		count[pet.Name]++
	}
	for _, name := range sortedKeys(dealt) {
		if dealt[name] > 0 {
			fmt.Fprintf(b, "| %s, in the sim | up to %d | %.1f |\n", name, count[name], dealt[name]/c.seconds())
		}
	}
}

// gainTable is the mana, Rage and other power that each spell gave.
func (c *Check) gainTable(b *strings.Builder) {
	type key struct {
		power string
		id    int32
	}
	log, sim := map[key]float64{}, map[key]float64{}
	powers := map[int]string{0: "Mana", 1: "Rage", 2: "Focus", 3: "Energy", 6: "Runic Power"}
	for _, e := range c.Fight.Energizes {
		name := powers[e.Power]
		if name == "" {
			name = fmt.Sprintf("Power %d", e.Power)
		}
		log[key{name, e.SpellID}] += e.Amount
	}
	types := map[proto.ResourceType]string{
		proto.ResourceType_ResourceTypeMana: "Mana", proto.ResourceType_ResourceTypeRage: "Rage",
		proto.ResourceType_ResourceTypeEnergy: "Energy", proto.ResourceType_ResourceTypeRunicPower: "Runic Power",
	}
	for _, r := range c.player().Resources {
		if name, id := types[r.Type], r.Id.GetSpellId(); r.Gain > 0 && id != 0 && name != "" {
			sim[key{name, id}] += r.Gain / float64(c.Options.Iterations)
		}
	}
	keys := union(log, sim)
	if len(keys) == 0 {
		return
	}
	slices.SortFunc(keys, func(x, y key) int {
		return first(strings.Compare(x.power, y.power), cmp.Compare(max(log[y], sim[y]), max(log[x], sim[x])), cmp.Compare(x.id, y.id))
	})
	fmt.Fprintf(b, "\n## Power gained\n\n| Spell | ID | Power | Log | Sim |\n|---|---|---|---|---|\n")
	for _, k := range keys {
		fmt.Fprintf(b, "| %s | %d | %s | %.0f | %.0f |\n", c.name(k.id), k.id, k.power, log[k], sim[k])
	}
}

// auraTable is how often each aura came up, and for how much of the fight.
func (c *Check) auraTable(b *strings.Builder) {
	type key struct {
		on string
		id int32
	}
	log, sim := map[key]*combatlog.Aura{}, map[key]*proto.AuraMetrics{}
	for _, a := range c.Fight.Auras {
		log[key{a.On, a.SpellID}] = a
	}
	for on, auras := range map[string][]*proto.AuraMetrics{"player": c.player().Auras, "target": c.Result.EncounterMetrics.Targets[0].Auras} {
		for _, a := range auras {
			if id := a.Id.GetSpellId(); id != 0 && a.ProcsAvg > 0 {
				sim[key{on, id}] = a
			}
		}
	}
	keys := union(log, sim)
	slices.SortFunc(keys, func(x, y key) int { return first(strings.Compare(x.on, y.on), cmp.Compare(x.id, y.id)) })
	fmt.Fprintf(b, "\n## Auras\n\n| Aura | ID | On | Applied log / sim | Uptime log / sim |\n|---|---|---|---|---|\n")
	for _, k := range keys {
		applied, up := [2]string{"-", "-"}, [2]string{"-", "-"}
		if a := log[k]; a != nil {
			applied[0], up[0] = fmt.Sprint(a.Applied), percent(a.Uptime.Seconds(), c.seconds())
		}
		if a := sim[k]; a != nil {
			applied[1], up[1] = fmt.Sprintf("%.1f", a.ProcsAvg), percent(a.UptimeSecondsAvg, c.seconds())
		}
		fmt.Fprintf(b, "| %s | %d | %s | %s / %s | %s / %s |\n", c.name(k.id), k.id, k.on, applied[0], applied[1], up[0], up[1])
	}
}

// simmed are the sim's spells, the character's own and its minions'.
func (c *Check) simmed() (own, minions map[int32]spellTotals) {
	own, minions = fromSim(c.player(), c.Options.Iterations), map[int32]spellTotals{}
	for _, pet := range c.player().Pets {
		for id, s := range fromSim(pet, c.Options.Iterations) {
			minions[id] = add(minions[id], s)
		}
	}
	return own, minions
}

// fromLog are the log's spells. Ticks count as hits, as most of the sim's do.
func fromLog(spells map[int32]*combatlog.Spell) map[int32]spellTotals {
	out := map[int32]spellTotals{}
	for id, s := range spells {
		out[id] = spellTotals{
			casts: float64(s.Casts), landed: float64(s.Landed() + s.Ticks), crits: float64(s.Crits + s.TickCrits),
			missed: float64(s.Attempts() - s.Landed()), dealt: s.Damage,
		}
	}
	return out
}

// fromSim are a unit's spells in the sim, for each fight, that did anything.
func fromSim(unit *proto.UnitMetrics, iterations int32) map[int32]spellTotals {
	out := map[int32]spellTotals{}
	for _, a := range unit.Actions {
		id := a.Id.GetSpellId()
		swing := a.Id.GetOtherId() == proto.OtherAction_OtherActionAttack || a.Id.GetOtherId() == proto.OtherAction_OtherActionShoot
		if id == 0 && !swing {
			continue
		}
		total := spellTotals{}
		for _, t := range a.Targets {
			total = add(total, spellTotals{
				casts: float64(t.Casts), landed: float64(t.Hits + t.Crits + t.Glances + t.Blocks), crits: float64(t.Crits),
				missed: float64(t.Misses + t.Dodges + t.Parries), dealt: t.Damage,
			})
		}
		if total.casts > 0 || total.dealt > 0 {
			n := 1 / float64(iterations)
			out[id] = add(out[id], spellTotals{casts: total.casts * n, landed: total.landed * n, crits: total.crits * n, missed: total.missed * n, dealt: total.dealt * n})
		}
	}
	return out
}

func add(a, b spellTotals) spellTotals {
	a.casts, a.landed, a.crits, a.missed, a.dealt = a.casts+b.casts, a.landed+b.landed, a.crits+b.crits, a.missed+b.missed, a.dealt+b.dealt
	return a
}

// name is the spell's in the data, or as the log has it.
func (c *Check) name(id int32) string {
	if id == combatlog.MeleeID {
		return "Auto attacks"
	}
	_, spells := coac.SimData()
	if s := spells.Spell(int(id)); s != nil {
		return s.SpellName
	}
	if s := c.Fight.Spells[id]; s != nil {
		return s.Name
	}
	for _, m := range c.Fight.Minions {
		if s := m.Spells[id]; s != nil {
			return s.Name
		}
	}
	for _, e := range c.Fight.Energizes {
		if e.SpellID == id {
			return e.Name
		}
	}
	for _, a := range c.Fight.Auras {
		if a.SpellID == id {
			return a.Name
		}
	}
	return "?"
}

// byDamage are the spells of either, the most damage first.
func byDamage(log, sim map[int32]spellTotals) []int32 {
	ids := union(log, sim)
	slices.SortFunc(ids, func(a, b int32) int {
		return first(cmp.Compare(max(log[b].dealt, sim[b].dealt), max(log[a].dealt, sim[a].dealt)), cmp.Compare(a, b))
	})
	return ids
}

func percent(a, b float64) string {
	if b <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*a/b)
}

func average(s spellTotals) string {
	if s.landed <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f", s.each())
}

// first is the first of the comparisons that tells the two apart.
func first(comparisons ...int) int {
	for _, c := range comparisons {
		if c != 0 {
			return c
		}
	}
	return 0
}

// union are the keys of either map, in no order.
func union[K comparable, A, B any](a map[K]A, b map[K]B) []K {
	var out []K
	for k := range a {
		out = append(out, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := union(m, map[string]V{})
	slices.Sort(out)
	return out
}
