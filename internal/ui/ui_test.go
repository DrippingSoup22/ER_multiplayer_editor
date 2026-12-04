package ui

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/ncruces/zenity"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// TestMain points the user config at a throwaway folder, so no test and no
// screenshot ever reads or writes the real settings.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mpe-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("AppData", dir)         // Windows
	os.Setenv("XDG_CONFIG_HOME", dir) // Linux and BSD
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// isolate gives a test a config folder of its own.
func isolate(t testing.TB) string {
	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	return dir
}

// openBaseline opens a temporary copy of the baseline save; the original is
// never opened for writing.
func openBaseline(t *testing.T) *file {
	t.Helper()
	src := os.Getenv("ER_SAVE")
	if src == "" {
		src = filepath.Join("..", "..", "..", "ER_research", "save_file", "memory-1.17.3.dat")
	}
	in, err := os.Open(src)
	if err != nil {
		t.Skipf("the baseline save is absent: %v", err)
	}
	defer in.Close()
	path := filepath.Join(t.TempDir(), "memory.dat")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	out.Close()
	f, err := openFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// newState is a window state with the baseline open.
func newState(t *testing.T) *State {
	isolate(t)
	s := New(nil)
	s.show(openBaseline(t), "Loaded memory.dat.")
	return s
}

// The window sizes every view is drawn and photographed at, in dp: the full
// screen of a 1920 x 1080 display at 125%, the app's own window, and the least
// the window may be.
var (
	sizeFull = image.Pt(1536, 864)
	sizeApp  = image.Pt(1180, 760)
	sizeMin  = image.Pt(980, 600)
	allSizes = []image.Point{sizeFull, sizeApp, sizeMin}
)

// testScale is pixels per dp: Windows at 125% is what the editor mostly meets.
const testScale float32 = 1.25

// rig draws one State at a size with an input router of its own, and presses,
// types, drags and scrolls in it. Regions are in pixels; the helpers below
// give the chrome's.
type rig struct {
	s      *State
	router *input.Router
	size   image.Point // pixels
}

// newRig is a rig for s in a window of dp.
func newRig(s *State, dp image.Point) *rig {
	r := &rig{s: s, router: new(input.Router)}
	r.size = image.Pt(r.px(float32(dp.X)), r.px(float32(dp.Y)))
	return r
}

// px is a length in dp as pixels, rounded as the layout does.
func (r *rig) px(dp float32) int { return int(math.Round(float64(dp * testScale))) }

// context is the layout context of one frame over ops.
func (r *rig) context(ops *op.Ops) layout.Context {
	return layout.Context{
		Ops:         ops,
		Metric:      unit.Metric{PxPerDp: testScale, PxPerSp: testScale},
		Constraints: layout.Exact(r.size),
		Source:      r.router.Source(),
		Now:         time.Now(),
	}
}

// frame lays one frame out the way the window does: with a router as the input
// source, since a zero Source draws every widget disabled.
func (r *rig) frame() (*op.Ops, D) {
	ops := new(op.Ops)
	dims := r.s.Layout(r.context(ops))
	r.router.Frame(ops)
	return ops, dims
}

// settle draws two frames: the second has the widgets' state settled.
func (r *rig) settle() {
	r.frame()
	r.frame()
}

func (r *rig) rect(x0, y0, x1, y1 float32) image.Rectangle {
	return image.Rect(r.px(x0), r.px(y0), r.px(x1), r.px(y1))
}

// sidebar, fileBar, footer and content are the chrome's regions.
func (r *rig) sidebar() image.Rectangle { return image.Rectangle{Max: image.Pt(r.px(200), r.size.Y)} }
func (r *rig) fileBar() image.Rectangle {
	return image.Rect(r.px(200), 0, r.size.X, r.px(float32(barHeight)))
}
func (r *rig) footer() image.Rectangle {
	return image.Rect(r.px(200), r.size.Y-r.px(float32(barHeight)), r.size.X, r.size.Y)
}
func (r *rig) content() image.Rectangle {
	pad, band := r.px(float32(pagePad)), r.px(float32(barHeight))
	return image.Rect(r.px(200)+pad, band+pad, r.size.X-pad, r.size.Y-band-pad)
}

func at(p image.Point) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }

