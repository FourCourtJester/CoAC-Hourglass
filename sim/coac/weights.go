package coac

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// WeightStep is the points of an item stat added and taken away to measure its weight; armor and
// mana, worth little a point, move by WeightStepLarge, and a weapon's DPS, worth a lot a point, by
// WeightStepWeapon.
const (
	WeightStep       = 20.0
	WeightStepLarge  = 200.0
	WeightStepWeapon = 5.0
)

// defensiveWeights are the weights that add no damage: left out unless asked for.
var defensiveWeights = map[string]bool{
	"stamina": true, "resilience": true, "pvpPower": true, "health": true, "armor": true,
	"healthRegen": true, "defense": true, "dodge": true, "parry": true, "block": true,
	"blockValue": true, "holyResistance": true, "fireResistance": true, "natureResistance": true,
	"frostResistance": true, "shadowResistance": true, "arcaneResistance": true,
}

// DamageWeights are the Masterwork stat IDs of the weights that can add damage and that the sim can
// measure: what Weights measures when the request names none, less the weapon slots the character
// has no weapon in.
func DamageWeights() []string {
	var out []string
	for _, line := range WeightLines {
		_, measured := line.Delta()
		_, weapon := line.WeaponSlot()
		if (measured || weapon) && !defensiveWeights[line.Stat] {
			out = append(out, line.Stat)
		}
	}
	return out
}

