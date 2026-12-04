// Package ui is the editor's window: a sidebar with the pages, a file bar along
// the top, the page, and a footer with the status and Discard and Save as.
// Loading, saving and the native file dialogs run off the frame goroutine and
// hand their results back through State.results.
package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// State is the whole window. Only the frame goroutine touches it.
type State struct {
	window   *app.Window
	th       *material.Theme
	settings Settings

	file *file // nil until a save is opened
	// blurred is the dialog the keyboard was last taken from: a number box
	// under a dialog must not keep typing into the file.
	blurred *dialog
	opened  []string // every path opened this session: none may be overwritten
	page    page
	status  string
	failed  bool   // the status reports an error
	shown   string // the live problem last drawn in place of the status
	busy    bool   // a dialog, load or save is running
	dialog  *dialog

	nav                   [4]widget.Clickable // the sidebar's rows, by page
	open, discard, saveAs widget.Clickable
	network               networkUI
	gameplay              gameplayUI
	rewards               rewardsUI
	picker                pickerUI
	prefs                 settingsUI
	marks                 map[string]*widget.Clickable // the "?" buttons by key

	pointerTag byte // the tag of the window-wide pointer handler

	results chan func(*State)
}

// New builds the window state, with the settings the user last chose.
func New(window *app.Window) *State {
	s := &State{
		window:   window,
		th:       newTheme(),
		settings: loadSettings(),
		marks:    map[string]*widget.Clickable{},
		results:  make(chan func(*State), 4),
	}
	s.useSettings()
	s.network = newNetworkUI()
	s.gameplay.selected = noRow
	s.rewards = newRewardsUI()
	s.picker = newPickerUI()
	s.prefs.fullScreen.Value = s.settings.FullScreen
	return s
}

// Layout draws one frame.
func (s *State) Layout(gtx C) D {
	for drained := false; !drained; {
		select {
		case apply := <-s.results:
			apply(s)
		default:
			drained = true
		}
	}
	size := gtx.Constraints.Max
	screen.size = size
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.pointerTag, Kinds: pointer.Move | pointer.Enter | pointer.Drag})
		if !ok {
			break
		}
		if e, isPointer := ev.(pointer.Event); isPointer {
			screen.pointer = image.Pt(int(e.Position.X), int(e.Position.Y))
		}
	}
	paint.FillShape(gtx.Ops, colorBg, clip.Rect{Max: size}.Op())
	before, problemBefore := s.file.snapshot(), s.problem()
	defer func() {
		// A value that changed mid-frame was drawn stale in the parts laid
		// out before it (the sidebar dots, the Save count, the footer's problem):
		// draw once more.
		if !before.same(s.file.snapshot()) || problemBefore != s.problem() {
			gtx.Execute(op.InvalidateCmd{})
		}
	}()
	s.update(gtx)
	if s.open.Clicked(gtx) {
		s.askOpen()
	}
	layout.Flex{}.Layout(gtx,
		layout.Rigid(s.layoutSidebar),
		layout.Flexed(1, s.layoutMain),
	)
	// The two hairlines run the full width, across the sidebar too: three bands.
	for _, y := range []int{gtx.Dp(barHeight), size.Y - gtx.Dp(barHeight)} {
		paint.FillShape(gtx.Ops, colorCardEdge, clip.Rect(image.Rect(0, y, size.X, y+gtx.Dp(1))).Op())
	}
	if s.dialog != nil {
		if s.blurred != s.dialog {
			s.blurred = s.dialog
			gtx.Execute(key.FocusCmd{}) // before the dialog's body, which may take focus itself
		}
		s.dialog.layout(gtx, s.th)
	}
	// A last, see-through handler that follows the pointer for the tooltips.
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.pointerTag)
	pass.Pop()
	area.Pop()
	// Last, so an Esc this reads is one nothing else took: an open list and a
	// dialog let theirs go first.
	if s.dialog == nil && escaped(gtx) {
		s.askQuit()
		gtx.Execute(op.InvalidateCmd{})
	}
	return D{Size: size}
}

// update answers the open dialog, if there is one.
func (s *State) update(gtx C) {
	d := s.dialog
	if d == nil {
		return
	}
	done, confirmed := d.update(gtx)
	if escaped(gtx) {
		done, confirmed = true, false
	}
	if done {
		s.dialog = nil
		if confirmed && d.onConfirm != nil {
			d.onConfirm()
		}
		if d.onClose != nil {
			d.onClose()
		}
	}
}

