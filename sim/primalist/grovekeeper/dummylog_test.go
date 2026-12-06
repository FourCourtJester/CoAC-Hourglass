package grovekeeper

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/combatlog"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// TestDummyLog puts a real dummy fight next to the sim's Ekawa over the same time. It needs a
// combat log, so it's skipped unless COAC_DUMMY_LOG names one:
//
//	COAC_DUMMY_LOG=~/WoWCombatLog.txt go test ./sim/primalist/grovekeeper -run TestDummyLog -v
//
// It takes the longest fight in the log. COAC_DUMMY_PLAYER picks the player (the logger's own by
// default), COAC_DUMMY_LEVEL and COAC_DUMMY_ARMOR set the dummy's level and armor (by default
// the Dynamic Training Dummy's: see dynamicDummy), and COAC_DUMMY_REPORT writes the table to a file as well. COAC_DUMMY_LINK
// names a file with the character's Masterwork link, read against the web sim's full data, in
// place of the saved Ekawa.
func TestDummyLog(t *testing.T) {
	path := os.Getenv("COAC_DUMMY_LOG")
	if path == "" {
		t.Skip("set COAC_DUMMY_LOG to a WoWCombatLog.txt to compare it with the sim")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fights, err := combatlog.Read(f, combatlog.Options{Player: os.Getenv("COAC_DUMMY_PLAYER")})
	if err != nil {
		t.Fatal(err)
	}
	fight := combatlog.Longest(fights)
	if fight == nil || fight.Duration().Seconds() < 10 {
		t.Fatalf("no fight of 10 sec or more in the log (%d fights)", len(fights))
	}

	target := dynamicDummy()
	if os.Getenv("COAC_DUMMY_LEVEL") != "" {
		target.Level = int32(envNum(t, "COAC_DUMMY_LEVEL"))
	}
	if os.Getenv("COAC_DUMMY_ARMOR") != "" {
		target.Stats[stats.Armor] = envNum(t, "COAC_DUMMY_ARMOR")
	}
	player := ekawa(t, nil)
	if path := os.Getenv("COAC_DUMMY_LINK"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		webdata.Load()
		player.Coac = &proto.CoacPlayer{Link: strings.TrimSpace(string(b))}
	}
	const iterations = 200
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = fight.Duration().Seconds()
	encounter.Targets = []*proto.Target{target}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}

	report := dummyReport(t, fight, result, target, iterations)
	t.Log("\n" + report)
	if out := os.Getenv("COAC_DUMMY_REPORT"); out != "" {
		if err := os.WriteFile(out, []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// dynamicDummy is the Dynamic Training Dummy (967254) a level 60 character fights. The server's
// npc_advanced_training_dummy sets it to the player's level and gives it that level's base armor
// (creature_classlevelstats): 3750 for a warrior class creature at 60, with no armor modifier.
// The 12/5 log fits that: 10% of her swings glanced, as at an equal level. The dummy's class and
// armor modifier aren't in the server code we have, so the armor is the likely value, not a
// known one.
func dynamicDummy() *proto.Target {
	target := core.NewDefaultTarget()
	target = &proto.Target{Level: 60, Stats: append([]float64(nil), target.Stats...), MobType: target.MobType}
	target.Stats[stats.Armor] = 3750
	return target
}

func envNum(t *testing.T, name string) float64 {
	v, err := strconv.ParseFloat(os.Getenv(name), 64)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

// simSpell is one action's totals a fight, averaged over the iterations.
type simSpell struct {
	casts, landed, crits, glances, misses, dodges, parries, damage float64
}

func dummyReport(t *testing.T, fight *combatlog.Fight, result *proto.RaidSimResult, target *proto.Target, iterations int32) string {
	_, spells := coactest.EkawaData(t)
	name := func(id int32) string {
		if id == combatlog.MeleeID {
			return "Melee"
		}
		if s := spells.Spell(int(id)); s != nil {
			return s.SpellName
		}
		if s := fight.Spells[id]; s != nil {
			return s.Name
		}
		for _, e := range fight.Energizes {
			if e.SpellID == id {
				return e.Name
			}
		}
		return "?"
	}
	n := float64(iterations)
	metrics := result.RaidMetrics.Parties[0].Players[0]
	sim := map[int32]*simSpell{}
	for _, a := range metrics.Actions {
		id := a.Id.GetSpellId()
		if a.Id.GetOtherId() == proto.OtherAction_OtherActionAttack {
			id = combatlog.MeleeID
		} else if id == 0 {
			continue
		}
		s := sim[id]
		if s == nil {
			s = &simSpell{}
			sim[id] = s
		}
		for _, tm := range a.Targets {
			s.casts += float64(tm.Casts) / n
			s.landed += float64(tm.Hits+tm.Crits+tm.Glances+tm.Blocks) / n
			s.crits += float64(tm.Crits) / n
			s.glances += float64(tm.Glances) / n
			s.misses += float64(tm.Misses) / n
			s.dodges += float64(tm.Dodges) / n
			s.parries += float64(tm.Parries) / n
			s.damage += tm.Damage / n
		}
	}

	var b strings.Builder
	secs := fight.Duration().Seconds()
	fmt.Fprintf(&b, "%s on %s, %.1f sec: %.0f DPS in the log, %.0f DPS in the sim (%d iterations, dummy level %d, %.0f armor)\n\n",
		fight.Player.Name, fight.Target.Name, secs, fight.DPS(), metrics.Dps.Avg, iterations, target.Level, target.Stats[stats.Armor])

	// Every spell either side has, the most damage first.
	ids := map[int32]bool{}
	for id := range fight.Spells {
		ids[id] = true
	}
	for id, s := range sim {
		if s.damage > 0 || s.casts > 0 {
			ids[id] = true
		}
	}
	order := make([]int32, 0, len(ids))
	for id := range ids {
		order = append(order, id)
	}
	logDamage := func(id int32) float64 {
		if s := fight.Spells[id]; s != nil {
			return s.Damage
		}
		return 0
	}
	simDamage := func(id int32) float64 {
		if s := sim[id]; s != nil {
			return s.damage
		}
		return 0
	}
	sort.Slice(order, func(i, j int) bool {
		a, c := max(logDamage(order[i]), simDamage(order[i])), max(logDamage(order[j]), simDamage(order[j]))
		if a != c {
			return a > c
		}
		return order[i] < order[j]
	})

	pct := func(a, b float64) string {
		if b <= 0 {
			return "-"
		}
		return fmt.Sprintf("%.1f%%", 100*a/b)
	}
	fmt.Fprintln(&b, "| Spell | ID | Casts log / sim | Landed log / sim | Crit log / sim | Miss+dodge+parry log / sim | Avg hit log / sim | DPS log / sim |")
	fmt.Fprintln(&b, "|---|---|---|---|---|---|---|---|")
	for _, id := range order {
		l, s := fight.Spells[id], sim[id]
		if l == nil {
			l = &combatlog.Spell{}
		}
		if s == nil {
			s = &simSpell{}
		}
		lLanded := float64(l.Landed() + l.Ticks)
		lCrits := float64(l.Crits + l.TickCrits)
		lMiss := float64(l.Attempts() - l.Landed())
		sMiss := s.misses + s.dodges + s.parries
		// The sim doesn't count ticks that can't miss or crit (Earthquake's) as hits.
		avg := func(damage, landed float64) string {
			if landed <= 0 {
				return "-"
			}
			return fmt.Sprintf("%.0f", damage/landed)
		}
		lAvg, sAvg := avg(l.Damage, lLanded), avg(s.damage, s.landed)
		fmt.Fprintf(&b, "| %s | %d | %d / %.1f | %.0f / %.1f | %s / %s | %s / %s | %s / %s | %.1f / %.1f |\n",
			name(id), id, l.Casts, s.casts, lLanded, s.landed,
			pct(lCrits, lLanded), pct(s.crits, s.landed),
			pct(lMiss, lLanded+lMiss), pct(sMiss, s.landed+sMiss),
			lAvg, sAvg, l.Damage/secs, s.damage/secs)
	}

	// Rage and mana gained, by spell. The log has no energize for Rage from auto attacks.
	fmt.Fprintln(&b, "\n| Gain | ID | Power | Log | Sim |")
	fmt.Fprintln(&b, "|---|---|---|---|---|")
	type gainKey struct {
		id    int32
		power string
	}
	logGain, simGain := map[gainKey]float64{}, map[gainKey]float64{}
	for _, e := range fight.Energizes {
		p := map[int]string{combatlog.PowerMana: "Mana", combatlog.PowerRage: "Rage"}[e.Power]
		if p == "" {
			p = fmt.Sprint(e.Power)
		}
		logGain[gainKey{e.SpellID, p}] += e.Amount
	}
	for _, r := range metrics.Resources {
		if r.Gain <= 0 || r.Id.GetSpellId() == 0 {
			continue
		}
		p := map[proto.ResourceType]string{proto.ResourceType_ResourceTypeMana: "Mana", proto.ResourceType_ResourceTypeRage: "Rage"}[r.Type]
		if p == "" {
			continue
		}
		simGain[gainKey{r.Id.GetSpellId(), p}] += r.Gain / n
	}
	keys := []gainKey{}
	for k := range logGain {
		keys = append(keys, k)
	}
	for k := range simGain {
		if _, ok := logGain[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].power != keys[j].power {
			return keys[i].power < keys[j].power
		}
		return max(logGain[keys[i]], simGain[keys[i]]) > max(logGain[keys[j]], simGain[keys[j]])
	})
	for _, k := range keys {
		fmt.Fprintf(&b, "| %s | %d | %s | %.0f | %.0f |\n", name(k.id), k.id, k.power, logGain[k], simGain[k])
	}

	// Auras: how often they came up and how long they stayed.
	fmt.Fprintln(&b, "\n| Aura | ID | On | Applied log / sim | Uptime log / sim |")
	fmt.Fprintln(&b, "|---|---|---|---|---|")
	simAuras := map[string]*proto.AuraMetrics{}
	for _, a := range metrics.Auras {
		simAuras[fmt.Sprintf("player/%d", a.Id.GetSpellId())] = a
	}
	for _, a := range result.EncounterMetrics.Targets[0].Auras {
		simAuras[fmt.Sprintf("target/%d", a.Id.GetSpellId())] = a
	}
	seen := map[string]bool{}
	for _, a := range fight.Auras {
		key := fmt.Sprintf("%s/%d", a.On, a.SpellID)
		seen[key] = true
		sa := simAuras[key]
		simProcs, simUp := "-", "-"
		if sa != nil {
			simProcs, simUp = fmt.Sprintf("%.1f", sa.ProcsAvg), pct(sa.UptimeSecondsAvg, secs)
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %d / %s | %s / %s |\n", a.Name, a.SpellID, a.On, a.Applied, simProcs,
			pct(a.Uptime.Seconds(), secs), simUp)
	}
	var rest []string
	for key, sa := range simAuras {
		if !seen[key] && sa.ProcsAvg > 0 && sa.Id.GetSpellId() != 0 {
			rest = append(rest, key)
		}
	}
	sort.Strings(rest)
	for _, key := range rest {
		sa := simAuras[key]
		on, _, _ := strings.Cut(key, "/")
		fmt.Fprintf(&b, "| %s | %d | %s | - / %.1f | - / %s |\n", name(sa.Id.GetSpellId()), sa.Id.GetSpellId(), on, sa.ProcsAvg,
			pct(sa.UptimeSecondsAvg, secs))
	}
	return b.String()
}
