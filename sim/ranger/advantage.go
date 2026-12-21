package ranger

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Advantage: what a Ranger's attacks build and its strongest ones spend, all at once, five at most
// (HandleRangerAdvantageCast and what follows it in AscensionClassMechanics.cpp). Each raises the
// damage of the spells that spend it, or how long they last.
type advantage struct {
	// maxFocus is the most Focus the character can have.
	maxFocus float64
	refunds  *core.ResourceMetrics
}

// mostAdvantage is how much Advantage there can be.
const mostAdvantage = 5

// What one Advantage adds to the damage of the spells that spend it, by their first rank, in percent
// (Advantage 804329 and the auras the server keeps beside it, 801429 and 704337). It's one modifier
// that grows, so five of them add five times as much.
var advantageDamage = map[int]float64{
	skullpiercer: 30, woodlandArrow: 30, emeraldArrow: 30, neurotoxin: 30,
	precisionShot: 40, incendiaryShot: 20, assault: 25, quills: 50,
}

// What one Advantage adds to how long a spell lasts (the same auras).
var advantageTime = map[int]time.Duration{
	serratedShot: 4 * time.Second, skirmish: 4 * time.Second, dirtyBlades: 4 * time.Second,
	uncoverWeakness: 5 * time.Second,
}

func (r *Ranger) registerAdvantage() {
	r.refunds = r.g.NewEnergyMetrics(core.ActionID{SpellID: snipersRefund})
}

// spent is how much Advantage a spell being cast spends.
func (r *Ranger) spent() float64 { return float64(r.g.Resource.Stacks()) }

func (r *Ranger) gainAdvantage(sim *core.Simulation, n int) { r.g.Resource.Add(sim, int32(n)) }

// advantageMult is what the character's Advantage multiplies the spell's damage by. Sharpshooter adds 25
// to each one's share, flat, on Advantage and its two companions but not on Assault's (ADR 0050,
// live-2026-12-20).
func (r *Ranger) advantageMult(a *coac.Ability) float64 {
	first := r.spells.FirstRank(a.ID)
	share := advantageDamage[first]
	if share > 0 && first != assault && r.has(sharpshooter) {
		share += r.value(sharpshooter, 0)
	}
	return 1 + share*r.spent()/100
}

// lasts is how long a spell that spends Advantage lasts with what there is.
func (r *Ranger) lasts(a *coac.Ability) time.Duration {
	base := time.Duration(a.DurationMs()) * time.Millisecond
	each := advantageTime[r.spells.FirstRank(a.ID)]
	if each > 0 && r.has(sharpshooter) {
		// Sharpshooter's flat 25 lands on the duration too, as milliseconds.
		each += time.Duration(r.value(sharpshooter, 0)) * time.Millisecond
	}
	return base + time.Duration(r.spent())*each
}

// castDone is what follows a spell the character cast: what spends Advantage does if it landed on
// anyone.
func (r *Ranger) castDone(sim *core.Simulation, target *core.Unit, a *coac.Ability, landed bool) {
	if spends(a) {
		r.heraldFlower(sim)
	}
	if !spends(a) || !landed {
		return
	}
	first := r.spells.FirstRank(a.ID)
	spent := int(r.spent())
	full := spent == mostAdvantage
	if full {
		if r.has(stonemasons) && (first == skullpiercer || first == assault) && up(r.dirty) {
			r.dirty.UpdateExpires(r.dirty.ExpiresAt() + stonemasonsTime)
		}
		if r.has(phoenixPlumes) && (first == skullpiercer || first == woodlandArrow) {
			r.summon(sim, falconTime)
			r.gainFocus(sim, phoenixFocus*r.maxFocus, r.refunds)
		}
		if r.has(maximumPower) && up(r.skirmish) {
			r.skirmish.UpdateExpires(r.skirmish.ExpiresAt() + maximumPowerTime)
		}
	}
	if up(r.threaded) && r.masks(threadedBuff, 0, a) {
		r.threaded.Deactivate(sim)
	}
	if r.has(elvenTactics) && sim.Proc(elvenTacticsChance, "Elven Tactics") {
		return
	}
	r.gainAdvantage(sim, -spent)
	// Rub It In rolls once, at the chance for each point spent, for a point back; Sniper's Focus
	// rolls for each (HandleRangerAdvantageSpent).
	if r.has(rubItIn) && spent > 0 && sim.Proc(min(1, float64(spent)*refundChance), "Rub It In") {
		r.gainAdvantage(sim, 1)
	}
	for i := 0; i < spent && r.has(snipersFocus); i++ {
		if sim.Proc(refundChance, "Sniper's Focus") {
			r.gainFocus(sim, r.value(snipersRefund, 0), r.refunds)
		}
	}
}

const (
	// The chance that spending Advantage costs none, with Elven Tactics, and for each point spent
	// that it gives something back (RANGER_ADVANTAGE_REFUND_CHANCE).
	elvenTacticsChance = 0.20
	refundChance       = 0.20

	stonemasonsTime  = 6 * time.Second
	maximumPowerTime = 5 * time.Second

	// The share of the most Focus there can be that Phoenix Plumes gives back (520558).
	phoenixFocus = 0.03
)