func (s *State) setStatus(message string, failed bool) { s.status, s.failed = message, failed }

// post hands a result to the frame goroutine.
func (s *State) post(apply func(*State)) {
	s.results <- apply
	if s.window != nil { // tests run without one
		s.window.Invalidate()
	}
}

// useSettings puts the settings' font and theme in place: on the material
// theme in place, because a new one would discard the shaper and its caches.
func (s *State) useSettings() {
	s.th.Face = typefaceFor(s.settings.Font)
	usePalette(s.settings.Theme)
	s.th.Palette = material.Palette{Bg: colorBg, Fg: colorText, ContrastBg: colorAccentFill, ContrastFg: colorText}
}

// applySettings puts the current settings into effect and stores them.
func (s *State) applySettings() {
	s.settings = s.settings.normalize()
	s.useSettings()
	if err := s.settings.save(); err != nil {
		s.setStatus("Could not store your settings: "+err.Error(), true)
	}
}

func newTheme() *material.Theme {
	th := material.NewTheme()
	th.Shaper = newShaper()
	th.Face = bodyFace
	return th
}

// layoutMain is everything right of the sidebar: the file bar, the page and the
// footer, in bands of fixed height.
func (s *State) layoutMain(gtx C) D {
	size := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, colorPanel, clip.Rect{Max: size}.Op())
	band := func(w layout.Widget) layout.Widget {
		return func(gtx C) D {
			gtx.Constraints = layout.Exact(image.Pt(size.X, gtx.Dp(barHeight)))
			return middle(w)(gtx)
		}
	}
	gtx.Constraints.Min = size
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(band(s.layoutFileBar)),
		layout.Flexed(1, s.layoutContent),
		layout.Rigid(band(s.layoutFooter)),
	)
}

