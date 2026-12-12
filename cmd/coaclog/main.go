// coaclog puts a fight from a WoWCombatLog.txt next to the sim of the same character. docs/dummy-fight.md says how to
// get the log and how to read the tables.
//
//	go run --tags=with_db ./cmd/coaclog -log WoWCombatLog.txt -link "<the character's Masterwork link>"
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wowsims/wotlk/sim/coac/combatlog"
	"github.com/wowsims/wotlk/sim/coac/logcheck"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "coaclog:", err)
		os.Exit(1)
	}
}

func run() error {
	log := flag.String("log", "", "the combat log")
	link := flag.String("link", "", "the character's Masterwork link, or a file with it")
	name := flag.String("player", "", "the player to read; by default the one who wrote the log")
	number := flag.Int("fight", 0, "which fight to read, from 1; by default the longest")
	list := flag.Bool("list", false, "list the log's fights, and stop")
	level := flag.Int("level", logcheck.DummyLevel, "the target's level")
	armor := flag.Float64("armor", logcheck.DummyArmor, "the target's armor")
	rage := flag.Float64("rage", 0, "the Rage the fight began with")
	stealth := flag.String("stealth", "", "yes or no: whether the fight began in stealth; by default as the sim has the class")
	rotation := flag.Bool("default-rotation", false, "have the sim play the spec's default rotation, not the log's casts")
	report := flag.String("report", "", "a file to write the report to")
	flag.Parse()

	file, err := os.Open(*log)
	if err != nil {
		return fmt.Errorf("-log: %w", err)
	}
	defer file.Close()
	fights, err := combatlog.Read(file, combatlog.Options{Player: *name})
	if err != nil {
		return err
	}
	if *list {
		for i, f := range fights {
			fmt.Printf("%d: %s on %s at %s, %.0f sec, %.0f DPS\n", i+1, f.Player.Name, f.Target.Name, f.Start.Format(time.TimeOnly), f.Duration().Seconds(), f.DPS())
		}
		return nil
	}

	fight := combatlog.Longest(fights)
	if *number != 0 {
		if *number < 1 || *number > len(fights) {
			return fmt.Errorf("-fight: the log has %d", len(fights))
		}
		fight = fights[*number-1]
	}
	if fight == nil || fight.Duration() < 10*time.Second {
		return fmt.Errorf("no fight of 10 sec or more in the log")
	}

	opts := logcheck.Options{Level: int32(*level), Armor: *armor, StartingRage: *rage, DefaultRotation: *rotation}
	if opts.Link, err = read(*link); err != nil {
		return fmt.Errorf("-link: %w", err)
	}
	switch *stealth {
	case "":
	case "yes", "no":
		starts := *stealth == "yes"
		opts.Stealth = &starts
	default:
		return fmt.Errorf("-stealth: yes or no, not %q", *stealth)
	}

	check, err := logcheck.Run(fight, opts)
	if err != nil {
		return err
	}
	if *report != "" {
		return os.WriteFile(*report, []byte(check.Report()), 0o644)
	}
	fmt.Print(check.Report())
	return nil
}

// read is the link itself, or what the file it names has.
func read(link string) (string, error) {
	if link == "" {
		return "", fmt.Errorf("it's needed, for the character's gear and talents")
	}
	if strings.Contains(link, "#/") || strings.Contains(link, "c=") {
		return link, nil
	}
	b, err := os.ReadFile(link)
	return strings.TrimSpace(string(b)), err
}