// click presses and releases the primary button at p.
func (r *rig) click(p image.Point) {
	r.router.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at(p)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at(p)})
	r.settle()
}

// drag presses at from, moves to to and releases there.
func (r *rig) drag(from, to image.Point) {
	r.router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at(from)})
	if to != from {
		r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at(to)})
	}
	r.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at(to)})
	r.settle()
}

// typeText types text into whatever has the keyboard.
func (r *rig) typeText(text string) {
	r.router.Queue(key.EditEvent{Text: text})
	r.settle()
}

// press presses and releases a key.
func (r *rig) press(name key.Name) {
	r.router.Queue(key.Event{Name: name, State: key.Press}, key.Event{Name: name, State: key.Release})
	r.settle()
}

// scroll turns the wheel by dy pixels at p.
func (r *rig) scroll(p image.Point, dy float32) {
	r.router.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: at(p), Scroll: f32.Pt(0, dy)})
	r.settle()
}

// focused reports whether the widget tagged tag has the keyboard.
func (r *rig) focused(tag any) bool { return r.router.Source().Focused(tag) }

// find presses points of region, step pixels apart, until done is true, and
// returns the point that made it so. A stray press that opened a popup closes
// it again, so the next press reaches the page.
func (r *rig) find(region image.Rectangle, step int, done func() bool) (image.Point, bool) {
	r.frame()
	for y := region.Min.Y; y < region.Max.Y; y += step {
		for x := region.Min.X; x < region.Max.X; x += step {
			p := image.Pt(x, y)
			r.click(p)
			if done() {
				return p, true
			}
			r.s.dialog = nil
		}
	}
	return image.Point{}, false
}

// column is the region of one pixel column of rect at x, for rows that span
// the width.
func column(rect image.Rectangle, x int) image.Rectangle {
	return image.Rect(x, rect.Min.Y, x+1, rect.Max.Y)
}

// stageEdits changes one value of every page, so the Save count, the sidebar
// dots and the summary have something to show: a network value, a compass
// distance and a switch, and two changed lots.
func stageEdits(s *State) {
	s.file.net["maxBreakInTargetListCount"] = 12
	s.file.play.Colosseum = gameplay.On
	s.file.play.Compass.EnemyHost = 45
	s.file.play.Compass.FriendHost = 40
	s.file.chains["Cooperator"][0][0].Count = 2
	s.file.chains["Recusant invader"][0][0].Count = 3 // a change the summary can show
}

// Every page draws with the baseline loaded, at every size and in both fonts,
// and the window is the whole of it. Their content is looked at in the
// screenshots (TestScreenshots and the views' own).
func TestPagesRender(t *testing.T) {
	isolate(t)
	empty := newRig(New(nil), sizeFull)
	if _, dims := empty.frame(); dims.Size != empty.size {
		t.Errorf("empty state laid out %v", dims.Size)
	}
	for _, font := range fontKeys {
		for _, dp := range allSizes {
			s := newState(t)
			s.settings.Font = font
			s.applySettings()
			stageEdits(s)
			r := newRig(s, dp)
			for p := range pageNames {
				s.page = page(p)
				r.frame()
				if _, dims := r.frame(); dims.Size != r.size {
					t.Errorf("%s, %v, %s page: laid out %v", font, dp, pageNames[p], dims.Size)
				}
			}
		}
	}
}

// The popups, the confirms and the summary draw over a page.
func TestDialogsRender(t *testing.T) {
	s := newState(t)
	r := newRig(s, sizeMin)
	stageEdits(s)
	s.page = pageRewards
	s.openPicker(pickTarget{role: "Cooperator"})
	r.frame()
	for _, ask := range []func(){
		s.askQuit, s.askReset, func() { s.askDiscard(4) }, s.askSave,
		func() { s.showInfo(longTopic) },
	} {
		s.dialog = nil
		ask()
		r.settle()
		if s.dialog == nil {
			t.Error("a dialog did not open")
		}
	}
}

