import { Consumes, EquipmentSpec } from '../core/proto/common.js';
import { Grovekeeper_Options as GrovekeeperOptions } from '../core/proto/primalist.js';
import { SavedTalents } from '../core/proto/ui.js';

import * as PresetUtils from '../core/preset_utils.js';

// A new visitor starts with Primal Ekawa, the level 60 Grovekeeper the sim is checked against, as
// the in-game addon exported her on 12/6 (sim/coac/testdata/ekawa_addon.link).
export const EKAWA_LINK = 'https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=Primal%20Ekawa&c=WILDWALKER&r=Human&s=58&g=102353-1367.1414556.1559476.249639.311926*928.1567746*927.100195*927.100284.249699.260442*1887.298385.1544935.1388591.127391.1388800*1900.248442*2563.241662&t=4060-1_6234-1_6235-1_6238-1_6240-1_6242-1_6243-1_6246-1_6260-1_6262-1_6289-1_6298-2_6305-1_6445-1_6509-2_6590-2_6654-1_7105-1_7107-1_7108-1_7322-1_7323-1_7326-1_7327-1_7334-1_7335-1_7796-1_7843-2_7844-2_9193-1_9687-1_9733-1_11134-1_11184-1_12208-1_12567-1_29230-1_29233-1_29252-1_29350-1_29383-1_30254-1_30346-2_30628-2_30633-1_30785-1_30966-1_30967-1_31209-1&src=addon';

// The rotations use the level 60 ranks' spell IDs. A character of another level has other ranks:
// pick its spells in the APL editor.
import DefaultApl from './apls/default.apl.json';
export const ROTATION_DEFAULT = PresetUtils.makePresetAPLRotation('Server order', DefaultApl);
import CrashFirstApl from './apls/crash_first.apl.json';
export const ROTATION_CRASH_FIRST = PresetUtils.makePresetAPLRotation('Crash before Wave', CrashFirstApl);
import AssistApl from './apls/assist.apl.json';
export const ROTATION_ASSIST = PresetUtils.makePresetAPLRotation('.rotation command', AssistApl);

// The gear and talents come from the Masterwork link, so these are empty.
export const NoGear = EquipmentSpec.create();
export const NoTalents = SavedTalents.create();
export const NoConsumes = Consumes.create();

export const DefaultOptions = GrovekeeperOptions.create({
	startingRage: 0,
});
