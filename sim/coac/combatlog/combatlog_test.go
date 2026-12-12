package combatlog

import (
	"strings"
	"testing"
	"time"
)

// A made-up dummy fight in the 3.3.5 format: two attempts, 30 sec apart, and someone else hitting
// the dummy too.
const sample = `12/5 20:00:00.000  SPELL_AURA_APPLIED,0x0700000000000001,"Ekawa",0x511,0x0700000000000001,"Ekawa",0x511,25,"Fake Buff",0x1,BUFF
12/5 20:00:01.000  SWING_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,100,0,1,0,0,0,nil,nil,nil
12/5 20:00:01.500  SWING_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,70,0,1,0,0,0,nil,1,nil
12/5 20:00:02.000  SWING_MISSED,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,DODGE
12/5 20:00:02.000  SPELL_CAST_SUCCESS,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,503264,"Seismic Crash",0x1
12/5 20:00:02.000  SPELL_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,503264,"Seismic Crash",0x1,500,0,1,0,0,0,1,nil,nil
12/5 20:00:02.000  SPELL_ENERGIZE,0x0700000000000001,"Ekawa",0x511,0x0700000000000001,"Ekawa",0x511,681355,"Seismic Crash",0x1,10,1
12/5 20:00:02.100  SPELL_AURA_APPLIED,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,575848,"Bioerosion",0x8,DEBUFF
12/5 20:00:03.000  SPELL_AURA_APPLIED_DOSE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,575848,"Bioerosion",0x8,DEBUFF,2
12/5 20:00:03.000  SPELL_PERIODIC_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,520745,"Earthquake, Deep",0x8,40,0,8,10,0,0,nil,nil,nil
12/5 20:00:03.000  SPELL_MISSED,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,582532,"Seismic Spike",0x1,MISS
12/5 20:00:03.000  SWING_DAMAGE,0x0700000000000002,"Someone",0x512,0xF130007E92000001,"Training Dummy",0xa48,9999,0,1,0,0,0,nil,nil,nil
12/5 20:00:05.000  SPELL_AURA_REMOVED,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,575848,"Bioerosion",0x8,DEBUFF
12/5 20:00:11.000  SWING_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,30,0,1,0,0,0,nil,nil,nil
this line is junk
12/5 20:00:41.000  SWING_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,100,0,1,0,0,0,nil,nil,nil
12/5 20:00:43.000  SWING_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,100,0,1,0,0,0,nil,nil,nil
`

