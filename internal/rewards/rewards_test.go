package rewards

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// baseline loads the workspace's baseline save; tests edit copies in memory.
func baseline(t *testing.T) *reg.Regulation {
	t.Helper()
	path := os.Getenv("ER_SAVE")
	if path == "" {
		path = filepath.Join("..", "..", "..", "ER_research", "save_file", "memory-1.17.3.dat")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("%s is absent: %v", path, err)
	}
	r, err := reg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func copyOf(t *testing.T) []byte { return bytes.Clone(baseline(t).BND4) }

func read(t *testing.T, bnd4 []byte) *State {
	t.Helper()
	s, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func rowOf(t *testing.T, bnd4 []byte, table string, id int32) []byte {
	t.Helper()
	tb, err := open(bnd4, table)
	if err != nil {
		t.Fatal(err)
	}
	row, err := tb.row(id)
	if err != nil || row == nil {
		t.Fatalf("%s row %d: %v", table, id, err)
	}
	return row
}

// apply runs a model on bnd4 and verifies the result; the input must not change.
func apply(t *testing.T, m Model, bnd4 []byte) []byte {
	t.Helper()
	before := bytes.Clone(bnd4)
	out, err := m.Apply(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bnd4, before) {
		t.Fatal("Apply modified its input")
	}
	if err := m.Verify(out); err != nil {
		t.Fatal(err)
	}
	return out
}

// lotRows is the ItemLotParam_map rows by id, as copies.
func lotRows(t *testing.T, bnd4 []byte) map[int32][]byte {
	t.Helper()
	tb, err := open(bnd4, "ItemLotParam_map")
	if err != nil {
		t.Fatal(err)
	}
	out := map[int32][]byte{}
	for id := range tb.rows {
		row, _ := tb.row(id)
		out[id] = bytes.Clone(row)
	}
	return out
}

// withLots inserts lot rows (copies of the one before) after the chain, the
// way a stray row or a long chain would come to be.
func withLots(t *testing.T, bnd4 []byte, first, copyFrom int32, ids ...int32) []byte {
	t.Helper()
	var ins []reg.RowInsertion
	after := first
	for _, id := range ids {
		anchor := after
		ins = append(ins, reg.RowInsertion{RowID: id, CopyFrom: copyFrom, InsertAfter: &anchor})
		after = id
	}
	out, err := reg.InsertRows(bnd4, reg.MustLayout("ItemLotParam_map"), ins)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// reward is a distinct, valid reward: n Rune Arcs (or Golden Runes) at 100%.
func reward(n int) Slots {
	if n%2 == 0 {
		return Slots{{Item: 190, Count: 1 + n, Weight: 10000}}
	}
	return Slots{{Item: 2900, Count: n, Weight: 7000}, {Item: 190, Count: 1, Weight: 3000}}
}

func chain(n int) []Slots {
	out := make([]Slots, n)
	for i := range out {
		out[i] = reward(i + 10)
	}
	return out
}

func wantOnly(role string, want []Slots) map[string][]Slots { return map[string][]Slots{role: want} }

// panel is the role's panel by name, so tests do not depend on the view's order.
func panel(t *testing.T, s *State, name string) Panel {
	t.Helper()
	i := slices.IndexFunc(s.Panels, func(p Panel) bool { return p.Name == name })
	if i < 0 {
		t.Fatalf("no %s panel", name)
	}
	return s.Panels[i]
}

// The baseline's six roles read as the pinned vanilla, in the view's order
// (Host, Cooperator, Duelist, Bloody Finger, Recusant, Hunter): 1, 2, 1, 2, 2
// and 2 rewards, all editable.
func TestBaselineReadsAsVanilla(t *testing.T) {
	s := read(t, copyOf(t))
	counts := []int{1, 2, 1, 2, 2, 2}
	if len(s.Panels) != 6 {
		t.Fatalf("%d panels", len(s.Panels))
	}
	for i, p := range s.Panels {
		if p.ReadOnly != "" || len(p.Rewards) != counts[i] || len(p.Lots) != counts[i] || p.VanillaCount != counts[i] {
			t.Errorf("%s: read-only %q, %d rewards, %d lots", p.Name, p.ReadOnly, len(p.Rewards), len(p.Lots))
		}
		for j, r := range p.Rewards {
			if r != vanilla[p.First+int32(j)] || r != VanillaRewards(p.Name)[j] {
				t.Errorf("%s reward %d reads %+v", p.Name, j+1, r)
			}
		}
	}
	if got := s.Rewards(); got["Cooperator"][0][0] != (Slot{Item: 190, Count: 1, Weight: 1000}) || got["Duelist"][0][0].Item != 150 {
		t.Error("the pinned lots differ")
	}
}

// 0, 1, 3 and 9 rewards read back; an inserted lot is a copy of the chain's
// last (seat bit kept), the row after the chain stays absent, other roles keep
// every byte, and vanilla lots past n are Nothing at 100% with their rows.
func TestWriteChainsAndReadBack(t *testing.T) {
	original := copyOf(t)
	before := lotRows(t, original)
	for _, n := range []int{0, 1, 3, 9} {
		want := chain(n)
		out := apply(t, NewChainModel(wantOnly("Cooperator", want), read(t, original).Rewards()), original)
		s := read(t, out)
		if p := panel(t, s, "Cooperator"); p.ReadOnly != "" || len(p.Rewards) != n || !slices.Equal(p.Rewards, want) {
			t.Fatalf("%d rewards: read-only %q, reads %+v", n, p.ReadOnly, p.Rewards)
		}
		rows := lotRows(t, out)
		lots := max(n, 2)
		if _, ok := rows[5410+int32(lots)]; ok {
			t.Errorf("%d rewards: the row after the chain exists", n)
		}
		for id, row := range before {
			inChain := id >= 5410 && id < 5410+int32(lots)
			if !inChain && !bytes.Equal(rows[id], row) {
				t.Errorf("%d rewards: lot %d changed", n, id)
			}
		}
		for i := range lots {
			row := rows[5410+int32(i)]
			if row == nil || row[bitsAt] != before[5411][bitsAt] {
				t.Fatalf("%d rewards: lot %d missing or lost its seat bits", n, 5410+i)
			}
			if i >= n && panel(t, read(t, out), "Cooperator").Lots[i].Slots != (Slots{{Weight: 10000}}) {
				t.Errorf("%d rewards: lot %d is not Nothing at 100%%", n, 5410+i)
			}
		}
	}
}

// 3 rewards and back to 2 removes the inserted row: the BND4 is the original.
// Turning a vanilla lot off keeps its row, and turning it back on restores it.
func TestRemoveAndTurnOff(t *testing.T) {
	original := copyOf(t)
	was := read(t, original).Rewards()
	three := apply(t, NewChainModel(wantOnly("Cooperator", chain(3)), was), original)
	if len(lotRows(t, three)) != len(lotRows(t, original))+1 {
		t.Fatal("the third reward added no row")
	}
	back := apply(t, NewChainModel(wantOnly("Cooperator", VanillaRewards("Cooperator")), read(t, three).Rewards()), three)
	if !bytes.Equal(back, original) {
		t.Error("3 back to 2 left a different BND4 from the original")
	}

	off := apply(t, NewChainModel(wantOnly("Hunter", VanillaRewards("Hunter")[:1]), was), original)
	p := panel(t, read(t, off), "Hunter")
	if len(p.Rewards) != 1 || len(p.Lots) != 2 || p.Lots[1].Slots != (Slots{{Weight: 10000}}) {
		t.Fatalf("a lot turned off: %d rewards, %+v", len(p.Rewards), p.Lots)
	}
	on := apply(t, NewChainModel(wantOnly("Hunter", VanillaRewards("Hunter")), read(t, off).Rewards()), off)
	if got := panel(t, read(t, on), "Hunter"); !slices.Equal(got.Rewards, VanillaRewards("Hunter")) {
		t.Errorf("turned back on: %+v", got.Rewards)
	}
}

// Nothing changed means no bytes change; a role is touched only when its list
// differs, and a Nothing-only reward in a vanilla position counts as absent.
func TestUntouchedRolesAndNormalising(t *testing.T) {
	original := copyOf(t)
	was := read(t, original).Rewards()
	if out := apply(t, NewChainModel(was, was), original); !bytes.Equal(out, original) {
		t.Error("an unchanged model changed bytes")
	}
	padded := slices.Clone(was["Hunter"])
	padded = append(padded[:1], Slots{{Weight: 10000}}) // reward 2 is Nothing only
	if got := Normalize("Hunter", padded); len(got) != 1 {
		t.Errorf("Normalize kept %d", len(got))
	}
	if got := Normalize("Hunter", append(padded, Slots{{Weight: 10000}})); len(got) != 3 {
		t.Errorf("a third reward past the vanilla positions was dropped: %d", len(got))
	}
	out := apply(t, NewChainModel(wantOnly("Hunter", padded), was), original)
	if got := panel(t, read(t, out), "Hunter").Rewards; len(got) != 1 {
		t.Errorf("reads %d rewards", len(got))
	}
	changed := wantOnly("Duelist", []Slots{reward(1)})
	out = apply(t, NewChainModel(changed, was), original)
	before, after := lotRows(t, original), lotRows(t, out)
	for id, row := range before {
		if id != 5420 && !bytes.Equal(after[id], row) {
			t.Errorf("lot %d changed with only the Duelist edited", id)
		}
	}
}

// A stray row in a role's range, or a chain that reaches first + 9, makes it
// read-only; so do the older causes; Apply refuses it and others stay editable.
func TestReadOnlyRoles(t *testing.T) {
	cases := map[string]func([]byte) []byte{
		"stray row": func(b []byte) []byte { return withLots(t, b, 5411, 5411, 5413) },
		"chain reaches 9": func(b []byte) []byte {
			return withLots(t, b, 5411, 5411, 5412, 5413, 5414, 5415, 5416, 5417, 5418, 5419)
		},
		"role row moved":      func(b []byte) []byte { rowOf(t, b, "RoleParam", 1)[lotAt] = 0x50; return b },
		"stray flag byte":     func(b []byte) []byte { rowOf(t, b, "ItemLotParam_map", 5411)[100] = 1; return b },
		"stray seat byte bit": func(b []byte) []byte { rowOf(t, b, "ItemLotParam_map", 5411)[bitsAt] |= 4; return b },
		"seat bit gone":       func(b []byte) []byte { rowOf(t, b, "ItemLotParam_map", 5411)[bitsAt] &^= friendly; return b },
		"foreign item": func(b []byte) []byte {
			rowOf(t, b, "ItemLotParam_map", 5410)[categoryAt+4] = 2
			rowOf(t, b, "ItemLotParam_map", 5410)[itemAt+4] = 7
			return b
		},
	}
	for name, edit := range cases {
		bnd4 := edit(copyOf(t))
		s := read(t, bnd4)
		if panel(t, s, "Cooperator").ReadOnly == "" {
			t.Errorf("%s: the Cooperator is editable", name)
		}
		if next := panel(t, s, "Duelist"); next.ReadOnly != "" {
			t.Errorf("%s: the next role went read-only: %s", name, next.ReadOnly)
		}
		m := NewChainModel(wantOnly("Cooperator", chain(1)), s.Rewards())
		if _, err := m.Apply(bnd4); err == nil {
			t.Errorf("%s: Apply wrote a read-only role", name)
		}
	}
	// A lot the file lacks keeps its place in the panel, marked missing.
	s, err := readPanels(copyOf(t), []def{{"Test", 9999990, 2, []int32{1}, friendly}})
	if err != nil {
		t.Fatal(err)
	}
	if p := panel(t, s, "Test"); len(p.Lots) != 2 || !p.Lots[0].Missing || p.Lots[1].ID != 9999991 || p.ReadOnly == "" {
		t.Errorf("panel %+v", p)
	}
}

// Everything is validated before anything is written, per changed lot as
// before: catalog, count, weights; at most nine rewards; an untouched odd slot
// does not block an edit of its lot.
func TestValidationAndAtomicity(t *testing.T) {
	original := copyOf(t)
	s := read(t, original)
	was := s.Rewards()
	cases := map[string]func(l *Slots){
		"not in the catalog":  func(l *Slots) { l[1] = Slot{Item: 1000, Count: 1, Weight: 10} },
		"count above maxNum":  func(l *Slots) { l[0].Count = 100 },
		"count zero":          func(l *Slots) { l[0].Count = 0 },
		"weights all zero":    func(l *Slots) { l[0].Weight = 0 },
		"weight sum too high": func(l *Slots) { l[0].Weight, l[1] = 40000, Slot{Item: 2900, Count: 1, Weight: 30000} },
	}
	for name, change := range cases {
		want := slices.Clone(was["Cooperator"])
		change(&want[0])
		want = append(want, reward(2)) // a good new reward alongside
		m := NewChainModel(wantOnly("Cooperator", want), was)
		if out, err := m.Apply(original); err == nil || out != nil {
			t.Errorf("%s: accepted", name)
		}
		if err := s.ValidateRewards("Cooperator", want); err == nil {
			t.Errorf("%s: ValidateRewards accepted", name)
		}
	}
	if _, err := NewChainModel(wantOnly("Cooperator", chain(10)), was).Apply(original); err == nil {
		t.Error("ten rewards accepted")
	}
	if _, err := NewChainModel(wantOnly("Nobody", chain(1)), was).Apply(original); err == nil {
		t.Error("an unknown role accepted")
	}
	// A new reward is judged whole: its item must be in the catalog.
	if err := s.ValidateRewards("Hunter", append(slices.Clone(was["Hunter"]), Slots{{Item: 1000, Count: 1, Weight: 10}})); err == nil || !strings.Contains(err.Error(), "catalog") {
		t.Errorf("a new reward with a foreign item: %v", err)
	}
	// One refused role writes nothing of another.
	both := map[string][]Slots{"Hunter": chain(3), "Duelist": {{{Item: 1000, Count: 1, Weight: 10}}}}
	if _, err := NewChainModel(both, was).Apply(original); err == nil {
		t.Error("a refused role did not stop the other")
	}

	odd := bytes.Clone(original)
	writeSlot(rowOf(t, odd, "ItemLotParam_map", 5430), 1, Slot{Item: 1000, Count: 200, Weight: 5}) // not in the catalog
	oddWas := read(t, odd).Rewards()
	want := slices.Clone(oddWas["Bloody Finger invader"])
	want[0][0].Weight = 900
	out := apply(t, NewChainModel(wantOnly("Bloody Finger invader", want), oddWas), odd)
	if got := rowOf(t, out, "ItemLotParam_map", 5430); le32(got[itemAt+4:]) != 1000 || got[countAt+1] != 200 || binary.LittleEndian.Uint16(got[weightAt:]) != 900 {
		t.Error("the untouched odd slot was rewritten or the edit missing")
	}

	// An item an older catalog gave (Cracked Pot 9500, maxNum 20) takes a new
	// count within what one holds; the role name leads the refusal past it.
	legacy := bytes.Clone(original)
	writeSlot(rowOf(t, legacy, "ItemLotParam_map", 5430), 0, Slot{Item: 9500, Count: 2, Weight: 1000})
	legacyWas := read(t, legacy).Rewards()
	want = slices.Clone(legacyWas["Bloody Finger invader"])
	want[0][0].Count = 20
	if err := read(t, legacy).ValidateRewards("Bloody Finger invader", want); err != nil {
		t.Errorf("a count edit on a kept item was refused: %v", err)
	}
	want[0][0].Count = 21
	if err := read(t, legacy).ValidateRewards("Bloody Finger invader", want); err == nil || !strings.HasPrefix(err.Error(), "Bloody Finger invader, reward 1:") {
		t.Errorf("a count past maxNum: %v", err)
	}
}

// The catalog parses, and every goods in it is a baseline row with the same
// maxNum.
func TestCatalogMatchesTheBaseline(t *testing.T) {
	s := read(t, copyOf(t))
	if len(Catalog()) < 100 {
		t.Fatalf("catalog holds %d goods", len(Catalog()))
	}
	for _, e := range Catalog() {
		if e.Name == "" || e.Group == "" || e.MaxNum < 1 {
			t.Errorf("malformed entry %+v", e)
		}
		if got := s.most[e.Key()]; got != e.MaxNum {
			t.Errorf("%s (%d): catalog maxNum %d, baseline %d", e.Name, e.ID, e.MaxNum, got)
		}
	}
	// A count stops at what one carries, never above 99 (the user, 2026-12-04).
	if a, b := s.MaxCount(Key{ID: 10100}), s.MaxCount(Key{ID: 2001200}); a != 99 || b != 1 {
		t.Errorf("Smithing Stone [1] caps at %d, Scorpion Stew at %d; want 99 and 1", a, b)
	}
	// The one-copy blessings: a copy that neither inventory nor storage takes
	// stays on the ground (batch 153b).
	for _, id := range []int32{190, 150, 2900, 10100, 2001200, 2000900, 3361, 3360, 2002100} {
		if _, ok := Lookup(Key{ID: id}); !ok {
			t.Errorf("goods %d is not in the catalog", id)
		}
	}
	// The consumed key items are in (the user, 2026-12-04); the quest items,
	// remembrances, slot upgrades, flask and blessing upgrades and the four empty
	// pot containers are not.
	ammo, keys := 0, 0
	for _, e := range Catalog() {
		if e.Group == "Key items" {
			keys++
		}
		if e.Weapon {
			ammo++
		}
	}
	if ammo != 68 || keys != 7 {
		t.Errorf("%d arrows and bolts and %d key items, want 68 and 7", ammo, keys)
	}
	for _, id := range []int32{1000, 10010, 10020, 10030, 10040, 2010000, 2010100, 2190, 1240, 2090, 8193, 2950, 2002900, 9500, 9501, 9510, 2009500} {
		if _, ok := Lookup(Key{ID: id}); ok {
			t.Errorf("goods %d must not be in the catalog", id)
		}
	}
}

// Every offset is the one Paramdex's definition gives, when a checkout is set.
func TestOffsetsMatchParamdex(t *testing.T) {
	root := os.Getenv("ER_PARAMDEX_ROOT")
	if root == "" {
		t.Skip("ER_PARAMDEX_ROOT is not set")
	}
	r := baseline(t)
	for table, want := range map[string]map[string]int{
		"ItemLotParam": {"lotItemId01": itemAt, "lotItemId08": itemAt + 28, "lotItemCategory01": categoryAt, "lotItemCategory08": categoryAt + 28,
			"lotItemBasePoint01": weightAt, "lotItemBasePoint08": weightAt + 14, "lotItemNum01": countAt, "lotItemNum08": countAt + 7,
			"canExecByFriendlyGhost": bitsAt, "canExecByHostileGhost": bitsAt},
		"RoleParam":        {"itemlotParamId": lotAt},
		"EquipParamGoods":  {"maxNum": maxNumAt},
		"EquipParamWeapon": {"maxArrowQuantity": maxArrowAt},
	} {
		schema, err := reg.LoadParamdexSchema(root, "ER", table, r.Version)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range schema.Fields {
			if at, ok := want[f.Name]; ok {
				if f.Offset != at {
					t.Errorf("%s.%s is at %d, the code says %d", table, f.Name, f.Offset, at)
				}
				delete(want, f.Name)
			}
		}
		for name := range want {
			t.Errorf("%s.%s is not in Paramdex", table, name)
		}
	}
}

// A lot row the file lacks keeps its place in the panel, marked missing, so a

// An untouched lot of a changed role keeps its bytes, even slots the editor
// would write differently (an item-0 slot holding a count).
func TestUntouchedLotOfChangedRoleKeepsItsBytes(t *testing.T) {
	odd := copyOf(t)
	rowOf(t, odd, "ItemLotParam_map", 5431)[countAt+7] = 5
	was := read(t, odd).Rewards()
	want := slices.Clone(was["Bloody Finger invader"])
	want[0][0].Weight = 900
	out := apply(t, NewChainModel(wantOnly("Bloody Finger invader", want), was), odd)
	if got := rowOf(t, out, "ItemLotParam_map", 5431); got[countAt+7] != 5 {
		t.Error("the untouched lot was rewritten")
	}
	if got := rowOf(t, out, "ItemLotParam_map", 5430); binary.LittleEndian.Uint16(got[weightAt:]) != 900 {
		t.Error("the edit is missing")
	}
}

// The Duelist, with one vanilla reward, goes to 0 and then to 9, read back.
func TestZeroAndNineRewardsForOneRole(t *testing.T) {
	original := copyOf(t)
	zero := apply(t, NewChainModel(wantOnly("Duelist", nil), read(t, original).Rewards()), original)
	if p := panel(t, read(t, zero), "Duelist"); len(p.Rewards) != 0 || len(p.Lots) != 1 || p.Lots[0].Slots != (Slots{{Weight: 10000}}) {
		t.Fatalf("0 rewards: %+v", p)
	}
	nine := apply(t, NewChainModel(wantOnly("Duelist", chain(9)), read(t, zero).Rewards()), zero)
	if p := panel(t, read(t, nine), "Duelist"); !slices.Equal(p.Rewards, chain(9)) || len(p.Lots) != 9 {
		t.Fatalf("9 rewards: %d lots, %+v", len(p.Lots), p.Rewards)
	}
}

// Verify fails on a reopened output with a lot altered, a row missing or a
// wrong chain length.
func TestVerifyFailsOnAlteredOutput(t *testing.T) {
	original := copyOf(t)
	m := NewChainModel(wantOnly("Cooperator", chain(3)), read(t, original).Rewards())
	out := apply(t, m, original)
	altered := bytes.Clone(out)
	writeSlot(rowOf(t, altered, "ItemLotParam_map", 5411), 0, Slot{Item: 190, Count: 7, Weight: 10000})
	missing, err := reg.RemoveRows(out, reg.MustLayout("ItemLotParam_map"), []int32{5412})
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]byte{
		"a lot altered":      altered,
		"a row missing":      missing,
		"a wrong chain size": withLots(t, out, 5412, 5412, 5413),
	} {
		if err := m.Verify(bad); err == nil {
			t.Errorf("%s: Verify passed", name)
		}
	}
}

// Arrows and bolts are weapon-table items in category 2 slots: a file lot with
// one reads as an editable entry and is left as it is; a goods entry becomes an
// arrow and back; counts stop at the ammo's own cap; a weapon that is not ammo
// keeps the role read-only; and every role reopens with ammo.
func TestAmmoEntries(t *testing.T) {
	arrow, great, bolt, ballista := Key{50000000, true}, Key{51000000, true}, Key{52000000, true}, Key{53000000, true}
	original := copyOf(t)
	filed := bytes.Clone(original)
	writeSlot(rowOf(t, filed, "ItemLotParam_map", 5411), 0, Slot{Item: arrow.ID, Weapon: true, Count: 10, Weight: 1000})
	was := read(t, filed).Rewards()
	if p := panel(t, read(t, filed), "Cooperator"); p.ReadOnly != "" || p.Rewards[1][0] != (Slot{Item: arrow.ID, Weapon: true, Count: 10, Weight: 1000}) {
		t.Fatalf("an arrow lot reads %+v, read-only %q", p.Rewards, p.ReadOnly)
	}
	row := func(b []byte, id int32) []byte { return bytes.Clone(rowOf(t, b, "ItemLotParam_map", id)) }
	edited := slices.Clone(was["Cooperator"])
	edited[0][0].Weight = 900 // another reward changes: the arrow lot is not written
	out := apply(t, NewChainModel(wantOnly("Cooperator", edited), was), filed)
	if !bytes.Equal(row(out, 5411), row(filed, 5411)) {
		t.Error("an untouched arrow lot changed")
	}
	// A goods to an arrow and back: the category and the id are what change in the row.
	toBolt := slices.Clone(was["Cooperator"])
	toBolt[0][0].Item, toBolt[0][0].Weapon = bolt.ID, true
	out = apply(t, NewChainModel(wantOnly("Cooperator", toBolt), was), original)
	if got := row(out, 5410); le32(got[categoryAt:]) != weaponCategory || le32(got[itemAt:]) != bolt.ID {
		t.Errorf("the bolt wrote category %d id %d", le32(got[categoryAt:]), le32(got[itemAt:]))
	}
	back := apply(t, NewChainModel(wantOnly("Cooperator", read(t, original).Rewards()["Cooperator"]), read(t, out).Rewards()), out)
	if !bytes.Equal(row(back, 5410), row(original, 5410)) {
		t.Error("the bolt did not go back to the Rune Arc")
	}
	// Counts stop at maxArrowQuantity, which is not a goods' maxNum.
	s := read(t, original)
	for key, most := range map[Key]int{arrow: 99, great: 30, bolt: 99, ballista: 20} {
		if got := s.MaxCount(key); got != most {
			t.Errorf("%v holds %d, want %d", key, got, most)
		}
		over := slices.Clone(was["Hunter"])
		over[0][0] = Slot{Item: key.ID, Weapon: true, Count: most + 1, Weight: 1000}
		if err := s.ValidateRewards("Hunter", over); err == nil {
			t.Errorf("%v: %d accepted", key, most+1)
		}
	}
	// A weapon that is not ammo is no entry, and an arrow's id is no goods.
	foreign := bytes.Clone(original)
	writeSlot(rowOf(t, foreign, "ItemLotParam_map", 5410), 0, Slot{Item: 1000000, Weapon: true, Count: 1, Weight: 1000})
	if panel(t, read(t, foreign), "Cooperator").ReadOnly == "" {
		t.Error("a Dagger lot left the role editable")
	}
	if err := s.ValidateRewards("Hunter", []Slots{{{Item: arrow.ID, Count: 1, Weight: 1000}}}); err == nil {
		t.Error("an arrow's id was accepted as a goods")
	}
	// The skip for an untouched slot compares the category, not the id alone.
	over := Slots{{Item: arrow.ID, Weapon: true, Count: 500, Weight: 1000}}
	if err := s.validate(5450, over, Slots{{Item: arrow.ID, Count: 500, Weight: 1000}}, []int{0}); err == nil {
		t.Error("an arrow over its cap passed as the goods slot it replaced")
	}
	// Ammo in every role reopens as written.
	all := map[string][]Slots{}
	for role := range was {
		all[role] = []Slots{{{Item: arrow.ID, Weapon: true, Count: 99, Weight: 6000}, {Item: 190, Count: 1, Weight: 4000}}, {{Item: ballista.ID, Weapon: true, Count: 20, Weight: 1000}}}
	}
	out = apply(t, NewChainModel(all, read(t, original).Rewards()), original)
	for _, p := range read(t, out).Panels {
		if p.ReadOnly != "" || !slices.Equal(p.Rewards, all[p.Name]) {
			t.Errorf("%s reopens as %+v, read-only %q", p.Name, p.Rewards, p.ReadOnly)
		}
	}
}

// The Host panel (lot 5500, no role row): the baseline reads one reward, nine
// rewards insert 5501-5508 as copies with the friendly bit and byte 137, the
// chain round-trips, 5510 is untouched, and a stray row at 5503 makes it
// read-only.
func TestHostPanel(t *testing.T) {
	original := copyOf(t)
	s := read(t, original)
	host := panel(t, s, "Host")
	if host.Name != "Host" || host.Roles != nil || host.ReadOnly != "" || len(host.Rewards) != 1 || host.Rewards[0] != one(150) {
		t.Fatalf("baseline host panel: %+v", host)
	}
	out := apply(t, NewChainModel(wantOnly("Host", chain(9)), s.Rewards()), original)
	after := panel(t, read(t, out), "Host")
	if after.ReadOnly != "" || !slices.Equal(after.Rewards, chain(9)) || len(after.Lots) != 9 {
		t.Fatalf("9 rewards: %+v", after)
	}
	rows, before := lotRows(t, out), lotRows(t, original)
	for id := int32(5500); id <= 5508; id++ {
		if rows[id][bitsAt] != friendly || rows[id][strayOK] != 0xff {
			t.Errorf("lot %d: seat byte %d, byte 137 %d", id, rows[id][bitsAt], rows[id][strayOK])
		}
	}
	if _, ok := rows[5509]; ok {
		t.Error("lot 5509 exists")
	}
	if !bytes.Equal(rows[5510], before[5510]) {
		t.Error("lot 5510 changed")
	}
	stray := withLots(t, copyOf(t), 5500, 5500, 5503)
	if p := panel(t, read(t, stray), "Host"); p.ReadOnly == "" {
		t.Error("a stray row at 5503 left the Host editable")
	}
}
