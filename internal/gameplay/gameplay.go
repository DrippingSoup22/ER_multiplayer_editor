// Package gameplay reads and writes the editor's gameplay switches in a
// regulation: the compass, the Colosseum reward, the granted fingers and the
// hostile phantoms' runes. Every row it touches is a vanilla row of
// regulation 11730034; nothing is inserted or deleted. The tables and the
// values are from console batches 150 and 151.
package gameplay

import (
	"fmt"
	"math"
)

// State is how a feature reads: its vanilla values, the editor's values, or
// anything else (a file edited by hand, or a feature only partly applied).
type State int

const (
	Off    State = iota // vanilla
	On                  // the editor's values
	Custom              // anything else; saving keeps it unless the user changes it
)

// Compass is the distance in metres inside which the compass hides a player,
// per role. 0 shows them everywhere.
type Compass struct {
	EnemyHost   float32 // the invader's view of the host
	FriendHost  float32 // the cooperator's view of the host
	FriendGuest float32 // the host's view of the cooperator
}

// Settings is every feature's state.
type Settings struct {
	Compass      Compass
	Colosseum    State // a win pays 50,000 runes once
	Fingers      State // the granted fingers stay in the inventory
	HostileRunes State // hostile phantoms keep their runes when they die
	// FormerTwig is the Twig an earlier editor version also gave row 13 (the
	// Colosseum duel) and the DS3 halves; a save with it false clears it.
	FormerTwig bool
}

// Same reports whether two settings hold the same values; the compass is
// compared by its bits, so a NaN read from a file equals itself.
func (s Settings) Same(o Settings) bool {
	bits := func(c Compass) [3]uint32 {
		return [3]uint32{math.Float32bits(c.EnemyHost), math.Float32bits(c.FriendHost), math.Float32bits(c.FriendGuest)}
	}
	return bits(s.Compass) == bits(o.Compass) &&
		s.Colosseum == o.Colosseum && s.Fingers == o.Fingers && s.HostileRunes == o.HostileRunes && s.FormerTwig == o.FormerTwig
}

const (
	menu    = "MenuCommonParam"
	spEff   = "SpEffectParam"
	goods   = "EquipParamGoods"
	role    = "RoleParam"
	maxDist = 100

	winRunes      = 50000 // what a Colosseum win pays
	winEffect     = 1140  // the match-end effect of a win
	winGlow       = 11112 // the glow it fires: a blank vanilla row
	lossEffect    = 1150  // the loss pair stays vanilla
	lossGlow      = 11113
	glowSeconds   = 10
	twigEffect    = 360700 // the Sacrificial Twig's effect, which keeps runes
	vanillaEffect = -1
)

var (
	compassSlots = [3]slot{
		{menu, 0, 0xa4, f32, 0}, // compassEnemyHostInnerDistance
		{menu, 0, 0xa0, f32, 0}, // compassFriendHostInnerDistance
		{menu, 0, 0xa8, f32, 0}, // compassFriendGuestInnerDistance
	}
	vanillaCompass = Compass{EnemyHost: 30}

	// The seven invader rows: teamType 16, phantomParamId 60, effect 4700, an
	// invader's reward lot. Batch 155: the Colosseum duel is row 13, which the
	// switch leaves alone.
	hostileRows = []int32{2, 15, 16, 18, 20, 21, 22}
	// Rows the editor's earlier versions also gave the Twig (row 13 and the DS3
	// halves). The editor clears the Twig from them on every save.
	formerHostileRows = []int32{13, 10002, 20002, 40002, 50002, 80002, 90002}
	grantedFinger     = []int32{107, 113, 114, 135}
)

// change is one value of a feature: what the editor writes and what vanilla
// holds. Vanilla comes from the baseline regulation (a test checks it).
type change struct {
	slot    slot
	on, off float64
}

// SpEffectParam offsets: soul, effectEndurance, cycleOccurrenceSpEffectId,
// spCategory, the two target bits and vfxId.
const (
	soulAt, enduranceAt, cycleAt, categoryAt, targetsAt, vfxAt = 0xec, 0x08, 0x128, 0x13e, 0x16c, 0x170
)

func effect(row int32, offset int, k kind) slot { return slot{spEff, row, offset, k, 0} }

func targetBit(row int32, b int) slot { return slot{spEff, row, targetsAt, bit, b} }

// same is a value the feature never changes.
func same(sl slot, v float64) change { return change{sl, v, v} }

// colosseum lists the four rows: the win effect and its glow are ours when on,
// the loss pair is vanilla either way (batch 151's saves paid on a loss).
func colosseum() []change {
	return []change{
		{effect(winEffect, soulAt, s32), winRunes, 0},
		{effect(winEffect, enduranceAt, f32), 0, -1},
		{effect(winEffect, cycleAt, s32), winGlow, -1},
		{effect(winGlow, categoryAt, u16), 20, 0},
		{targetBit(winGlow, 0), 1, 0},
		{targetBit(winGlow, 1), 1, 0},
		{effect(winGlow, vfxAt, s32), 11140, -1},
		{effect(winGlow, enduranceAt, f32), glowSeconds, 0},
		same(effect(winGlow, soulAt, s32), 0),
		same(effect(lossEffect, soulAt, s32), 0),
		same(effect(lossEffect, enduranceAt, f32), -1),
		same(effect(lossEffect, cycleAt, s32), -1),
		same(effect(lossGlow, categoryAt, u16), 0),
		same(targetBit(lossGlow, 0), 0),
		same(targetBit(lossGlow, 1), 0),
		same(effect(lossGlow, vfxAt, s32), -1),
		same(effect(lossGlow, enduranceAt, f32), 0),
		same(effect(lossGlow, soulAt, s32), 0),
		same(effect(lossGlow, cycleAt, s32), -1),
	}
}

