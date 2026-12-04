package ui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The compass slider runs 0-100 m in steps of 5.
const (
	compassMax  = 100
	compassStep = 5
)

// snapCompass rounds a distance to the slider's grid and keeps it in range.
func snapCompass(metres float32) float32 {
	snapped := float32(math.Round(float64(metres)/compassStep) * compassStep)
	return min(max(snapped, 0), compassMax)
}

// compassText is a distance as the value column shows it.
func compassText(metres float32) string {
	if metres <= 0 {
		return "Always shown"
	}
	return metresText(metres) + " m"
}

func metresText(metres float32) string {
	return strconv.FormatFloat(float64(metres), 'f', -1, 32)
}

// onGrid reports whether a distance is one the slider can show.
func onGrid(metres float32) bool { return metres == snapCompass(metres) }

// chanceTotal is what a reward's chances add up to: the view counts in units
// of 0.01%, so the percentages shown are exact.
const chanceTotal = 10000

func sum(w []int) (n int) {
	for _, v := range w {
		n += v
	}
	return n
}

// percentText shows a chance with at most two decimals.
func percentText(p float64) string {
	return strconv.FormatFloat(math.Round(p*100)/100, 'f', -1, 64) + "%"
}

// scaleWeights returns w with its nonzero entries scaled, by ratio, to add up
// to total: each gets its share rounded down, the leftover units go to the
// largest remainders, and none is left at zero. A zero stays zero.
func scaleWeights(w []int, total int) []int {
	out := make([]int, len(w))
	sum := 0
	for _, v := range w {
		sum += v
	}
	if sum == 0 {
		return out
	}
	type part struct{ k, rem int }
	var parts []part
	left := total
	for k, v := range w {
		if v > 0 {
			out[k] = v * total / sum
			left -= out[k]
			parts = append(parts, part{k, v * total % sum})
		}
	}
	slices.SortStableFunc(parts, func(a, b part) int { return b.rem - a.rem })
	for i := 0; left > 0; i, left = (i+1)%len(parts), left-1 {
		out[parts[i].k]++
	}
	for _, p := range parts { // an entry that rounded to nothing takes one unit from the largest
		if out[p.k] == 0 {
			out[p.k] = 1
			out[slices.Index(out, slices.Max(out))]--
		}
	}
	return out
}

// presetOf is the index of the first preset of the view whose values the
// shown fields hold (hidden fields never count), or -1 when none matches.
func presetOf(view netparam.View, values netparam.Values) int {
	for i, p := range netparam.Presets[view] {
		if presetMatches(p, view, values) {
			return i
		}
	}
	return -1
}

func presetMatches(p netparam.Preset, view netparam.View, values netparam.Values) bool {
	for _, f := range netparam.FieldsOf(view) {
		want, listed := p.Values[f.Key]
		switch {
		case p.Values == nil:
			want, listed = f.Default, true
		case !listed:
			continue
		}
		if values[f.Key] != want {
			return false
		}
	}
	return true
}

// allPresetOf is the preset index every view holds, or -1.
func allPresetOf(values netparam.Values) int {
	first := presetOf(netparam.Views[0], values)
	for _, v := range netparam.Views[1:] {
		if presetOf(v, values) != first {
			return -1
		}
	}
	return first
}

// slotName is a slot's item for display.
func slotName(item rewards.Key) string {
	if item.ID == 0 {
		return "Nothing"
	}
	if e, ok := rewards.Lookup(item); ok {
		return e.Name
	}
	if item.Weapon {
		return fmt.Sprintf("Weapon %d", item.ID)
	}
	return fmt.Sprintf("Goods %d", item.ID)
}

// The chance rules of a reward. A reward is rewards.Slots whose weights are in
// units of 0.01% (viewReward): an entry is a slot with a weight. locked marks
// the entries whose chance the user set or locked; the tools move only the
// others.

type locked [rewards.SlotCount]bool

func isEntry(s rewards.Slot) bool { return s.Weight > 0 }

// entries lists the slots that hold an entry, in order.
func entries(s rewards.Slots) (idx []int) {
	for k, sl := range s {
		if isEntry(sl) {
			idx = append(idx, k)
		}
	}
	return idx
}

// chanceSum is what a reward's chances add up to, in units.
func chanceSum(s rewards.Slots) int { return sum(weightsOf(s)) }

func weightsOf(s rewards.Slots) []int {
	w := make([]int, len(s))
	for k, sl := range s {
		w[k] = sl.Weight
	}
	return w
}

func withWeights(s rewards.Slots, w []int) rewards.Slots {
	for k := range s {
		s[k].Weight = w[k]
	}
	return s
}

// viewReward is a reward as the file holds it, its weights scaled to the
// view's units (a vanilla lot of 1000 becomes 10000).
func viewReward(s rewards.Slots) rewards.Slots {
	return withWeights(s, scaleWeights(weightsOf(s), chanceTotal))
}

