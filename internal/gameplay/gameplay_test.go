package gameplay

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// baseline is the BND4 of the workspace's baseline save; tests edit copies in
// memory and never write a file.
func baseline(t *testing.T) []byte {
	t.Helper()
	path := os.Getenv("ER_SAVE")
	if path == "" {
		path = filepath.Join("..", "..", "..", "ER_research", "save_file", "memory-1.17.3.dat")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("%s is absent: %v", path, err)
	}
	regulation, err := reg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return regulation.BND4
}

func apply(t *testing.T, bnd4 []byte, want, was Settings) {
	t.Helper()
	if err := Apply(bnd4, want, was); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, bnd4 []byte) Settings {
	t.Helper()
	s, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// rowOf is a row's bytes inside the BND4.
func rowOf(t *testing.T, bnd4 []byte, table string, id int32) []byte {
	t.Helper()
	b, err := newStore(bnd4).rowBytes(table, id)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type rowKey struct {
	table string
	id    int32
}

// maskOf is the bits of a row's byte i that a slot owns: all the bytes of its
// width, or the one bit of a bit slot.
func maskOf(sl slot, i int) byte {
	switch {
	case sl.kind == bit && i == sl.offset:
		return 1 << sl.bit
	case sl.kind == bit, i < sl.offset:
		return 0
	case i < sl.offset+map[kind]int{s32: 4, f32: 4, u16: 2}[sl.kind]:
		return 0xff
	}
	return 0
}

// onlySlotsDiffer fails unless the BND4s differ in the bits of the slots
// alone: no other bit of a touched row and no other row changed. It returns
// how many bytes changed.
func onlySlotsDiffer(t *testing.T, before, after []byte, slots []slot) int {
	t.Helper()
	total := 0
	for i := range before {
		if before[i] != after[i] {
			total++
		}
	}
	inSlots, seen := 0, map[rowKey]bool{}
	for _, row := range slots {
		key := rowKey{row.table, row.row}
		if seen[key] {
			continue
		}
		seen[key] = true
		a, b := rowOf(t, before, row.table, row.row), rowOf(t, after, row.table, row.row)
		for i := range a {
			if a[i] == b[i] {
				continue
			}
			inSlots++
			var owned byte
			for _, sl := range slots {
				if sl.table == row.table && sl.row == row.row {
					owned |= maskOf(sl, i)
				}
			}
			if diff := a[i] ^ b[i]; diff&^owned != 0 {
				t.Errorf("%s row %d: byte %#x changed bits %#02x outside the slots", row.table, row.row, i, diff&^owned)
			}
		}
	}
	if total != inSlots {
		t.Errorf("%d bytes changed, %d of them in the slots' rows", total, inSlots)
	}
	return total
}

func slotsOf(list []change) []slot {
	var slots []slot
	for _, c := range list {
		slots = append(slots, c.slot)
	}
	return slots
}

// Vanilla is the baseline's own values: every constant the features call
// vanilla is read back from the baseline as Off.
func TestVanillaIsTheBaseline(t *testing.T) {
	if got := read(t, baseline(t)); got != Vanilla() {
		t.Fatalf("baseline reads %+v, Vanilla is %+v", got, Vanilla())
	}
}

// Each feature turns on and off, changes only its own slots, and off restores
// the exact baseline bytes.
func TestFeaturesRoundTrip(t *testing.T) {
	original := baseline(t)
	cases := []struct {
		name  string
		set   func(*Settings, State)
		slots []slot
	}{
		{"colosseum", func(s *Settings, v State) { s.Colosseum = v }, slotsOf(colosseum())},
		{"fingers", func(s *Settings, v State) { s.Fingers = v }, slotsOf(fingers())},
		{"hostile runes", func(s *Settings, v State) { s.HostileRunes = v }, slotsOf(hostileRunes())},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			edited := bytes.Clone(original)
			want := Vanilla()
			c.set(&want, On)
			apply(t, edited, want, Vanilla())
			if got := read(t, edited); got != want {
				t.Fatalf("on reads %+v, want %+v", got, want)
			}
			onlySlotsDiffer(t, original, edited, c.slots)
			apply(t, edited, Vanilla(), want)
			if !bytes.Equal(edited, original) {
				t.Error("off does not restore the baseline's bytes")
			}
		})
	}
	t.Run("compass", func(t *testing.T) {
		edited := bytes.Clone(original)
		want := Vanilla()
		want.Compass = Compass{EnemyHost: 0, FriendHost: 45, FriendGuest: 100}
		apply(t, edited, want, Vanilla())
		if got := read(t, edited); got != want {
			t.Fatalf("reads %+v, want %+v", got, want)
		}
		onlySlotsDiffer(t, original, edited, compassSlots[:])
		apply(t, edited, Vanilla(), want)
		if !bytes.Equal(edited, original) {
			t.Error("vanilla does not restore the baseline's bytes")
		}
		if err := Apply(edited, Settings{Compass: Compass{EnemyHost: 101}}, Vanilla()); err == nil {
			t.Error("a compass of 101 m was accepted")
		}
	})
}

