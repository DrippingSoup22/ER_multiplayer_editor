package ui

import (
	"image"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The Rewards tests press the real pixels of the page: they find a control by
// scanning the region where the layout's own measures put it, until the state
// they expect appears.

// The roles' places in the Rewards view (Host, Cooperator, Duelist, Bloody
// Finger, Recusant, Hunter); TestRolePlaces pins them.
const coopAt, duelistAt, bloodyAt, hunterAt = 1, 2, 3, 5

func TestRolePlaces(t *testing.T) {
	s := newState(t)
	var names []string
	for _, p := range s.file.rew.Panels {
		names = append(names, p.Name)
	}
	want := []string{"Host", "Cooperator", "Duelist", "Bloody Finger invader", "Recusant invader", "Hunter"}
	if !slices.Equal(names, want) || names[coopAt] != "Cooperator" || names[bloodyAt] != "Bloody Finger invader" || names[hunterAt] != "Hunter" {
		t.Errorf("the view lists %v", names)
	}
}

// rewardsPage is a rig on the Rewards page with the baseline open.
type rewardsPage struct {
	t *testing.T
	s *State
	r *rig
}

func newRewardsPage(t *testing.T, size image.Point) *rewardsPage {
	s := newState(t)
	s.page = pageRewards
	s.rewards.role = coopAt // the rig's tests start on a two-reward role
	r := newRig(s, size)
	r.settle()
	return &rewardsPage{t, s, r}
}

// geometry is the page's layout, its columns, the content's corner and a dp
// in pixels.
func (v *rewardsPage) geometry() (lay rewardsLayout, g entryGrid, origin image.Point, dp func(int) int) {
	gtx := v.r.context(new(op.Ops))
	gtx.Constraints = layout.Exact(v.r.content().Size())
	lay = newRewardsLayout(gtx)
	g = newEntryGrid(gtx, lay.editW-2*gtx.Dp(rewardsPadX), lay.cardH)
	return lay, g, v.r.content().Min, func(n int) int { return gtx.Dp(unitDp(n)) }
}

// at is the one-pixel-high region from x0 to x0+w dp-less pixels at y.
func at1(x0, w, y int) image.Rectangle { return image.Rect(x0, y, x0+w, y+1) }

// entry is the region of a column of entry row i: x and w are pixels from the
// editor's inner left edge.
func (v *rewardsPage) entry(i, x, w int) image.Rectangle {
	lay, g, o, dp := v.geometry()
	y := o.Y + lay.top + dp(rewardsPadY+rewardsHeadH+rewardsColH) + i*g.rowH + g.rowH/2
	return at1(o.X+lay.editX+dp(rewardsPadX)+x, w, y)
}

func (v *rewardsPage) item(i int) image.Rectangle {
	_, g, _, _ := v.geometry()
	return v.entry(i, 0, g.itemW)
}

// dec, count and inc are the three parts of a count stepper.
func (v *rewardsPage) dec(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.stepX, dp(24))
}
func (v *rewardsPage) inc(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.stepX+dp(72), dp(24))
}
func (v *rewardsPage) countBox(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.stepX+dp(28), dp(40))
}
func (v *rewardsPage) chance(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.boxX, dp(rewardsBox))
}
func (v *rewardsPage) bar(i int) image.Rectangle {
	_, g, _, _ := v.geometry()
	return v.entry(i, g.barX, g.barW)
}
func (v *rewardsPage) lock(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.lockX, dp(24))
}
func (v *rewardsPage) removeEntry(i int) image.Rectangle {
	_, g, _, dp := v.geometry()
	return v.entry(i, g.removeX, dp(24))
}

// tool is the middle of the editor's tool button i: Equal, Random, Auto-correct.
func (v *rewardsPage) tool(i int) image.Rectangle {
	lay, _, o, dp := v.geometry()
	gtx := v.r.context(new(op.Ops))
	x := o.X + lay.editX + dp(rewardsPadX)
	for n, name := range []string{"Equal", "Random", "Auto-correct"} {
		w := textWidth(gtx, v.s.th, 15, name) + dp(32)
		if n == i {
			return at1(x+w/2, 1, o.Y+lay.top+lay.cardH-dp(rewardsToolsH/2))
		}
		x += w + dp(8)
	}
	return image.Rectangle{}
}

// removeReward is the Remove button in the editor's header.
func (v *rewardsPage) removeReward() image.Rectangle {
	lay, _, o, dp := v.geometry()
	w := textWidth(v.r.context(new(op.Ops)), v.s.th, 15, "Remove reward") + dp(32)
	return at1(o.X+lay.editX+lay.editW-dp(rewardsPadX)-w/2, 1, o.Y+lay.top+dp(rewardsPadY+rewardsHeadH/2))
}

