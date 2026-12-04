package ui

import (
	"image"
	"testing"

	"gioui.org/io/pointer"
	"gioui.org/op"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// sidebarClick presses page p's row in the sidebar.
func sidebarClick(r *rig, p page) { r.click(image.Pt(100, navRows[p])) }

// Gameplay opens on its presentation with no row selected; a row shows its own
// text; arriving on the page again clears the selection.
func TestGameplayShowsItsPresentationOnArrival(t *testing.T) {
	s, r, gtx := gameplayRig(t, sizeApp)
	if s.gameplay.selected != noRow {
		t.Fatalf("row %d is selected on arrival", s.gameplay.selected)
	}
	if doc := s.gameplayDoc(s.gameplay.selected, gameplayEditable, ""); doc.title != "Gameplay" || doc.facts != "" {
		t.Errorf("the panel opens on %q (%q), not the presentation", doc.title, doc.facts)
	}
	names := gameplayLeft(r, gtx)
	names.Max.X = names.Min.X + gtx.Dp(100)
	if _, ok := r.find(names, 12, func() bool { return s.gameplay.selected != noRow }); !ok {
		t.Fatal("pressing a row selected nothing")
	}
	if doc := s.gameplayDoc(s.gameplay.selected, gameplayEditable, ""); doc.title == "Gameplay" || doc.facts == "" {
		t.Errorf("a selected row shows %q, not its own text", doc.title)
	}
	sidebarClick(r, pageGameplay)
	if s.gameplay.selected != noRow {
		t.Errorf("clicking the page shown left row %d selected", s.gameplay.selected)
	}
	r.find(names, 12, func() bool { return s.gameplay.selected != noRow })
	sidebarClick(r, pageNetwork)
	sidebarClick(r, pageGameplay)
	if s.page != pageGameplay || s.gameplay.selected != noRow {
		t.Errorf("arriving again left row %d selected", s.gameplay.selected)
	}
}

// Network shows its presentation until a parameter is selected, and its
// toolbar's Vanilla has nothing to reset meanwhile.
func TestNetworkShowsItsPresentationAndVanillaNeedsASelection(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	r.settle()
	if s.network.selected != "" {
		t.Fatalf("%q is selected on arrival", s.network.selected)
	}
	k := netparam.FieldsOf(netparam.Invader)[0].Key
	s.file.net[k] += 1
	left, _, _, _ := networkGeometry(r)
	c := r.content()
	vanilla := image.Pt(c.Min.X+left-r.px(30), c.Min.Y+r.px(toolbarHeight/2))
	r.click(vanilla)
	if s.file.net[k] == netparam.FieldsOf(netparam.Invader)[0].Default {
		t.Fatal("Vanilla reset a field with none selected")
	}
	s.network.selected = k
	r.settle()
	r.click(vanilla)
	if s.file.net[k] != netparam.FieldsOf(netparam.Invader)[0].Default {
		t.Error("Vanilla did not reset the selected field")
	}
	sidebarClick(r, pageRewards)
	sidebarClick(r, pageNetwork)
	if s.network.selected != "" {
		t.Errorf("arriving again left %q selected", s.network.selected)
	}
	r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(vanilla)})
	r.settle()
	if !s.network.vanillaHover {
		t.Error("the disabled Vanilla button does not hear the pointer, so its tooltip cannot show")
	}
}

// Each "?" on the Rewards cards opens its popup.
func TestTheRewardsHelpMarksOpenTheirPopups(t *testing.T) {
	v := newRewardsPage(t, sizeApp)
	lay, _, o, dp := v.geometry()
	gtx := v.r.context(new(op.Ops))
	y := o.Y + lay.top + dp(rewardsPadY+rewardsHeadH/2)
	for _, c := range []struct {
		x     int
		title string
	}{
		{o.X + dp(rewardsPadX) + textWidth(gtx, v.s.th, 18, "Rewards"), "Rewards"},
		{o.X + lay.editX + dp(rewardsPadX) + textWidth(gtx, v.s.th, 18, "Reward 1"), "Reward"},
	} {
		region := image.Rect(c.x+dp(8), y, c.x+dp(8)+dp(18), y+1)
		if !v.press(region, func() bool { return v.s.dialog != nil && v.s.dialog.title == c.title }) {
			t.Errorf("the ? after %q opened no popup", c.title)
		}
		v.s.dialog = nil
	}
}