// Weights measures Masterwork's weights for the request's one player, as DPS per point of the item
// stat, the way the core measures stat weights (sim/core/statweight.go): a baseline, then a sim with
// the step added and one with it taken away, each with half the iterations, the same seed and
// test-level RNG, so each iteration's difference from the baseline is the stat's alone. A weapon
// slot's weight is measured the same way, with DPS added to and taken from that slot's weapon. A stat
// the character has less of than a step is measured with the step added only, and one the step added
// gains nothing from (a capped stat) is worth 0. It sends
// progress, and the result in FinalCoacWeights, to progress when that isn't nil.
func Weights(req *proto.CoacWeightsRequest, progress chan *proto.ProgressMetrics) (result *proto.CoacWeightsResult) {
	defer func() {
		if err := recover(); err != nil {
			result = &proto.CoacWeightsResult{Error: fmt.Sprint(err)}
		}
		if progress != nil {
			progress <- &proto.ProgressMetrics{FinalCoacWeights: result}
			close(progress)
		}
	}()

	base := googleProto.Clone(req.Sim).(*proto.RaidSimRequest)
	player := onlyPlayer(base)
	if player.BonusStats == nil {
		player.BonusStats = &proto.UnitStats{}
	}
	if len(player.BonusStats.Stats) < int(stats.Len) {
		player.BonusStats.Stats = append(player.BonusStats.Stats, make([]float64, int(stats.Len)-len(player.BonusStats.Stats))...)
	}
	pseudoLen := len(proto.PseudoStat_name)
	if len(player.BonusStats.PseudoStats) < pseudoLen {
		player.BonusStats.PseudoStats = append(player.BonusStats.PseudoStats, make([]float64, pseudoLen-len(player.BonusStats.PseudoStats))...)
	}
	opts := base.SimOptions
	opts.SaveAllValues = true
	opts.Iterations /= 2
	if opts.Iterations < 1 {
		opts.Iterations = 1
	}
	if opts.RandomSeed == 0 {
		opts.RandomSeed = time.Now().UnixNano()
	}
	opts.IsTest = true

	// The character, for her stats and her weapons. A stat she has less of than a step is measured
	// upward only: taking a step away would leave her below none, which she can't be (negative spell
	// penetration would put a resistance back that she has already beaten). So is a weapon with less
	// DPS than a step.
	encounter := base.Encounter
	if encounter == nil {
		encounter = &proto.Encounter{}
	}
	env, raidStats, _ := core.NewEnvironment(base.Raid, encounter, true)
	final := raidStats.Parties[0].Players[0].FinalStats.Stats
	character := env.Raid.Parties[0].Players[0].GetCharacter()
	weaponDps := map[proto.PseudoStat]float64{}
	if character.HasMHWeapon() {
		weaponDps[proto.PseudoStat_PseudoStatMainHandDps] = weaponItemDps(character.GetMHWeapon())
	}
	if character.HasOHWeapon() {
		weaponDps[proto.PseudoStat_PseudoStatOffHandDps] = weaponItemDps(character.GetOHWeapon())
	}
	if character.HasRangedWeapon() {
		weaponDps[proto.PseudoStat_PseudoStatRangedDps] = weaponItemDps(character.GetRangedWeapon())
	}

	names := req.Stats
	asked := len(names) > 0
	if !asked {
		names = DamageWeights()
	}
	type job struct {
		line   WeightLine
		delta  stats.Stats
		pseudo []float64 // the bonus weapon DPS a step adds, for a weapon slot's weight
		step   float64
		upOnly bool
	}
	var jobs []job
	for _, name := range names {
		line, ok := weightLine(name)
		if !ok {
			return &proto.CoacWeightsResult{Error: fmt.Sprintf("no weight %q", name)}
		}
		if slot, ok := line.WeaponSlot(); ok {
			have, held := weaponDps[slot]
			if !held {
				if asked {
					return &proto.CoacWeightsResult{Error: fmt.Sprintf("%q: the character has no weapon there", name)}
				}
				continue // nothing to weigh: left out
			}
			pseudo := make([]float64, pseudoLen)
			pseudo[slot] = 1
			jobs = append(jobs, job{line: line, pseudo: pseudo, step: WeightStepWeapon, upOnly: have < WeightStepWeapon})
			continue
		}
		delta, measured := line.Delta()
		if !measured {
			return &proto.CoacWeightsResult{Error: fmt.Sprintf("the sim can't measure %q", name)}
		}
		step := WeightStep
		if line.Stat == "armor" || line.Stat == "mana" {
			step = WeightStepLarge
		}
		upOnly := false
		for i, v := range delta {
			if v > 0 && (i >= len(final) || final[i] < v*step) {
				upOnly = true
			}
		}
		jobs = append(jobs, job{line: line, delta: delta, step: step, upOnly: upOnly})
	}

	// Each sim's progress: its iterations done, summed for the whole.
	sims := int32(1)
	for _, j := range jobs {
		sims += 2
		if j.upOnly {
			sims--
		}
	}
	total := sims * opts.Iterations
	var mu sync.Mutex
	var done, simsDone int32
	report := func() {
		if progress != nil {
			progress <- &proto.ProgressMetrics{
				TotalIterations: total, CompletedIterations: done,
				TotalSims: sims, CompletedSims: simsDone,
			}
		}
	}
	run := func(request *proto.RaidSimRequest) *proto.RaidSimResult {
		reporter := make(chan *proto.ProgressMetrics, 10)
		go func() {
			// With test-level RNG the core doesn't recover a panic: hand it back as the sim's error.
			defer func() {
				if err := recover(); err != nil {
					reporter <- &proto.ProgressMetrics{FinalRaidResult: &proto.RaidSimResult{ErrorResult: fmt.Sprint(err)}}
				}
			}()
			core.RunSim(request, reporter)
		}()
		var last int32
		for metrics := range reporter {
			mu.Lock()
			done += metrics.CompletedIterations - last
			last = metrics.CompletedIterations
			if metrics.FinalRaidResult != nil {
				simsDone++
			}
			report()
			mu.Unlock()
			if res := metrics.FinalRaidResult; res != nil {
				if res.ErrorResult != "" {
					panic(res.ErrorResult)
				}
				return res
			}
		}
		panic("the sim stopped without a result")
	}
	shifted := func(delta stats.Stats, pseudo []float64, by float64) *proto.RaidSimRequest {
		request := googleProto.Clone(base).(*proto.RaidSimRequest)
		bonus := onlyPlayer(request).BonusStats
		for i, v := range delta {
			bonus.Stats[i] += v * by
		}
		for i, v := range pseudo {
			bonus.PseudoStats[i] += v * by
		}
		return request
	}

	baseline := run(base)
	baseDps := baseline.RaidMetrics.Parties[0].Players[0].Dps

	// The sims, a few at a time.
	workers := runtime.NumCPU() - 1
	if workers < 1 {
		workers = 1
	}
	low := make([]*proto.RaidSimResult, len(jobs))
	high := make([]*proto.RaidSimResult, len(jobs))
	var errs []any
	var wg sync.WaitGroup
	tickets := make(chan struct{}, workers)
	for i, j := range jobs {
		for _, side := range []struct {
			out []*proto.RaidSimResult
			by  float64
		}{{low, -j.step}, {high, j.step}} {
			if j.upOnly && side.by < 0 {
				continue
			}
			wg.Add(1)
			go func(i int, out []*proto.RaidSimResult, request *proto.RaidSimRequest) {
				defer wg.Done()
				tickets <- struct{}{}
				defer func() {
					<-tickets
					if err := recover(); err != nil {
						mu.Lock()
						errs = append(errs, err)
						mu.Unlock()
					}
				}()
				out[i] = run(request)
			}(i, side.out, shifted(j.delta, j.pseudo, side.by))
		}
	}
	wg.Wait()
	if len(errs) > 0 {
		panic(errs[0])
	}

	result = &proto.CoacWeightsResult{Dps: baseDps.Avg}
	values := map[string]float64{}
	for i, j := range jobs {
		hi := high[i].RaidMetrics.Parties[0].Players[0].Dps
		var loValues []float64 // none when measured upward only
		if low[i] != nil {
			loValues = low[i].RaidMetrics.Parties[0].Players[0].Dps.AllValues
		}
		weight := &proto.CoacWeight{Stat: j.line.Stat, Code: j.line.Code, Step: j.step}
		// A weight is what more of the stat is worth. If the step added gives the baseline back
		// exactly (the RNG is fixed), more is worth nothing: the stat is capped (PvE Power at 495,
		// say) or the character doesn't use it, whatever taking the step away would cost.
		if hi.Avg != baseDps.Avg {
			weight.Weight, weight.Stderr = pairedWeight(baseDps.AllValues, loValues, hi.AllValues, j.step)
		}
		values[j.line.Stat] = weight.Weight
		result.Weights = append(result.Weights, weight)
	}
	if link := player.GetCoac().GetLink(); link != "" {
		out, err := ReplaceWeights(link, values)
		if err != nil {
			panic(err)
		}
		result.Link = out
	}
	return result
}

