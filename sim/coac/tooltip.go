package coac

import (
	"regexp"
	"strconv"
	"strings"
)

// Tooltip coefficients: for a spell with no spell_bonus_data row and no EffectBonusMultiplier, the
// coefficients its tooltip shows, such as "$m1+0+$spn*0.871" for Brine. Many of the custom classes'
// spells have only these; the server's own table of them isn't in the data. A tooltip's
// $cond($gt($spfr,$spn),A,B) picks between two schools' spell power, which the sim's one spell power
// makes equal: it reads B. A coefficient of $d*1000/$T1 ticks, ${($d*1000/$T1)*($m1+$SP*.2)}, is a
// tick's.

// TooltipCoefficient is an effect's coefficients from the tooltip: of spell power and attack power.
type TooltipCoefficient struct {
	SP, AP float64
}

var (
	// $m1, $123m1 or $123m1*$<var>, then +0 and the terms.
	tooltipEffect = regexp.MustCompile(`\$(\d*)m([123])(?:\s*\*\s*\$<\w+>)?((?:\s*\+\s*(?:0|\$\w+\s*\*\s*(?:\d*\.)?\d+))+)`)
	tooltipTerm   = regexp.MustCompile(`\+\s*\$(\w+)\s*\*\s*((?:\d*\.)?\d+)`)
)

// TooltipCoefficients are the coefficients the spell's tooltip shows, by effect index.
func (s *Spell) TooltipCoefficients() map[int]TooltipCoefficient {
	text := resolveConds(s.Description)
	var out map[int]TooltipCoefficient
	for _, m := range tooltipEffect.FindAllStringSubmatch(text, -1) {
		if m[1] != "" && m[1] != strconv.Itoa(s.ID) {
			continue
		}
		i := int(m[2][0] - '1')
		var c TooltipCoefficient
		for _, t := range tooltipTerm.FindAllStringSubmatch(m[3], -1) {
			v, err := strconv.ParseFloat(t[2], 64)
			if err != nil {
				continue
			}
			switch v2 := strings.ToLower(t[1]); {
			case strings.HasPrefix(v2, "sp"):
				c.SP += v
			case v2 == "ap" || v2 == "rap":
				c.AP += v
			}
		}
		if c == (TooltipCoefficient{}) {
			continue
		}
		if out == nil {
			out = map[int]TooltipCoefficient{}
		}
		if _, ok := out[i]; !ok {
			out[i] = c
		}
	}
	return out
}

// resolveConds replaces each $cond(test, a, b) in the text with b.
func resolveConds(text string) string {
	for {
		start := strings.Index(text, "$cond(")
		if start < 0 {
			return text
		}
		args, end := splitArgs(text, start+len("$cond("))
		if end < 0 || len(args) != 3 {
			return text
		}
		text = text[:start] + strings.TrimSpace(args[2]) + text[end+1:]
	}
}

// splitArgs splits the arguments from just inside an opening parenthesis at i to its closing one,
// at the commas outside any inner parentheses; end is the closing one's index, -1 for none.
func splitArgs(text string, i int) (args []string, end int) {
	depth, from := 0, i
	for j := i; j < len(text); j++ {
		switch text[j] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return append(args, text[from:j]), j
			}
			depth--
		case ',':
			if depth == 0 {
				args = append(args, text[from:j])
				from = j + 1
			}
		}
	}
	return nil, -1
}