// A feature the user did not change keeps the file's bytes, a custom one
// included; only the changed feature is written.
func TestCustomStateIsKeptWhenUntouched(t *testing.T) {
	original := baseline(t)
	edited := bytes.Clone(original)
	st := newStore(edited)
	custom := []struct {
		sl slot
		v  float64
	}{{compassSlots[1], 12.5}, {hostileRunes()[3].slot, twigEffect}, {fingers()[2].slot, 0}, {colosseum()[0].slot, 777}}
	for _, c := range custom {
		if err := st.put(c.sl, c.v); err != nil {
			t.Fatal(err)
		}
	}
	was := read(t, edited)
	if was.Compass.FriendHost != 12.5 || was.HostileRunes != Custom || was.Fingers != Custom || was.Colosseum != Custom {
		t.Fatalf("custom file reads %+v", was)
	}
	before := bytes.Clone(edited)
	apply(t, edited, was, was)
	if !bytes.Equal(edited, before) {
		t.Fatal("nothing changed, yet bytes did")
	}
	want := was
	want.Fingers = Off
	apply(t, edited, want, was)
	onlySlotsDiffer(t, before, edited, slotsOf(fingers()))
	if got := read(t, edited); got != want {
		t.Errorf("reads %+v, want %+v", got, want)
	}
}

// A partly applied Q3 reads as custom and a write completes it either way; a
// hostile row holding another effect is refused, and nothing is written.
func TestHostileRunesPartialAndRefusal(t *testing.T) {
	original := baseline(t)
	edited := bytes.Clone(original)
	st := newStore(edited)
	for _, c := range hostileRunes()[:5] {
		if err := st.put(c.slot, c.on); err != nil {
			t.Fatal(err)
		}
	}
	was := read(t, edited)
	if was.HostileRunes != Custom {
		t.Fatalf("partial Q3 reads %v", was.HostileRunes)
	}
	for _, state := range []State{On, Off} {
		fixed := bytes.Clone(edited)
		want := was
		want.HostileRunes = state
		apply(t, fixed, want, was)
		if got := read(t, fixed); got.HostileRunes != state {
			t.Errorf("partial Q3 written %v reads %v", state, got.HostileRunes)
		}
	}
	if err := st.put(hostileRunes()[5].slot, 123456); err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(edited)
	want := was
	want.Fingers, want.HostileRunes = On, On
	if err := Apply(edited, want, was); err == nil {
		t.Error("a hostile row holding another effect was overwritten")
	}
	if !bytes.Equal(edited, before) {
		t.Error("a refused write changed bytes")
	}
}

// Batch 151's files paid on a loss (1150: 750 runes, endurance 0, the glow
// 11113). Writing the Colosseum, on or off, puts the loss pair back to the
// baseline's bytes.
func TestColosseumRestoresTheLossPair(t *testing.T) {
	original := baseline(t)
	b151 := bytes.Clone(original)
	st := newStore(b151)
	soul, endurance, cycle := effect(lossEffect, soulAt, s32), effect(lossEffect, enduranceAt, f32), effect(lossEffect, cycleAt, s32)
	for _, c := range []change{{soul, 750, 0}, {endurance, 0, 0}, {cycle, lossGlow, 0},
		{effect(lossGlow, categoryAt, u16), 20, 0}, {targetBit(lossGlow, 0), 1, 0}, {targetBit(lossGlow, 1), 1, 0},
		{effect(lossGlow, vfxAt, s32), 11150, 0}, {effect(lossGlow, enduranceAt, f32), 10, 0}} {
		if err := st.put(c.slot, c.on); err != nil {
			t.Fatal(err)
		}
	}
	was := read(t, b151)
	if was.Colosseum != Custom {
		t.Fatalf("batch 151's loss pair reads %v", was.Colosseum)
	}
	for _, state := range []State{On, Off} {
		edited := bytes.Clone(b151)
		want := was
		want.Colosseum = state
		apply(t, edited, want, was)
		for _, id := range []int32{lossEffect, lossGlow} {
			if !bytes.Equal(rowOf(t, edited, spEff, id), rowOf(t, original, spEff, id)) {
				t.Errorf("colosseum %v leaves row %d unlike the baseline", state, id)
			}
		}
		if got := read(t, edited); got.Colosseum != state {
			t.Errorf("colosseum written %v reads %v", state, got.Colosseum)
		}
	}
}

