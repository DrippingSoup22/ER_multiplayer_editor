// Package rewards reads and writes the reward chains of the multiplayer roles
// in ItemLotParam_map: what a won session gives. A role's rewards are its
// chain, the lots from its first id read in order until the first absent row;
// vanilla has 2 lots for four roles and 1 for the Duelist, and a role may have
// 0 to MaxRewards (9). The row after a chain must stay absent, because the game
// draws through every consecutive row.
//
// The chain API, which the Rewards view uses:
//   - Read gives a State; State.Panels[i].Rewards is the shown chain (the lots
//     minus trailing Nothing-only lots in vanilla positions), ReadOnly says why
//     a role cannot be edited (a stray row in its range of first id to first
//     id + 9, a chain that reaches first id + 9, a seat bit or a slot the
//     editor does not write, a moved role row).
//   - The wanted state is a map[string][]Slots by role name, each list the
//     role's rewards in order; State.Rewards is it as read.
//   - A slot is an item of a category, goods or weapon (lot categories 1 and
//     2): only the catalog's arrows and bolts are weapons the editor reads as
//     entries; any other category keeps a role read-only.
//   - State.ValidateRewards checks a wanted list, Normalize drops trailing
//     Nothing-only vanilla positions, VanillaCount and VanillaRewards give the
//     baseline.
//   - NewChainModel(want, was) writes the roles that differ: slots of the lots
//     that changed, a new lot inserted as a byte copy of the chain's last lot,
//     a vanilla lot past the wanted ones set to Nothing at 100% (never cut),
//     and inserted lots past the wanted ones removed. Format work (row
//     insertion and removal, the rebuild) is ER_shared's.
package rewards

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"

	reg "github.com/DrippingSoup22/ER_shared/regulation"
)

// SlotCount is how many items a lot holds.
const SlotCount = 8

// Offsets inside an ItemLotParam row (Paramdex Defs/ItemLotParam.xml), and the
// two fields read from other tables; a test checks them against Paramdex.
const (
	itemAt     = 0   // lotItemId01-08, s32
	categoryAt = 32  // lotItemCategory01-08, s32
	weightAt   = 64  // lotItemBasePoint01-08, u16
	countAt    = 138 // lotItemNum01-08, u8
	strayOK    = 137 // 0xff in every vanilla role lot, left alone
	bitsAt     = 149 // canExecByFriendlyGhost (bit 0), canExecByHostileGhost (bit 1)
	lotAt      = 60  // RoleParam.itemlotParamId, s32
	maxNumAt   = 58  // EquipParamGoods.maxNum, s16
	maxArrowAt = 565 // EquipParamWeapon.maxArrowQuantity, u8

	friendly, hostile = 1, 2
	goodsCategory     = 1
	weaponCategory    = 2
	maxWeight         = 65535
	maxCount          = MaxSlotCount
)

// MaxSlotCount is the most one reward entry gives: what one can hold, never
// above 99 (the user, 2026-12-04; lotItemNum, a u8, would take 255).
const MaxSlotCount = 99

// Key is an item: an id in the goods table or, for the arrows and bolts, in
// the weapon table. An id is never matched across the two.
type Key struct {
	ID     int32
	Weapon bool
}

// Slot is one item of a lot. Item 0 is "nothing": its weight is the chance of
// nothing. Weapon says the item is a weapon, not a goods.
type Slot struct {
	Item          int32
	Weapon        bool
	Count, Weight int
}

// Key is the slot's item.
func (s Slot) Key() Key { return Key{s.Item, s.Weapon} }

// Slots is a lot's eight items.
type Slots [SlotCount]Slot

// Lot is one ItemLotParam_map row.
type Lot struct {
	ID      int32
	Slots   Slots
	Missing bool // the file has no such row; Slots are empty
}

// MaxRewards is the most rewards a role may have. The game draws on through
// every consecutive lot row from the role's first id, so a chain of 10 would
// run into the next role's first row; the row after a chain must stay absent.
const MaxRewards = 9

