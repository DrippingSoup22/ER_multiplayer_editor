package netparam

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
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

func ps4Save(t *testing.T) string {
	return save(t, "ER_SAVE", filepath.Join("..", "..", "..", "ER_research", "save_file", "memory-1.17.3.dat"))
}

// The table is data, so its consistency is checked rather than trusted: every
// field fits the row without overlap, the defaults validate, and every preset
// names only its own view's fields and validates once applied.
func TestFieldsAndPresetsAreConsistent(t *testing.T) {
	width := map[Kind]int{S32: 4, F32: 4, U8: 1}
	used := map[int]string{}
	for _, f := range Fields {
		if f.Offset+width[f.Kind] > reg.MustLayout("NetworkParam").RowSize || f.Min > f.Default || f.Default > f.Max {
			t.Errorf("%s: offset %#x, default %v outside %v-%v", f.Key, f.Offset, f.Default, f.Min, f.Max)
		}
		for b := f.Offset; b < f.Offset+width[f.Kind]; b++ {
			if other, clash := used[b]; clash {
				t.Errorf("%s overlaps %s at %#x", f.Key, other, b)
			}
			used[b] = f.Key
		}
	}
	if err := Validate(Defaults(), nil); err != nil {
		t.Fatal(err)
	}
	for _, view := range Views {
		own := map[string]bool{}
		for _, f := range Fields {
			if f.View == view {
				own[f.Key] = true
			}
		}
		for _, preset := range Presets[view] {
			for key := range preset.Values {
				if !own[key] {
					t.Errorf("%s %s sets %s, not one of its fields", view, preset.Name, key)
				}
			}
			if err := Validate(preset.Apply(view, Defaults()), nil); err != nil {
				t.Errorf("%s %s: %v", view, preset.Name, err)
			}
		}
	}
}

// Vanilla is the shipped row: every default equals what the baseline save
// holds, so Vanilla writes back the shipped bits (0x18 holds the integer 5's
// bits, about 7e-45 as f32, not 0).
func TestDefaultsAreTheShippedRow(t *testing.T) {
	values := readBaseline(t)
	for _, f := range Fields {
		if values[f.Key] != f.Default {
			t.Errorf("%s: shipped %v, default %v", f.Key, values[f.Key], f.Default)
		}
	}
}

// A preset, Vanilla included, writes only the shown fields: a hidden field
// keeps whatever the file holds.
func TestPresetsNeverChangeAHiddenField(t *testing.T) {
	values := Defaults()
	for _, f := range Fields {
		if f.Hidden {
			values[f.Key] = f.Max
		}
	}
	for _, view := range Views {
		for _, preset := range Presets[view] {
			got := preset.Apply(view, values)
			for _, f := range Fields {
				if f.Hidden && got[f.Key] != values[f.Key] {
					t.Errorf("%s %s changed hidden %s to %v", view, preset.Name, f.Key, got[f.Key])
				}
			}
		}
	}
}

// A field, shown or hidden, and a rule between fields are validated only when
// they changed: an odd value the file holds does not block Validate, a changed
// one is checked.
func TestHiddenFieldIsCheckedOnlyWhenChanged(t *testing.T) {
	regulation, err := reg.Load(ps4Save(t))
	if err != nil {
		t.Fatal(err)
	}
	bnd4 := bytes.Clone(regulation.BND4)
	values, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	odd := values.Clone()
	odd["summonTimeoutTime"] = 5 // below its range
	if err := Validate(odd, odd); err != nil {
		t.Errorf("an odd hidden value the file holds was refused: %v", err)
	}
	if err := Validate(odd, values); err == nil {
		t.Error("a changed hidden value outside its range was accepted")
	}
	if err := Apply(bnd4, odd); err == nil {
		t.Error("Apply wrote a changed hidden value outside its range")
	}
	shown := values.Clone()
	shown["maxBreakInTargetListCount"] = 12365
	shown["reloadSignCellCount"], shown["reloadSignTotalCount"] = 12, 10 // a rule broken in the file
	if err := Validate(shown, shown); err != nil {
		t.Errorf("odd shown values the file holds were refused: %v", err)
	}
	if err := Validate(shown, values); err == nil {
		t.Error("a changed shown value outside its range was accepted")
	}
}

