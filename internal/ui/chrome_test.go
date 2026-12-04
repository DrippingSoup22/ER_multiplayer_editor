package ui

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"gioui.org/io/key"
)

// A button that draws but is never read has shipped once, so the click tests
// press the real pixels of the window: they scan a region with presses until
// the state they expect appears. The views' tests use the app's window
// (1180 x 760 dp at 125%, 1475 x 950 px), where a page's controls sit where
// each file says.

// navRows are the centres of the sidebar's rows in that window, in pixels.
var navRows = map[page]int{pageGameplay: 110, pageNetwork: 160, pageRewards: 210, pageSettings: 915}

// The sidebar reaches every page.
func TestSidebarReachesEveryPage(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	for _, p := range []page{pageNetwork, pageGameplay, pageRewards, pageSettings} {
		s.page = pageSettings
		if p == pageSettings {
			s.page = pageNetwork
		}
		y := navRows[p]
		region := image.Rect(40, y-10, 200, y+10)
		done := func() bool { return s.page == p }
		if _, ok := r.find(region, 8, done); !ok {
			t.Errorf("the sidebar never reached %s", pageNames[p])
		}
	}
}

// Discard asks first, names what it throws away, and does so only when told.
func TestDiscardAsksBeforeDroppingChanges(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	stageEdits(s)
	n := len(s.file.summarize().Changes)
	if _, ok := r.find(r.footer(), 8, func() bool { return s.dialog != nil && strings.HasPrefix(s.dialog.title, "Discard") }); !ok {
		t.Fatal("Discard did not ask")
	}
	if want := fmt.Sprintf("Discard %d %s?", n, plural(n, "change", "changes")); s.dialog.title != want {
		t.Errorf("title %q, want %q", s.dialog.title, want)
	}
	if !s.file.anyChange() {
		t.Fatal("asking discarded the changes")
	}
	s.dialog.onConfirm()
	if s.file.anyChange() {
		t.Error("confirming kept the changes")
	}
}

// The footer names what stops a save as the user types, and the sidebar dot
// of the page at fault turns red.
func TestProblemShowsInTheFooterAndTheSidebar(t *testing.T) {
	s := newState(t)
	if s.problem() != "" || s.pageMark(pageNetwork) != markNone {
		t.Fatalf("a vanilla file has the problem %q", s.problem())
	}
	s.file.net["reloadSignCellCount"] = 20
	s.file.net["reloadSignTotalCount"] = 10
	msg := s.problem()
	if msg == "" || !strings.HasSuffix(msg, ".") || msg != strings.ToUpper(msg[:1])+msg[1:] {
		t.Errorf("problem %q is not a sentence", msg)
	}
	if s.pageMark(pageNetwork) != markError || s.pageMark(pageGameplay) == markError {
		t.Error("the red dot is not on Network alone")
	}
	newRig(s, sizeApp).settle()
}

// Open... stays reachable at the least window with both notes and a long path:
// tested with the other Open... clicks in ui_test.go.

// A save that is running leaves no edit to be lost: the quit and open asks
// say so.
func TestQuitWhileSavingSaysSo(t *testing.T) {
	s := newState(t)
	s.busy = true
	s.askQuit()
	if s.dialog.body == nil {
		t.Error("a quit during a save explained nothing")
	}
}

// Esc asks to close the editor; a second Esc answers the dialog, and it does
// not come back once the frames have settled.
func TestEscapeAsksThenCloses(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	r.settle()
	r.press(key.NameEscape)
	if s.dialog == nil || s.dialog.title != "Close the editor?" {
		t.Fatalf("Esc did not ask to close: %+v", s.dialog)
	}
	r.press(key.NameEscape)
	r.settle()
	if s.dialog != nil {
		t.Errorf("a second Esc left %q open", s.dialog.title)
	}
}

// With the item picker open, Esc closes the picker and nothing else.
func TestEscapeClosesOnlyThePicker(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	s.page = pageRewards
	s.openPicker(pickTarget{role: "Cooperator"})
	r.settle()
	r.press(key.NameEscape)
	r.settle()
	if s.dialog != nil {
		t.Errorf("Esc over the picker left %q", s.dialog.title)
	}
}

// A live problem is drawn in place of the status, and a failed status that only
// repeated it does not come back when it is fixed.
func TestProblemTakesTheStatusPlaceAndLeavesNoStaleCopy(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	s.file.net["reloadSignCellCount"] = 20
	s.file.net["reloadSignTotalCount"] = 10
	problem := s.problem()
	s.setStatus("Loaded memory.dat.", false)
	r.settle()
	if s.shown != problem {
		t.Fatalf("the footer drew %q, not the problem %q", s.shown, problem)
	}

	// Save as... with the problem: no copy of it is left as the status.
	s.file.net["maxBreakInTargetListCount"] = 12
	s.askSave()
	if s.dialog != nil || s.status != "" {
		t.Errorf("a refused save left dialog %v and status %q", s.dialog != nil, s.status)
	}
	// A refusal that the footer does not already show would be kept (below);
	// and one that was shown and is fixed now goes away.
	s.setStatus("Not saved: "+strings.ToLower(problem), true)
	s.file.net["reloadSignCellCount"] = 5
	r.settle()
	if s.problem() != "" || s.status != "" || s.failed {
		t.Errorf("after the fix: problem %q, status %q (failed %v)", s.problem(), s.status, s.failed)
	}

	// Other failures show once there is no problem.
	s.setStatus("Could not open x.dat: broken", true)
	r.settle()
	if s.status == "" || !s.failed {
		t.Error("a failed Open was dropped")
	}
}

// Discard from the footer asks, takes the keyboard from the page, and drops the
// edits once confirmed.
func TestDiscardFromTheFooterClearsFocus(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeApp)
	stageEdits(s)
	if _, ok := r.find(r.footer(), 8, func() bool { return s.dialog != nil && strings.HasPrefix(s.dialog.title, "Discard") }); !ok {
		t.Fatal("Discard did not ask")
	}
	r.settle()
	if r.focused(&s.discard) {
		t.Error("the Discard button kept the keyboard under its dialog")
	}
	s.dialog.onConfirm()
	r.settle()
	if s.file.anyChange() || r.focused(&s.discard) {
		t.Errorf("after confirming: changes %v, focus on Discard %v", s.file.anyChange(), r.focused(&s.discard))
	}
}

// A tooltip near the right or bottom edge of the window is placed so it is not
// cut off.
func TestTooltipKeepsInsideTheWindow(t *testing.T) {
	win, ctrl, tip := image.Pt(1000, 700), image.Pt(24, 24), image.Pt(200, 30)
	for _, c := range []struct {
		pointer image.Point
		want    image.Point
	}{
		{image.Pt(100, 100), image.Pt(0, 28)},
		{image.Pt(950, 100), image.Pt(-176, 28)},
		{image.Pt(100, 690), image.Pt(0, -34)},
	} {
		if got := tooltipOffset(win, c.pointer, ctrl, tip, 4); got != c.want {
			t.Errorf("pointer %v: offset %v, want %v", c.pointer, got, c.want)
		}
	}
}

// The summary lists no line whose before and after read the same.
func TestSummaryLinesDiffer(t *testing.T) {
	s := newState(t)
	stageEdits(s)
	s.file.chains["Duelist"][0][0].Count = 2
	found := false
	for _, c := range s.file.summarize().Changes {
		if c.was == c.now {
			t.Errorf("%s: %q before and after", c.name, c.was)
		}
		if c.name == "Duelist, Reward 1" {
			found = true
		}
	}
	if !found {
		t.Error("the Duelist's change is not in the summary")
	}
}