// layoutFileBar is the open file's line: its name, its folder, what differs
// about it, and Open... at the right. All sit on one baseline.
func (s *State) layoutFileBar(gtx C) D {
	return layout.Inset{Left: pagePad, Right: pagePad}.Layout(gtx, func(gtx C) D {
		kids := []layout.FlexChild{layout.Flexed(1, s.fileBarLeft)}
		if s.file != nil {
			kids = append(kids, layout.Rigid(gap(16)), layout.Rigid(button(s.th, &s.open, "Open...", buttonPlain, !s.busy)))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}

// fileBarLeft is the file bar without Open...: the name, the folder that
// flexes, and the notes against Open.... When the width is short the folder
// goes first; then the notes that do not fit collapse, in order from the last,
// into one "?" (its popup has a section for each); then the name is cut.
func (s *State) fileBarLeft(gtx C) D {
	if s.file == nil {
		return label(s.th, 15, "No file open", colorMuted).Layout(gtx)
	}
	f, avail := s.file, gtx.Constraints.Max.X
	path := f.save.Path
	name, dir := filepath.Base(path), filepath.Dir(path)
	notes := f.notes()
	ring, g16 := gtx.Dp(ringSize), gtx.Dp(16)
	nameW := textWidth(gtx, s.th, 15, name)
	// full is how many notes show their text: the most that fit, with one "?"
	// for the rest.
	full, used := 0, nameW
	for _, n := range notes {
		w := g16 + ring + gtx.Dp(8) + textWidth(gtx, s.th, 13, n.text)
		rest := 0
		if full+1 < len(notes) {
			rest = g16 + ring
		}
		if used+w+rest > avail {
			break
		}
		used, full = used+w, full+1
	}
	if full < len(notes) {
		used += g16 + ring
	}
	showFolder := avail-used-gtx.Dp(12) >= gtx.Dp(100)
	shift13 := baselineOffset(gtx, s.th, 15) - baselineOffset(gtx, s.th, 13)
	nameLabel := label(s.th, 15, name, colorText)
	var kids []layout.FlexChild
	switch {
	case used > avail:
		kids = append(kids, layout.Flexed(1, oneLine(nameLabel).Layout))
	case showFolder:
		kids = append(kids, layout.Rigid(nameLabel.Layout), layout.Rigid(gap(12)), layout.Flexed(1, shifted(shift13, func(gtx C) D {
			l := label(s.th, 13, cutStart(gtx, s.th, 13, dir, gtx.Constraints.Max.X), colorMuted)
			l.MaxLines = 1
			return l.Layout(gtx)
		})))
	default:
		kids = append(kids, layout.Rigid(nameLabel.Layout), layout.Flexed(1, flexSpacer))
	}
	for _, n := range notes[:full] {
		kids = append(kids, layout.Rigid(gap(16)),
			layout.Rigid(shifted(shift13, label(s.th, 13, n.text, colorMuted).Layout)), layout.Rigid(gap(8)),
			layout.Rigid(s.helpMark("file-"+n.text, n.info)))
	}
	if rest := notes[full:]; len(rest) > 0 {
		kids = append(kids, layout.Rigid(gap(16)), layout.Rigid(s.helpMark("file-notes", combineNotes(rest))))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
}

// combineNotes is one popup for several notes: a section for each, headed by
// the note's text.
func combineNotes(notes []note) infoTopic {
	if len(notes) == 1 {
		return notes[0].info
	}
	t := infoTopic{title: "About this file"}
	for _, n := range notes {
		var parts []string
		for _, sec := range n.info.sections {
			parts = append(parts, sec.text)
		}
		t.sections = append(t.sections, infoSection{head: n.text, text: strings.Join(parts, " ")})
	}
	return t
}

// cutStart is txt cut at the start to fit width pixels, after a path separator
// where it can: "...\TestScreenshots\014".
func cutStart(gtx C, th *material.Theme, size float32, txt string, width int) string {
	if textWidth(gtx, th, size, txt) <= width {
		return txt
	}
	for i := range txt {
		if i > 0 && os.IsPathSeparator(txt[i-1]) {
			if cut := "..." + txt[i-1:]; textWidth(gtx, th, size, cut) <= width {
				return cut
			}
		}
	}
	runes := []rune(txt)
	for i := 1; i < len(runes); i++ {
		if cut := "..." + string(runes[i:]); textWidth(gtx, th, size, cut) <= width {
			return cut
		}
	}
	return "..."
}

// layoutFooter is the status, then Discard and Save as... at the right. A live
// problem takes the status's place while it lasts.
func (s *State) layoutFooter(gtx C) D {
	changes := 0
	if s.file != nil && s.file.anyChange() {
		changes = len(s.file.summarize().Changes)
	}
	canAct := changes > 0 && !s.busy
	save := "Save as..."
	if changes > 0 {
		save += " (" + strconv.Itoa(changes) + ")"
	}
	if s.saveAs.Clicked(gtx) && canAct {
		s.askSave()
	}
	if s.discard.Clicked(gtx) && canAct {
		s.askDiscard(changes)
	}
	return layout.Inset{Left: pagePad, Right: pagePad}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, s.layoutStatus),
			layout.Rigid(gap(16)),
			layout.Rigid(button(s.th, &s.discard, "Discard", buttonPlain, canAct)),
			layout.Rigid(gap(8)),
			layout.Rigid(button(s.th, &s.saveAs, save, buttonMain, canAct)),
		)
	})
}

// layoutStatus is the footer's one-line message, muted or in the error colour.
// One too long for the line is cut, with a "?" that opens the whole of it.
func (s *State) layoutStatus(gtx C) D {
	msg, failed := s.status, s.failed
	if p := s.problem(); p != "" {
		msg, failed, s.shown = p, true, p
	} else if s.shown != "" {
		// The problem was fixed: a failed status that only repeats it is stale.
		if failed && strings.Contains(strings.ToLower(s.status), strings.ToLower(strings.TrimSuffix(s.shown, "."))) {
			s.setStatus("", false)
			msg, failed = "", false
		}
		s.shown = ""
	}
	if msg == "" {
		return D{Size: image.Pt(gtx.Constraints.Max.X, 0)}
	}
	c := colorMuted
	if failed {
		c = colorError
	}
	line := label(s.th, 15, msg, c)
	if textWidth(gtx, s.th, 15, msg) <= gtx.Constraints.Max.X {
		return line.Layout(gtx)
	}
	title := "Message"
	if failed {
		title = "Error"
	}
	more := s.helpMark("status", infoTopic{title: title, sections: []infoSection{{text: msg}}})
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, oneLine(line).Layout), layout.Rigid(gap(8)), layout.Rigid(more))
}

