import { Spec } from '../core/proto/common.js';

import * as InputHelpers from '../core/components/input_helpers.js';

export const StartingRage = InputHelpers.makeSpecOptionsNumberInput<Spec.SpecGrovekeeper>({
	fieldName: 'startingRage',
	label: 'Starting Rage',
	labelTooltip: 'Rage at the start of the fight, 0 to 100.',
});
