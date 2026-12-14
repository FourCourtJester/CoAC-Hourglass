package coac

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// GearSlots are the character sheet's slots in a link's order (Masterwork's GEAR_SLOTS).
var GearSlots = [...]string{
	"head", "neck", "shoulder", "back", "chest", "wrist", "hands", "waist", "legs", "feet",
	"finger1", "finger2", "trinket1", "trinket2", "mainHand", "offHand", "ranged",
}

// ConsumableSlots are the consumable slots in a link's order (Masterwork's CONSUMABLE_SLOTS).
var ConsumableSlots = [...]string{"flask", "battle", "guardian", "food", "mainHand", "offHand", "ranged"}

// NameMax is the longest character name a link carries.
const NameMax = 24

// Item is a gear slot in a link: an item, its random roll and its enchant. 0 for none.
type Item struct {
	ID      int
	Roll    int // The game's random property ID.
	Enchant int // The enchant's spell ID.
	// The enchant as the game's enchantment (SpellItemEnchantment) ID, as the in-game addon's links
	// carry it. Resolve finds its spell.
	Enchantment int
}

// Link is a Masterwork share link as Masterwork reads it (parseBuild), less what Hourglass doesn't
// use: weights (w) and rolls by name (x). 0 or "" for what the link doesn't have.
type Link struct {
	Name    string
	ClassID int
	RaceID  int
	// The class's token (WILDWALKER) and the race's name (Human), as the in-game addon's links
	// carry them in place of the IDs. Resolve finds the IDs.
	ClassToken  string
	RaceName    string
	SpecID      int
	DataVersion string // v: the data the link's IDs come from.
	Gear        [len(GearSlots)]Item
	// Talent choices, as Masterwork keeps them: "<id>" to a rank from 1 to 5, and "<id>b" (a
	// conditional switched on), "<id>d" (a debuff kept up) and "<spell>s" (the class's stance or
	// buff of that first rank switched on) to 1.
	Talents     map[string]int
	Consumables [len(ConsumableSlots)]int
}

// The query string of a link: what follows the ? of Masterwork's `#/?`, or the whole text when it
// is a bare query.
func querySpan(link string) (start int, end int) {
	start, end = 0, len(link)
	if i := strings.IndexByte(link, '#'); i >= 0 {
		start = i + 1
	}
	if i := strings.IndexByte(link[start:], '?'); i >= 0 {
		start += i + 1
	}
	return start, end
}

// ParseLink reads a Masterwork share link: the page's address, or its query string. Like
// Masterwork, it keeps what it can read and leaves out the rest.
func ParseLink(link string) *Link {
	link = strings.TrimSpace(link)
	start, end := querySpan(link)
	// ParseQuery keeps every parameter it can decode, whatever error it reports for the others.
	params, _ := url.ParseQuery(link[start:end])
	return parseParams(params)
}

