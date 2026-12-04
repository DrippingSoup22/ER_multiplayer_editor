package ui

import (
	"image"
	"math"
	"testing"

	"gioui.org/io/key"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The Network page is driven through real presses: each helper scans a region
// of the window until the control it looks for answers, so no pixel of the
// layout is written down here.

// networkGeometry is where the page's parts sit in a rig's content area, in
// pixels, from the spec's sizes alone: the width of the tables (the left
// column), of one table and of the panel.
func networkGeometry(r *rig) (left, table, panel int, wide bool) {
	c := r.content()
	wide = c.Dx() >= r.px(1240) && c.Dy() >= r.px(700)
	panelDp := min(max(math.Round(0.273*float64(c.Dx())/float64(testScale)), 240), 352)
	panel = r.px(float32(panelDp))
	gapDp := float32(16)
	if wide {
		gapDp = 24
	}
	left = c.Dx() - r.px(gapDp) - panel
	table = left // stacked: the tables span the column, its scroll bar over their edge
	if wide {
		table = (left - r.px(16)) / 2
	}
	return left, table, panel, wide
}

// networkRowAt is a point on the label of the row of key, at the row's middle,
// found by pressing down the left edge of each column of tables until that row
// is selected.
func networkRowAt(t *testing.T, r *rig, key string) image.Point {
	t.Helper()
	s := r.s
	other := "maxBreakInTargetListCount"
	if key == other {
		other = "breakInRequestAreaCount"
	}
	c := r.content()
	_, table, _, wide := networkGeometry(r)
	xs := []int{c.Min.X + r.px(40)}
	if wide {
		xs = append(xs, c.Min.X+table+r.px(16+40))
	}
	for y := c.Min.Y + r.px(toolbarHeight+toolbarGap); y < c.Max.Y; y += r.px(4) {
		for _, x := range xs {
			s.network.selected, s.network.lastSel = other, other // without a reveal that would scroll the column
			r.click(image.Pt(x, y))
			if s.network.selected == key { // y is within a step of the row's top
				return image.Pt(x, y+r.px(rowPitch)/2-r.px(2))
			}
		}
	}
	t.Fatalf("no press reached the row of %s", key)
	return image.Point{}
}

// networkScan presses along a band of the window until done.
func networkScan(r *rig, band image.Rectangle, done func() bool) bool {
	_, ok := r.find(band, r.px(4), done)
	return ok
}

// Pressing a row selects it, and Up and Down move within its table, stopping at
// the first and last rows.
func TestNetworkRowsSelectAndArrowKeysMove(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	r.settle()
	if s.network.selected != "" {
		t.Fatalf("selected %q on load, want none", s.network.selected)
	}
	r.press(key.NameDownArrow)
	if first := netparam.FieldsOf(netparam.Invader)[0].Key; s.network.selected != first {
		t.Fatalf("Down with no selection selected %q, want %q", s.network.selected, first)
	}
	hunter := netparam.FieldsOf(netparam.Hunter)
	networkRowAt(t, r, hunter[2].Key)
	r.press(key.NameUpArrow)
	if s.network.selected != hunter[1].Key {
		t.Errorf("Up selected %q, want %q", s.network.selected, hunter[1].Key)
	}
	r.press(key.NameUpArrow)
	r.press(key.NameUpArrow)
	if s.network.selected != hunter[0].Key {
		t.Errorf("Up on the first row moved to %q", s.network.selected)
	}
	for range hunter {
		r.press(key.NameDownArrow)
	}
	if last := hunter[len(hunter)-1].Key; s.network.selected != last {
		t.Errorf("Down on the last row moved to %q, want %q", s.network.selected, last)
	}
}

// A slider drag sets the value and selects the row; a typed number sets it too;
// a number out of range is a problem until the box is left, and is never saved.
func TestNetworkSliderAndBoxEdit(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	f := s.file
	const k = "maxBreakInTargetListCount" // 1-20, vanilla 5
	row := networkRowAt(t, r, k)
	y := row.Y

	moved := false
	for x := row.X; x < row.X+r.px(500) && !moved; x += r.px(4) {
		s.network.selected = "breakInRequestAreaCount"
		r.drag(image.Pt(x, y), image.Pt(x+r.px(10), y))
		moved = f.net[k] != 5
	}
	if !moved || s.network.selected != k {
		t.Fatalf("a drag along the row left the value %v and selected %q", f.net[k], s.network.selected)
	}

	ui := s.network.fields[k]
	found := false
	for x := row.X; x < row.X+r.px(500) && !found; x += r.px(4) {
		for dy := 0; dy < r.px(rowPitch) && !found; dy += r.px(8) {
			r.click(image.Pt(x, y+dy))
			found = r.focused(&ui.edit)
		}
	}
	if !found {
		t.Fatal("no press reached the value box")
	}
	ui.edit.SetText("")
	r.typeText("9")
	if f.net[k] != 9 {
		t.Errorf("typing 9 gave %v", f.net[k])
	}
	r.typeText("9") // 99
	if f.net[k] != 9 || s.problem() == "" {
		t.Errorf("99 gave %v with the problem %q", f.net[k], s.problem())
	}
	networkRowAt(t, r, "breakInRequestAreaCount") // a press on another row takes the keyboard from the box
	if r.focused(&ui.edit) {
		t.Fatal("the box kept the keyboard")
	}
	if ui.edit.Text() != "9" || s.problem() != "" {
		t.Errorf("after leaving, the box says %q with the problem %q", ui.edit.Text(), s.problem())
	}
}

// The role's presets and All roles answer presses; a role matching no preset
// has none selected, and All roles agrees only when every role does.
func TestNetworkPresetsAndAllRoles(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	f, c := s.file, r.content()
	left, table, _, _ := networkGeometry(r)

	headerY := c.Min.Y + r.px(toolbarHeight+toolbarGap+tablePadY-headerLift)
	header := image.Rect(c.Min.X+table-r.px(300), headerY, c.Min.X+table, headerY+r.px(headerHeight))
	if !networkScan(r, header, func() bool { return presetOf(netparam.Invader, f.net) == 1 }) {
		t.Fatal("no press on the role's header chose Fast")
	}
	if presetOf(netparam.Hunter, f.net) != 0 || allPresetOf(f.net) != -1 {
		t.Error("a role's preset changed another role, or All roles does not read as mixed (no segment selected)")
	}
	toolbar := image.Rect(c.Min.X, c.Min.Y, c.Min.X+left, c.Min.Y+r.px(toolbarHeight))
	presets := toolbar
	presets.Max.X = toolbar.Min.X + r.px(400)
	if !networkScan(r, presets, func() bool { return allPresetOf(f.net) == 2 }) {
		t.Fatal("no press on the toolbar chose Aggressive for all roles")
	}
	for _, v := range netparam.Views {
		if presetOf(v, f.net) != 2 {
			t.Errorf("%v is not Aggressive", v)
		}
	}
}

// The toolbar's Vanilla, at its right end, sets the selected
// field alone back to vanilla and is disabled once that field is vanilla; a rule
// between fields shows as the panel's Error on the fields it involves only, and
// in the footer.
func TestNetworkToolbarVanillaAndErrorsInThePanel(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	f, c := s.file, r.content()
	left, _, _, _ := networkGeometry(r)
	const k, other = "maxBreakInTargetListCount", "breakInRequestIntervalTimeSec"
	if s.canResetField(fieldOf(k)) {
		t.Error("Vanilla is enabled on a field that is vanilla")
	}
	f.net[k], f.net[other] = 12, 12
	s.network.selected = k
	r.settle()
	if !s.canResetField(fieldOf(k)) {
		t.Error("Vanilla is disabled on a field that is not vanilla")
	}
	toolbar := image.Rect(c.Min.X+left-r.px(110), c.Min.Y, c.Min.X+left, c.Min.Y+r.px(toolbarHeight))
	if !networkScan(r, toolbar, func() bool { return f.net[k] == 5 }) {
		t.Fatal("Vanilla in the toolbar did not set the field to vanilla")
	}
	if f.net[other] != 12 {
		t.Errorf("Vanilla changed another field to %v", f.net[other])
	}
	if s.canResetField(fieldOf(k)) {
		t.Error("Vanilla stays enabled after the field is vanilla")
	}

	f.net["reloadSignCellCount"], f.net["reloadSignTotalCount"] = 20, 10
	r.settle()
	if s.problem() == "" {
		t.Fatal("the footer has no problem for a cell cap above the pool")
	}
	var pr *netparam.Problem
	if err := netparam.Validate(f.net, f.netWas); err != nil {
		pr, _ = err.(*netparam.Problem)
	}
	hasError := func(key string) bool {
		for _, field := range netparam.Fields {
			if field.Key == key {
				return s.networkDoc(field, pr).blocks[0].kind == blockError
			}
		}
		return false
	}
	if !hasError("reloadSignCellCount") || !hasError("reloadSignTotalCount") || hasError(k) {
		t.Error("the panel's Error is not on exactly the fields the rule involves")
	}
}

// A hidden field is never shown or selected: the table's first row is.
func TestNetworkSelectionFallsBackFromAHiddenField(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	hunterHidden := ""
	for _, f := range netparam.Fields {
		if f.Hidden && f.View == netparam.Hunter {
			hunterHidden = f.Key
		}
	}
	s.network.selected = hunterHidden
	r.settle()
	if first := netparam.FieldsOf(netparam.Hunter)[0].Key; s.network.selected != first {
		t.Errorf("selected %q, want %q", s.network.selected, first)
	}
}

// The stacked column of the compact layouts scrolls the selected row into view
// and is pressable there.
func TestNetworkStackedColumnScrollsSelectionIntoView(t *testing.T) {
	for _, dp := range []image.Point{sizeApp, sizeMin} {
		s := newState(t)
		s.page = pageNetwork
		r := newRig(s, dp)
		hunter := netparam.FieldsOf(netparam.Hunter)
		last := hunter[len(hunter)-1].Key
		s.network.selected, s.network.reveal = last, true
		r.settle()
		if s.network.stack.Position.Offset == 0 {
			t.Errorf("%v: the column did not scroll to the last Hunter row", dp)
		}
		t.Logf("%v: offset %d", dp, s.network.stack.Position.Offset)
		networkRowAt(t, r, last)
	}
}

// A row selected in the wide layout is on show after the window narrows to the
// stacked one, though nothing but the width changed.
func TestNetworkSelectionIsRevealedAfterWideToCompactSwitch(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	hunter := netparam.FieldsOf(netparam.Hunter)
	last := hunter[len(hunter)-1].Key
	s.network.selected = last
	r.settle()
	r.size = newRig(s, sizeApp).size
	r.settle()
	r.frame()
	if s.network.stack.Position.Offset == 0 {
		t.Fatal("the column stayed at the top after the switch")
	}
	networkRowAt(t, r, last)
}

// A selection that changes by any means brings its row into view.
func TestNetworkNewSelectionIsRevealed(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeApp)
	r.settle()
	hunter := netparam.FieldsOf(netparam.Hunter)
	s.network.selected = hunter[len(hunter)-1].Key
	r.settle()
	r.frame()
	if s.network.stack.Position.Offset == 0 {
		t.Fatal("the column did not follow the new selection")
	}
}