// Apply lands every value in the row and nothing else: the other bytes of the
// BND4 stay, and an invalid set is refused with the BND4 untouched.
func TestApplyWritesTheFieldsOnly(t *testing.T) {
	regulation, err := reg.Load(ps4Save(t))
	if err != nil {
		t.Fatal(err)
	}
	bnd4 := bytes.Clone(regulation.BND4)
	values, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range Views {
		values = Presets[view][2].Apply(view, values)
	}
	if err := Apply(bnd4, values); err != nil {
		t.Fatal(err)
	}
	got, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Fields {
		if got[f.Key] != values[f.Key] {
			t.Errorf("%s: wrote %v, read %v", f.Key, values[f.Key], got[f.Key])
		}
	}
	changed := 0
	for i := range bnd4 {
		if bnd4[i] != regulation.BND4[i] {
			changed++
		}
	}
	if changed == 0 || changed > 4*len(Fields) {
		t.Errorf("%d bytes changed, expected at most %d inside the row", changed, 4*len(Fields))
	}

	bad := values.Clone()
	bad["reloadSignCellCount"] = bad["reloadSignTotalCount"] + 1
	before := bytes.Clone(bnd4)
	if err := Apply(bnd4, bad); err == nil || !bytes.Equal(before, bnd4) {
		t.Error("a sign cap above the pool was accepted, or changed the BND4")
	}
}

func readBaseline(t *testing.T) Values {
	t.Helper()
	regulation, err := reg.Load(ps4Save(t))
	if err != nil {
		t.Fatal(err)
	}
	values, err := Read(regulation.BND4)
	if err != nil {
		t.Fatal(err)
	}
	return values
}

// A refusal names the fields it involves, so a view can mark them.
func TestValidateReportsTheFieldsARuleInvolves(t *testing.T) {
	for _, c := range []struct {
		set  map[string]float64
		keys []string
	}{
		{map[string]float64{"reloadSignCellCount": 12, "reloadSignTotalCount": 10}, []string{"reloadSignCellCount", "reloadSignTotalCount"}},
		{map[string]float64{"reloadSignTotalCount": 20, "singGetMax": 10}, []string{"reloadSignTotalCount", "singGetMax"}},
		{map[string]float64{"reloadSearchCoopBlueMin": 30, "reloadSearchCoopBlueMax": 20}, []string{"reloadSearchCoopBlueMin", "reloadSearchCoopBlueMax"}},
		{map[string]float64{"reloadSignIntervalTime1": 0.5}, []string{"reloadSignIntervalTime1"}},
		{map[string]float64{"breakInRequestTimeOutSec": 3}, []string{"breakInRequestTimeOutSec"}},
	} {
		values := Defaults()
		for k, v := range c.set {
			values[k] = v
		}
		var problem *Problem
		if err := Validate(values, nil); !errors.As(err, &problem) || !slices.Equal(problem.Keys, c.keys) || problem.Message == "" {
			t.Errorf("%v: %v", c.set, err)
		}
	}
}

// A hidden field holding a value no editor would accept (here a signalling NaN,
// out of every range, whose bits a rewrite would change) never blocks Apply and
// is left byte for byte as it is: only a changed hidden field is checked or
// written. Equal sees the same bits as no change.
func TestApplyLeavesAnOddHiddenValueAlone(t *testing.T) {
	regulation, err := reg.Load(ps4Save(t))
	if err != nil {
		t.Fatal(err)
	}
	bnd4 := bytes.Clone(regulation.BND4)
	data, err := row(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Fields {
		if f.Hidden && f.Kind == F32 {
			binary.LittleEndian.PutUint32(data[f.Offset:], 0x7FA00001)
		}
	}
	rowBefore := bytes.Clone(data)
	values, err := Read(bnd4)
	if err != nil {
		t.Fatal(err)
	}
	if !values.Equal(values.Clone()) {
		t.Error("a NaN the file holds reads as a change against itself")
	}
	if err := Apply(bnd4, values); err != nil {
		t.Fatalf("an odd hidden value blocks Apply: %v", err)
	}
	if after, _ := row(bnd4); !bytes.Equal(after, rowBefore) {
		t.Error("Apply rewrote the row though nothing changed")
	}
}
