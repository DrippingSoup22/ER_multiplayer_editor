// Package editor opens a PS4 save and writes the changes of several models
// into one new save: one regulation rebuild, then a reopen that checks every
// model reads back.
package editor

import (
	"bytes"
	"errors"
	"fmt"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// BaselineVersion is the regulation the editor knows: Gameplay and Rewards
// are editable only on it. Network works on any version whose rows match.
const BaselineVersion = 11730034

// NetworkName is the Name of the model that is allowed on any version.
const NetworkName = "Network"

// ErrPCSave refuses a PC save: the PC game downloads vanilla network
// parameters at every login, so an edit there would never take effect.
var ErrPCSave = errors.New("this is a PC save; the PC game replaces these parameters at every login, so only PS4 saves are edited")

// Model is a part of the regulation the editor reads and writes. Apply gets the
// regulation's BND4 and returns the new one: a model that inserts or removes
// rows returns a different slice (the size changes), the others edit bnd4 in
// place and return it. Build runs once after every model applied.
type Model interface {
	Name() string
	Apply(bnd4 []byte) ([]byte, error) // write the user's changes only
	Verify(bnd4 []byte) error          // after the reopen: every written value reads back
}

// tableRows is a touched table's row count.
type tableRows struct {
	table string
	rows  int
}

// baselineRows is the table whose row count is checked against the baseline
// regulation: created items (EquipParamGoods rows) are the one change the
// editor does not make and the game may refuse. Reward lot rows are the
// editor's to insert and remove.
var baselineRows = []tableRows{
	{"EquipParamGoods", 2329},
}

// Save is an opened PS4 save.
type Save struct {
	Path       string
	Version    uint32   // the regulation's version
	Warnings   []string // on the baseline version: EquipParamGoods when its row count differs from the baseline
	regulation *reg.Regulation
}

// Open reads a decrypted PS4 save.
func Open(path string) (*Save, error) {
	regulation, err := reg.Load(path)
	if err != nil {
		return nil, err
	}
	if regulation.Platform != reg.PS4 {
		return nil, ErrPCSave
	}
	s := &Save{Path: path, Version: regulation.Version, regulation: regulation}
	if s.Editable() { // other versions differ in their counts as a matter of course
		s.Warnings = rowCountWarnings(regulation.BND4, baselineRows)
	}
	return s, nil
}

// BND4 is the regulation as the save holds it. Models read it; do not edit it.
func (s *Save) BND4() []byte { return s.regulation.BND4 }

// Editable reports whether Gameplay and Rewards may be edited: only the
// baseline's regulation version.
func (s *Save) Editable() bool { return s.Version == BaselineVersion }

func rowCountWarnings(bnd4 []byte, expected []tableRows) []string {
	var warnings []string
	for _, e := range expected {
		table, want := e.table, e.rows
		layout := reg.MustLayout(table)
		_, rows, err := reg.LoadRowsByID(bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
		switch {
		case err != nil:
			warnings = append(warnings, fmt.Sprintf("%s cannot be read: %v", table, err))
		case len(rows) != want:
			warnings = append(warnings, fmt.Sprintf("%s holds %d rows, the baseline %d: items created or cut in the game may be refused online", table, len(rows), want))
		}
	}
	return warnings
}

// Write applies every model to a copy of the regulation and writes a new save
// at outPath, which may replace a file the user chose but never the input. The
// written file is reopened and every model must read its values back before it
// takes the output's name.
func (s *Save) Write(outPath string, models []Model) error {
	for _, m := range models {
		if m.Name() != NetworkName && !s.Editable() {
			return fmt.Errorf("%s needs regulation %d, this save holds %d: %w", m.Name(), BaselineVersion, s.Version, reg.ErrUnsupportedRegulation)
		}
	}
	edited := *s.regulation
	edited.BND4 = bytes.Clone(s.regulation.BND4)
	for _, m := range models {
		applied, err := m.Apply(edited.BND4)
		if err != nil {
			return fmt.Errorf("%s: %w", m.Name(), err)
		}
		edited.BND4 = applied
	}
	output, _, err := reg.Build(&edited)
	if err != nil {
		return err
	}
	return reg.ReplaceAtomicValidated(s.Path, outPath, output, func(candidate string) error {
		written, err := reg.Load(candidate)
		if err != nil {
			return err
		}
		for _, m := range models {
			if err := m.Verify(written.BND4); err != nil {
				return fmt.Errorf("%s: %w", m.Name(), err)
			}
		}
		return nil
	})
}
