package ui

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// A file the editor saved opens showing what was saved, not vanilla: every
// switch, compass distance, network field and reward reads back, and nothing
// is pending.
func TestSavedFileReopensAsSaved(t *testing.T) {
	f := openBaseline(t)
	f.play.Colosseum, f.play.Fingers, f.play.HostileRunes = gameplay.On, gameplay.On, gameplay.On
	f.play.Compass = gameplay.Compass{EnemyHost: 45, FriendHost: 10, FriendGuest: 20}
	for _, v := range netparam.Views {
		f.net = netparam.Presets[v][2].Apply(v, f.net) // Aggressive
	}
	host := []rewards.Slots{
		{{Item: 190, Count: 3, Weight: 10000}},
		{{Item: 10100, Count: 99, Weight: 6000}, {Item: 2130, Count: 1, Weight: 4000}},
	}
	f.chains["Host"] = host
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
	if !g.play.Same(f.play) || !g.net.Equal(f.net) {
		t.Errorf("gameplay %+v and network read back differently, want %+v", g.play, f.play)
	}
	if got := g.chains["Host"]; len(got) != len(host) || !slices.Equal(got[0][:], host[0][:]) || !slices.Equal(got[1][:], host[1][:]) {
		t.Errorf("the Host rewards read back as %v", got)
	}
	if g.anyChange() {
		t.Error("the reopened file shows unsaved changes")
	}
}
