package editor

import (
	"fmt"
	"math"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

type network struct{ want netparam.Values }

// Network is the model that writes want into NetworkParam.
func Network(want netparam.Values) Model { return network{want} }

func (network) Name() string { return NetworkName }

func (n network) Apply(bnd4 []byte) ([]byte, error) { return bnd4, netparam.Apply(bnd4, n.want) }

func (n network) Verify(bnd4 []byte) error {
	got, err := netparam.Read(bnd4)
	if err != nil {
		return err
	}
	for _, f := range netparam.Fields {
		want := n.want[f.Key]
		if f.Kind == netparam.F32 {
			want = float64(float32(want)) // the row stores an f32 rounded
		}
		if math.Float64bits(got[f.Key]) != math.Float64bits(want) { // bits, so a NaN in a file is no change
			return fmt.Errorf("%s reads back as %s", f.Label, f.Format(got[f.Key]))
		}
	}
	return nil
}

type gameplayModel struct{ want, was gameplay.Settings }

// Gameplay is the model that writes the features of want that differ from was,
// the settings as the file read them.
func Gameplay(want, was gameplay.Settings) Model { return gameplayModel{want, was} }

func (gameplayModel) Name() string { return "Gameplay" }

func (g gameplayModel) Apply(bnd4 []byte) ([]byte, error) {
	return bnd4, gameplay.Apply(bnd4, g.want, g.was)
}

func (g gameplayModel) Verify(bnd4 []byte) error {
	got, err := gameplay.Read(bnd4)
	if err != nil {
		return err
	}
	if !got.Same(g.want) {
		return fmt.Errorf("reads back as %+v, wrote %+v", got, g.want)
	}
	return nil
}
