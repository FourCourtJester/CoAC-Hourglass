package coac

// Every character carries two tuning auras, its class's and its spec's ("CoA Aura
// - Cultist Class"), which the server's balance turns up and down. They change the damage done to
// creatures, by a value that grows with the level. Some change healing too, which the sim doesn't play.

// classTuning is each class's tuning aura, by the class's ID (AscensionClassTuningData.h
// in the server's source).
var classTuning = map[int]int{
	12: 887000,
	13: 887001,
	14: 887002,
	15: 887003,
	16: 887004,
	17: 887005,
	18: 887006,
	19: 887007,
	20: 887008,
	21: 887009,
	22: 887010,
	23: 887011,
	24: 887012,
	25: 887013,
	26: 887014,
	27: 887015,
	28: 887016,
	29: 887017,
	30: 887018,
	31: 887019,
	32: 887020,
}

// specTuning is each spec's.
var specTuning = map[int]int{
	2:   887021,
	1:   887022,
	3:   887023,
	5:   887024,
	6:   887025,
	4:   887026,
	8:   887027,
	7:   887028,
	9:   887029,
	10:  887030,
	11:  887031,
	97:  887032,
	12:  887033,
	15:  887034,
	13:  887035,
	14:  887036,
	18:  887037,
	16:  887038,
	17:  887039,
	21:  887040,
	20:  887041,
	19:  887042,
	23:  887043,
	22:  887044,
	24:  887045,
	26:  887046,
	27:  887047,
	25:  887048,
	99:  887049,
	28:  887050,
	30:  887051,
	29:  887052,
	32:  887053,
	31:  887054,
	33:  887055,
	34:  887056,
	36:  887057,
	35:  887058,
	38:  887059,
	37:  887060,
	39:  887061,
	42:  887062,
	41:  887063,
	96:  887064,
	40:  887065,
	100: 887066,
	44:  887067,
	43:  887068,
	45:  887069,
	46:  887070,
	47:  887071,
	98:  887072,
	48:  887073,
	49:  887074,
	51:  887075,
	50:  887076,
	54:  887077,
	53:  887078,
	52:  887079,
	101: 887080,
	56:  887081,
	55:  887082,
	57:  887083,
	59:  887084,
	60:  887085,
	95:  887086,
	58:  887087,
	62:  887088,
	61:  887089,
	63:  887090,
}

// specGrovekeeper is the one spec the sim leaves untuned. The server cuts its damage by 9%, but its hits
// in a training dummy's log of December 5, 2026 show no cut (docs/primalist-spells.md: 833 a hit of
// Lesser Spirit Charge, 825 in the sim without it). Until a new log settles why, the log is followed.
const specGrovekeeper = 58

// TuningSpells are the tuning auras the character carries, as far as the sim plays them.
func (c *Character) TuningSpells() []int {
	if c.SpecID == specGrovekeeper {
		return nil
	}
	var out []int
	for _, id := range []int{classTuning[c.Class.ID], specTuning[c.SpecID]} {
		if id != 0 {
			out = append(out, id)
		}
	}
	return out
}

// Tuning is what the character's tuning auras multiply its damage to creatures by. The two multiply
// together (Unit::GetAscensionNormalTuningDamageMultiplier).
func (c *Character) Tuning() float64 {
	_, spells := SimData()
	mult := 1.0
	for _, id := range c.TuningSpells() {
		s := spells.Spell(id)
		if s == nil {
			continue
		}
		for _, e := range s.Effects() {
			if e.Aura == AuraAscensionModPveDamageDonePct {
				mult *= 1 + s.ValueAt(e, c.Level)/100
			}
		}
	}
	return mult
}
