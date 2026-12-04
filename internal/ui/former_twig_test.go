package ui

import (
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/editor"
	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// earlierEditor writes the Twig (360700) the way the editor's earlier versions
// did: on the seven invader rows and on row 13 and the DS3 halves.
type earlierEditor struct{}

var earlierTwigRows = []int32{2, 15, 16, 18, 20, 21, 22, 13, 10002, 20002, 40002, 50002, 80002, 90002}

func (earlierEditor) Name() string { return "earlier editor" }

func (earlierEditor) Apply(bnd4 []byte) ([]byte, error) {
	layout := reg.MustLayout("RoleParam")
	data, rows, err := reg.LoadRowsByID(bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
	if err != nil {
		return nil, err
	}
	for _, id := range earlierTwigRows {
		binary.LittleEndian.PutUint32(data[rows[id].DataOffset+0x10:], 360700) // spEffectID2
	}
	return bnd4, nil
}

func (earlierEditor) Verify([]byte) error { return nil }

// twigOn reads which of the earlier rows hold the Twig in a saved file.
func twigOn(t *testing.T, f *file) map[int32]bool {
	t.Helper()
	layout := reg.MustLayout("RoleParam")
	data, rows, err := reg.LoadRowsByID(f.save.BND4(), layout.Entry, layout.ParamType, layout.DataVersion)
	if err != nil {
		t.Fatal(err)
	}
	on := map[int32]bool{}
	for _, id := range earlierTwigRows {
		on[id] = binary.LittleEndian.Uint32(data[rows[id].DataOffset+0x10:]) == 360700
	}
	return on
}

// A file an earlier version saved opens with the Twig's removal from the
// Colosseum duel staged: a Gameplay change the summary names, which Discard and
// Reset keep, and saving clears those seven rows and keeps the invader rows.
func TestFormerTwigFileOpensWithItsRemovalStaged(t *testing.T) {
	base := openBaseline(t)
	old := filepath.Join(t.TempDir(), "old.dat")
	if err := base.save.Write(old, []editor.Model{earlierEditor{}}); err != nil {
		t.Fatal(err)
	}
	f, err := openFile(old)
	if err != nil {
		t.Fatal(err)
	}
	named := func() bool {
		for _, c := range f.summarize().Changes {
			if c.name == formerTwigName {
				return true
			}
		}
		return false
	}
	if !f.playWas.FormerTwig || !f.changed(pageGameplay) || !named() {
		t.Fatalf("opened: former Twig %v, Gameplay changed %v, summary named %v", f.playWas.FormerTwig, f.changed(pageGameplay), named())
	}
	f.discard()
	if !f.changed(pageGameplay) || !named() {
		t.Error("Discard dropped the staged removal")
	}
	f.resetToVanilla()
	if !named() {
		t.Error("Reset to vanilla dropped the staged removal")
	}
	f.discard() // back to the file's switches: hostile runes on
	models, err := f.models()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "saved.dat")
	if err := f.save.Write(out, models); err != nil {
		t.Fatal(err)
	}
	g, err := openFile(out)
	if err != nil {
		t.Fatal(err)
	}
	on := twigOn(t, g)
	for i, id := range earlierTwigRows {
		if invader := i < 7; on[id] != invader {
			t.Errorf("row %d holds the Twig: %v", id, on[id])
		}
	}
	if g.playWas.FormerTwig || g.anyChange() {
		t.Error("the saved file still stages a removal")
	}
}
