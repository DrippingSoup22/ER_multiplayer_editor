package ui

import (
	"image"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// Gameplay is the first page and the one the editor opens on.
func TestGameplayIsTheFirstPage(t *testing.T) {
	if pageNames != [...]string{"Gameplay", "Network", "Rewards", "Settings"} {
		t.Errorf("page order: %v", pageNames)
	}
	if s := newState(t); s.page != pageGameplay {
		t.Errorf("the editor opens on %s", pageNames[s.page])
	}
}

// A role's preset control holds its three presets and nothing else: no Custom
// segment (a role matching none shows none selected).
func TestSegmentedHasNoCustomSegment(t *testing.T) {
	s := newState(t)
	if slices.Contains(presetNames, "Custom") || len(presetNames) != 3 {
		t.Fatalf("preset names %v", presetNames)
	}
	gtx := newRig(s, sizeFull).context(new(op.Ops))
	gtx.Constraints = layout.Constraints{Max: image.Pt(2000, 200)}
	var clicks [3]widget.Clickable
	want := 2 * gtx.Dp(2) // the control's own padding
	for _, name := range presetNames {
		want += textWidth(gtx, s.th, 13, name) + 2*gtx.Dp(8)
	}
	for _, selected := range []int{-1, 0} {
		if got := segmented(s.th, clicks[:], presetNames, selected, nil, true)(gtx).Size.X; got != want {
			t.Errorf("selected %d: the control is %d px wide, three segments make %d", selected, got, want)
		}
	}
}

func hiddenFields() (out []netparam.Field) {
	for _, f := range netparam.Fields {
		if f.Hidden {
			out = append(out, f)
		}
	}
	return out
}

// A hidden field the file holds with an odd value never blocks a save, and the
// presets leave it be; changing it to something out of range is refused.
func TestOddHiddenValueDoesNotBlockASave(t *testing.T) {
	s := newState(t)
	f := s.file
	odd := hiddenFields()[0]
	f.net[odd.Key], f.netWas[odd.Key] = odd.Min-1, odd.Min-1
	if _, err := f.models(); err != nil || s.problem() != "" {
		t.Fatalf("an odd hidden value from the file blocks the save: %v, %q", err, s.problem())
	}
	for _, v := range netparam.Views {
		f.net = netparam.Presets[v][2].Apply(v, f.net)
	}
	if f.net[odd.Key] != odd.Min-1 {
		t.Errorf("a preset changed the hidden field to %v", f.net[odd.Key])
	}
	f.net[odd.Key] = odd.Min - 2
	if _, err := f.models(); err == nil {
		t.Error("a changed hidden value outside its range was accepted")
	}
}

// Reset to vanilla brings the hidden fields back too, and the summary names the
// ones it changes.
func TestResetToVanillaChangesHiddenFieldsAndTheSummaryNamesThem(t *testing.T) {
	f := openBaseline(t)
	for _, h := range hiddenFields() {
		f.net[h.Key], f.netWas[h.Key] = h.Max, h.Max // an old file holding another value
	}
	f.resetToVanilla()
	names := ""
	for _, c := range f.summarize().Changes {
		names += c.name + "\n"
	}
	for _, h := range hiddenFields() {
		if f.net[h.Key] != h.Default {
			t.Errorf("%s stays %v after the reset", h.Label, f.net[h.Key])
		}
		if !strings.Contains(names, h.View.String()+", "+h.Label+"\n") {
			t.Errorf("the summary does not name %s", h.Label)
		}
	}
}

// Nothing the player reads tells how the editor was tested or where a text comes from.
func TestNoTestHistoryInTheTexts(t *testing.T) {
	s := newState(t)
	var texts []string
	for i := range 6 {
		for _, b := range s.gameplayDoc(i, gameplayEditable, "").blocks {
			texts = append(texts, b.paras...)
		}
	}
	texts = append(texts, gameplayCustomCaution, gameplayOffGridCaution, gameplayRuleText[2].caution)
	for _, f := range netparam.Fields {
		if !f.Hidden {
			texts = append(texts, f.Short, f.Long, f.Warning)
		}
	}
	for _, text := range texts {
		low := strings.ToLower(text)
		for _, word := range []string{"tested", "community", "paramdef", "paramdex", "hidden field", "earlier versions", "warning above", "invariant", "unconfirmed", "documented"} {
			if strings.Contains(low, word) {
				t.Errorf("%q in %q: developer talk the player does not need", word, text)
			}
		}
	}
}

// Seven rows at the row pitch fill a table cell exactly, and Hunter has seven.
func TestSevenRowsFillAWideCell(t *testing.T) {
	if got := 2*tablePadY + headerHeight + headerRule + headerGap + 7*rowPitch; got != cellHeight {
		t.Errorf("a table with seven rows is %d dp high, its cell %d", got, cellHeight)
	}
	for _, v := range netparam.Views {
		if n := len(netparam.FieldsOf(v)); n > 7 {
			t.Errorf("%v has %d rows, more than a cell holds", v, n)
		}
	}
	if n := len(netparam.FieldsOf(netparam.Hunter)); n != 7 {
		t.Errorf("Hunter has %d rows", n)
	}
}

// The toolbar's Vanilla button, disabled because its field is at vanilla, still
// knows the pointer is over it, so its tooltip can say why.
func TestToolbarVanillaHearsTheHoverWhileDisabled(t *testing.T) {
	s := newState(t)
	s.page = pageNetwork
	r := newRig(s, sizeFull)
	left, _, _, _ := networkGeometry(r)
	c := r.content()
	s.network.selected = netparam.FieldsOf(netparam.Invader)[0].Key
	if field, _ := s.network.current(); s.canResetField(field) {
		t.Fatal("the first field is not at vanilla")
	}
	over := image.Pt(c.Min.X+left-r.px(30), c.Min.Y+r.px(toolbarHeight/2))
	r.settle()
	r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(over)})
	r.settle()
	if !s.network.vanillaHover {
		t.Error("the pointer over the disabled Vanilla button is not seen")
	}
	r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(c.Max)})
	r.settle()
	if s.network.vanillaHover {
		t.Error("the pointer left the button but the hover stays")
	}
}

