export const CURRENT_PHASE = 5;

// GitHub Pages serves the site under /CoAC-Hourglass (the repository's name).
export const REPO_NAME = 'CoAC-Hourglass';

// Get 'elemental_shaman', the pathname part after the repo name
const pathnameParts = window.location.pathname.split('/');
const repoPartIdx = pathnameParts.findIndex(part => part == REPO_NAME);
export const SPEC_DIRECTORY = repoPartIdx == -1 ? '' : pathnameParts[repoPartIdx + 1];