// longTopic is a popup with a lot to say, for the minimum window.
var longTopic = infoTopic{title: "A popup with a long title that may wrap onto a second line", sections: []infoSection{
	{head: headWhat, text: strings.Repeat("It sets how close another player may be before the compass stops marking them, and the distance is read in metres. ", 5)},
	{head: headVanilla, text: "30 m."},
	{head: headInGame, text: strings.Repeat("At 0 the host is always shown. Other distances hide the mark nearby. ", 6)},
	{head: headCaution, text: strings.Repeat("When the file holds other values, the switch shows off and saving keeps them. ", 4), caution: true},
}}

// shotsDir is where MPE_SHOTS asks for the renders, or "".
func shotsDir() string { return os.Getenv("MPE_SHOTS") }

// shoot renders a fresh State (the baseline open) at size dp in font, after
// setup has staged it, to <MPE_SHOTS>/<width>-<font>-<name>.png. It does
// nothing when MPE_SHOTS is not set. A setup may close the file for the empty
// state.
func shoot(t *testing.T, name string, size image.Point, font string, setup func(*State)) {
	t.Helper()
	if shotsDir() == "" {
		return
	}
	s := newState(t)
	s.settings.Font = font
	s.applySettings()
	if setup != nil {
		setup(s)
	}
	r := newRig(s, size)
	r.settle()
	ops, _ := r.frame()
	writeShot(t, name, size, font, r.size, ops)
}

// shotTheme, when set, is the theme shootWidget draws in.
var shotTheme string

// shootWidget renders w alone on the page ground, 24 dp in from the corner of a
// window of size dp, for parts that have no page of their own yet.
func shootWidget(t *testing.T, name string, size image.Point, font string, w func(gtx C, th *material.Theme) D) {
	t.Helper()
	if shotsDir() == "" {
		return
	}
	isolate(t)
	s := New(nil)
	s.settings.Font = font
	if shotTheme != "" {
		s.settings.Theme = shotTheme
	}
	s.applySettings()
	r := newRig(s, size)
	ops := new(op.Ops)
	gtx := r.context(ops)
	paintGround(gtx)
	pad := r.px(24)
	gtx.Constraints = layout.Exact(image.Pt(r.size.X-2*pad, r.size.Y-2*pad))
	defer op.Offset(image.Pt(pad, pad)).Push(ops).Pop()
	w(gtx, s.th)
	writeShot(t, name, size, font, r.size, ops)
}

// paintGround fills the window with the page colour.
func paintGround(gtx C) {
	fill(gtx, colorPanel, func(gtx C) D { return D{Size: gtx.Constraints.Max} })
}

// writeShot renders ops in a headless window and saves the PNG.
func writeShot(t *testing.T, name string, size image.Point, font string, px image.Point, ops *op.Ops) {
	t.Helper()
	window, err := headless.NewWindow(px.X, px.Y)
	if err != nil {
		t.Skipf("no headless GPU here: %v", err)
	}
	defer window.Release()
	if err := window.Frame(ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: px})
	if err := window.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(shotsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(shotsDir(), fmt.Sprintf("%d-%s-%s.png", size.X, font, name)))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := png.Encode(out, img); err != nil {
		t.Fatal(err)
	}
}