// The win glow pays nothing: a soul on row 11112 reads as custom, and On writes it back to 0.
func TestColosseumGlowSoulIsPinned(t *testing.T) {
	edited := bytes.Clone(baseline(t))
	if err := newStore(edited).put(effect(winGlow, soulAt, s32), 500); err != nil {
		t.Fatal(err)
	}
	was := read(t, edited)
	if was.Colosseum != Custom {
		t.Fatalf("a paying glow reads %v", was.Colosseum)
	}
	want := was
	want.Colosseum = On
	apply(t, edited, want, was)
	if got := read(t, edited); got.Colosseum != On {
		t.Errorf("colosseum written On reads %v", got.Colosseum)
	}
	if soul := int32(binary.LittleEndian.Uint32(rowOf(t, edited, spEff, winGlow)[soulAt:])); soul != 0 {
		t.Errorf("the glow's soul is %d after On", soul)
	}
}

// Every offset is the one Paramdex's definition gives, when a checkout is set.
func TestOffsetsMatchParamdex(t *testing.T) {
	root := os.Getenv("ER_PARAMDEX_ROOT")
	if root == "" {
		t.Skip("ER_PARAMDEX_ROOT is not set")
	}
	names := []struct {
		field string
		sl    slot
	}{
		{"compassEnemyHostInnerDistance", compassSlots[0]}, {"compassFriendHostInnerDistance", compassSlots[1]},
		{"compassFriendGuestInnerDistance", compassSlots[2]},
		{"soul", effect(0, soulAt, s32)}, {"effectEndurance", effect(0, enduranceAt, f32)},
		{"cycleOccurrenceSpEffectId", effect(0, cycleAt, s32)}, {"spCategory", effect(0, categoryAt, u16)},
		{"effectTargetOpposeTarget", targetBit(0, 0)}, {"effectTargetFriendlyTarget", targetBit(0, 1)},
		{"vfxId", effect(0, vfxAt, s32)},
		{"isAutoEquip", fingers()[0].slot}, {"spEffectID2", hostileRunes()[0].slot},
	}
	types := map[kind]string{s32: "s32", f32: "f32", u16: "u16", bit: "u8"}
	for _, n := range names {
		layout := reg.MustLayout(n.sl.table)
		schema, err := reg.LoadParamdexSchema(root, "ER", layout.SchemaName(), 11730034)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range schema.Fields {
			if f.Name == n.field {
				found = true
				if f.Offset != n.sl.offset || f.Type != types[n.sl.kind] || (n.sl.kind == bit && f.BitOffset != n.sl.bit) {
					t.Errorf("%s %s: Paramdex has %s at %#x bit %d, the code %s at %#x bit %d",
						n.sl.table, n.field, f.Type, f.Offset, f.BitOffset, types[n.sl.kind], n.sl.offset, n.sl.bit)
				}
			}
		}
		if !found {
			t.Errorf("%s has no field %s", n.sl.table, n.field)
		}
	}
}

