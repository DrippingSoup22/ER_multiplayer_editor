package ui

import (
	"strings"

	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/unit"
)

// The window the editor opens in when it is not full screen, and the least it
// may be made.
const (
	windowWidth, windowHeight       = unit.Dp(1180), unit.Dp(760)
	windowMinWidth, windowMinHeight = unit.Dp(980), unit.Dp(600)
)

// FullScreen reports whether the editor fills the screen.
func (s *State) FullScreen() bool { return s.settings.FullScreen }

// WindowOptions are the window's options at creation. Full screen comes after
// Size, because the options apply in order and Size puts the mode back to
// Windowed.
func (s *State) WindowOptions() []app.Option {
	options := []app.Option{
		app.Title("ER Multiplayer Editor"),
		app.Size(windowWidth, windowHeight),
		app.MinSize(windowMinWidth, windowMinHeight),
	}
	if s.FullScreen() {
		options = append(options, app.Fullscreen.Option())
	}
	return options
}

// applyWindowMode puts the window in the mode Settings now says: full screen,
// or a window of the default size, which Size sets.
func (s *State) applyWindowMode() {
	if s.window == nil {
		return
	}
	if s.FullScreen() {
		s.window.Option(app.Fullscreen.Option())
		return
	}
	s.window.Option(app.Size(windowWidth, windowHeight))
}

// EnsureFullScreen asks for full screen again; main calls it on the first
// frame, in case a driver applies the creation options before the window can
// take them. Gio's Windows driver keeps no record of the mode it last set, so
// the ask costs nothing when the window is full screen already.
func (s *State) EnsureFullScreen() {
	if s.FullScreen() {
		s.window.Option(app.Fullscreen.Option())
	}
}

// escaped reports whether Esc was pressed this frame, and takes the press: the
// first reader in a frame gets it, so the order of the readers is the order of
// who is closed first (an open list, a dialog, then the quit question).
func escaped(gtx C) bool {
	pressed := false
	for {
		got, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			return pressed
		}
		if e, isKey := got.(key.Event); isKey && e.State == key.Press {
			pressed = true
		}
	}
}

// askQuit opens the dialog that asks whether to close the editor. A full
// screen window has no title bar to close it from, so Esc asks. It says what
// closing loses, when something is.
func (s *State) askQuit() {
	d := &dialog{title: "Close the editor?", width: 440, confirm: "Close", onConfirm: s.close}
	text := ""
	if s.file != nil && s.file.anyChange() {
		d.confirm, text = "Close without saving", "Unsaved changes will be lost."
	}
	if s.busy {
		text = "A save is still running. " + text
	}
	if text != "" {
		d.body = textBody(s.th, strings.TrimSpace(text))
	}
	s.dialog = d
}

// close closes the window, as the title bar's close button would.
func (s *State) close() {
	if s.window != nil {
		s.window.Perform(system.ActionClose)
	}
}
