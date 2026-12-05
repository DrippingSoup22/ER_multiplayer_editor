package editor

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	reg "github.com/DrippingSoup22/ER_shared/regulation"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// save is a private save, named by an environment variable; the default is
// where the workspace keeps one. Tests that need it skip without it.
func save(t *testing.T, env, fallback string) string {
	t.Helper()
	path := os.Getenv(env)
	if path == "" {
		path = fallback
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("%s is absent: %v", path, err)
	}
	return path
}

// The public build takes the published ER_shared, and v3.0.0 crashed on Open
// because that release lacked ItemLotParam_map. Unlike the tests that read a
// save, this one runs in CI and in publish.py.
func TestPublishedSharedKnowsEveryTableTheEditorReads(t *testing.T) {
	for _, table := range []string{"EquipParamGoods", "EquipParamWeapon", "ItemLotParam_map",
		"MenuCommonParam", "NetworkParam", "RoleParam", "SpEffectParam"} {
		if _, ok := reg.LayoutFor(table); !ok {
			t.Errorf("ER_shared has no layout for %s", table)
		}
	}
}

func baselinePath(t *testing.T) string {
	return save(t, "ER_SAVE", filepath.Join("..", "..", "..", "ER_research", "save_file", "memory-1.17.3.dat"))
}

// The baseline opens clean: its version is the editable one and its row counts
// are the pinned ones.
func TestOpenBaseline(t *testing.T) {
	s, err := Open(baselinePath(t))
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != BaselineVersion || !s.Editable() || len(s.Warnings) != 0 {
		t.Fatalf("version %d, editable %v, warnings %v", s.Version, s.Editable(), s.Warnings)
	}
}