// roleVanilla is the role's Vanilla button, at the right end of the role row.
func (v *rewardsPage) roleVanilla() image.Rectangle {
	lay, _, o, dp := v.geometry()
	return at1(o.X+lay.w-dp(70), dp(60), o.Y+dp(rewardsRoleH/2))
}

// roles is the role row without the Vanilla button.
func (v *rewardsPage) roles() image.Rectangle {
	lay, _, o, dp := v.geometry()
	return at1(o.X, lay.w-dp(100), o.Y+dp(rewardsRoleH/2))
}

// reward is the slot list's row i: a reward, or, with i the number of rewards,
// its Add reward row.
func (v *rewardsPage) reward(i int) image.Rectangle {
	lay, _, o, dp := v.geometry()
	head := dp(rewardsPadY + rewardsHeadH + rewardsColH)
	pitch := float64(lay.cardH-head-dp(rewardsPadY)) / rewards.MaxRewards
	return at1(o.X+dp(rewardsPadX+4), dp(120), o.Y+lay.top+head+int((float64(i)+0.5)*pitch))
}

func (v *rewardsPage) rewardCount() int {
	return v.s.rewardCount(v.s.file.rew.Panels[v.s.rewards.role])
}

// press presses the region until done holds.
func (v *rewardsPage) press(region image.Rectangle, done func() bool) bool {
	_, ok := v.r.find(region, 3, done)
	return ok
}

// pressNothing presses the region and says whether anything at all changed:
// the chains, the dialog or the keyboard.
func (v *rewardsPage) pressNothing(region image.Rectangle) bool {
	f, r := v.s.file, v.r
	before := f.snapshot()
	focusBefore := r.focused(&v.s.rewards.entry[0].chance) || r.focused(&v.s.rewards.entry[0].count)
	changed := func() bool {
		return !before.same(f.snapshot()) || v.s.dialog != nil || focusBefore != (r.focused(&v.s.rewards.entry[0].chance) || r.focused(&v.s.rewards.entry[0].count))
	}
	return !v.press(region, changed)
}

func (v *rewardsPage) chain() []rewards.Slots {
	return v.s.file.chains[v.s.file.rew.Panels[v.s.rewards.role].Name]
}

func (v *rewardsPage) selected() rewards.Slots { return v.chain()[v.s.rewards.sel[v.s.rewards.role]] }

// setReward gives the selected reward of the Cooperator these weights, as the
// file's own too (so nothing counts as a change).
func (v *rewardsPage) setReward(weights ...int) {
	var slots rewards.Slots
	for k, w := range weights {
		e := rewards.Catalog()[k]
		slots[k] = rewards.Slot{Item: e.ID, Weapon: e.Weapon, Count: 1, Weight: w}
	}
	f := v.s.file
	f.chains["Cooperator"][0], f.chainsWas["Cooperator"][0] = slots, slots
	v.r.settle()
}

// typeInto presses a box until it has the keyboard, replaces its text and
// presses Enter.
func (v *rewardsPage) typeInto(region image.Rectangle, ed interface{ SetText(string) }, tag any, text string) {
	v.t.Helper()
	if !v.press(region, func() bool { return v.r.focused(tag) }) {
		v.t.Fatal("the box took no focus")
	}
	ed.SetText("")
	v.r.typeText(text)
}

func (v *rewardsPage) typeChance(i int, text string) {
	ui := &v.s.rewards.entry[i]
	v.typeInto(v.chance(i), &ui.chance, &ui.chance, text)
}

// pickByTyping answers the open picker with the first item matching text.
func (v *rewardsPage) pickByTyping(text string) {
	v.t.Helper()
	if v.s.dialog == nil {
		v.t.Fatal("no picker is open")
	}
	v.r.settle()
	v.r.typeText(text)
	v.r.press(key.NameReturn)
	if v.s.dialog != nil {
		v.t.Fatal("Enter left the picker open")
	}
}

