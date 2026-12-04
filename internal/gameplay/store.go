package gameplay

import (
	"encoding/binary"
	"fmt"
	"math"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// kind is how a slot is stored in its row.
type kind int

const (
	s32 kind = iota
	f32
	u16
	bit // one bit of a byte
)

// slot is one value of one row: where it lives, as Paramdex's definitions lay
// the rows out (a test checks every offset against them).
type slot struct {
	table  string
	row    int32
	offset int
	kind   kind
	bit    int // for bit slots: 0 is the lowest bit
}

// store reads the tables of a BND4 once and gives access to its rows in place.
type store struct {
	bnd4   []byte
	tables map[string]loadedTable
}

type loadedTable struct {
	data   []byte
	rows   map[int32]reg.ParamRow
	layout reg.TableLayout
}

func newStore(bnd4 []byte) *store {
	return &store{bnd4: bnd4, tables: map[string]loadedTable{}}
}

// rowBytes is the row's bytes inside the BND4; writing to them edits it.
func (s *store) rowBytes(table string, id int32) ([]byte, error) {
	t, ok := s.tables[table]
	if !ok {
		layout := reg.MustLayout(table)
		data, rows, err := reg.LoadRowsByID(s.bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
		if err != nil {
			return nil, err
		}
		t = loadedTable{data, rows, layout}
		s.tables[table] = t
	}
	r, ok := t.rows[id]
	if !ok {
		return nil, fmt.Errorf("%s has no row %d: %w", table, id, reg.ErrUnsupportedRegulation)
	}
	if err := reg.RequireRowSize(t.data, r, t.layout.RowSize, table); err != nil {
		return nil, err
	}
	return t.data[r.DataOffset : r.DataOffset+t.layout.RowSize], nil
}

func (s *store) get(sl slot) (float64, error) {
	b, err := s.rowBytes(sl.table, sl.row)
	if err != nil {
		return 0, err
	}
	b = b[sl.offset:]
	switch sl.kind {
	case f32:
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b))), nil
	case u16:
		return float64(binary.LittleEndian.Uint16(b)), nil
	case bit:
		return float64(b[0] >> sl.bit & 1), nil
	}
	return float64(int32(binary.LittleEndian.Uint32(b))), nil
}

// put writes a value and leaves every other byte, and the other bits of a
// shared byte, as they are.
func (s *store) put(sl slot, v float64) error {
	b, err := s.rowBytes(sl.table, sl.row)
	if err != nil {
		return err
	}
	b = b[sl.offset:]
	switch sl.kind {
	case f32:
		binary.LittleEndian.PutUint32(b, math.Float32bits(float32(v)))
	case u16:
		binary.LittleEndian.PutUint16(b, uint16(v))
	case bit:
		b[0] = b[0]&^(1<<sl.bit) | byte(v)<<sl.bit
	default:
		binary.LittleEndian.PutUint32(b, uint32(int32(v)))
	}
	return nil
}
