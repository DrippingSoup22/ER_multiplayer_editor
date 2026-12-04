package icons

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

func TestEveryCatalogItemHasAnIcon(t *testing.T) {
	for _, e := range rewards.Catalog() {
		b, ok := PNG(e.Key())
		if !ok {
			t.Errorf("%s (%d) has no icon", e.Name, e.ID)
			continue
		}
		if img, err := png.Decode(bytes.NewReader(b)); err != nil || img.Bounds().Dx() != 96 {
			t.Errorf("%s (%d): bad icon: %v", e.Name, e.ID, err)
		}
	}
}