// The panel's blocks on a Network-like and a Gameplay-like page.
var (
	networkBlocks = []panelBlock{
		errorBlock("The per-cell sign cap must not exceed the total sign pool."),
		shortBlock("In short", "Maximum candidates returned per server query. The client works through the list attempting connections before restarting the interval.\nRaise → more connection attempts per cycle; fewer wasted intervals when hosts are unavailable.\nLower → smaller batch; the interval restarts more often.\nLeave at vanilla → the game's own balance."),
		cautionBlock("Community-inferred: the effect comes from community testing, not from FromSoftware's documentation.", "Treat changes conservatively."),
		ruleBlock(),
		sectionBlock("In full", strings.Repeat("When you use an invasion item your game does not immediately connect you to someone else's world. ", 4), strings.Repeat("If every name on the list fails, the game waits and asks the server for a fresh list. ", 4)),
	}
	gameplayBlocks = []panelBlock{
		sectionBlock("Read-only", "This regulation is not the one the editor knows.", "Network stays editable."),
		shortBlock("In short", gameplayRuleText[0].short),
		cautionBlock(gameplayCustomCaution),
		ruleBlock(),
		sectionBlock("In full", splitParagraphs(gameplayRuleText[0].full)...),
	}
)

// shootPanels renders the explanation panel on both block sets at its widest
// and narrowest.
func shootPanels(t *testing.T, font string) {
	for _, c := range []struct {
		name   string
		doc    panelDoc
		blocks []panelBlock
	}{
		{"network", panelDoc{title: "Target list size", facts: "Vanilla 5 · Range 1-20"}, networkBlocks},
		{"gameplay", panelDoc{title: "Enable Colosseum reward"}, gameplayBlocks},
	} {
		for _, w := range []int{352, 240} {
			doc, ui := c.doc, new(panelUI)
			doc.blocks = c.blocks
			shootWidget(t, fmt.Sprintf("panel-%s-%d", c.name, w), image.Pt(w+48, 760), font, func(gtx C, th *material.Theme) D {
				gtx.Constraints.Max.X = gtx.Dp(unit.Dp(w))
				dims := ui.layout(gtx, th, c.name, doc)
				return dims
			})
		}
	}
}

// MPE_SHOTS=<dir> writes a PNG of each chrome state, to look at: at the full
// screen of a 1920 x 1080 display (1536 x 864 dp), the app's window and the
// least window, in both fonts, and once in each theme.
func TestScreenshots(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	for _, font := range fontKeys {
		shootPanels(t, font)
		for _, size := range allSizes {
			for _, p := range []page{pageNetwork, pageGameplay, pageRewards} {
				shoot(t, "page-"+strings.ToLower(pageNames[p]), size, font, func(s *State) { stageEdits(s); s.page = p })
			}
			shoot(t, "empty", size, font, func(s *State) { s.file = nil; s.setStatus("", false) })
			shoot(t, "settings", size, font, func(s *State) { s.page = pageSettings })
			shoot(t, "settings-empty", size, font, func(s *State) { s.page, s.file = pageSettings, nil; s.setStatus("", false) })
			shoot(t, "quit-confirm", size, font, func(s *State) { stageEdits(s); s.askQuit() })
			shoot(t, "quit-clean", size, font, func(s *State) { s.askQuit() })
			shoot(t, "reset-confirm", size, font, func(s *State) { s.askReset() })
			shoot(t, "settings-reset-confirm", size, font, func(s *State) { stageEdits(s); s.page = pageSettings; s.askReset() })
			shoot(t, "discard-confirm", size, font, func(s *State) { stageEdits(s); s.askDiscard(6) })
			shoot(t, "summary", size, font, func(s *State) { stageEdits(s); s.askSave() })
			shoot(t, "summary-reset", size, font, func(s *State) { // an old file holding other hidden values (a plain 0 in the sparse refresh), then Reset
				for _, h := range hiddenFields() {
					s.file.net[h.Key], s.file.netWas[h.Key] = h.Max, h.Max
				}
				s.file.net["reloadSignIntervalTime1"], s.file.netWas["reloadSignIntervalTime1"] = 0, 0
				s.file.resetToVanilla()
				s.askSave()
			})
			shoot(t, "popup-long", size, font, func(s *State) { s.showInfo(longTopic) })
			shoot(t, "file-bar-notes", size, font, func(s *State) {
				s.file.save.Warnings = []string{"The regulation differs from the baseline."}
				s.file.playErr = errReadOnly
				s.file.save.Path = filepath.Join(filepath.Dir(s.file.save.Path), "a-save-with-a-rather-long-file-name-for-testing.dat")
				stageEdits(s)
				s.file.net["reloadSignCellCount"] = 20
				s.file.net["reloadSignTotalCount"] = 10
			})
			shoot(t, "footer-status", size, font, func(s *State) {
				s.setStatus("Not saved: a long refusal that needs the whole width of the window to read, and more than that when the window is small", true)
			})
		}
	}
	// each theme once
	for _, theme := range themeKeys {
		shotTheme = theme
		doc, ui := panelDoc{title: "Target list size", facts: "Vanilla 5 · Range 1-20", blocks: networkBlocks}, new(panelUI)
		shootWidget(t, "theme-"+theme+"-panel", image.Pt(400, 760), "lora", func(gtx C, th *material.Theme) D {
			gtx.Constraints.Max.X = gtx.Dp(352)
			dims := ui.layout(gtx, th, "x", doc)
			return dims
		})
		shotTheme = ""
	}
	for _, theme := range themeKeys {
		shoot(t, "theme-"+theme+"-network", sizeApp, "lora", func(s *State) { s.settings.Theme = theme; s.applySettings(); stageEdits(s); s.page = pageNetwork })
		shoot(t, "theme-"+theme+"-settings", sizeFull, "lora", func(s *State) { s.settings.Theme = theme; s.applySettings(); s.page = pageSettings })
		shoot(t, "theme-"+theme+"-summary", sizeFull, "lora", func(s *State) { s.settings.Theme = theme; s.applySettings(); stageEdits(s); s.askSave() })
		shoot(t, "theme-"+theme+"-empty", sizeMin, "cinzel", func(s *State) { s.settings.Theme = theme; s.applySettings(); s.file = nil; s.setStatus("", false) })
	}
}

