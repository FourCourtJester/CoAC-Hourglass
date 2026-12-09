package coac

import (
	"fmt"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// SimCharacter is the player's CoAC character (player.Coac, or the Masterwork link in it) worked
// out against the data UseData set, with its gear as the sim's equipment.
func SimCharacter(player *proto.Player) (*Character, *SimGear, error) {
	data, spells := SimData()
	if data == nil {
		return nil, nil, fmt.Errorf("no CoAC data loaded (coac.UseData)")
	}
	coacPlayer := player.Coac
	if link := coacPlayer.GetLink(); link != "" {
		imported, err := ParseLink(link).Player(data)
		if err != nil {
			return nil, nil, fmt.Errorf("the Masterwork link: %w", err)
		}
		coacPlayer = imported.Player
	}
	c, err := data.PlayerCharacter(coacPlayer, spells)
	if err != nil {
		return nil, nil, err
	}
	gear, err := data.SimGear(c.Gear, spells)
	if err != nil {
		return nil, nil, err
	}
	return c, gear, nil
}
