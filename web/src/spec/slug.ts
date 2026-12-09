/**
 * A spec's address on the site (#/<slug>) and its page (<slug>/index.html) from its name:
 * "Grovekeeper" is grovekeeper, "Beast Mastery" beast-mastery. No imports, so the build reads it too.
 */
export function slugOf(name: string): string {
  return name
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
}