func fingers() []change {
	var list []change
	for _, id := range grantedFinger {
		list = append(list, change{slot{goods, id, 73, bit, 0}, 0, 1}) // isAutoEquip
	}
	return list
}

func hostileRunes() []change { return twigRows(hostileRows) }

func twigRows(rows []int32) []change {
	var list []change
	for _, id := range rows {
		list = append(list, change{slot{role, id, 0x10, s32, 0}, twigEffect, vanillaEffect}) // spEffectID2
	}
	return list
}

// Vanilla is every feature in its shipped state.
func Vanilla() Settings { return Settings{Compass: vanillaCompass} }

// stateOf reads a feature's state from its slots.
func stateOf(st *store, list []change) (State, error) {
	on, off := true, true
	for _, c := range list {
		v, err := st.get(c.slot)
		if err != nil {
			return Custom, err
		}
		on = on && v == c.on
		off = off && v == c.off
	}
	switch {
	case off:
		return Off, nil
	case on:
		return On, nil
	}
	return Custom, nil
}

// Read reports every feature of the regulation's BND4.
func Read(bnd4 []byte) (Settings, error) {
	st := newStore(bnd4)
	var s Settings
	var d [3]float32
	for i, sl := range compassSlots {
		v, err := st.get(sl)
		if err != nil {
			return s, err
		}
		d[i] = float32(v)
	}
	s.Compass = Compass{d[0], d[1], d[2]}
	var err error
	for _, f := range []struct {
		state *State
		list  []change
	}{{&s.Colosseum, colosseum()}, {&s.Fingers, fingers()}, {&s.HostileRunes, hostileRunes()}} {
		if *f.state, err = stateOf(st, f.list); err != nil {
			return s, err
		}
	}
	for _, c := range twigRows(formerHostileRows) {
		if v, err := st.get(c.slot); err == nil && v == twigEffect {
			s.FormerTwig = true
		}
	}
	return s, nil
}

// distances lists the three values in compassSlots' order.
func (c Compass) distances() [3]float32 { return [3]float32{c.EnemyHost, c.FriendHost, c.FriendGuest} }

// write is one value to store.
type write struct {
	sl slot
	v  float64
}

// Apply writes the features that differ between want and was (what Read
// reported) into the BND4, in place, and leaves the others untouched. A
// feature that changed must be on or off in want; each compass distance that
// changed takes 0-100 m (an untouched one keeps its bytes, whatever it holds).
// Hostile runes are refused when an invader row holds an effect that is neither
// vanilla nor ours. Unless want.FormerTwig, it also clears the Twig from the
// former rows (13 and the DS3 halves), whatever the switch says. Everything is
// checked first: an error writes nothing.
func Apply(bnd4 []byte, want, was Settings) error {
	st := newStore(bnd4)
	var writes []write
	wantDist, wasDist := want.Compass.distances(), was.Compass.distances()
	for i, sl := range compassSlots {
		if math.Float32bits(wantDist[i]) == math.Float32bits(wasDist[i]) {
			continue
		}
		if v := wantDist[i]; math.IsNaN(float64(v)) || v < 0 || v > maxDist {
			return fmt.Errorf("a compass distance must be 0-%d m, got %v", maxDist, v)
		}
		writes = append(writes, write{sl, float64(wantDist[i])})
	}
	for _, f := range []struct {
		name      string
		want, was State
		list      []change
	}{{"Colosseum reward", want.Colosseum, was.Colosseum, colosseum()},
		{"granted fingers", want.Fingers, was.Fingers, fingers()},
		{"hostile runes", want.HostileRunes, was.HostileRunes, hostileRunes()}} {
		if f.want == f.was {
			continue
		}
		if f.want == Custom {
			return fmt.Errorf("%s cannot be written as custom", f.name)
		}
		if f.name == "hostile runes" {
			if err := checkHostileSlots(st, f.list); err != nil {
				return err
			}
		}
		for _, c := range f.list {
			v := c.off
			if f.want == On {
				v = c.on
			}
			writes = append(writes, write{c.slot, v})
		}
	}
	// Migration: a save of an earlier editor has the Twig on the former rows too.
	// It counts as ours, so a save clears it; any other value stays.
	for _, c := range twigRows(formerHostileRows) {
		if v, err := st.get(c.slot); err == nil && v == twigEffect && !want.FormerTwig {
			writes = append(writes, write{c.slot, vanillaEffect})
		}
	}
	for _, w := range writes { // reads every row first: a missing row writes nothing
		if _, err := st.get(w.sl); err != nil {
			return err
		}
	}
	for _, w := range writes {
		if err := st.put(w.sl, w.v); err != nil {
			return err
		}
	}
	return nil
}

// checkHostileSlots refuses a hostile row that already holds some other
// effect: the editor would overwrite a value it does not know.
func checkHostileSlots(st *store, list []change) error {
	for _, c := range list {
		if v, err := st.get(c.slot); err != nil {
			return err
		} else if v != c.on && v != c.off {
			return fmt.Errorf("RoleParam row %d holds effect %v in spEffectID2, which is neither vanilla (-1) nor ours (%d)", c.slot.row, v, twigEffect)
		}
	}
	return nil
}