// layoutContent is the current page, 24 dp in from every edge of its band.
func (s *State) layoutContent(gtx C) D {
	gtx.Constraints.Min = gtx.Constraints.Max
	return layout.UniformInset(pagePad).Layout(gtx, func(gtx C) D {
		if s.page == pageSettings {
			return s.layoutSettings(gtx)
		}
		if s.file == nil {
			return s.layoutEmpty(gtx)
		}
		if s.busy { // a save is running: the edits would be lost when it ends
			gtx = gtx.Disabled()
		}
		switch s.page {
		case pageNetwork:
			return s.layoutNetwork(gtx)
		case pageGameplay:
			return s.layoutGameplay(gtx)
		}
		return s.layoutRewards(gtx)
	})
}

// layoutEmpty is every page's state with no file open.
func (s *State) layoutEmpty(gtx C) D {
	return layout.Center.Layout(gtx, func(gtx C) D {
		note := label(s.th, 15, "A decrypted PS4 memory.dat. The file you open is never overwritten.", colorMuted)
		note.Alignment = text.Middle
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(heading(s.th, 22, "Open a save").Layout),
			layout.Rigid(gap(8)),
			layout.Rigid(note.Layout),
			layout.Rigid(gap(24)),
			layout.Rigid(button(s.th, &s.open, "Open...", buttonMain, !s.busy)),
		)
	})
}

// problem is what keeps the open file from being saved as it stands, worded
// for the footer, or "". Each page names its own; the first found shows.
func (s *State) problem() string {
	for _, p := range []page{pageGameplay, pageNetwork, pageRewards} {
		if msg := s.pageProblem(p); msg != "" {
			return msg
		}
	}
	return ""
}

// pageProblem is problem for one page: the view's own report of what is typed
// in it, then the rules the save would check.
func (s *State) pageProblem(p page) string {
	f := s.file
	if f == nil {
		return ""
	}
	switch p {
	case pageNetwork:
		if msg := s.network.problem(); msg != "" {
			return msg
		}
		if err := netparam.Validate(f.net, f.netWas); err != nil {
			return sentence(err.Error())
		}
	case pageRewards:
		if msg := s.rewards.problem(); msg != "" {
			return msg
		}
		return f.rewardsProblem()
	}
	return ""
}

// sentence capitalises a message and ends it with a full stop.
func sentence(msg string) string {
	if msg == "" {
		return msg
	}
	msg = strings.ToUpper(msg[:1]) + msg[1:]
	if !strings.HasSuffix(msg, ".") {
		msg += "."
	}
	return msg
}

// askDiscard confirms before the screen goes back to the file's values.
func (s *State) askDiscard(changes int) {
	s.dialog = &dialog{title: fmt.Sprintf("Discard %d %s?", changes, plural(changes, "change", "changes")), width: 440, confirm: "Discard",
		onConfirm: func() {
			s.file.discard()
			s.setStatus("Changes discarded.", false)
		}}
}

// plural is the singular for one, else the plural.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// note is a line about the open file as a whole, with its "?" popup.
type note struct {
	text string
	info infoTopic
}

// notes are the file bar's right side: what differs about the file, and what
// it makes read-only.
func (f *file) notes() []note {
	var out []note
	if len(f.save.Warnings) > 0 {
		var secs []infoSection
		for _, w := range f.save.Warnings {
			secs = append(secs, infoSection{text: w})
		}
		out = append(out, note{"Different regulation", infoTopic{title: "Different regulation", sections: secs}})
	}
	var parts, secs []string
	if f.playErr != nil {
		parts, secs = append(parts, "Gameplay"), append(secs, f.playErr.Error())
	}
	if f.rewErr != nil {
		parts = append(parts, "Rewards")
		if f.playErr == nil || f.rewErr.Error() != f.playErr.Error() {
			secs = append(secs, f.rewErr.Error())
		}
	}
	if len(parts) > 0 {
		var sections []infoSection
		for _, t := range secs {
			sections = append(sections, infoSection{text: strings.ToUpper(t[:1]) + t[1:] + "."})
		}
		sections = append(sections, infoSection{text: "Network stays editable."})
		out = append(out, note{strings.Join(parts, " and ") + " read-only", infoTopic{title: "Read-only", sections: sections}})
	}
	return out
}