// Typing a chance sets that entry alone and locks it; Enter keeps the keyboard
// in the box; a total that is off is reported.
func TestTypingAChanceLocksItAndTheOthersTakeTheRest(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		f := v.s.file
		v.setReward(3334, 3333, 3333)
		v.typeChance(0, "40")
		v.r.press(key.NameReturn)
		if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{4000, 3333, 3333}) {
			t.Fatalf("%v: typing 40 left %v", size, w)
		}
		if lk := f.lockedOf("Cooperator", 0); lk != (locked{true}) {
			t.Errorf("locks %v", lk)
		}
		if !v.r.focused(&v.s.rewards.entry[0].chance) {
			t.Error("Enter took the keyboard out of the box")
		}
		if !strings.Contains(v.s.problem(), "add up to 106.66%") {
			t.Errorf("an off total is not reported: %q", v.s.problem())
		}
		v.typeChance(1, "50")
		v.r.press(key.NameReturn)
		if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{4000, 5000, 3333}) {
			t.Errorf("then typing 50 left %v", w)
		}
		// The lock toggles with a press; the others keep their values.
		if !v.press(v.lock(0), func() bool { return f.lockedOf("Cooperator", 0)[0] == false }) {
			t.Error("the lock did not unlock")
		}
		// Typing something that is no chance changes nothing, and leaving restores it.
		before := slices.Clone(weightsOf(v.selected()))
		v.typeChance(2, "150")
		v.r.press(key.NameReturn)
		if !slices.Equal(weightsOf(v.selected()), before) || v.s.rewards.problem() == "" {
			t.Errorf("a typed 150: %v, problem %q", weightsOf(v.selected()), v.s.rewards.problem())
		}
		if !v.press(v.item(0), func() bool { return v.s.dialog != nil }) {
			t.Fatal("the item field opened no picker")
		}
		if v.s.rewards.problem() != "" || v.s.rewards.entry[2].chance.Text() != "33.33" {
			t.Errorf("leaving the box left %q, %q", v.s.rewards.problem(), v.s.rewards.entry[2].chance.Text())
		}
	}
}

// Equal, Random and Auto-correct work through their buttons, on a mix of locked
// and unlocked entries; Auto-correct is off while the total is exact.
func TestEqualRandomAndAutoCorrectButtons(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	f := v.s.file
	v.setReward(5000, 3000, 2000)
	f.setLocked("Cooperator", 0, locked{true})
	if v.pressNothing(v.tool(2)) == false {
		t.Error("Auto-correct did something on an exact total")
	}
	if !v.press(v.tool(0), func() bool { return slices.Equal(weightsOf(v.selected())[:3], []int{5000, 2500, 2500}) }) {
		t.Errorf("Equal beside a lock: %v", weightsOf(v.selected()))
	}
	was, drawn := randomBelow, 0
	randomBelow = func(int) int { drawn++; return drawn * 300 }
	t.Cleanup(func() { randomBelow = was })
	if !v.press(v.tool(1), func() bool { return weightsOf(v.selected())[1] != weightsOf(v.selected())[2] }) {
		t.Fatalf("Random beside a lock: %v", weightsOf(v.selected()))
	}
	if w := weightsOf(v.selected()); w[0] != 5000 || chanceSum(v.selected()) != chanceTotal {
		t.Errorf("Random beside a lock: %v", w)
	}
	f.chains["Cooperator"][0][0].Weight = 6000 // an off total of 110%
	if !v.press(v.tool(2), func() bool { return chanceSum(v.selected()) == chanceTotal }) {
		t.Fatalf("Auto-correct left %v", weightsOf(v.selected()))
	}
	if w := weightsOf(v.selected()); w[0] != 6000 {
		t.Errorf("Auto-correct moved the locked entry: %v", w)
	}
}

// A reward whose chances do not add up is a live problem that names it, refuses
// the save and turns the sidebar's dot red; Auto-correct clears it.
func TestAnOffTotalBlocksTheSaveAndNamesTheReward(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	s, f := v.s, v.s.file
	f.chains["Cooperator"][1] = rewards.Slots{{Item: 190, Count: 1, Weight: 6000}, {Item: 150, Count: 1, Weight: 4450}}
	v.r.settle()
	const want = "Cooperator, Reward 2: the chances add up to 104.5%."
	if got := s.problem(); got != want {
		t.Fatalf("problem %q, want %q", got, want)
	}
	if s.pageMark(pageRewards) != markError {
		t.Error("the sidebar's dot is not red")
	}
	if _, err := f.models(); err == nil {
		t.Error("the models accepted an off total")
	}
	s.askSave()
	if s.dialog != nil {
		t.Error("the save dialog opened")
	}
	// Another role's name colour: the segment shows the error ink; select reward 2 to fix it.
	if !v.press(v.reward(1), func() bool { return s.rewards.sel[coopAt] == 1 }) {
		t.Fatal("the second reward was not selected")
	}
	if !v.press(v.tool(2), func() bool { return s.problem() == "" }) {
		t.Fatalf("Auto-correct left %v", weightsOf(v.selected()))
	}
	if s.askSave(); s.dialog == nil {
		t.Error("the fixed rewards cannot be saved")
	}
}