// Panel is one role's rewards: its chain of lots, the consecutive rows from
// First until the first absent one.
type Panel struct {
	Name         string
	Roles        []int32 // the role rows that share the chain
	First        int32   // the id of the chain's first lot
	VanillaCount int     // how many lots the baseline holds in the chain
	Rewards      []Slots // the rewards shown: the chain without trailing Nothing-only lots in vanilla positions
	Lots         []Lot   // the chain as the file holds it, plus a Missing entry for each absent vanilla lot
	ReadOnly     string  // why it cannot be edited: the first reason found; empty when it can
}

// refuse makes the panel read-only; the first reason stays.
func (p *Panel) refuse(format string, args ...any) {
	if p.ReadOnly == "" {
		p.ReadOnly = fmt.Sprintf(format, args...)
	}
}

type def struct {
	name    string
	first   int32 // the first lot of the chain
	vanilla int   // the baseline's chain length
	roles   []int32
	bit     byte
}

// defs is every role in the order the Rewards view lists them.
var defs = []def{
	// The host's reward for killing an invader: no RoleParam row names lot 5500
	// (batch 155b), so the panel has no role rows to check.
	{"Host", 5500, 1, nil, friendly},
	{"Cooperator", 5410, 2, []int32{1, 19, 1000000002}, friendly},
	{"Duelist", 5420, 1, []int32{2}, hostile},
	{"Bloody Finger invader", 5430, 2, []int32{15, 18, 20}, hostile},
	{"Recusant invader", 5440, 2, []int32{16, 21, 22}, hostile},
	{"Hunter", 5450, 2, []int32{17}, friendly},
}

func find(role string) (def, bool) {
	i := slices.IndexFunc(defs, func(d def) bool { return d.name == role })
	if i < 0 {
		return def{}, false
	}
	return defs[i], true
}

// vanilla is the baseline's lots: one item, weight 1000, the rest nothing.
var vanilla = map[int32]Slots{
	5410: one(190), 5411: one(150), 5420: one(150), 5430: one(190), 5431: one(150),
	5440: one(190), 5441: one(150), 5450: one(190), 5451: one(150), 5500: one(150),
}

func one(item int32) Slots { return Slots{{Item: item, Count: 1, Weight: 1000}} }

// VanillaCount is how many rewards the baseline gives the role (0 for an
// unknown role).
func VanillaCount(role string) int {
	d, _ := find(role)
	return d.vanilla
}

// VanillaRewards is the role's baseline chain, one Slots per reward.
func VanillaRewards(role string) []Slots {
	d, _ := find(role)
	out := make([]Slots, d.vanilla)
	for i := range out {
		out[i] = vanilla[d.first+int32(i)]
	}
	return out
}

// nothingOnly says a lot gives nothing but Nothing: some weight on item 0 and
// none on any item.
func nothingOnly(l Slots) bool {
	nothing := false
	for _, s := range l {
		switch {
		case s.Weight == 0:
		case s.Item != 0:
			return false
		default:
			nothing = true
		}
	}
	return nothing
}

// nothingAt100 is the lot a vanilla position past the chain becomes.
var nothingAt100 = Slots{{Weight: 10000}}

// Normalize drops the trailing rewards of the role's wanted list that are
// Nothing only and lie in vanilla positions: they are written as Nothing
// anyway, so the list round-trips through a save. The result is a copy.
func Normalize(role string, want []Slots) []Slots {
	n := len(want)
	for v := VanillaCount(role); n > 0 && n <= v && nothingOnly(want[n-1]); n-- {
	}
	return slices.Clone(want[:n])
}

// State is the reward lots as a file holds them.
type State struct {
	Panels []Panel
	most   map[Key]int // the most one holds: EquipParamGoods.maxNum, EquipParamWeapon.maxArrowQuantity
}

// MaxCount is the most of an item one slot may give: what one can hold, at
// most MaxSlotCount. It is 0 for an id that is no row of its table.
func (s *State) MaxCount(item Key) int { return min(s.most[item], maxCount) }