// pairedWeight is the mean of each iteration's difference from the baseline per point, over both
// sides, and its standard error.
func pairedWeight(base, low, high []float64, step float64) (mean, stderr float64) {
	var sum, sumSq float64
	n := 0
	add := func(values []float64, by float64) {
		for i := range values {
			if i >= len(base) {
				break
			}
			d := (values[i] - base[i]) / by
			sum += d
			sumSq += d * d
			n++
		}
	}
	add(low, -step)
	add(high, step)
	if n == 0 {
		return 0, 0
	}
	mean = sum / float64(n)
	variance := sumSq/float64(n) - mean*mean
	if variance < 0 || n < 2 {
		return mean, 0
	}
	return mean, math.Sqrt(variance / float64(n-1))
}

// weaponItemDps is a weapon's own DPS, as its tooltip gives it.
func weaponItemDps(item *core.Item) float64 {
	if item.SwingSpeed <= 0 {
		return 0
	}
	return (item.WeaponDamageMin + item.WeaponDamageMax) / 2 / item.SwingSpeed
}

func weightLine(stat string) (WeightLine, bool) {
	for _, line := range WeightLines {
		if line.Stat == stat {
			return line, true
		}
	}
	return WeightLine{}, false
}

func onlyPlayer(request *proto.RaidSimRequest) *proto.Player {
	parties := request.GetRaid().GetParties()
	if len(parties) == 0 || len(parties[0].Players) == 0 {
		panic("the request has no player")
	}
	return parties[0].Players[0]
}