// A table whose row count differs from the expected one warns, in the order
// the tables are listed.
func TestRowCountWarnings(t *testing.T) {
	s, err := Open(baselinePath(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := rowCountWarnings(s.BND4(), baselineRows); len(got) != 0 {
		t.Fatalf("baseline warns %v", got)
	}
	got := rowCountWarnings(s.BND4(), []tableRows{{"RoleParam", 48}, {"NetworkParam", 1}, {"MenuCommonParam", 2}})
	if len(got) != 2 || !strings.HasPrefix(got[0], "RoleParam holds 49") || !strings.HasPrefix(got[1], "MenuCommonParam holds 1") {
		t.Errorf("warnings %q", got)
	}
}

func TestOpenRefusesAPCSave(t *testing.T) {
	pc := save(t, "ER_PC_SAVE", filepath.Join("..", "..", "..", "er_bak", "ER0000.sl2"))
	if _, err := Open(pc); !errors.Is(err, ErrPCSave) {
		t.Fatalf("Open(PC save) = %v", err)
	}
}

// One write carries both models; the output reopens with every value, and the
// input path is refused, as is a model of another regulation version.
func TestWriteAppliesModelsAndRefuses(t *testing.T) {
	in := baselinePath(t)
	s, err := Open(in)
	if err != nil {
		t.Fatal(err)
	}
	was, err := gameplay.Read(s.BND4())
	if err != nil {
		t.Fatal(err)
	}
	want := was
	want.Compass = gameplay.Compass{EnemyHost: 0, FriendHost: 10, FriendGuest: 20}
	want.Colosseum, want.Fingers, want.HostileRunes = gameplay.On, gameplay.On, gameplay.On
	network, err := netparam.Read(s.BND4())
	if err != nil {
		t.Fatal(err)
	}
	network = netparam.Presets[netparam.Invader][2].Apply(netparam.Invader, network)
	models := []Model{Network(network), Gameplay(want, was)}

	out := filepath.Join(t.TempDir(), "out.dat")
	if err := s.Write(out, models); err != nil {
		t.Fatal(err)
	}
	written, err := Open(out)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := gameplay.Read(written.BND4()); got != want {
		t.Errorf("gameplay reads %+v, wrote %+v", got, want)
	}
	if got, _ := netparam.Read(written.BND4()); !got.Equal(network) {
		t.Error("network values differ from what was written")
	}

	if err := s.Write(in, models); !errors.Is(err, reg.ErrOutputExists) {
		t.Errorf("writing over the input returned %v", err)
	}
	other := &Save{Path: in, Version: BaselineVersion + 1}
	if err := other.Write(filepath.Join(t.TempDir(), "x.dat"), models); !errors.Is(err, reg.ErrUnsupportedRegulation) {
		t.Errorf("gameplay on another version returned %v", err)
	}
}

// The warning sees only EquipParamGoods; a full Save.Write with an inserted
// reward chain reopens with 3 rewards, no warning, and the other models intact.
func TestWriteInsertedRewardChainRoundTrip(t *testing.T) {
	if len(baselineRows) != 1 || baselineRows[0].table != "EquipParamGoods" {
		t.Fatalf("baselineRows is %v", baselineRows)
	}
	s, err := Open(baselinePath(t))
	if err != nil {
		t.Fatal(err)
	}
	state, err := rewards.Read(s.BND4())
	if err != nil {
		t.Fatal(err)
	}
	const role = "Bloody Finger invader"
	want := state.Rewards()
	want[role] = append(want[role], rewards.Slots{{Item: 2900, Count: 2, Weight: 10000}})
	play, err := gameplay.Read(s.BND4())
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.dat")
	if err := s.Write(out, []Model{Gameplay(play, play), rewards.NewChainModel(want, state.Rewards())}); err != nil {
		t.Fatal(err)
	}
	written, err := Open(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(written.Warnings) != 0 {
		t.Errorf("warnings %v", written.Warnings)
	}
	got, err := rewards.Read(written.BND4())
	if err != nil {
		t.Fatal(err)
	}
	byName := func(name string) rewards.Panel {
		return got.Panels[slices.IndexFunc(got.Panels, func(p rewards.Panel) bool { return p.Name == name })]
	}
	if p := byName(role); len(p.Rewards) != 3 || p.Rewards[2] != want[role][2] || p.ReadOnly != "" {
		t.Errorf("reads %d rewards, read-only %q", len(p.Rewards), p.ReadOnly)
	}
	if len(byName("Cooperator").Rewards) != 2 {
		t.Error("an untouched role changed")
	}
	if len(rowCountWarnings(written.BND4(), []tableRows{{"ItemLotParam_map", 5592}})) != 1 {
		t.Error("the inserted row is not in the file")
	}
}

// A saved file with an arrow or a bolt in every role (category 2 lots) reopens
// as written and editable.
func TestWriteAmmoInEveryRoleRoundTrip(t *testing.T) {
	s, err := Open(baselinePath(t))
	if err != nil {
		t.Fatal(err)
	}
	state, err := rewards.Read(s.BND4())
	if err != nil {
		t.Fatal(err)
	}
	want := state.Rewards()
	for role := range want {
		want[role] = append(want[role], rewards.Slots{{Item: 52000000, Weapon: true, Count: 99, Weight: 7000}, {Item: 53000000, Weapon: true, Count: 20, Weight: 3000}})
	}
	out := filepath.Join(t.TempDir(), "out.dat")
	if err := s.Write(out, []Model{rewards.NewChainModel(want, state.Rewards())}); err != nil {
		t.Fatal(err)
	}
	written, err := Open(out)
	if err != nil {
		t.Fatal(err)
	}
	got, err := rewards.Read(written.BND4())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range got.Panels {
		if p.ReadOnly != "" || !slices.Equal(p.Rewards, want[p.Name]) {
			t.Errorf("%s reopens as %+v, read-only %q", p.Name, p.Rewards, p.ReadOnly)
		}
	}
}

// A NaN a file holds in a field the editor leaves alone is no phantom change:
// Verify compares bits, so it passes on what Read returns.
func TestNetworkVerifyAcceptsANaNTheFileHolds(t *testing.T) {
	s, err := Open(baselinePath(t))
	if err != nil {
		t.Fatal(err)
	}
	bnd4 := append([]byte(nil), s.BND4()...)
	layout := reg.MustLayout("NetworkParam")
	data, rows, err := reg.LoadRowsByID(bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
	if err != nil {
		t.Fatal(err)
	}
	const summonTimeout = 0x8 // a hidden f32 field
	binary.LittleEndian.PutUint32(data[rows[0].DataOffset+summonTimeout:], 0x7FC00000)
	want, err := netparam.Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	if err := Network(want).Verify(bnd4); err != nil {
		t.Errorf("Verify reports a change on a NaN the file holds: %v", err)
	}
}