// Rewards is every role's shown chain by role name: the state a view starts
// from, and the was of NewChainModel.
func (s *State) Rewards() map[string][]Slots {
	out := map[string][]Slots{}
	for _, p := range s.Panels {
		out[p.Name] = slices.Clone(p.Rewards)
	}
	return out
}

// table is a PARAM's rows inside the BND4; slices into it alias the BND4.
type table struct {
	data   []byte
	rows   map[int32]reg.ParamRow
	layout reg.TableLayout
}

func open(bnd4 []byte, name string) (*table, error) {
	layout := reg.MustLayout(name)
	data, rows, err := reg.LoadRowsByID(bnd4, layout.Entry, layout.ParamType, layout.DataVersion)
	if err != nil {
		return nil, err
	}
	return &table{data, rows, layout}, nil
}

// row is a row's bytes, or nil when the table has none.
func (t *table) row(id int32) ([]byte, error) {
	r, ok := t.rows[id]
	if !ok {
		return nil, nil
	}
	if err := reg.RequireRowSize(t.data, r, t.layout.RowSize, t.layout.Entry); err != nil {
		return nil, err
	}
	return t.data[r.DataOffset : r.DataOffset+t.layout.RowSize], nil
}

func le32(b []byte) int32 { return int32(binary.LittleEndian.Uint32(b)) }

// readSlots decodes a lot row; bad names the first slot the editor cannot
// represent (a weapon that is not a catalog arrow or bolt, an item of another
// category or a negative id).
func readSlots(row []byte) (slots Slots, bad int) {
	for k := range slots {
		id, category := le32(row[itemAt+4*k:]), le32(row[categoryAt+4*k:])
		slots[k] = Slot{Count: int(row[countAt+k]), Weight: int(binary.LittleEndian.Uint16(row[weightAt+2*k:]))}
		_, ammo := Lookup(Key{id, true})
		switch {
		case category == goodsCategory && id > 0:
			slots[k].Item = id
		case category == weaponCategory && ammo:
			slots[k].Item, slots[k].Weapon = id, true
		case category != 0 || id != 0:
			if bad == 0 {
				bad = k + 1
			}
		}
	}
	return slots, bad
}

// strayByte is the offset of the first nonzero byte of a lot row that is not in
// the slot arrays, the seat bits or byte 137 (0xff in every vanilla role lot),
// or -1: a flag or counter another tool set, which a copied lot would repeat.
func strayByte(row []byte) int {
	for at, b := range row {
		slots := at < weightAt+2*SlotCount || (at >= countAt && at < countAt+SlotCount)
		switch {
		case b == 0, slots, at == strayOK:
		case at == bitsAt && b&^(friendly|hostile) == 0:
		default:
			return at
		}
	}
	return -1
}

func writeSlot(row []byte, k int, s Slot) {
	category := int32(goodsCategory)
	switch {
	case s.Item == 0:
		category, s.Count = 0, 0
	case s.Weapon:
		category = weaponCategory
	}
	binary.LittleEndian.PutUint32(row[itemAt+4*k:], uint32(s.Item))
	binary.LittleEndian.PutUint32(row[categoryAt+4*k:], uint32(category))
	binary.LittleEndian.PutUint16(row[weightAt+2*k:], uint16(s.Weight))
	row[countAt+k] = byte(s.Count)
}

// Read decodes the six panels. A panel whose rows are not the ones the editor
// knows is read-only, with the reason.
func Read(bnd4 []byte) (*State, error) { return readPanels(bnd4, defs) }