func viewChain(chain []rewards.Slots) []rewards.Slots {
	out := make([]rewards.Slots, len(chain))
	for i, s := range chain {
		out[i] = viewReward(s)
	}
	return out
}

// share is the entries free to move (not locked) and the units they share:
// what the locked entries leave.
func share(s rewards.Slots, lk locked) (free []int, rest int) {
	rest = chanceTotal
	for _, k := range entries(s) {
		if lk[k] {
			rest -= s[k].Weight
		} else {
			free = append(free, k)
		}
	}
	return free, rest
}

// refill scales the free entries to rest units, keeping their ratios. It does
// nothing, and says so, when they cannot hold it (none free, or fewer units
// than entries).
func refill(s rewards.Slots, free []int, rest int) (rewards.Slots, bool) {
	if len(free) == 0 || rest < len(free) {
		return s, false
	}
	w := make([]int, len(free))
	for i, k := range free {
		w[i] = s[k].Weight
	}
	if sum(w) == 0 {
		return s, false
	}
	for i, v := range scaleWeights(w, rest) {
		s[free[i]].Weight = v
	}
	return s, true
}

// setChance gives entry k exactly the units and locks it: nothing else moves,
// so the total may go off.
func setChance(s rewards.Slots, lk locked, k, units int) (rewards.Slots, locked) {
	s[k].Weight, lk[k] = min(max(units, 1), chanceTotal), true
	return s, lk
}

// spread gives the free entries the weights weight(k) scaled to what the locks
// leave. With no free entry, or too few units for them, every entry takes part
// and the locks clear.
func spread(s rewards.Slots, lk locked, weight func(k int) int) (rewards.Slots, locked) {
	free, rest := share(s, lk)
	if len(free) == 0 || rest < len(free) {
		free, rest, lk = entries(s), chanceTotal, locked{}
	}
	w := make([]int, len(free))
	for i, k := range free {
		w[i] = weight(k)
	}
	for i, v := range scaleWeights(w, rest) {
		s[free[i]].Weight = v
	}
	return s, lk
}

// equalChances gives the free entries the same chance (spare units to the top
// rows).
func equalChances(s rewards.Slots, lk locked) (rewards.Slots, locked) {
	return spread(s, lk, func(int) int { return 1 })
}

// randomChances gives the free entries random chances; below(n) is a number
// from 0 to n-1.
func randomChances(s rewards.Slots, lk locked, below func(n int) int) (rewards.Slots, locked) {
	return spread(s, lk, func(int) int { return below(1000) + 1 })
}

// autoCorrect scales the free entries, by ratio, to what the locks leave.
func autoCorrect(s rewards.Slots, lk locked) (rewards.Slots, locked) {
	return spread(s, lk, func(k int) int { return max(s[k].Weight, 1) })
}

// addEntry puts a new entry in slot k. It and the unlocked entries share what
// the locked ones leave equally; where that is less than a unit each, the new
// entry takes 1/n and nothing else moves. Locks stay.
func addEntry(s rewards.Slots, lk locked, k int, item rewards.Key, count int) (rewards.Slots, locked) {
	s[k], lk[k] = rewards.Slot{Item: item.ID, Weapon: item.Weapon, Count: count, Weight: 1}, false
	free, rest := share(s, lk)
	if rest < len(free) {
		s[k].Weight = chanceTotal / len(entries(s))
		return s, lk
	}
	for i, v := range scaleWeights(slices.Repeat([]int{1}, len(free)), rest) {
		s[free[i]].Weight = v
	}
	return s, lk
}

// removeEntry clears slot k and gives its share back to the free entries by
// ratio (with none free the total goes off). Locks stay; an entry left alone
// is certain and unlocked.
func removeEntry(s rewards.Slots, lk locked, k int) (rewards.Slots, locked) {
	s[k], lk[k] = rewards.Slot{}, false
	switch left := entries(s); len(left) {
	case 0:
	case 1:
		s[left[0]].Weight, lk[left[0]] = chanceTotal, false
	default:
		free, rest := share(s, lk)
		s, _ = refill(s, free, rest)
	}
	return s, lk
}

// setItem puts an item into an entry, keeping its count within what the item
// allows (at least 1, as a Nothing entry it replaces has none) and its chance
// as it is.
func setItem(s rewards.Slot, item rewards.Key, most int) rewards.Slot {
	s.Item, s.Weapon = item.ID, item.Weapon
	s.Count = min(max(s.Count, 1), max(most, 1))
	return s
}

// parseChance reads a typed chance: 0.01 to 100 with at most two decimals, "."
// or ",", as units of 0.01%.
func parseChance(text string) (int, bool) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	if _, frac, found := strings.Cut(text, "."); found && len(frac) > 2 {
		return 0, false
	}
	v, err := strconv.ParseFloat(text, 64)
	units := int(math.Round(v * 100))
	return units, err == nil && units >= 1 && units <= chanceTotal
}