// A positive whole number, or 0 (Masterwork's `id`).
func linkID(text string) int {
	n, err := strconv.Atoi(text)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// An item, its roll after a -, and its enchant: the spell after a +, or the in-game addon's
// enchantment after a *.
var gearSlotPattern = regexp.MustCompile(`^(\d*)(?:-(\d+))?(?:\+(\d+)|\*(\d+))?$`)

func parseParams(params url.Values) *Link {
	l := &Link{
		ClassID:     linkID(params.Get("c")),
		RaceID:      linkID(params.Get("r")),
		ClassToken:  nameOrEmpty(params.Get("c")),
		RaceName:    nameOrEmpty(params.Get("r")),
		SpecID:      linkID(params.Get("s")),
		DataVersion: strings.TrimSpace(params.Get("v")),
	}
	name := strings.TrimSpace(params.Get("n"))
	if utf8.RuneCountInString(name) > NameMax {
		name = string([]rune(name)[:NameMax])
	}
	l.Name = name

	// A link's + reads back as a space.
	parts := strings.Split(strings.ReplaceAll(params.Get("g"), " ", "+"), ".")
	for i := range GearSlots {
		if i >= len(parts) {
			break
		}
		m := gearSlotPattern.FindStringSubmatch(parts[i])
		if m == nil {
			continue
		}
		item := linkID(m[1])
		// A roll needs its item; an enchant on an empty slot does nothing in a sim.
		if item == 0 {
			continue
		}
		l.Gear[i] = Item{ID: item, Roll: linkID(m[2]), Enchant: linkID(m[3]), Enchantment: linkID(m[4])}
	}

	l.Talents = ParseTalents(params.Get("t"))
	l.Consumables = parseConsumables(params.Get("k"))
	return l
}

// The text, when it isn't a number: the in-game addon's links name the class and race.
func nameOrEmpty(text string) string {
	text = strings.TrimSpace(text)
	if _, err := strconv.Atoi(text); err == nil {
		return ""
	}
	return text
}

// Resolve fills in the IDs that the in-game addon's links carry by name: the class from its token,
// the race from its name, and each enchant's spell from its enchantment, the one that fits the item.
// What the data doesn't have stays 0.
func (l *Link) Resolve(d *Data) {
	if l.ClassID == 0 && l.ClassToken != "" {
		for _, c := range d.Characters.Classes {
			if strings.EqualFold(c.Token, l.ClassToken) || strings.EqualFold(c.Name, l.ClassToken) {
				l.ClassID = c.ID
			}
		}
	}
	if l.RaceID == 0 && l.RaceName != "" {
		for _, r := range d.Characters.Races {
			if strings.EqualFold(strings.ReplaceAll(r.Name, " ", ""), strings.ReplaceAll(l.RaceName, " ", "")) {
				l.RaceID = r.ID
			}
		}
	}
	for i := range l.Gear {
		g := &l.Gear[i]
		if g.Enchant != 0 || g.Enchantment == 0 {
			continue
		}
		item := d.Item(g.ID)
		for _, e := range d.Enchants {
			if e.Enchantment == g.Enchantment && (item == nil || e.Fits(item)) {
				g.Enchant = e.ID
				break
			}
		}
	}
}

var (
	talentPartSplit = regexp.MustCompile(`[_,]`)
	talentKeySplit  = regexp.MustCompile(`[-:]`)
	rankKey         = regexp.MustCompile(`^\d+$`)
	flagKey         = regexp.MustCompile(`^\d+[dbs]$`)
)

// ParseTalents reads a link's t: `1001-2_1002-1_1002d-1` (Masterwork's parseTalents and
// cleanTalents), or the older `1001:2,1002:1`. Ranks are 1 to 5; b, d and s keys are 1.
func ParseTalents(text string) map[string]int {
	raw := map[string]float64{}
	for _, part := range talentPartSplit.Split(text, -1) {
		kv := talentKeySplit.Split(part, -1)
		if len(kv) < 2 || kv[0] == "" {
			continue
		}
		v, err := strconv.ParseFloat(kv[1], 64)
		if kv[1] == "" {
			v, err = 0, nil
		}
		if err != nil {
			v = math.NaN()
		}
		raw[kv[0]] = v
	}
	out := map[string]int{}
	for k, v := range raw {
		if v != math.Trunc(v) {
			continue
		}
		if rankKey.MatchString(k) && v > 0 && v <= 5 {
			out[k] = int(v)
		} else if flagKey.MatchString(k) && v == 1 {
			out[k] = 1
		}
	}
	return out
}

// Ranks are the talents chosen at a rank, by talent ID: the link's talents without its
// conditionals and debuffs, which a sim plays out instead.
func (l *Link) Ranks() map[int]int {
	out := map[int]int{}
	for k, v := range l.Talents {
		if id, err := strconv.Atoi(k); err == nil {
			out[id] = v
		}
	}
	return out
}

// ClassBuffs are the class's stances and buffs the link switches on, by their first rank's spell,
// in ID order.
func (l *Link) ClassBuffs() []int { return l.flagged("s") }

// The talents whose flag (b for a conditional, d for a debuff) the link switches on, in ID order.
func (l *Link) flagged(flag string) []int {
	var out []int
	for k, v := range l.Talents {
		if v == 1 && strings.HasSuffix(k, flag) {
			if id, err := strconv.Atoi(strings.TrimSuffix(k, flag)); err == nil && id > 0 {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return out
}

func parseConsumables(text string) [len(ConsumableSlots)]int {
	var out [len(ConsumableSlots)]int
	if text == "" {
		return out
	}
	parts := strings.Split(text, ".")
	for i := range ConsumableSlots {
		if i < len(parts) {
			out[i] = linkID(parts[i])
		}
	}
	return out
}

// WeightSignificantDigits is how many significant digits a weight keeps in a link.
const WeightSignificantDigits = 3

func roundSignificant(v float64, digits int) float64 {
	if v == 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return v
	}
	scale := math.Pow(10, float64(digits-1)-math.Floor(math.Log10(math.Abs(v))))
	return math.Round(v*scale) / scale
}

// SerializeWeights writes weights as a link's w: `str2.1_hit1.5_crit0.8`, in WeightLines order,
// each to WeightSignificantDigits significant digits, zeros left out. Weights are keyed by
// Masterwork's stat ID.
func SerializeWeights(weights map[string]float64) (string, error) {
	known := map[string]bool{}
	var parts []string
	for _, wc := range WeightLines {
		known[wc.Stat] = true
		v, ok := weights[wc.Stat]
		if !ok {
			continue
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("weight for %s is %v", wc.Stat, v)
		}
		v = roundSignificant(v, WeightSignificantDigits)
		if v == 0 {
			continue
		}
		parts = append(parts, wc.Code+strconv.FormatFloat(v, 'f', -1, 64))
	}
	for stat := range weights {
		if !known[stat] {
			return "", fmt.Errorf("no weight code for stat %q", stat)
		}
	}
	return strings.Join(parts, "_"), nil
}

// ReplaceWeights returns the link with its w replaced by these weights and nothing else changed,
// character for character: what the sim drops (conditionals, debuffs, rolls by name, keys added to
// Masterwork later) comes back as it was. A link without w gets one where Masterwork writes it,
// before t, k and x; with no weights left, w is taken out.
func ReplaceWeights(link string, weights map[string]float64) (string, error) {
	w, err := SerializeWeights(weights)
	if err != nil {
		return "", err
	}
	start, end := querySpan(link)
	query := link[start:end]
	var params []string
	if query != "" {
		params = strings.Split(query, "&")
	}
	key := func(param string) string {
		k, _, _ := strings.Cut(param, "=")
		if unescaped, err := url.QueryUnescape(k); err == nil {
			return unescaped
		}
		return k
	}
	out := make([]string, 0, len(params)+1)
	placed := w == ""
	for _, param := range params {
		switch key(param) {
		case "w":
			if !placed {
				out = append(out, "w="+w)
				placed = true
			}
			continue
		case "t", "k", "x":
			if !placed {
				out = append(out, "w="+w)
				placed = true
			}
		}
		out = append(out, param)
	}
	if !placed {
		out = append(out, "w="+w)
	}
	return link[:start] + strings.Join(out, "&") + link[end:], nil
}