// A panel returns to the top when its selection changes, and not otherwise.
func TestPanelScrollsToTheTopOnANewSelection(t *testing.T) {
	isolate(t)
	s := New(nil)
	r := newRig(s, sizeMin)
	ui := new(panelUI)
	doc := panelDoc{title: "T", blocks: networkBlocks}
	draw := func(selection string) {
		gtx := r.context(new(op.Ops))
		gtx.Constraints = layout.Exact(image.Pt(r.px(240), r.px(300)))
		ui.layout(gtx, s.th, selection, doc)
	}
	draw("a")
	ui.list.Position.First = 3
	draw("a")
	if ui.list.Position.First == 0 {
		t.Error("the same selection scrolled back to the top")
	}
	draw("b")
	if ui.list.Position.First != 0 {
		t.Errorf("a new selection left the panel at item %d", ui.list.Position.First)
	}
}

func TestShortBlockSplitsTheSentenceFromItsKeys(t *testing.T) {
	b := shortBlock("In short", "A sentence.\nRaise → more.\n  Leave at vanilla → none.  \n")
	if len(b.paras) != 3 || b.paras[0] != "A sentence." || !strings.HasPrefix(b.paras[2], "Leave at vanilla") {
		t.Errorf("%q", b.paras)
	}
}

// The panel is a quarter of the content, between 240 and 352 dp, and the same
// on every page that has one.
func TestPanelWidth(t *testing.T) {
	gtx := (&rig{}).context(new(op.Ops))
	for _, c := range []struct{ w, h, want int }{
		{1288, 704, 352}, {1240, 700, 339}, {2000, 900, 352}, // wide: 27.3%
		{932, 600, 352}, {732, 440, 240}, {1100, 600, 352}, {800, 440, 304}, // compact: what the toolbar leaves
	} {
		gtx.Constraints.Max = image.Pt(gtx.Dp(unit.Dp(c.w)), gtx.Dp(unit.Dp(c.h)))
		if got := panelWidth(gtx, gtx.Constraints.Max.X); got != gtx.Dp(unit.Dp(c.want)) {
			t.Errorf("content %dx%d dp: panel %d px, want %d dp", c.w, c.h, got, c.want)
		}
	}
}

