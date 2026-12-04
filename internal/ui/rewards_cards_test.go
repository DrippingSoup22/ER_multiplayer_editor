package ui

import (
	"testing"

	"gioui.org/io/key"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// An added reward that is Nothing in a vanilla position writes nothing, so it
// is no change: neither the page's dot nor the summary lists it.
func TestAnAddedNothingInAVanillaPositionIsNoChange(t *testing.T) {
	f := openBaseline(t)
	was := f.chainsWas["Cooperator"][:1]
	f.chainsWas["Cooperator"] = was
	f.chains["Cooperator"] = []rewards.Slots{was[0], reward([3]int{-1, 0, chanceTotal})}
	if f.roleChanged("Cooperator") || f.changed(pageRewards) || len(f.summarize().Changes) != 0 {
		t.Errorf("a Nothing that writes nothing counts as a change: %+v", f.summarize().Changes)
	}
	f.chains["Cooperator"][1] = reward([3]int{20, 1, chanceTotal})
	if !f.roleChanged("Cooperator") || !f.changed(pageRewards) {
		t.Error("an added reward with an item is no change")
	}
}

// The summary reads an added reward "New".
func TestSummaryNamesAnAddedReward(t *testing.T) {
	f := openBaseline(t)
	f.chains["Cooperator"] = append(f.chains["Cooperator"], reward([3]int{20, 1, chanceTotal}))
	for _, c := range f.summarize().Changes {
		if c.name == "Cooperator, Reward 3" {
			if c.was != "New" {
				t.Errorf("an added reward was %q", c.was)
			}
			return
		}
	}
	t.Error("the added reward has no line in the summary")
}

// A read-only role takes no key edit: digits, Enter and Space change nothing,
// and Up and Down only move the selection.
func TestReadOnlyRoleTakesNoKeyEdit(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s, f := v.s, v.s.file
		v.setReward(5000, 5000)
		ui := &s.rewards.entry[0]
		if !v.press(v.chance(0), func() bool { return v.r.focused(&ui.chance) }) {
			t.Fatalf("%v: the chance box took no focus", size)
		}
		// Typed while editable, then the role turns read-only before Enter:
		// the typed value must not land.
		before := f.snapshot()
		ui.chance.SetText("")
		v.r.typeText("30")
		f.rew.Panels[coopAt].ReadOnly = "lot 5410 is not drawn by this role's seat"
		v.r.settle()
		v.r.press(key.NameReturn)
		v.r.press(key.NameSpace)
		v.r.press(key.NameDownArrow)
		if s.rewards.sel[coopAt] != 1 {
			t.Errorf("%v: Down selected reward %d", size, s.rewards.sel[coopAt]+1)
		}
		v.r.press(key.NameUpArrow)
		if s.rewards.sel[coopAt] != 0 || !before.same(f.snapshot()) || s.dialog != nil {
			t.Errorf("%v: keys changed a read-only role: selected %d, dialog %v", size, s.rewards.sel[coopAt]+1, s.dialog != nil)
		}
	}
}