// Rewards are added up to 9 and removed down to 0, wide and compact.
func TestAddAndRemoveRewardsFromTwoToNineAndDownToNone(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s, f := v.s, v.s.file
		for n := 2; n < rewards.MaxRewards; n++ {
			if !v.press(v.reward(n), func() bool { return s.dialog != nil }) {
				t.Fatalf("%v: Add reward at %d rewards opened no picker", size, n)
			}
			v.pickByTyping("rune")
			if got := f.chains["Cooperator"]; len(got) != n+1 || s.rewards.sel[coopAt] != n || got[n][0].Weight != chanceTotal || len(entries(got[n])) != 1 {
				t.Fatalf("%v: after adding reward %d: %d rewards, selected %d", size, n+1, len(got), s.rewards.sel[coopAt])
			}
		}
		for n := rewards.MaxRewards; n > 0; n-- {
			if !v.press(v.removeReward(), func() bool { return len(f.chains["Cooperator"]) == n-1 }) {
				t.Fatalf("%v: Remove at %d rewards did nothing", size, n)
			}
		}
		if f.chains["Cooperator"] == nil || len(f.chains["Cooperator"]) != 0 || s.rewards.sel[coopAt] != 0 {
			t.Errorf("%v: %d rewards left", size, len(f.chains["Cooperator"]))
		}
		if !v.press(v.reward(0), func() bool { return s.dialog != nil }) {
			t.Errorf("%v: no Add reward on an empty role", size)
		}
		s.dialog = nil
		// the summary says the count and no more
		lines := map[string]change{}
		for _, c := range f.summarize().Changes {
			lines[c.name] = c
		}
		if c := lines["Cooperator"]; c.was != "2 rewards" || c.now != "0 rewards" || len(lines) != 1 {
			t.Errorf("%v: summary lines %+v", size, lines)
		}
	}
}

// Entries are added up to 8 and removed down to one, which is certain at 100%
// with no lock and no x.
func TestAddAndRemoveEntriesUpToEightAndDownToOne(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s, f := v.s, v.s.file
		for n := 1; n < rewards.SlotCount; n++ {
			if !v.press(v.item(n), func() bool { return s.dialog != nil }) {
				t.Fatalf("%v: Add item at %d entries opened no picker", size, n)
			}
			v.pickByTyping("rune")
			if got := f.chains["Cooperator"][0]; len(entries(got)) != n+1 || chanceSum(got) != chanceTotal {
				t.Fatalf("%v: after adding entry %d: %v", size, n+1, weightsOf(got))
			}
		}
		if got := f.chains["Cooperator"][0]; len(entries(got)) != 8 || chanceSum(got) != chanceTotal {
			t.Fatalf("%v: %v", size, weightsOf(got))
		}
		for n := rewards.SlotCount; n > 1; n-- {
			if !v.press(v.removeEntry(n-1), func() bool { return len(entries(f.chains["Cooperator"][0])) == n-1 }) {
				t.Fatalf("%v: the x of entry %d did nothing", size, n)
			}
		}
		lone := f.chains["Cooperator"][0]
		if idx := entries(lone); len(idx) != 1 || lone[idx[0]].Weight != chanceTotal || f.lockedOf("Cooperator", 0) != (locked{}) {
			t.Errorf("%v: a lone entry %v, locks %v", size, weightsOf(lone), f.lockedOf("Cooperator", 0))
		}
		if !v.pressNothing(v.lock(0)) || !v.pressNothing(v.removeEntry(0)) {
			t.Errorf("%v: a lone entry has a lock or an x", size)
		}
	}
}

// Vanilla on a role, and Reset to vanilla, bring the number of rewards and every
// entry back; the model removes the rows the editor inserted.
func TestRoleVanillaAndResetRestoreTheRewards(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s, f := v.s, v.s.file
		if v.pressNothing(v.roleVanilla()) == false {
			t.Errorf("%v: Vanilla did something at vanilla", size)
		}
		f.chains["Cooperator"] = append(f.chains["Cooperator"], rewards.Slots{{Item: 190, Count: 4, Weight: chanceTotal}})
		f.chains["Cooperator"][0][0].Count = 5
		s.rewards.sel[coopAt] = 2
		f.setLocked("Cooperator", 0, locked{true})
		v.r.settle()
		if !v.press(v.roleVanilla(), func() bool { return f.atVanilla("Cooperator") }) {
			t.Fatalf("%v: Vanilla left %d rewards", size, len(f.chains["Cooperator"]))
		}
		if s.rewards.sel[coopAt] != 0 || len(f.locks) != 0 || f.changed(pageRewards) {
			t.Errorf("%v: selection %d, locks %v", size, s.rewards.sel[coopAt], f.locks)
		}
	}
	f := openBaseline(t)
	f.chains["Duelist"] = nil
	f.chains["Hunter"] = append(f.chains["Hunter"], f.chains["Hunter"]...)
	f.chains["Recusant invader"] = f.chains["Recusant invader"][:1]
	f.setLocked("Hunter", 0, locked{true})
	f.resetToVanilla()
	for role, n := range map[string]int{"Cooperator": 2, "Bloody Finger invader": 2, "Recusant invader": 2, "Hunter": 2, "Duelist": 1} {
		if len(f.chains[role]) != n {
			t.Errorf("Reset left %d rewards for %s, want %d", len(f.chains[role]), role, n)
		}
	}
	if f.anyChange() || len(f.locks) != 0 {
		t.Errorf("Reset left changes or locks: %v", f.locks)
	}
}