func readPanels(bnd4 []byte, defs []def) (*State, error) {
	lots, err := open(bnd4, "ItemLotParam_map")
	if err != nil {
		return nil, err
	}
	roles, err := open(bnd4, "RoleParam")
	if err != nil {
		return nil, err
	}
	goods, err := open(bnd4, "EquipParamGoods")
	if err != nil {
		return nil, err
	}
	weapons, err := open(bnd4, "EquipParamWeapon")
	if err != nil {
		return nil, err
	}
	s := &State{most: map[Key]int{}}
	for id, r := range goods.rows {
		if err := reg.RequireRowSize(goods.data, r, goods.layout.RowSize, goods.layout.Entry); err != nil {
			return nil, err
		}
		s.most[Key{id, false}] = int(int16(binary.LittleEndian.Uint16(goods.data[r.DataOffset+maxNumAt:])))
	}
	for id, r := range weapons.rows {
		if err := reg.RequireRowSize(weapons.data, r, weapons.layout.RowSize, weapons.layout.Entry); err != nil {
			return nil, err
		}
		s.most[Key{id, true}] = int(weapons.data[r.DataOffset+maxArrowAt])
	}
	for _, d := range defs {
		p := Panel{Name: d.name, Roles: slices.Clone(d.roles), First: d.first, VanillaCount: d.vanilla}
		// The chain runs to the first absent row; one id past MaxRewards is read
		// to tell a chain that fills the range.
		for id := d.first; id <= d.first+MaxRewards; id++ {
			row, err := lots.row(id)
			if err != nil {
				return nil, err
			}
			if row == nil {
				break
			}
			slots, bad := readSlots(row)
			p.Lots = append(p.Lots, Lot{ID: id, Slots: slots})
			switch {
			case row[bitsAt]&d.bit == 0:
				p.refuse("lot %d is not drawn by this role's seat", id)
			case bad > 0:
				p.refuse("lot %d slot %d holds an item the editor does not write", id, bad)
			default:
				if at := strayByte(row); at >= 0 {
					p.refuse("lot %d has byte %d set, which the editor does not write", id, at)
				}
			}
		}
		chain := len(p.Lots)
		if chain > MaxRewards {
			p.refuse("the reward chain reaches lot %d, past its %d rewards", d.first+MaxRewards, MaxRewards)
		}
		for id := d.first + int32(chain); id <= d.first+MaxRewards; id++ {
			if _, ok := lots.rows[id]; ok {
				p.refuse("lot %d lies in this role's range but not in its chain", id)
			}
		}
		for i := chain; i < d.vanilla; i++ {
			p.refuse("lot %d is missing", d.first+int32(i))
			p.Lots = append(p.Lots, Lot{ID: d.first + int32(i), Missing: true})
		}
		for _, l := range p.Lots[:min(chain, MaxRewards)] {
			p.Rewards = append(p.Rewards, l.Slots)
		}
		p.Rewards = Normalize(d.name, p.Rewards)
		for _, id := range d.roles {
			row, err := roles.row(id)
			if err != nil {
				return nil, err
			}
			if row == nil || le32(row[lotAt:]) != d.first {
				p.refuse("role %d no longer names lot %d", id, d.first)
			}
		}
		s.Panels = append(s.Panels, p)
	}
	return s, nil
}

// ValidateRewards checks a role's wanted list the way Apply does: at most
// MaxRewards, and every reward that differs from the shown chain as Validate
// judges a lot. A list of Nothing-only vanilla positions is judged
// after Normalize.
func (s *State) ValidateRewards(role string, want []Slots) error {
	i := slices.IndexFunc(s.Panels, func(p Panel) bool { return p.Name == role })
	if i < 0 {
		return fmt.Errorf("%q is not a reward role", role)
	}
	return s.validateRewards(&s.Panels[i], Normalize(role, want), s.Panels[i].Rewards)
}

// written says whether reward i of want is written: it is new or it differs.
func written(want, was []Slots, i int) bool { return i >= len(was) || want[i] != was[i] }

func (s *State) validateRewards(p *Panel, want, was []Slots) error {
	if len(want) > MaxRewards {
		return fmt.Errorf("%s: at most %d rewards, got %d", p.Name, MaxRewards, len(want))
	}
	for i, w := range want {
		if !written(want, was, i) {
			continue
		}
		id := p.First + int32(i)
		inFile := Slots{}
		if i < len(p.Lots) {
			inFile = p.Lots[i].Slots
		}
		var changed []int
		for k := range w {
			if i >= len(was) || w[k] != was[i][k] {
				changed = append(changed, k)
			}
		}
		if err := s.validate(id, w, inFile, changed); err != nil {
			return fmt.Errorf("%s, reward %d: %w", p.Name, i+1, err)
		}
	}
	return nil
}

