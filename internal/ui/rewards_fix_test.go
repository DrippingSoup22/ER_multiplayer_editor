package ui

import (
	"image"
	"slices"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

// The pointer's moves through the bar, one frame each, for the tests of drags
// that the page has to read as they go.

// held queues a pointer event with the primary button down and draws a frame.
func (v *rewardsPage) held(kind pointer.Kind, p image.Point) {
	v.r.router.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at(p)})
	v.r.settle()
}

// dragThrough presses at the first point, moves through the others and lets go
// at the last.
func (v *rewardsPage) dragThrough(points ...image.Point) {
	v.held(pointer.Press, points[0])
	for _, p := range points[1:] {
		v.held(pointer.Move, p)
	}
	v.r.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at(points[len(points)-1])})
	v.r.settle()
}

// eight is a reward of eight entries of 12.5%.
func (v *rewardsPage) eight() {
	v.setReward(1250, 1250, 1250, 1250, 1250, 1250, 1250, 1250)
}

// A pointer that moves less than 4 dp while down is a press, not a drag.
func TestADragOfThreeDpChangesNothing(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.setReward(5000, 3000, 2000)
	before := v.s.file.snapshot()
	from := v.barAt(0, 50)
	v.dragThrough(from, from.Add(image.Pt(v.r.px(3), 0)))
	if !before.same(v.s.file.snapshot()) || v.s.file.lockedOf("Cooperator", 0) != (locked{}) {
		t.Errorf("a drag of 3 dp left %v, locks %v", weightsOf(v.selected()), v.s.file.lockedOf("Cooperator", 0))
	}
}

// A drag that goes away from where it began and comes back puts the weight and
// the lock back as they were, though the bar was set on the way.
func TestADragBackToItsStartRestoresTheWeightAndTheLock(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.setReward(5000, 3000, 2000)
	v.held(pointer.Press, v.barAt(0, 50))
	v.held(pointer.Move, v.barAt(0, 70))
	if w := weightsOf(v.selected())[0]; w != 7000 || !v.s.file.lockedOf("Cooperator", 0)[0] {
		t.Fatalf("dragging to 70%% left %v, locks %v", weightsOf(v.selected()), v.s.file.lockedOf("Cooperator", 0))
	}
	v.held(pointer.Move, v.barAt(0, 50))
	if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{5000, 3000, 2000}) || v.s.file.lockedOf("Cooperator", 0) != (locked{}) {
		t.Errorf("a drag back to 50%% left %v, locks %v", w, v.s.file.lockedOf("Cooperator", 0))
	}
}

// A value typed in the dragged entry's own box does not outlive the drag.
func TestDragEndsOnTheDraggedValueAfterTypingInItsOwnBox(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.setReward(3334, 3333, 3333)
	v.typeChance(0, "20")
	v.r.drag(v.barAt(0, 10), v.barAt(0, 50))
	if w := weightsOf(v.selected())[0]; w != 5000 || v.s.rewards.entry[0].chance.Text() != "50" {
		t.Errorf("typed 20 then dragged to 50: %d, the box reads %q", w, v.s.rewards.entry[0].chance.Text())
	}
}

// A drag does not follow the selection: with Down pressed while the mouse is
// held, the next reward keeps what it had.
func TestADragDoesNotWriteIntoTheRewardSelectedMeanwhile(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.setReward(5000, 3000, 2000)
	v.s.file.chains["Cooperator"][1] = reward([3]int{20, 1, 5000}, [3]int{30, 1, 3000}, [3]int{40, 1, 2000})
	next := v.s.file.chains["Cooperator"][1]
	v.held(pointer.Press, v.barAt(0, 20))
	v.held(pointer.Move, v.barAt(0, 40))
	v.r.press(key.NameDownArrow)
	v.held(pointer.Move, v.barAt(0, 60))
	v.held(pointer.Move, v.barAt(0, 80))
	if v.s.rewards.sel[coopAt] != 1 {
		t.Fatalf("Down left reward %d selected", v.s.rewards.sel[coopAt])
	}
	if got := v.s.file.chains["Cooperator"][1]; got != next || v.s.file.lockedOf("Cooperator", 1) != (locked{}) {
		t.Errorf("the drag wrote into the next reward: %v, locks %v", weightsOf(got), v.s.file.lockedOf("Cooperator", 1))
	}
}

// Eight entries fill the minimum card without a cut row, and the grid leaves
// the item field 160 dp and the bar 64.
func TestEightEntriesFitTheMinimumCard(t *testing.T) {
	v := newRewardsPage(t, sizeMin)
	lay, g, o, dp := v.geometry()
	if g.itemW < dp(rewardsItemMin) || g.barW < dp(rewardsBarMin) {
		t.Errorf("the item field is %d px and the bar %d", g.itemW, g.barW)
	}
	v.eight()
	if end := o.Y + lay.top + lay.cardH - dp(rewardsToolsH); v.item(7).Min.Y+g.rowH/2 > end {
		t.Errorf("the eighth row is cut by the tools at %d", end)
	}
	if !v.press(v.item(7), func() bool { return v.s.dialog != nil }) {
		t.Error("the eighth row cannot be pressed")
	}
}

// The entry list starts from its top when another reward is selected. A
// read-only role of eight entries at the minimum size is the one that scrolls.
func TestEntryListScrollResetsWhenTheSelectionChanges(t *testing.T) {
	v := newRewardsPage(t, sizeMin)
	v.eight()
	v.s.file.chains["Cooperator"][1] = v.s.file.chains["Cooperator"][0]
	v.s.file.rew.Panels[coopAt].ReadOnly = "lot 5410 is not drawn by this role's seat"
	v.r.settle()
	list := &v.s.rewards.slots
	inList := v.entry(4, 0, 10).Min
	if !v.press(v.entry(4, 0, 10), func() bool { v.r.scroll(inList, 400); return list.Position.First > 0 || list.Position.Offset > 0 }) {
		t.Fatal("the entry list did not scroll")
	}
	if !v.press(v.reward(1), func() bool { return v.s.rewards.sel[coopAt] == 1 }) || list.Position.First != 0 || list.Position.Offset != 0 {
		t.Errorf("the next reward opened scrolled to %+v", list.Position)
	}
}

// Removing a reward moves the later rewards' locks up with them.
func TestRemovingARewardKeepsTheOtherRewardsLocks(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	f := v.s.file
	f.setLocked("Cooperator", 0, locked{true})
	f.setLocked("Cooperator", 1, locked{false, true})
	if !v.press(v.removeReward(), func() bool { return len(f.chains["Cooperator"]) == 1 }) {
		t.Fatal("Remove reward did nothing")
	}
	if lk := f.lockedOf("Cooperator", 0); lk != (locked{false, true}) {
		t.Errorf("the remaining reward's locks are %v", lk)
	}
	if lk := f.lockedOf("Cooperator", 1); lk != (locked{}) {
		t.Errorf("the lock stayed behind: %v", lk)
	}
}

// A read-only role's item is text, not a button: the pointer over it is not a
// click target.
func TestReadOnlyItemFieldIsNotAButton(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.s.file.rew.Panels[coopAt].ReadOnly = "lot 5410 is not drawn by this role's seat"
	v.r.settle()
	v.r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(v.item(0).Min.Add(image.Pt(v.r.px(60), 0)))})
	v.r.settle()
	if v.s.rewards.entry[0].item.Hovered() {
		t.Error("the read-only item field is a button")
	}
}
