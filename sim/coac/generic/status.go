package generic

import (
	"sync"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// TalentCoverage is how a spec's code plays one of its talents, for the site's Talents tab.
type TalentCoverage struct {
	Status proto.CoacTalentStatus
	Note   string
}

// Modeled, NoDamage, NotYet and Setting are the statuses a spec's table gives its talents.
func Modeled(note string) TalentCoverage {
	return TalentCoverage{proto.CoacTalentStatus_CoacTalentModeled, note}
}
func NoDamage(note string) TalentCoverage {
	return TalentCoverage{proto.CoacTalentStatus_CoacTalentNoDamage, note}
}
func NotYet(note string) TalentCoverage {
	return TalentCoverage{proto.CoacTalentStatus_CoacTalentNotYet, note}
}
func Setting(note string) TalentCoverage {
	return TalentCoverage{proto.CoacTalentStatus_CoacTalentSetting, note}
}

// SpecStatus is a spec's talent statuses: its table's, by the spell of any rank, and for a talent
// the table hasn't (the class tree's, shared with the class's other specs) what the spec map says
// the generic player does with it from the data.
func SpecStatus(specID int, table map[int]TalentCoverage) coac.TalentStatus {
	var once sync.Once
	var fromData map[int]TalentCoverage
	return func(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
		if cov, ok := lookup(table, t, spell); ok {
			return cov.Status, cov.Note
		}
		once.Do(func() { fromData = dataStatus(specID) })
		if cov, ok := lookup(fromData, t, spell); ok {
			return cov.Status, cov.Note
		}
		return proto.CoacTalentStatus_CoacTalentUnknown, ""
	}
}

func lookup(table map[int]TalentCoverage, t *coac.TalentInfo, spell int) (TalentCoverage, bool) {
	if cov, ok := table[spell]; ok {
		return cov, true
	}
	for _, r := range t.Ranks {
		if cov, ok := table[r.Spell]; ok {
			return cov, true
		}
	}
	return TalentCoverage{}, false
}

// dataStatus is the spec map's word on each of the spec's talents, by the spell of each rank.
func dataStatus(specID int) map[int]TalentCoverage {
	data, spells := coac.SimData()
	out := map[int]TalentCoverage{}
	for _, s := range spells.SpecMap(data) {
		if s.Spec.ID != specID {
			continue
		}
		for _, needs := range [][]coac.TalentNeed{s.ClassTalents, s.SpecTalents} {
			for _, n := range needs {
				cov := needCoverage(n)
				for _, r := range n.Talent.Ranks {
					out[r.Spell] = cov
				}
			}
		}
	}
	return out
}

func needCoverage(n coac.TalentNeed) TalentCoverage {
	switch {
	case n.Kind.Generic():
		return Modeled("from the data (" + n.Kind.String() + ": " + n.Why + ")")
	case n.Kind == coac.KindHand:
		return NotYet("needs code (" + n.Why + ")")
	}
	return NoDamage("nothing the sim measures (" + n.Kind.String() + ": " + n.Why + ")")
}