func (s *State) validate(lot int32, want, was Slots, changed []int) error {
	sum := 0
	for _, w := range want {
		sum += w.Weight
	}
	if sum == 0 || sum > maxWeight {
		return fmt.Errorf("lot %d: the weights add up to %d, they must add up to 1-%d", lot, sum, maxWeight)
	}
	for _, k := range changed {
		w := want[k]
		if w.Weight < 0 || w.Weight > maxWeight {
			return fmt.Errorf("lot %d slot %d: the weight must be 0-%d", lot, k+1, maxWeight)
		}
		if w.Item == 0 || (w.Key() == was[k].Key() && w.Count == was[k].Count) {
			continue
		}
		// An item the file already holds keeps its place when only its count
		// changes, even if the catalog no longer lists it.
		if _, ok := Lookup(w.Key()); !ok && w.Key() != was[k].Key() {
			return fmt.Errorf("lot %d slot %d: item %d is not in the catalog", lot, k+1, w.Item)
		}
		most := s.MaxCount(w.Key())
		if most == 0 {
			return fmt.Errorf("lot %d slot %d: item %d is not in this save", lot, k+1, w.Item)
		}
		if w.Count < 1 || w.Count > most {
			return fmt.Errorf("lot %d slot %d: the count must be 1-%d, got %d", lot, k+1, most, w.Count)
		}
	}
	return nil
}

// Model writes the rewards the user changed, by role name. It satisfies the
// editor's Model interface.
type Model struct{ want, was map[string][]Slots }

// NewChainModel is the model that writes the roles of want that differ from
// was (State.Rewards as the file read them). A role's list is its rewards in
// order, 0 to MaxRewards of them. Applying it, per changed role:
//   - rewards 1..n are written, only those that differ from was;
//   - a reward past the file's chain is inserted as a byte copy of the role's
//     last lot, then written;
//   - a vanilla lot past n becomes Nothing at 100% and keeps its row;
//   - a lot past both n and the vanilla count is removed.
//
// Everything is validated before anything is written.
func NewChainModel(want, was map[string][]Slots) Model {
	return Model{cloneChains(want), cloneChains(was)}
}

func cloneChains(m map[string][]Slots) map[string][]Slots {
	out := make(map[string][]Slots, len(m))
	for k, v := range m {
		out[k] = slices.Clone(v)
	}
	return out
}

// Name is the model's name in the editor.
func (Model) Name() string { return "Rewards" }

// plan is what one changed role needs.
type plan struct {
	p       *Panel
	want    []Slots
	was     []Slots
	insert  []int32 // new lot ids, in order
	remove  []int32
	nothing []int32 // vanilla lots to turn into Nothing at 100%
}

func (m Model) changedPlans(s *State) ([]plan, error) {
	var plans []plan
	for i := range s.Panels {
		p := &s.Panels[i]
		raw, ok := m.want[p.Name]
		if !ok {
			continue
		}
		want, was := Normalize(p.Name, raw), Normalize(p.Name, m.was[p.Name])
		if slices.Equal(want, was) {
			continue
		}
		if p.ReadOnly != "" {
			return nil, fmt.Errorf("%s: %s", p.Name, p.ReadOnly)
		}
		if err := s.validateRewards(p, want, was); err != nil {
			return nil, err
		}
		pl := plan{p: p, want: want, was: was}
		chain, keep := len(p.Lots), max(len(want), p.VanillaCount)
		for id := p.First + int32(chain); id < p.First+int32(len(want)); id++ {
			pl.insert = append(pl.insert, id)
		}
		for i := keep; i < chain; i++ {
			pl.remove = append(pl.remove, p.First+int32(i))
		}
		for i := len(want); i < min(p.VanillaCount, chain); i++ {
			if !nothingOnly(p.Lots[i].Slots) {
				pl.nothing = append(pl.nothing, p.First+int32(i))
			}
		}
		plans = append(plans, pl)
	}
	for role := range m.want {
		if _, ok := find(role); !ok {
			return nil, fmt.Errorf("%q is not a reward role", role)
		}
	}
	return plans, nil
}

