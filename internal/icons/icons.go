// Package icons holds the item icons of the reward catalog, one 96x96 PNG per
// item: a goods "<id>.png", an arrow or bolt "w<id>.png". They are SaveForge's
// (GPLv3); tools/iconpack writes them.
package icons

import (
	"embed"
	"strconv"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

//go:embed png/*.png
var files embed.FS

// File is the icon's file name inside png/.
func File(item rewards.Key) string {
	if item.Weapon {
		return "w" + strconv.Itoa(int(item.ID)) + ".png"
	}
	return strconv.Itoa(int(item.ID)) + ".png"
}

// PNG is the icon of an item, if there is one.
func PNG(item rewards.Key) ([]byte, bool) {
	b, err := files.ReadFile("png/" + File(item))
	return b, err == nil
}