// The save writes the chains: through the real Save.Write into a temp dir, and
// reopened they read as staged. Only the roles that changed are written.
func TestTheSaveWritesTheRewardChains(t *testing.T) {
	f := openBaseline(t)
	f.chains["Cooperator"] = append(f.chains["Cooperator"],
		rewards.Slots{{Item: 190, Count: 3, Weight: 4000}, {Item: 150, Count: 1, Weight: 3500}, {Weight: 2500}})
	f.chains["Cooperator"][0][0].Count = 2
	f.chains["Duelist"] = nil // the vanilla reward turns off: Nothing in the file
	f.chains["Hunter"] = append(f.chains["Hunter"], rewards.Slots{{Item: 150, Count: 1, Weight: chanceTotal}}, rewards.Slots{{Item: 190, Count: 2, Weight: chanceTotal}})
	if want := f.rewardsToWrite(); len(want) != 3 || want["Recusant invader"] != nil || want["Bloody Finger invader"] != nil {
		t.Fatalf("roles to write: %v", want)
	}
	models, err := f.models()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.dat")
	if err := f.save.Write(out, models); err != nil {
		t.Fatal(err)
	}
	g, err := openFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if g.rewErr != nil || !chainsEqual(g.chains, f.chains) {
		t.Errorf("reopened %v (%v), staged %v", g.chains, g.rewErr, f.chains)
	}
	for _, p := range g.rew.Panels {
		if p.ReadOnly != "" {
			t.Errorf("%s reads back read-only: %s", p.Name, p.ReadOnly)
		}
	}
	// A save without a reward change holds no rewards edit.
	if want := openBaselineWant(t); len(want) != 0 {
		t.Errorf("an untouched file writes %v", want)
	}
}

func openBaselineWant(t *testing.T) map[string][]rewards.Slots {
	return openBaseline(t).rewardsToWrite()
}

// A read-only role shows its rewards and takes no edit.
func TestReadOnlyRoleTakesNoEdit(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s, f := v.s, v.s.file
		s.file.rew.Panels[coopAt].ReadOnly = "lot 5410 is not drawn by this role's seat"
		v.r.settle()
		for name, region := range map[string]image.Rectangle{
			"dec": v.dec(0), "inc": v.inc(0), "count": v.countBox(0), "item": v.item(0), "lock": v.lock(0), "x": v.removeEntry(0),
			"chance": v.chance(0), "add item": v.item(2), "equal": v.tool(0), "auto": v.tool(2), "remove": v.removeReward(),
			"add reward": v.reward(2), "vanilla": v.roleVanilla(),
		} {
			f.chains["Cooperator"][0][0].Count = 2 // a change for Vanilla to undo, and for Auto-correct to find
			f.chains["Cooperator"][0][0].Weight = 4000
			if !v.pressNothing(region) {
				t.Errorf("%v: a press on the %s of a read-only role did something", size, name)
			}
		}
	}
}

// Esc in a box restores it and drops the keyboard without asking to quit; Up
// and Down walk the rewards when no box has the keyboard; a dialog takes the
// keyboard from a box.
func TestKeyboardBasics(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	s, r, f := v.s, v.r, v.s.file
	ui := &s.rewards.entry[0]
	v.setReward(5000, 5000)
	v.typeChance(0, "30")
	r.press(key.NameEscape)
	if r.focused(&ui.chance) || s.dialog != nil || ui.chance.Text() != "50" || weightsOf(f.chains["Cooperator"][0])[0] != 5000 {
		t.Errorf("Esc in a box: focused %v, dialog %v, text %q, %v", r.focused(&ui.chance), s.dialog != nil, ui.chance.Text(), weightsOf(f.chains["Cooperator"][0]))
	}
	r.press(key.NameDownArrow)
	if s.rewards.sel[coopAt] != 1 {
		t.Errorf("Down selected reward %d", s.rewards.sel[coopAt]+1)
	}
	r.press(key.NameDownArrow)
	if s.rewards.sel[coopAt] != 1 {
		t.Errorf("Down past the last reward selected %d", s.rewards.sel[coopAt]+1)
	}
	r.press(key.NameUpArrow)
	if s.rewards.sel[coopAt] != 0 {
		t.Errorf("Up selected reward %d", s.rewards.sel[coopAt]+1)
	}
	r.press(key.NameEscape)
	if s.dialog == nil {
		t.Error("Esc without a box did not ask to quit")
	}
	s.dialog = nil
	v.typeChance(0, "30")
	s.askQuit()
	r.settle()
	if r.focused(&ui.chance) {
		t.Error("a box kept the keyboard under a dialog")
	}
}

