// Package netparam reads and writes the multiplayer timings and capacities in
// NetworkParam row 0 of a decrypted PS4 save. The save format itself is
// ER_shared's.
package netparam

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strconv"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// View is the player role a field belongs to.
type View int

const (
	Invader View = iota
	FindSigns
	PlaceSign
	Hunter
)

// Views is every view, in display order.
var Views = []View{Invader, FindSigns, PlaceSign, Hunter}

func (v View) String() string {
	return [...]string{"Invader", "Find Signs", "Place Sign", "Hunter"}[v]
}

// Kind is a field's storage type in the row.
type Kind int

const (
	S32 Kind = iota
	F32
	U8
)

// Field is one editable value of the row.
type Field struct {
	Key, Label        string
	View              View
	Offset            int
	Kind              Kind
	Min, Max, Default float64
	Hidden            bool   // not shown by the editor: only Reset to vanilla changes it
	Warning           string // a real risk to the player, if there is one
	Short, Long       string // the summary and the full explanation
}

// Format shows a value without a trailing ".0", and a float to two decimals:
// a shipped float can hold a value like 7e-45 that only reads as 0.
func (f Field) Format(v float64) string {
	if f.Kind == F32 {
		v = math.Round(v*100) / 100
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Parse reads a typed value: a whole number, or a decimal for a float field.
func (f Field) Parse(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || (f.Kind != F32 && v != math.Trunc(v)) {
		return 0, fmt.Errorf("%s needs a whole number", f.Label)
	}
	if f.Kind == F32 {
		v = float64(float32(v))
	}
	return v, nil
}

// Values maps a field's key to its value. float64 holds every s32, u8 and f32
// exactly, so a value read and written back unchanged keeps its bytes.
type Values map[string]float64

// Clone copies values.
func (v Values) Clone() Values {
	out := make(Values, len(v))
	for key, value := range v {
		out[key] = value
	}
	return out
}

// Equal reports whether both hold the same bits for every field, so a NaN a
// file holds is no change.
func (v Values) Equal(other Values) bool {
	for _, f := range Fields {
		if math.Float64bits(v[f.Key]) != math.Float64bits(other[f.Key]) {
			return false
		}
	}
	return true
}

// Preset is one of a view's named value sets. Nil Values means the view's
// shipped defaults.
type Preset struct {
	Name   string
	Values Values
}

// FieldsOf lists the fields of a view that the editor shows: the hidden ones
// are left out.
func FieldsOf(view View) []Field {
	var out []Field
	for _, f := range Fields {
		if f.View == view && !f.Hidden {
			out = append(out, f)
		}
	}
	return out
}

// Defaults is every field's shipped value.
func Defaults() Values {
	out := make(Values, len(Fields))
	for _, f := range Fields {
		out[f.Key] = f.Default
	}
	return out
}

// Apply returns values with the preset's settings for the shown fields of
// view; the hidden ones and the other views' are left as they are.
func (p Preset) Apply(view View, values Values) Values {
	out := values.Clone()
	for _, f := range FieldsOf(view) {
		switch {
		case p.Values == nil:
			out[f.Key] = f.Default
		default:
			if value, ok := p.Values[f.Key]; ok {
				out[f.Key] = value
			}
		}
	}
	return out
}

// Problem is why values cannot be saved: a message and the keys of every field
// it involves, so a view can mark them.
type Problem struct {
	Keys    []string
	Message string
}

func (p *Problem) Error() string { return p.Message }

// Validate checks every field's range, the three cross-field rules the game's
// sign pool and Hunter search depend on, and that the sparse-area refresh is
// either its shipped bits or at least Paramdex's minimum of 1 s. A field, and
// a rule, is checked only when one of its fields differs from was (the values
// the file holds; nil for none), so an odd value the file already has never
// blocks a save.
// A refusal is a *Problem.
func Validate(values, was Values) error {
	unchanged := func(key string) bool {
		return was != nil && math.Float64bits(values[key]) == math.Float64bits(was[key])
	}
	for _, f := range Fields {
		if unchanged(f.Key) {
			continue
		}
		v, ok := values[f.Key]
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) || v < f.Min || v > f.Max {
			return &Problem{[]string{f.Key}, fmt.Sprintf("%s must be %s-%s, got %s", f.Label, f.Format(f.Min), f.Format(f.Max), f.Format(v))}
		}
	}
	changed := func(keys ...string) bool {
		return slices.ContainsFunc(keys, func(k string) bool { return !unchanged(k) })
	}
	switch {
	case changed("reloadSignCellCount", "reloadSignTotalCount") && values["reloadSignCellCount"] > values["reloadSignTotalCount"]:
		return &Problem{[]string{"reloadSignCellCount", "reloadSignTotalCount"}, "the per-cell sign cap must not exceed the total sign pool"}
	case changed("reloadSignTotalCount", "singGetMax") && values["reloadSignTotalCount"] > values["singGetMax"]:
		return &Problem{[]string{"reloadSignTotalCount", "singGetMax"}, "the total sign pool must not exceed the sign buffer cap"}
	case changed("reloadSearchCoopBlueMin", "reloadSearchCoopBlueMax") && values["reloadSearchCoopBlueMin"] > values["reloadSearchCoopBlueMax"]:
		return &Problem{[]string{"reloadSearchCoopBlueMin", "reloadSearchCoopBlueMax"}, "the co-op search minimum must not exceed its maximum"}
	case !unchanged("reloadSignIntervalTime1") && values["reloadSignIntervalTime1"] != sparseRefreshShipped && values["reloadSignIntervalTime1"] < 1:
		return &Problem{[]string{"reloadSignIntervalTime1"}, "the sparse-area refresh interval must be the shipped value or at least 1 s"}
	}
	return nil
}

// row is NetworkParam's single row, checked against the measured layout so a
// regulation whose table changed is refused rather than written at guessed
// offsets.
func row(bnd4 []byte) ([]byte, error) {
	layout := reg.MustLayout("NetworkParam")
	data, rows, err := reg.LoadRowsByID(bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
	if err != nil {
		return nil, err
	}
	r, ok := rows[0]
	if !ok || len(rows) != 1 {
		return nil, fmt.Errorf("%s holds %d rows, expected row 0 alone: %w", layout.Entry, len(rows), reg.ErrUnsupportedRegulation)
	}
	if err := reg.RequireRowSize(data, r, layout.RowSize, layout.Entry); err != nil {
		return nil, err
	}
	return data[r.DataOffset : r.DataOffset+layout.RowSize], nil
}

// Read is the values the BND4's NetworkParam row holds.
func Read(bnd4 []byte) (Values, error) {
	data, err := row(bnd4)
	if err != nil {
		return nil, err
	}
	values := make(Values, len(Fields))
	for _, f := range Fields {
		values[f.Key] = get(data[f.Offset:], f.Kind)
	}
	return values, nil
}

// Apply validates values and writes them into the BND4's NetworkParam row, in
// place. A field whose bits equal the row's is not checked (a hidden one is not
// written either).
func Apply(bnd4 []byte, values Values) error {
	was, err := Read(bnd4)
	if err != nil {
		return err
	}
	if err := Validate(values, was); err != nil {
		return err
	}
	data, err := row(bnd4)
	if err != nil {
		return err
	}
	for _, f := range Fields {
		if f.Hidden && math.Float64bits(values[f.Key]) == math.Float64bits(was[f.Key]) {
			continue
		}
		put(data[f.Offset:], f.Kind, values[f.Key])
	}
	return nil
}

func get(b []byte, kind Kind) float64 {
	switch kind {
	case F32:
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	case U8:
		return float64(b[0])
	default:
		return float64(int32(binary.LittleEndian.Uint32(b)))
	}
}

func put(b []byte, kind Kind, v float64) {
	switch kind {
	case F32:
		binary.LittleEndian.PutUint32(b, math.Float32bits(float32(v)))
	case U8:
		b[0] = byte(v)
	default:
		binary.LittleEndian.PutUint32(b, uint32(int32(v)))
	}
}
