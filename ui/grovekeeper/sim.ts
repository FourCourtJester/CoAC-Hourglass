import {
	Debuffs,
	IndividualBuffs,
	PartyBuffs,
	RaidBuffs,
	Spec,
	Stat,
	PseudoStat,
} from '../core/proto/common.js';
import { APLRotation } from '../core/proto/apl.js';
import { Stats } from '../core/proto_utils/stats.js';
import { Player } from '../core/player.js';
import { IndividualSimUI, registerSpecConfig } from '../core/individual_sim_ui.js';

import * as OtherInputs from '../core/components/other_inputs.js';

import * as GrovekeeperInputs from './inputs.js';
import * as Presets from './presets.js';

const SPEC_CONFIG = registerSpecConfig(Spec.SpecGrovekeeper, {
	cssClass: 'grovekeeper-sim-ui',
	cssScheme: 'druid',
	knownIssues: [
		'The character comes from a Masterwork link: paste it on the Character tab.',
		'Grove Guardian, Neptulon\'s Wrath, Hand of the Earthmother and the other spells the sim doesn\'t model can\'t be used in a rotation.',
		'Buffs, debuffs and consumables on the Settings tab don\'t apply to a Primalist yet.',
	],

	epStats: [
		Stat.StatStrength,
		Stat.StatAgility,
		Stat.StatIntellect,
		Stat.StatSpellPower,
		Stat.StatAttackPower,
		Stat.StatPvePower,
		Stat.StatMeleeHit,
		Stat.StatMeleeCrit,
		Stat.StatMeleeHaste,
		Stat.StatSpellHit,
		Stat.StatSpellCrit,
		Stat.StatExpertise,
		Stat.StatArmorPenetration,
	],
	epPseudoStats: [
		PseudoStat.PseudoStatMainHandDps,
		PseudoStat.PseudoStatOffHandDps,
	],
	epReferenceStat: Stat.StatAttackPower,
	displayStats: [
		Stat.StatHealth,
		Stat.StatMana,
		Stat.StatStamina,
		Stat.StatStrength,
		Stat.StatAgility,
		Stat.StatIntellect,
		Stat.StatSpirit,
		Stat.StatAttackPower,
		Stat.StatSpellPower,
		Stat.StatPvePower,
		Stat.StatMeleeHit,
		Stat.StatMeleeCrit,
		Stat.StatMeleeHaste,
		Stat.StatSpellHit,
		Stat.StatSpellCrit,
		Stat.StatSpellHaste,
		Stat.StatExpertise,
		Stat.StatArmorPenetration,
		Stat.StatArmor,
	],

	defaults: {
		gear: Presets.NoGear,
		epWeights: Stats.fromMap({
			[Stat.StatAttackPower]: 1,
		}),
		consumes: Presets.NoConsumes,
		talents: Presets.NoTalents,
		specOptions: Presets.DefaultOptions,
		raidBuffs: RaidBuffs.create(),
		partyBuffs: PartyBuffs.create(),
		individualBuffs: IndividualBuffs.create(),
		debuffs: Debuffs.create(),
	},

	playerIconInputs: [],
	includeBuffDebuffInputs: [],
	excludeBuffDebuffInputs: [],
	otherInputs: {
		inputs: [
			GrovekeeperInputs.StartingRage,
			OtherInputs.InFrontOfTarget,
		],
	},
	encounterPicker: {
		showExecuteProportion: false,
	},

	presets: {
		talents: [],
		rotations: [
			Presets.ROTATION_DEFAULT,
			Presets.ROTATION_CRASH_FIRST,
			Presets.ROTATION_ASSIST,
		],
		gear: [],
	},

	// An empty rotation: the sim then plays the character's own default, the server's order for
	// the ranks the character has.
	autoRotation: (_player: Player<Spec.SpecGrovekeeper>): APLRotation => APLRotation.create(),

	raidSimPresets: [],

	coac: {
		defaultLink: Presets.EKAWA_LINK,
	},
});

export class GrovekeeperSimUI extends IndividualSimUI<Spec.SpecGrovekeeper> {
	constructor(parentElem: HTMLElement, player: Player<Spec.SpecGrovekeeper>) {
		super(parentElem, player, SPEC_CONFIG);
	}
}