// The count box takes typing, and Up and Down in it step by one.
func TestCountBoxTypingAndArrows(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	ui := &v.s.rewards.entry[0]
	most := v.s.file.rew.MaxCount(v.selected()[0].Key())
	v.typeInto(v.countBox(0), &ui.count, &ui.count, "3")
	v.r.press(key.NameReturn)
	if v.selected()[0].Count != 3 {
		t.Fatalf("typing 3 left %d", v.selected()[0].Count)
	}
	v.r.press(key.NameUpArrow)
	if v.selected()[0].Count != 4 || ui.count.Text() != "4" {
		t.Errorf("Up in the box: %d, %q", v.selected()[0].Count, ui.count.Text())
	}
	v.r.press(key.NameDownArrow)
	v.r.press(key.NameDownArrow)
	if v.selected()[0].Count != 2 {
		t.Errorf("Down twice: %d", v.selected()[0].Count)
	}
	v.typeInto(v.countBox(0), &ui.count, &ui.count, "9999")
	v.r.press(key.NameReturn)
	if v.selected()[0].Count != 2 || v.s.rewards.problem() == "" || most >= 9999 {
		t.Errorf("a typed count past the most (%d): %d, problem %q", most, v.selected()[0].Count, v.s.rewards.problem())
	}
	if !v.press(v.inc(0), func() bool { return v.selected()[0].Count == 3 }) {
		t.Error("+ did nothing")
	}
	if !v.press(v.dec(0), func() bool { return v.selected()[0].Count == 2 }) {
		t.Error("- did nothing")
	}
}

// The picker takes a search, Enter picks the first match, and Esc closes it
// without a change.
func TestPickerSearchAndEsc(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	s, f := v.s, v.s.file
	two := rewards.Slots{{Item: 190, Count: 1, Weight: 5000}, {Item: 150, Count: 1, Weight: 5000}}
	v.setReward(5000, 5000)
	f.chains["Cooperator"][0], f.chainsWas["Cooperator"][0] = two, two
	if !v.press(v.item(1), func() bool { return s.dialog != nil }) {
		t.Fatal("the item field opened no picker")
	}
	v.pickByTyping("rune")
	catalog := rewards.Catalog()
	if want := catalog[filtered(catalog, "rune", "")[0]]; f.chains["Cooperator"][0][1].Item != want.ID || f.chains["Cooperator"][0][1].Weight != 5000 {
		t.Errorf("Enter picked %+v, want %v", f.chains["Cooperator"][0][1], want)
	}
	s.openPicker(pickTarget{role: "Cooperator", slot: 0})
	v.r.settle()
	v.r.press(key.NameEscape)
	if s.dialog != nil || f.chains["Cooperator"][0][0].Item != 190 {
		t.Error("Esc left the picker open or changed the item")
	}
	// Enter on an empty search picks nothing.
	s.openPicker(pickTarget{role: "Cooperator", slot: 0})
	v.r.settle()
	v.r.press(key.NameReturn)
	if s.dialog == nil {
		t.Error("Enter on an empty search closed the picker")
	}
}

// The picker lists its groups alphabetically (the user, 2026-12-04), arrows and
// bolts first; picking one into an entry makes it a weapon item with its own
// icon, its count held to its own cap (a great arrow 30), and picking a goods
// back clears that.
func TestPickerArrowsAndBolts(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	s, f := v.s, v.s.file
	if !slices.IsSorted(s.picker.groups) || len(s.picker.groups) != 11 || s.picker.groups[0] != "Arrows and bolts" {
		t.Errorf("the picker lists %v", s.picker.groups)
	}
	v.setReward(5000, 5000)
	f.chains["Cooperator"][0][1].Count = 50
	greatArrow, runeArc := rewards.Key{ID: 51000000, Weapon: true}, rewards.Key{ID: 190}
	s.applyPick(pickTarget{role: "Cooperator", slot: 1}, greatArrow)
	got := f.chains["Cooperator"][0][1]
	if got.Key() != greatArrow || got.Count != 30 || got.Weight != 5000 || slotName(got.Key()) != "Great Arrow" || iconOp(got.Key()) == nil {
		t.Errorf("the great arrow entry is %+v, %q", got, slotName(got.Key()))
	}
	if text := rewardText(f.chains["Cooperator"][0]); !strings.Contains(text, "Great Arrow x30") {
		t.Errorf("the summary reads %q", text)
	}
	if !f.rewardChanged("Cooperator", 0) {
		t.Error("an arrow replacing a goods is no change")
	}
	// An arrow's count box and + work up to its own cap, 99.
	s.applyPick(pickTarget{role: "Cooperator", slot: 1}, rewards.Key{ID: 50000000, Weapon: true})
	v.r.settle()
	ui := &s.rewards.entry[1]
	v.typeInto(v.countBox(1), &ui.count, &ui.count, "50")
	v.r.press(key.NameReturn)
	if v.selected()[1].Count != 50 || s.rewards.problem() != "" {
		t.Errorf("typing 50 into an arrow's count left %d, problem %q", v.selected()[1].Count, s.rewards.problem())
	}
	if !v.press(v.inc(1), func() bool { return v.selected()[1].Count == 51 }) {
		t.Error("+ on an arrow did nothing")
	}
	s.applyPick(pickTarget{role: "Cooperator", slot: 1}, runeArc)
	if got := f.chains["Cooperator"][0][1]; got.Key() != runeArc {
		t.Errorf("a goods picked over an arrow is %+v", got)
	}
}

