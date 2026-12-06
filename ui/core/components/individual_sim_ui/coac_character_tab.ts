import { IndividualSimUI } from '../../individual_sim_ui';
import { CoacPlayer } from '../../proto/coac';
import { Spec } from '../../proto/common';
import { TypedEvent } from '../../typed_event';
import { ContentBlock } from '../content_block';
import { SimTab } from '../sim_tab';

// The character tab of a CoAC sim, in place of the gear and talents tabs. A CoAC character's gear,
// talents and race come from a Masterwork share link: the page sends the link as it is, and the sim
// reads the character from it against the Masterwork data built into it.
export class CoacCharacterTab extends SimTab {
	protected simUI: IndividualSimUI<Spec>;

	readonly leftPanel: HTMLElement;

	constructor(parentElem: HTMLElement, simUI: IndividualSimUI<Spec>) {
		super(parentElem, simUI, { identifier: 'coac-character-tab', title: 'Character' });
		this.simUI = simUI;
		this.rootElem.classList.add('active', 'show');

		this.leftPanel = document.createElement('div');
		this.leftPanel.classList.add('coac-character-tab-left', 'tab-panel-left');
		this.contentContainer.appendChild(this.leftPanel);

		this.buildTabContent();
	}

	protected buildTabContent() {
		const block = new ContentBlock(this.leftPanel, 'coac-character', {
			header: {
				title: 'Masterwork link',
				tooltip: 'Make the character in Masterwork, press Share, and paste the link here. The sim takes the gear, enchants, talents, race and the class buffs switched on (as pre-buffs) from it.',
			},
		});

		const input = document.createElement('textarea');
		input.classList.add('form-control', 'coac-link-input');
		input.rows = 4;
		input.spellcheck = false;
		input.placeholder = 'https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=...';
		block.bodyElement.appendChild(input);

		const buttons = document.createElement('div');
		buttons.classList.add('d-flex', 'gap-2', 'mt-2');
		block.bodyElement.appendChild(buttons);

		const load = document.createElement('button');
		load.classList.add('btn', 'btn-primary');
		load.textContent = 'Load character';
		buttons.appendChild(load);

		const open = document.createElement('a');
		open.classList.add('btn', 'btn-outline-primary');
		open.target = '_blank';
		open.rel = 'noopener';
		open.textContent = 'Open in Masterwork';
		buttons.appendChild(open);

		const summary = document.createElement('div');
		summary.classList.add('coac-character-summary', 'mt-3');
		block.bodyElement.appendChild(summary);

		const player = this.simUI.player;
		const update = () => {
			const link = player.getCoac().link;
			if (document.activeElement != input) {
				input.value = link;
			}
			open.href = link || 'https://fourcourtjester.github.io/CoAC-Masterwork/';
			summary.textContent = describeLink(link);
		};
		load.addEventListener('click', () => {
			player.setCoac(TypedEvent.nextEventID(), CoacPlayer.create({ link: input.value.trim() }));
		});
		player.gearChangeEmitter.on(update);
		update();
	}
}

// A line about the character in a Masterwork link, from its one plain part: the name. The sim reads
// the rest.
export function describeLink(link: string): string {
	if (!link) {
		return 'No character yet. Paste a Masterwork link and press Load character.';
	}
	const query = link.includes('?') ? link.substring(link.indexOf('?') + 1) : '';
	const params = new URLSearchParams(query);
	const name = params.get('n');
	if (!name || !params.get('g')) {
		return 'This doesn\'t look like a Masterwork share link: it has no name or no gear.';
	}
	return `${name}. The sidebar shows the stats the sim reads from the link.`;
}

// The Masterwork link in the page's ?masterwork= (Masterwork's "Sim this build"), or '' when there's
// none. It's taken out of the address, so that a reload keeps the character the player loads after.
export function takeMasterworkLink(): string {
	const url = new URL(window.location.href);
	const link = (url.searchParams.get('masterwork') || '').trim();
	if (url.searchParams.has('masterwork')) {
		url.searchParams.delete('masterwork');
		window.history.replaceState(window.history.state, '', url.toString());
	}
	return link;
}
