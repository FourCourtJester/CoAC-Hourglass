package core

// CoAC's PvE Power (src/server/coa/AscensionPvePower.cpp, AscensionPvpPowerPolicy.h): from level 60,
// the PvE Power on a character's gear, up to 495, raises the damage it and its pets deal to
// creatures and the healing it does in instances, and lowers the damage creatures deal to it.
const (
	PvePowerCap          = 495.0
	PvePowerMinimumLevel = 60

	// Per point of PvE Power: 0.05% damage dealt and taken (5 basis points).
	PvePowerDamagePerPoint = 0.0005
	// Per point of PvE Power: 0.02% healing and absorbs in instances (2 basis points).
	PvePowerHealingPerPoint = 0.0002
)

// PvePowerDamageMultiplier is what PvE Power does to damage between these units: more from a
// player or pet to a creature, less from a creature to a player or pet.
func PvePowerDamageMultiplier(attacker *Unit, defender *Unit) float64 {
	if attacker == defender {
		return 1
	}
	if attacker.Type != EnemyUnit && defender.Type == EnemyUnit {
		return 1 + attacker.PvePower()*PvePowerDamagePerPoint
	}
	if attacker.Type == EnemyUnit && defender.Type != EnemyUnit {
		return 1 - defender.PvePower()*PvePowerDamagePerPoint
	}
	return 1
}

// PvePowerHealingMultiplier is what PvE Power does to a player's healing. The sim's fights are raid
// instances, where the server applies it.
func PvePowerHealingMultiplier(healer *Unit) float64 {
	if healer.Type == EnemyUnit {
		return 1
	}
	return 1 + healer.PvePower()*PvePowerHealingPerPoint
}