// Each compass distance is judged on its own: an untouched slot holding NaN or
// 150 m neither blocks the write nor is rewritten, a changed one is validated,
// and a refused write changes nothing.
func TestCompassSlotsAreIndependent(t *testing.T) {
	original := baseline(t)
	edited := bytes.Clone(original)
	st := newStore(edited)
	nan := float64(math.Float32frombits(0x7fc00001))
	if err := st.put(compassSlots[1], nan); err != nil {
		t.Fatal(err)
	}
	if err := st.put(compassSlots[2], 150); err != nil {
		t.Fatal(err)
	}
	was := read(t, edited)
	want := was
	want.Compass.EnemyHost = 55
	before := bytes.Clone(edited)
	apply(t, edited, want, was)
	onlySlotsDiffer(t, before, edited, compassSlots[:1])
	if !bytes.Equal(rowOf(t, edited, menu, 0)[0xa0:0xa4], rowOf(t, before, menu, 0)[0xa0:0xa4]) {
		t.Error("the untouched NaN slot was rewritten")
	}
	apply(t, edited, was, was) // nothing changed, with NaN: still nothing written
	bad := was
	bad.Compass.FriendGuest = 101
	bad.Fingers = On
	snapshot := bytes.Clone(edited)
	if err := Apply(edited, bad, was); err == nil {
		t.Error("a changed slot of 101 m was accepted")
	}
	if !bytes.Equal(edited, snapshot) {
		t.Error("a refused Apply changed bytes")
	}
	bad.Compass.FriendGuest = was.Compass.FriendGuest
	bad.Compass.FriendHost = float32(nan)
	if err := Apply(edited, bad, was); err != nil {
		t.Errorf("NaN unchanged by bits was refused: %v", err)
	}
	bad.Compass.FriendHost = float32(math.Inf(1)) // a changed slot out of range
	if err := Apply(edited, bad, was); err == nil {
		t.Error("a changed +Inf was accepted")
	}
}

// A refused Apply (a custom request after a valid change) writes nothing.
func TestApplyWritesNothingOnError(t *testing.T) {
	edited := bytes.Clone(baseline(t))
	before := bytes.Clone(edited)
	want := Vanilla()
	want.Compass.EnemyHost = 40
	want.Fingers = On
	want.Colosseum = Custom
	if err := Apply(edited, want, Vanilla()); err == nil {
		t.Fatal("a custom request was accepted")
	}
	if !bytes.Equal(edited, before) {
		t.Error("a refused Apply changed bytes")
	}
}

// A save of the earlier editor has the Twig on all 14 rows: Read reports the
// former ones. Saving with FormerTwig false, without touching the switch, clears
// the seven former rows (Colosseum row 13 included) and keeps the seven invader
// rows; FormerTwig kept leaves them; Off clears all 14; a foreign effect on a
// former row is left alone.
func TestFormerTwigRowsAreCleared(t *testing.T) {
	original := baseline(t)
	old := bytes.Clone(original)
	st := newStore(old)
	for _, c := range append(twigRows(hostileRows), twigRows(formerHostileRows)...) {
		if err := st.put(c.slot, twigEffect); err != nil {
			t.Fatal(err)
		}
	}
	was := read(t, old)
	if was.HostileRunes != On || !was.FormerTwig {
		t.Fatalf("the 14-row save reads %v, former Twig %v", was.HostileRunes, was.FormerTwig)
	}
	clean := was
	clean.FormerTwig = false
	untouched := bytes.Clone(old)
	apply(t, untouched, was, was)
	if !bytes.Equal(untouched, old) {
		t.Error("keeping FormerTwig rewrote the former rows")
	}
	kept := bytes.Clone(old)
	apply(t, kept, clean, was)
	for _, c := range twigRows(formerHostileRows) {
		if v, _ := newStore(kept).get(c.slot); v != vanillaEffect {
			t.Errorf("former row %d still holds %v", c.slot.row, v)
		}
	}
	if got := read(t, kept); got.HostileRunes != On || got.FormerTwig {
		t.Errorf("the invader rows read %v after the save", got.HostileRunes)
	}
	off := bytes.Clone(old)
	want := clean
	want.HostileRunes = Off
	apply(t, off, want, was)
	if !bytes.Equal(off, original) {
		t.Error("Off did not restore the baseline's bytes")
	}
	foreign := bytes.Clone(old)
	if err := newStore(foreign).put(twigRows(formerHostileRows)[0].slot, 123456); err != nil {
		t.Fatal(err)
	}
	apply(t, foreign, clean, was)
	if v, _ := newStore(foreign).get(twigRows(formerHostileRows)[0].slot); v != 123456 {
		t.Errorf("a foreign effect on row 13 became %v", v)
	}
}
