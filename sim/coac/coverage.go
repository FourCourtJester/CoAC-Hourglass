package coac

import (
	"fmt"
	"slices"
	"strings"
)

// RuleCoverage is what one of the server's rotation rules needs of the sim.
type RuleCoverage struct {
	Rule RotationRule
	// The spell the rule casts at the data's level, nil when no class spell or talent has its name.
	Spell *Spell
	// The server's `.rotation` command casts it (AssistCasts).
	Assist bool
	// It ticks on its target, so the rotation waits for its own copy to end.
	Periodic bool
	// The rule's condition never holds in the sim.
	NeverHolds bool
}

// SpecCoverage is what the server's rotation for a spec needs of the sim: each rule's spell, and the
// fallback's.
type SpecCoverage struct {
	Class *ClassInfo
	Spec  SpecInfo
	Rules []RuleCoverage
	// The fallback's first spell: the highest level one AssistFallback passes, nil for none.
	Fallback *Spell
}

// Unresolved are the rules whose spell no class spell or talent of the spec has: a gap in the data
// or a name the rules spell differently.
func (c SpecCoverage) Unresolved() []RotationRule {
	var out []RotationRule
	for _, r := range c.Rules {
		if r.Spell == nil {
			out = append(out, r.Rule)
		}
	}
	return out
}

// Coverage is every spec's rotation rules resolved against the data at its level. Each spec is read
// as a character with every talent of the class tree and its own at full rank, every choice taken,
// and every talent replacement whose aura can be up, so a rule resolves when any build of the spec
// can cast it.
func (d *SpellData) Coverage(data *Data) []SpecCoverage {
	var out []SpecCoverage
	for i := range data.Characters.Classes {
		cls := &data.Characters.Classes[i]
		for _, spec := range cls.Specs {
			out = append(out, d.specCoverage(cls, spec, data.Characters.Level))
		}
	}
	return out
}

func (d *SpellData) specCoverage(cls *ClassInfo, spec SpecInfo, level int) SpecCoverage {
	c := &Character{Class: cls, SpecID: spec.ID, Level: level}
	for _, t := range cls.Talents {
		if (t.Spec == 0 || t.Spec == spec.ID) && len(t.Ranks) > 0 {
			c.Talents = append(c.Talents, LearnedTalent{Talent: t, Rank: len(t.Ranks)})
		}
	}
	replaced := c.CastReplacements(d, true)
	byName := d.learnedByName(c.learnedSpells(d, replaced), replaced)

	out := SpecCoverage{Class: cls, Spec: spec}
	for _, rule := range d.RotationRules(spec.ID) {
		rc := RuleCoverage{Rule: rule, NeverHolds: rule.When == RuleSelfHealth}
		if s := byName[strings.ToLower(rule.Spell)]; s != nil {
			rc.Spell, rc.Assist, rc.Periodic = s, d.AssistCasts(s), s.IsPeriodic()
		}
		out.Rules = append(out.Rules, rc)
	}

	var fallback []*Spell
	for _, s := range byName {
		if d.AssistFallback(s) {
			fallback = append(fallback, s)
		}
	}
	slices.SortFunc(fallback, func(a, b *Spell) int {
		return slices.Compare([]int{b.SpellLevel, b.ID}, []int{a.SpellLevel, a.ID})
	})
	if len(fallback) > 0 {
		out.Fallback = fallback[0]
	}
	return out
}

// CoverageReport is Coverage as Markdown: a summary line for each spec, then its rules.
func CoverageReport(specs []SpecCoverage, dataVersion string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Rotation coverage\n\n")
	fmt.Fprintf(&b, "Written by `go test ./sim/coac/webdata -run TestRotationCoverage -update` from the web data\n")
	fmt.Fprintf(&b, "(dataVersion `%s`). Do not edit by hand.\n\n", dataVersion)
	b.WriteString("Each spec's rotation rules from the server (`server.rotationRules`), resolved against the data at\n")
	b.WriteString("the data's level, as `coac.RotationUnit` builds the default rotation. A spec is read with every\n")
	b.WriteString("talent of its trees, so a rule resolves when any build can cast it. For a spec to get its\n")
	b.WriteString("default rotation in the sim, its class's code has to build each resolved spell; an unresolved\n")
	b.WriteString("rule names a spell the data has no class spell or talent for.\n\n")
	b.WriteString("- **Assist:** the server's `.rotation` command casts it (`SpellData.AssistCasts`).\n")
	b.WriteString("- **Ticks:** the rotation waits for its own copy to end on the target.\n")
	b.WriteString("- **Never:** the condition never holds in the sim (the player's own health).\n\n")

	total, resolved := 0, 0
	for _, s := range specs {
		for _, r := range s.Rules {
			total++
			if r.Spell != nil {
				resolved++
			}
		}
	}
	fmt.Fprintf(&b, "%d rules for %d specs; %d resolve to a spell.\n\n", total, len(specs), resolved)

	b.WriteString("## Summary\n\n")
	b.WriteString("| Class | Spec | Rules | Resolved | Assist | Fallback | Unresolved |\n")
	b.WriteString("|---|---|---:|---:|---:|---|---|\n")
	for _, s := range specs {
		found, assist := 0, 0
		for _, r := range s.Rules {
			if r.Spell != nil {
				found++
			}
			if r.Assist {
				assist++
			}
		}
		var missing []string
		for _, r := range s.Unresolved() {
			missing = append(missing, r.Spell)
		}
		fmt.Fprintf(&b, "| %s | %s (%d) | %d | %d | %d | %s | %s |\n", cell(s.Class.Name), cell(s.Spec.Name), s.Spec.ID,
			len(s.Rules), found, assist, spellCell(s.Fallback), cell(strings.Join(missing, ", ")))
	}

	b.WriteString("\n## Rules by spec\n")
	for _, s := range specs {
		if len(s.Rules) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s: %s (%d)\n\n", s.Class.Name, s.Spec.Name, s.Spec.ID)
		b.WriteString("| # | Spell | Condition | ID | Assist | Ticks |\n|---:|---|---|---:|---|---|\n")
		for i, r := range s.Rules {
			cond := r.Rule.When
			if r.Rule.Argument != "" {
				cond += " " + r.Rule.Argument
			}
			if r.Rule.Threshold != 0 {
				cond += fmt.Sprintf(" %g", r.Rule.Threshold)
			}
			if r.Rule.SelfOnly {
				cond += " (self only)"
			}
			if r.NeverHolds {
				cond += " (never)"
			}
			id := "not found"
			if r.Spell != nil {
				id = fmt.Sprint(r.Spell.ID)
			}
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s |\n", i+1, cell(r.Rule.Spell), cell(cond), id, yes(r.Assist), yes(r.Periodic))
		}
	}
	return b.String()
}

func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

func spellCell(s *Spell) string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf("%s (%d)", cell(s.SpellName), s.ID)
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return ""
}
