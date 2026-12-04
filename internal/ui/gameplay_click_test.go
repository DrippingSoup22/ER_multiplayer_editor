package ui

import (
	"image"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
)

// The Gameplay tests press the real pixels of the page: they scan the regions
// where its controls must be, found from the layout's own measures, until the
// state they expect appears.

// gameplayRig is a rig on the Gameplay page with the baseline open, and the
// layout context of its content area.
func gameplayRig(t *testing.T, size image.Point) (*State, *rig, C) {
	s := newState(t)
	s.page = pageGameplay
	r := newRig(s, size)
	r.settle()
	gtx := r.context(new(op.Ops))
	gtx.Constraints = layout.Exact(r.content().Size())
	return s, r, gtx
}

// gameplayLeft is the controls column's region, in pixels.
func gameplayLeft(r *rig, gtx C) image.Rectangle {
	c := r.content()
	gapW := gtx.Dp(16)
	if isWide(gtx) {
		gapW = gtx.Dp(24)
	}
	c.Max.X = c.Min.X + c.Dx() - gapW - panelWidth(gtx, c.Dx())
	return c
}

// gameplayHeader is the right end of a card's header, where its Vanilla
// button is: card 0 is Compass, card 1 Rules.
func gameplayHeader(r *rig, gtx C, card int) image.Rectangle {
	m, left := gameplayMeasures(gtx), gameplayLeft(r, gtx)
	top := left.Min.Y + card*(m.cardHeight()+m.cardGap) + m.pad
	return image.Rect(left.Max.X-gtx.Dp(90), top, left.Max.X-gtx.Dp(gameplayPadX)+gtx.Dp(8), top+m.header)
}

func TestGameplayRowsAreSelectedByAClick(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	names := gameplayLeft(r, gtx)
	names.Max.X = names.Min.X + gtx.Dp(100)
	seen := map[int]bool{}
	r.find(names, 12, func() bool { seen[s.gameplay.selected] = true; return false })
	for i := range 6 {
		if !seen[i] {
			t.Errorf("clicking the names selected rows %v, not all six", seen)
			break
		}
	}
}

func TestGameplaySwitchesFlipAndCustomStaysUntilFlipped(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	f := s.file
	f.play.Fingers, f.playWas.Fingers = gameplay.Custom, gameplay.Custom
	strip := gameplayLeft(r, gtx)
	strip.Min.X = strip.Max.X - gtx.Dp(60)
	r.settle()
	if f.play.Fingers != gameplay.Custom {
		t.Fatal("drawing a Custom rule changed it")
	}
	if _, ok := r.find(strip, 8, func() bool { return f.play.Colosseum == gameplay.On }); !ok || s.gameplay.selected != 3 {
		t.Errorf("the Colosseum switch did nothing, or did not select its row (%d)", s.gameplay.selected)
	}
	if _, ok := r.find(strip, 8, func() bool { return f.play.Fingers == gameplay.On }); !ok || s.gameplay.selected != 4 {
		t.Errorf("flipping the Custom switch did not turn the rule on, or select it (%d)", s.gameplay.selected)
	}
}

func TestGameplaySliderDragsAndNeverSnapsAnOffGridValue(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	f := s.file
	left := gameplayLeft(r, gtx)
	from, to := left.Min.X+left.Dx()*45/100, left.Min.X+left.Dx()*70/100
	was := f.play.Compass
	var row image.Point
	for y := left.Min.Y; y < left.Max.Y && f.play.Compass == was; y += 6 {
		row = image.Pt(from, y)
		r.drag(row, image.Pt(to, y))
	}
	if f.play.Compass == was {
		t.Fatal("dragging a slider changed no distance")
	}
	if i := s.gameplay.selected; i > 2 || *compassPtr(&f.play.Compass, i) == *compassPtr(&was, i) {
		t.Fatalf("the drag selected row %d, which it did not change", i)
	}

	// A press on the knob of a value the file holds off the grid keeps it; a
	// press far from the knob sets a distance on the grid.
	i := s.gameplay.selected
	cur := compassPtr(&f.play.Compass, i)
	var moved []bool
	for x := left.Min.X; x < left.Max.X; x += 3 {
		*cur = 32.5
		r.click(image.Pt(x, row.Y))
		moved = append(moved, *cur != 32.5)
	}
	first, last := -1, -1
	for k, m := range moved {
		if m {
			last = k
			if first < 0 {
				first = k
			}
		}
	}
	held := false
	for k := first; k > -1 && k < last; k++ {
		held = held || !moved[k]
	}
	if !held || !onGrid(snapCompass(*cur)) {
		t.Errorf("no press on the track kept 32.5 m (moved: %v)", moved)
	}
}