func TestRead(t *testing.T) {
	events, skipped, err := ReadEvents(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if skipped != 1 || len(events) != 16 {
		t.Fatalf("%d events, %d skipped", len(events), skipped)
	}
	// The logger's own player with the most damage, not "Someone" with the biggest hit.
	fights, err := Fights(events, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(fights) != 2 {
		t.Fatalf("%d fights, want 2", len(fights))
	}
	f := fights[0]
	if f.Player.Name != "Ekawa" || f.Target.Name != "Training Dummy" {
		t.Errorf("player %q, target %q", f.Player.Name, f.Target.Name)
	}
	if f.Duration() != 10*time.Second || f.Damage() != 740 || f.DPS() != 74 {
		t.Errorf("%v, %.0f damage, %.1f DPS", f.Duration(), f.Damage(), f.DPS())
	}
	if l := Longest(fights); l != f {
		t.Errorf("the longest fight is %v long", l.Duration())
	}

	melee := f.Spells[MeleeID]
	if melee.Hits != 2 || melee.Glances != 1 || melee.Misses["DODGE"] != 1 || melee.Damage != 200 || melee.Attempts() != 4 {
		t.Errorf("melee %+v", melee)
	}
	crash := f.Spells[503264]
	if crash.Casts != 1 || crash.Crits != 1 || crash.Damage != 500 {
		t.Errorf("Seismic Crash %+v", crash)
	}
	quake := f.Spells[520745]
	if quake.Name != "Earthquake, Deep" || quake.Ticks != 1 || quake.Resisted != 10 || quake.Landed() != 0 {
		t.Errorf("Earthquake %+v", quake)
	}
	if spike := f.Spells[582532]; spike.Misses["MISS"] != 1 {
		t.Errorf("Seismic Spike %+v", spike)
	}

	if len(f.Energizes) != 1 || f.Energizes[0].Power != PowerRage || f.Energizes[0].Amount != 10 {
		t.Errorf("energizes %+v", f.Energizes)
	}
	// The buff went up before the fight, so it's not in it; Bioerosion is.
	if len(f.Auras) != 1 {
		t.Fatalf("auras %+v", f.Auras)
	}
	if a := f.Auras[0]; a.On != "target" || a.Applied != 1 || a.Doses != 1 || a.MaxStacks() != 2 || a.Uptime != 2900*time.Millisecond {
		t.Errorf("Bioerosion %+v", a)
	}

	if _, err := Fights(events, Options{Player: "Nobody"}); err == nil {
		t.Error("no error for a player who isn't in the log")
	}
	someone, err := Fights(events, Options{Player: "someone"})
	if err != nil || len(someone) != 1 || someone[0].Damage() != 9999 {
		t.Errorf("Someone's fights: %v, %v", someone, err)
	}
}

// A fight with a pet that was there before the log began, a minion summoned in it, and somebody else's pet.
const petSample = `12/5 20:00:00.000  SPELL_CAST_START,0x0700000000000001,"Ekawa",0x511,0x0000000000000000,nil,0x80000000,500627,"Soul Bolt",0x20
12/5 20:00:02.000  SPELL_CAST_SUCCESS,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,500627,"Soul Bolt",0x20
12/5 20:00:02.500  SPELL_DAMAGE,0x0700000000000001,"Ekawa",0x511,0xF130007E92000001,"Training Dummy",0xa48,500627,"Soul Bolt",0x20,300,0,32,0,0,0,nil,nil,nil
12/5 20:00:03.000  SWING_DAMAGE,0xF140000000000007,"Wolf",0x1111,0xF130007E92000001,"Training Dummy",0xa48,50,0,1,0,0,0,nil,nil,nil
12/5 20:00:03.000  SWING_DAMAGE,0xF140000000000008,"Cat",0x1112,0xF130007E92000001,"Training Dummy",0xa48,7000,0,1,0,0,0,nil,nil,nil
12/5 20:00:04.000  SPELL_SUMMON,0x0700000000000001,"Ekawa",0x511,0xF130000000000009,"Ghoul",0x2111,500971,"Raise: Ghoul",0x20
12/5 20:00:04.000  SPELL_SUMMON,0x0700000000000001,"Ekawa",0x511,0xF13000000000000A,"Ghoul",0x2111,500971,"Raise: Ghoul",0x20
12/5 20:00:05.000  SPELL_DAMAGE,0xF130000000000009,"Ghoul",0x2111,0xF130007E92000001,"Training Dummy",0xa48,47468,"Claw",0x1,80,0,1,0,0,0,1,nil,nil
12/5 20:00:06.000  SWING_MISSED,0xF13000000000000A,"Ghoul",0x2111,0xF130007E92000001,"Training Dummy",0xa48,PARRY
12/5 20:00:08.000  SWING_DAMAGE,0xF13000000000000A,"Ghoul",0x2111,0xF130007E92000001,"Training Dummy",0xa48,20,0,1,0,0,0,nil,nil,nil
`

func TestMinionsAndCasts(t *testing.T) {
	fights, err := Read(strings.NewReader(petSample), Options{})
	if err != nil || len(fights) != 1 {
		t.Fatalf("%d fights, %v", len(fights), err)
	}
	f := fights[0]
	if f.Damage() != 300 || f.MinionDamage() != 150 || len(f.Minions) != 2 {
		t.Errorf("%.0f damage, and %.0f from %d kinds of minions, want 300, and 150 from two", f.Damage(), f.MinionDamage(), len(f.Minions))
	}
	ghouls := f.Minions["Ghoul"]
	if ghouls == nil || ghouls.Units != 2 || ghouls.Spells[47468].Crits != 1 || ghouls.Spells[MeleeID].Misses["PARRY"] != 1 {
		t.Fatalf("the ghouls: %+v", ghouls)
	}
	// The opener counts from when its cast began, two and a half seconds before its damage.
	if len(f.Casts) != 1 || f.Casts[0].SpellID != 500627 || f.Casts[0].At != -2500*time.Millisecond {
		t.Errorf("casts %+v", f.Casts)
	}
}