// A panel with a missing lot, or none at all, draws read-only without a panic:
// kept with the views' tests.

// A regulation the editor does not know draws Gameplay and Rewards as one
// muted line, with no made-up values.
func TestReadOnlyPagesDraw(t *testing.T) {
	s := newState(t)
	s.file.playErr, s.file.rewErr = errReadOnly, errReadOnly
	r := newRig(s, sizeApp)
	for _, p := range []page{pageGameplay, pageRewards} {
		s.page = p
		r.settle()
	}
}

func TestSaveNames(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "x.dat"), filepath.Join(dir, "x_edited.dat")
	if got := suggestedName(in, []string{in}); got != out {
		t.Errorf("suggested %q", got)
	}
	if got, want := suggestedName(out, []string{in, out}), filepath.Join(dir, "x_edited2.dat"); got != want {
		t.Errorf("suggested %q after a save, want %q", got, want)
	}
	for _, p := range []string{in, out} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !protected([]string{in, out}, in) || protected([]string{out}, in) {
		t.Error("an opened path must be protected, another not")
	}
	if got, want := suggestedName(in, nil), filepath.Join(dir, "x_edited2.dat"); got != want {
		t.Errorf("suggested %q past a file on disk, want %q", got, want)
	}
}

// Settings load over the defaults, a broken or odd file repairs itself, and
// they are stored under the (isolated) user config folder.
func TestSettingsLoadSaveNormalize(t *testing.T) {
	dir := isolate(t)
	want := defaultSettings()
	if want.Theme != "spirit" || want.Font != "lora" || !want.FullScreen {
		t.Fatalf("defaults %+v", want)
	}
	if got := loadSettings(); got != want {
		t.Errorf("no file: %+v", got)
	}
	saved := Settings{Theme: "leather", Font: "cinzel", FullScreen: false}
	if err := saved.save(); err != nil {
		t.Fatal(err)
	}
	if path, _ := configPath(); !strings.HasPrefix(path, dir) {
		t.Errorf("config at %s, outside the isolated folder %s", path, dir)
	}
	if got := loadSettings(); got != saved {
		t.Errorf("round trip: %+v", got)
	}
	path, _ := configPath()
	for body, want := range map[string]Settings{
		`{"theme":"nope","font":"comic"}`: {Theme: "spirit", Font: "lora", FullScreen: true}, // unknown values, a missing field
		`{"font":"cinzel"}`:               {Theme: "spirit", Font: "cinzel", FullScreen: true},
		`{broken`:                         defaultSettings(),
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings(); got != want {
			t.Errorf("%s: %+v, want %+v", body, got, want)
		}
	}
}