func TestGameplayVanillaButtonsRestoreTheirCard(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	f := s.file
	f.play.Compass = gameplay.Compass{EnemyHost: 55, FriendHost: 5, FriendGuest: 10}
	f.play.Colosseum, f.play.Fingers = gameplay.On, gameplay.On
	if _, ok := r.find(gameplayHeader(r, gtx, 0), 6, func() bool { return f.play.Compass == gameplay.Vanilla().Compass }); !ok {
		t.Error("the Compass card's Vanilla button did nothing")
	}
	if f.play.Colosseum != gameplay.On {
		t.Error("the Compass card's button changed a rule")
	}
	if _, ok := r.find(gameplayHeader(r, gtx, 1), 6, func() bool { return f.play.Colosseum == gameplay.Off && f.play.Fingers == gameplay.Off }); !ok {
		t.Error("the Rules card's Vanilla button did nothing")
	}
}

// A file Gameplay could not be read from shows "—" for every value, takes no
// edit anywhere, and still selects rows.
func TestGameplayUnreadPageTakesNoEdit(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	f := s.file
	f.playErr = errReadOnly
	before := f.play
	r.find(gameplayLeft(r, gtx), 12, func() bool { return false })
	if !f.play.Same(before) {
		t.Errorf("a read-only page changed: %+v", f.play)
	}
	if s.gameplay.selected == 0 {
		t.Error("a read-only page did not select a row")
	}
	for i := range compassNames {
		if v := s.gameplayValue(gameplayUnread, i); v != gameplayMissing {
			t.Errorf("row %d shows %q", i, v)
		}
	}
}

// The panel's blocks, in Network's shape: In short, the Caution of a Custom
// rule or an off-grid value, a rule, In full; the Vanilla value on the facts
// line; for a file that was not read the reason first. No test-history text.
func TestGameplayPanelBlocks(t *testing.T) {
	s := newState(t)
	join := func(d panelDoc) string {
		var heads []string
		for _, b := range d.blocks {
			heads = append(heads, b.head)
		}
		return strings.Join(heads, "|")
	}
	doc := s.gameplayDoc(0, gameplayEditable, "")
	if got := join(doc); got != "In short||In full" || doc.facts != "Vanilla 30 m · Range 0-100 m" {
		t.Errorf("compass row: %s, %q", got, doc.facts)
	}
	if f := s.gameplayDoc(2, gameplayEditable, "").facts; f != "Vanilla always shown · Range 0-100 m" {
		t.Errorf("compass facts: %q", f)
	}
	if f := s.gameplayDoc(3, gameplayEditable, "").facts; f != "Vanilla off" {
		t.Errorf("rule facts: %q", f)
	}
	s.file.play.HostileRunes = gameplay.Custom
	doc = s.gameplayDoc(5, gameplayEditable, "")
	if got := join(doc); got != "In short|Caution||In full" || len(doc.blocks[1].paras) != 2 {
		t.Errorf("Custom hostile rule: %s", got)
	}
	s.file.play.Compass.FriendHost = 32.5
	doc = s.gameplayDoc(1, gameplayEditable, "")
	if got := join(doc); got != "In short|Caution||In full" || !strings.Contains(doc.blocks[1].paras[0], "Saving keeps it unless you move the slider") {
		t.Errorf("off-grid: %s %q", got, doc.blocks)
	}
	doc = s.gameplayDoc(1, gameplayUnread, "Not this regulation.")
	if got := join(doc); got != "Read-only|In short||In full" || doc.title != compassNames[1] ||
		doc.blocks[0].paras[1] != "Network stays editable." || doc.facts != "" {
		t.Errorf("unread: %s %+v", got, doc)
	}
}

// A save or dialog only dims the page: the same panel text, the same size, and
// no edit taken.
func TestGameplayBusyDimsWithoutMoving(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	for i := 0; i < 6; i++ {
		s.busy = false
		a := s.gameplayDoc(i, gameplayEditable, "")
		s.busy = true
		mode, reason := s.gameplayMode()
		b := s.gameplayDoc(i, mode, reason)
		if mode != gameplayDimmed || len(a.blocks) != len(b.blocks) || a.title != b.title || a.facts != b.facts {
			t.Errorf("row %d: busy changed the panel: %v / %v", i, a, b)
		}
	}
	s.busy = false
	before := s.layoutGameplay(gtx).Size
	s.busy = true
	if after := s.layoutGameplay(gtx).Size; after != before {
		t.Errorf("busy moved the page: %v -> %v", before, after)
	}
	f := s.file
	was := f.play
	r.find(gameplayLeft(r, gtx), 12, func() bool { return false })
	if !f.play.Same(was) {
		t.Errorf("a busy page took an edit: %+v", f.play)
	}
}