// The picker offers items only: the first row under the search is the
// catalog's first item, and there is no Nothing to pick.
func TestPickerHasNoNothing(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	s, f := v.s, v.s.file
	catalog := rewards.Catalog()
	added := len(f.chains["Cooperator"])
	s.openPicker(pickTarget{role: "Cooperator", reward: added, kind: pickAddReward})
	v.r.settle()
	at := image.Pt(v.r.size.X/2+v.r.px(100), 0)
	for at.Y = v.r.size.Y/2 - v.r.px(300); at.Y < v.r.size.Y/2 && s.dialog != nil; at.Y += 2 {
		v.r.click(at)
	}
	if s.dialog != nil || len(f.chains["Cooperator"]) != added+1 || f.chains["Cooperator"][added][0].Key() != catalog[0].Key() {
		t.Errorf("the first row did not pick the catalog's first item, %d", catalog[0].ID)
	}
}

// An entry that reads Nothing in the file still shows as Nothing and can be
// replaced by an item.
func TestAFileNothingEntryShowsAndCanBeReplaced(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	s, f := v.s, v.s.file
	v.setReward(5000, 5000)
	f.chains["Cooperator"][0][1] = rewards.Slot{Weight: 5000}
	f.chainsWas["Cooperator"][0] = f.chains["Cooperator"][0]
	v.r.settle()
	if slotName(rewards.Key{}) != "Nothing" {
		t.Fatalf("a Nothing entry reads %q", slotName(rewards.Key{}))
	}
	if !v.press(v.item(1), func() bool { return s.dialog != nil }) {
		t.Fatal("the Nothing entry's item field opened no picker")
	}
	v.pickByTyping("rune")
	if got := f.chains["Cooperator"][0][1]; got.Item == 0 || got.Count < 1 || got.Weight != 5000 {
		t.Errorf("the Nothing entry became %+v", got)
	}
}

// The typed text of a box is reported while it has the keyboard, never when the
// page is left.
func TestTypedBadChanceReportsAndClears(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	s := v.s
	v.setReward(5000, 5000)
	const want = "Cooperator, Reward 1: a chance is 0.01 to 100."
	v.typeChance(0, "150")
	if got := s.problem(); got != want {
		t.Fatalf("problem %q, want %q", got, want)
	}
	v.typeChance(0, "40")
	if got := s.rewards.problem(); got != "" {
		t.Errorf("a fixed box still says %q", got)
	}
	v.typeChance(0, "150")
	if !v.press(v.chance(1), func() bool { return v.r.focused(&s.rewards.entry[1].chance) }) {
		t.Fatal("the other box took no focus")
	}
	if got := s.rewards.problem(); got != "" {
		t.Errorf("a blurred box still says %q", got)
	}
}

// The role row picks the role; each keeps its own selected reward.
func TestRoleRowPicksTheRoleAndKeepsItsReward(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s := v.s
		if !v.press(v.reward(1), func() bool { return s.rewards.sel[coopAt] == 1 }) {
			t.Fatalf("%v: the second reward was not selected", size)
		}
		for _, i := range []int{0, 3, 4, 5, duelistAt} { // every other role, ending on the Duelist
			if !v.press(v.roles(), func() bool { return s.rewards.role == i }) {
				t.Fatalf("%v: the role row never reached role %d", size, i)
			}
		}
		if got := len(v.chain()); got != 1 || v.selected()[0].Item != 150 { // the Duelist
			t.Errorf("%v: the Duelist shows %d rewards, %v", size, got, v.selected()[0])
		}
		if !v.press(v.roles(), func() bool { return s.rewards.role == coopAt }) || s.rewards.sel[coopAt] != 1 {
			t.Errorf("%v: the Cooperator forgot its selected reward (%d)", size, s.rewards.sel[coopAt])
		}
	}
}

// barAt is where the bar of entry i reads pct percent, in the bar's cell.
func (v *rewardsPage) barAt(i int, pct float64) image.Point {
	r := v.bar(i)
	x := int(math.Round(pct / 100 * float64(r.Dx())))
	for px := range r.Dx() + 1 { // a narrow bar has no pixel for every percent: take the one that rounds to it
		if got := math.Round(float64(float32(px)/float32(r.Dx())) * 100); got == math.Round(pct) {
			x = px
			break
		}
	}
	return image.Pt(r.Min.X+x, r.Min.Y)
}

