# Hourglass

A combat sim for Conquest of AzerothCore (CoAC) classes: Go in `sim/`, the site in `web/`.

**Before any work, read [docs/contributing.md](docs/contributing.md)**, then
[docs/adding-a-spec.md](docs/adding-a-spec.md). Together they cover setup, claiming a class,
branches, the shared files and how a spec is built.

Rules that always hold:

- Work only on the class you've claimed on its GitHub issue, on the branch `class/<class>`.
- Never merge a pull request or turn on auto-merge. A merge into `master` deploys the live site.
- Keep your branch current with `git merge origin/master`. Don't rebase or force-push.
- Changes to shared code (`sim/coac`, `sim/core`, `proto`) stay small, in their own commits.
- Don't reformat files you didn't otherwise change. Delete `zz_*_test.go` scratch tests before
  committing.
- No model names or IDs in commits, code or docs.
- Leave Masterwork and Spellbook alone; say what they need in your pull request.
- The server's code is the source of truth for how a spell plays, not its tooltip.

Go commands run from `sim/` with `--tags=with_db`.