// Reset to vanilla stages the shipped values on every writable page, skips what
// the file does not let it write, and leaves an untouched file untouched.
func TestResetToVanilla(t *testing.T) {
	f := openBaseline(t)
	if skipped := f.resetToVanilla(); len(skipped) != 0 || f.anyChange() {
		t.Fatalf("a vanilla file: skipped %v, changed %v", skipped, f.anyChange())
	}

	for _, v := range netparam.Views {
		f.net = netparam.Presets[v][2].Apply(v, f.net)
	}
	for _, field := range netparam.Fields { // and the hidden fields, which no preset reaches
		if field.Hidden {
			f.net[field.Key] = field.Max
		}
	}
	f.play = gameplay.Settings{Compass: gameplay.Compass{EnemyHost: 55, FriendHost: 5}, Colosseum: gameplay.On, Fingers: gameplay.On, HostileRunes: gameplay.On}
	for role := range f.chains {
		f.chains[role] = []rewards.Slots{{{Item: 190, Count: 3, Weight: chanceTotal}}, {{Item: 150, Count: 1, Weight: 5000}, {Item: 151, Count: 1, Weight: 5000}}, {{Item: 151, Count: 2, Weight: chanceTotal}}}
	}
	if skipped := f.resetToVanilla(); len(skipped) != 0 || f.anyChange() {
		t.Errorf("reset left changes: skipped %v, network %v, gameplay %v, rewards %v",
			skipped, f.changed(pageNetwork), f.changed(pageGameplay), f.changed(pageRewards))
	}

	// A foreign effect in a hostile row stays Custom, a read-only panel keeps its edit.
	f.playWas.HostileRunes = gameplay.Custom
	f.play = gameplay.Settings{Colosseum: gameplay.On, HostileRunes: gameplay.On}
	panels := f.rew.Panels
	panels[coopAt].ReadOnly = "lot 5410 is missing"
	edited := rewards.Slots{{Item: 190, Count: 2, Weight: chanceTotal}}
	f.chains["Cooperator"] = []rewards.Slots{edited}
	skipped := f.resetToVanilla()
	if f.play.HostileRunes != gameplay.Custom || f.play.Colosseum != gameplay.Off || len(f.chains["Cooperator"]) != 1 || f.chains["Cooperator"][0] != edited || len(skipped) != 2 {
		t.Errorf("hostile %v, colosseum %v, rewards kept %v, skipped %v", f.play.HostileRunes, f.play.Colosseum, f.chains["Cooperator"], skipped)
	}

	// Read-only Gameplay and Rewards: only Network moves.
	f.playErr, f.rewErr = errReadOnly, errReadOnly
	f.net["maxBreakInTargetListCount"] = 9
	if skipped := f.resetToVanilla(); len(skipped) != 2 || !f.net.Equal(netparam.Defaults()) {
		t.Errorf("read-only file: skipped %v", skipped)
	}
}

// Esc asks before closing, and says what closing loses.
func TestQuitDialogNamesUnsavedChanges(t *testing.T) {
	s := newState(t)
	s.askQuit()
	if d := s.dialog; d.confirm != "Close" || d.body != nil {
		t.Errorf("no changes: %q, body %v", d.confirm, d.body != nil)
	}
	s.file.net["maxBreakInTargetListCount"] = 12
	s.askQuit()
	if d := s.dialog; d.confirm != "Close without saving" || d.onConfirm == nil || d.body == nil {
		t.Errorf("changes: %q", d.confirm)
	}
}

// Open... asks for a file, from the empty state and from the file bar, at the
// full screen and, with both notes and a long path, at the least window: a
// button that draws but is never read did ship once.
func TestOpenButtonAsksForAFile(t *testing.T) {
	// The dialog stub waits, so a press that reached the handler leaves the
	// state busy; nothing else sets it.
	release := make(chan struct{})
	selectFile = func(...zenity.Option) (string, error) { <-release; return "", zenity.ErrCanceled }
	t.Cleanup(func() { close(release); selectFile = zenity.SelectFile })
	isolate(t)

	clicks := func(s *State, r *rig, region image.Rectangle) bool {
		_, ok := r.find(region, 16, func() bool { return s.busy })
		return ok
	}
	empty := New(nil)
	emptyRig := newRig(empty, sizeFull)
	centre := emptyRig.content().Min.Add(emptyRig.content().Max).Div(2)
	box := image.Rectangle{Min: centre.Sub(image.Pt(emptyRig.px(200), emptyRig.px(80))), Max: centre.Add(image.Pt(emptyRig.px(200), emptyRig.px(120)))}
	if !clicks(empty, emptyRig, box) {
		t.Error("the empty state's Open... never asked for a file")
	}
	for _, dp := range []image.Point{sizeFull, sizeMin} {
		s := New(nil)
		s.show(openBaseline(t), "")
		s.file.save.Warnings = []string{"differs"}
		s.file.playErr = errReadOnly
		s.file.save.Path = filepath.Join(filepath.Dir(s.file.save.Path), strings.Repeat("a-long-name-", 8)+".dat")
		r := newRig(s, dp)
		right := r.fileBar()
		right.Min.X = right.Max.X - r.px(200)
		if !clicks(s, r, right) {
			t.Errorf("the file bar's Open... at %v never asked for a file", dp)
		}
	}
}