// The slot list has nine rows at every size: the rewards, then Add reward, then
// rows that do nothing; it and the editor are as tall as the content allows, up
// to the editor of eight entries.
func TestSlotListHasNineRowsAndOnlyTheNextAddsAReward(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		s := v.s
		lay, _, _, dp := v.geometry()
		if want := min(v.r.content().Dy()-dp(rewardsTop), dp(rewardsCardH)); lay.cardH != want {
			t.Errorf("%v: the cards are %d px high, want %d", size, lay.cardH, want)
		}
		if lay.slotW < dp(rewardsSlotMin) || lay.editW < dp(rewardsEditMin) {
			t.Errorf("%v: the slot list is %d px wide and the editor %d", size, lay.slotW, lay.editW)
		}
		if !v.press(v.reward(1), func() bool { return s.rewards.sel[coopAt] == 1 }) {
			t.Fatalf("%v: the second reward was not selected", size)
		}
		for i := 3; i < rewards.MaxRewards; i++ {
			if !v.pressNothing(v.reward(i)) {
				t.Errorf("%v: slot %d, past Add reward, did something", size, i+1)
			}
		}
		if !v.press(v.reward(2), func() bool { return s.dialog != nil }) {
			t.Errorf("%v: slot 3 did not offer a reward", size)
		}
	}
}

// A drag on an entry's bar sets that entry alone, to the pointer's whole
// percent, and locks it; a press alone, or a drag that ends on the percent it
// began on, changes nothing.
func TestDraggingABarSetsOnlyThatEntry(t *testing.T) {
	for _, size := range allSizes {
		v := newRewardsPage(t, size)
		f := v.s.file
		v.setReward(3334, 3333, 3333)
		if !v.pressNothing(v.bar(0)) {
			t.Errorf("%v: a press on a bar changed something", size)
		}
		v.r.drag(v.barAt(0, 20), v.barAt(0, 60.3))
		if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{6000, 3333, 3333}) {
			t.Fatalf("%v: dragging to 60.3%% left %v", size, w)
		}
		if lk := f.lockedOf("Cooperator", 0); lk != (locked{true}) {
			t.Errorf("%v: locks %v", size, lk)
		}
		v.setReward(4000, 3000, 3000)
		f.setLocked("Cooperator", 0, locked{})
		v.r.drag(v.barAt(1, 10), v.barAt(1, 30)) // ends on the 30% step it began on
		if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{4000, 3000, 3000}) || f.lockedOf("Cooperator", 0) != (locked{}) {
			t.Errorf("%v: a drag back to its own step left %v, locks %v", size, w, f.lockedOf("Cooperator", 0))
		}
		v.r.drag(v.barAt(2, 50), v.barAt(2, -30)) // past the left end: 1%
		if w := weightsOf(v.selected())[:3]; w[2] != 100 {
			t.Errorf("%v: dragging past the end left %v", size, w)
		}
	}
}

// A drag does nothing in a read-only role, while saving, or on a lone entry.
func TestBarsDoNotDragWhereNothingMayChange(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	s, f := v.s, v.s.file
	v.setReward(5000, 5000)
	drag := func(what string) {
		before := f.snapshot()
		v.r.drag(v.barAt(0, 10), v.barAt(0, 80))
		if !before.same(f.snapshot()) {
			t.Errorf("a drag changed the rewards %s", what)
		}
	}
	s.busy = true
	v.r.settle()
	drag("while saving")
	s.busy = false
	f.rew.Panels[coopAt].ReadOnly = "lot 5410 is not drawn by this role's seat"
	v.r.settle()
	drag("of a read-only role")
	f.rew.Panels[coopAt].ReadOnly = ""
	v.setReward(10000)
	drag("on a lone entry")
}

// A drag that begins while a box holds typed text commits the text first, and
// the box then shows the dragged value.
func TestDragCommitsTypedTextAndTheBoxShowsTheDraggedValue(t *testing.T) {
	v := newRewardsPage(t, sizeFull)
	v.setReward(3334, 3333, 3333)
	v.typeChance(1, "20")
	v.r.drag(v.barAt(0, 10), v.barAt(0, 50))
	if w := weightsOf(v.selected())[:3]; !slices.Equal(w, []int{5000, 2000, 3333}) {
		t.Fatalf("typed 20 then dragged to 50: %v", w)
	}
	if ui := &v.s.rewards.entry; ui[0].chance.Text() != "50" || ui[1].chance.Text() != "20" || v.r.focused(&ui[1].chance) {
		t.Errorf("the boxes read %q and %q", ui[0].chance.Text(), ui[1].chance.Text())
	}
}
