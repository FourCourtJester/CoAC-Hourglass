import { COAC_DOMAIN, COAC_SITE, ISSUES_URL, MASTERWORK_URL, REPO_URL, VANGUARD_URL } from '../data/links.ts'
import { Dialog } from './Dialog.tsx'

const ext = { target: '_blank', rel: 'noopener noreferrer' } as const

/** The top bar's help: what Hourglass is, then how to use it. */
export function HelpDialog({ onClose }: { onClose: () => void }) {
  return (
    <Dialog title="How to use Hourglass" className="help" onClose={onClose}>
      <section>
        <h3>About Hourglass</h3>
        <ul>
          <li>
            Hourglass is a raid simulator for Conquest of AzerothCore. It fights your character against a raid boss thousands of times
            over and shows what it can do: damage per second, where the damage comes from and what each stat is worth.
          </li>
          <li>
            Hourglass is a fan project, not made or endorsed by the Conquest of AzerothCore team or Blizzard. For the game itself
            (accounts, downloads, news) go to{' '}
            <a href={COAC_SITE} {...ext}>
              {COAC_DOMAIN}
            </a>
            .
          </li>
          <li>
            It’s one of three companion sites:{' '}
            <a href={MASTERWORK_URL} {...ext}>
              Masterwork
            </a>
            , the gear planner, and{' '}
            <a href={VANGUARD_URL} {...ext}>
              Vanguard
            </a>
            , the raid planner.
          </li>
          <li>
            Its{' '}
            <a href={REPO_URL} {...ext}>
              source is on GitHub
            </a>{' '}
            under the MIT licence. That covers only the code: the game’s data, names and art belong to the CoAC team and Blizzard.
          </li>
          <li>Its simulator is built on wowsims (MIT licence). Game icons are shown from Masterwork.</li>
          <li>
            Something wrong or missing?{' '}
            <a href={ISSUES_URL} {...ext}>
              Report a problem
            </a>
            .
          </li>
        </ul>
      </section>

      <section>
        <h3>Your character</h3>
        <ul>
          <li>
            Plan gear and talents in Masterwork, then press its <strong>Sim</strong> button, or paste its share link on your spec’s page.
          </li>
          <li>
            To sim the character you play, copy it in game with Masterwork’s add-on (<code>/mw copy</code>) and paste the link.
          </li>
          <li>
            Characters you bring are kept in this browser. Each is a folder of its attempts: every build you’ve brought of it, what
            changed, and its last sim’s DPS.
          </li>
          <li>
            <strong>Try</strong> starts a character with every talent and no gear, to build a rotation before you have a link.
          </li>
        </ul>
      </section>

      <section>
        <h3>The fight and sim settings</h3>
        <ul>
          <li>
            <strong>Fight length</strong> and <strong>Variation</strong> set how long each fight lasts; <strong>Target level</strong> 63
            is a raid boss.
          </li>
          <li>
            <strong>Iterations</strong> is how many fights are simmed. More fights give a steadier answer but take longer.
          </li>
          <li>Some specs have their own options under the fight settings.</li>
        </ul>
      </section>

      <section>
        <h3>Rotation</h3>
        <ul>
          <li>Each spec starts with preset rotations. Edit one, or start a new rotation; yours are saved in this browser.</li>
          <li>Export a rotation to share it, and import one someone shared with you.</li>
        </ul>
      </section>

      <section>
        <h3>Results and weights</h3>
        <ul>
          <li>
            <strong>Results</strong> shows the damage per second, the damage by spell and how long buffs stay up.
          </li>
          <li>
            <strong>Weights</strong> sims your character again with each stat raised and lowered, to show what each stat is worth. Open
            Masterwork with them to rank your gear.
          </li>
        </ul>
      </section>

      <section>
        <h3>Spec status</h3>
        <ul>
          <li>
            <strong>Alpha</strong> specs sim, but players haven’t yet checked them against what they see in game. They move to{' '}
            <strong>Beta</strong> and then <strong>Launched</strong> as players confirm them.
          </li>
          <li>
            <strong>Rotations only</strong> specs don’t sim yet, but you can build and share their rotations.
          </li>
        </ul>
      </section>
    </Dialog>
  )
}