// A rule name too long for its column wraps to a second line inside the row,
// never cut.
func TestLongRuleNameWrapsWithinItsRow(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeMin)
	gtx := r.context(new(op.Ops))
	m := gameplayMeasures(gtx)
	name := ruleNames[2]
	gtx.Constraints = layout.Constraints{Max: image.Pt(textWidth(gtx, s.th, 15, name)*2/3, m.pitch)}
	dims := s.nameColumn(name, false)(gtx)
	wide := gtx
	wide.Constraints.Max.X *= 2
	if one := s.nameColumn(name, false)(wide).Size.Y; dims.Size.Y <= one {
		t.Fatalf("the name did not wrap: %d px high, one line %d", dims.Size.Y, one)
	}
	if dims.Size.Y > m.pitch {
		t.Errorf("a wrapped name is %d px high in a %d px row", dims.Size.Y, m.pitch)
	}
	if got := tight("Vanilla 30 m · Range 0-100 m, 5 s, 10 seconds"); got != "Vanilla 30\u00a0m · Range 0-100\u00a0m, 5\u00a0s, 10 seconds" {
		t.Errorf("numbers and units: %q", got)
	}
}

// A Reset line for a value that reads the same before and after (a stale 0
// against the shipped bits) says so instead of showing "0 -> 0".
func TestSummaryNamesAResetThatLooksLikeNothing(t *testing.T) {
	f := openBaseline(t)
	const key = "reloadSignIntervalTime1"
	f.net[key], f.netWas[key] = 0, 0
	f.resetToVanilla()
	for _, c := range f.summarize().Changes {
		if c.name == "Find Signs, Sparse refresh interval" {
			if c.note != "restored to the shipped value" || c.was != "" {
				t.Errorf("the line reads %+v", c)
			}
			return
		}
	}
	t.Error("the summary does not list the sparse refresh interval")
}

// The toolbar's Vanilla button is as high as the All roles control beside it, in
// both fonts.
func TestToolbarVanillaIsAsHighAsAllRoles(t *testing.T) {
	s := newState(t)
	for _, font := range fontKeys {
		s.settings.Font = font
		s.applySettings()
		gtx := newRig(s, sizeFull).context(new(op.Ops))
		gtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(900), gtx.Dp(toolbarHeight))}
		want := segmented(s.th, s.network.all[:], presetNames, -1, nil, true)(gtx).Size.Y
		got := buttonHeight(s.th, &s.network.vanilla, "Vanilla", buttonPlain, true, want)(gtx).Size.Y
		if got != want {
			t.Errorf("%s: Vanilla is %d px high, All roles %d", font, got, want)
		}
	}
}