// Apply validates the changed roles, then inserts and removes lot rows and
// writes the slots, on a copy of bnd4 which it returns. bnd4 itself is not
// modified.
func (m Model) Apply(bnd4 []byte) ([]byte, error) {
	s, err := Read(bnd4)
	if err != nil {
		return nil, err
	}
	plans, err := m.changedPlans(s) // everything is checked before anything is written
	if err != nil {
		return nil, err
	}
	layout := reg.MustLayout("ItemLotParam_map")
	out := bytes.Clone(bnd4)
	var inserts []reg.RowInsertion
	var removals []int32
	for _, pl := range plans {
		prev := pl.p.Lots[len(pl.p.Lots)-1].ID // every insertion copies the chain's last lot
		after := prev
		for _, id := range pl.insert {
			anchor := after
			inserts = append(inserts, reg.RowInsertion{RowID: id, CopyFrom: prev, InsertAfter: &anchor})
			after = id
		}
		removals = append(removals, pl.remove...)
	}
	if len(inserts) > 0 {
		if out, err = reg.InsertRows(out, layout, inserts); err != nil {
			return nil, err
		}
	}
	if len(removals) > 0 {
		if out, err = reg.RemoveRows(out, layout, removals); err != nil {
			return nil, err
		}
	}
	lots, err := open(out, "ItemLotParam_map")
	if err != nil {
		return nil, err
	}
	for _, pl := range plans {
		for i, w := range pl.want {
			if !written(pl.want, pl.was, i) {
				continue
			}
			if err := writeLot(lots, pl.p.First+int32(i), w); err != nil {
				return nil, err
			}
		}
		for _, id := range pl.nothing {
			if err := writeLot(lots, id, nothingAt100); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// readBack is a lot as a read returns it: Nothing slots hold no count.
func readBack(l Slots) Slots {
	for k := range l {
		if l[k].Item == 0 {
			l[k].Count = 0
		}
	}
	return l
}

func writeLot(lots *table, id int32, l Slots) error {
	row, err := lots.row(id)
	if err != nil {
		return err
	}
	if row == nil {
		return fmt.Errorf("lot %d is missing", id)
	}
	for k := range l {
		writeSlot(row, k, l[k])
	}
	return nil
}

// Verify checks that every changed role reads back as wanted: the chain's
// length, each written reward's slots, and Nothing in the vanilla lots past
// the wanted ones.
func (m Model) Verify(bnd4 []byte) error {
	s, err := Read(bnd4)
	if err != nil {
		return err
	}
	for _, p := range s.Panels {
		raw, ok := m.want[p.Name]
		if !ok {
			continue
		}
		want, was := Normalize(p.Name, raw), Normalize(p.Name, m.was[p.Name])
		if slices.Equal(want, was) {
			continue
		}
		if p.ReadOnly != "" {
			return fmt.Errorf("%s reads back read-only: %s", p.Name, p.ReadOnly)
		}
		if got, n := len(p.Lots), max(len(want), p.VanillaCount); got != n {
			return fmt.Errorf("%s reads back with %d lots, wrote %d", p.Name, got, n)
		}
		for i, w := range want {
			if w = readBack(w); written(want, was, i) && p.Lots[i].Slots != w {
				return fmt.Errorf("lot %d reads back as %+v, wrote %+v", p.Lots[i].ID, p.Lots[i].Slots, w)
			}
		}
		for i := len(want); i < p.VanillaCount; i++ {
			if !nothingOnly(p.Lots[i].Slots) {
				return fmt.Errorf("lot %d reads back as %+v, wrote Nothing", p.Lots[i].ID, p.Lots[i].Slots)
			}
		}
	}
	return nil
}