// goTo presses the sidebar row of page p (the app's window).
func goTo(t *testing.T, r *rig, p page) {
	t.Helper()
	y := navRows[p]
	if _, ok := r.find(image.Rect(40, y-10, 200, y+10), 8, func() bool { return r.s.page == p }); !ok {
		t.Fatalf("the sidebar never reached %s", pageNames[p])
	}
}

// A box holding text the file cannot take stops reporting once its page is
// left, and shows the file's value when the page returns: on Network and on
// a Rewards chance box.
func TestBadTypedTextDoesNotOutliveItsPage(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeApp)
	const k = "maxBreakInTargetListCount" // 1-20
	row := networkRowAt(t, r, k)
	ui := s.network.fields[k]
	found := false
	for x := row.X; x < row.X+r.px(500) && !found; x += r.px(4) {
		r.click(image.Pt(x, row.Y))
		found = r.focused(&ui.edit)
	}
	if !found {
		t.Fatal("no press reached the value box")
	}
	ui.edit.SetText("")
	r.typeText("99")
	if s.problem() == "" {
		t.Fatal("99 was not reported")
	}
	goTo(t, r, pageRewards)
	if msg := s.problem(); msg != "" {
		t.Errorf("after leaving Network, the footer says %q", msg)
	}
	goTo(t, r, pageNetwork)
	if shown := s.file.net[k]; ui.edit.Text() != fieldOf(k).Format(shown) {
		t.Errorf("back on Network the box says %q, the file holds %v", ui.edit.Text(), shown)
	}

	two := rewards.Slots{{Item: 190, Count: 1, Weight: 5000}, {Item: 150, Count: 1, Weight: 5000}}
	s.file.chains["Cooperator"][0], s.file.chainsWas["Cooperator"][0] = two, two
	s.rewards.role = coopAt
	goTo(t, r, pageRewards)
	page := &rewardsPage{t, s, r}
	page.typeChance(0, "150")
	if s.problem() == "" {
		t.Fatal("a chance of 150 was not reported")
	}
	goTo(t, r, pageNetwork)
	if msg := s.problem(); msg != "" {
		t.Errorf("after leaving Rewards, the footer says %q", msg)
	}
	goTo(t, r, pageRewards)
	if got := s.rewards.entry[0].chance.Text(); got != "50" {
		t.Errorf("back on Rewards the chance box says %q, want 50", got)
	}
}

// A press on the Network slider's knob keeps an off-grid file value; a press
// far from it sets a whole number.
func TestNetworkSliderNeverSnapsAnOffGridValue(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	const k = "maxBreakInTargetListCount"
	row := networkRowAt(t, r, k)
	f := s.file
	f.net[k] = 7.4
	r.settle()
	if f.net[k] != 7.4 {
		t.Fatalf("an unfocused box rewrote the file's 7.4 as %v", f.net[k])
	}
	var moved []bool
	for x := row.X; x < row.X+r.px(500); x += r.px(2) {
		f.net[k] = 7.4
		r.click(image.Pt(x, row.Y))
		moved = append(moved, f.net[k] != 7.4)
	}
	first, last := -1, -1
	for i, m := range moved {
		if m {
			last = i
			if first < 0 {
				first = i
			}
		}
	}
	held := false
	for i := first; i > -1 && i < last; i++ {
		held = held || !moved[i]
	}
	if !held {
		t.Errorf("no press on the track kept 7.4 (moved: %v)", moved)
	}
}

func fieldOf(key string) netparam.Field {
	for _, f := range netparam.Fields {
		if f.Key == key {
			return f
		}
	}
	panic("no field " + key)
}
