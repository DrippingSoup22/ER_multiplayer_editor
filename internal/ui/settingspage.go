package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// settingsUI is the widget state of the Settings page.
type settingsUI struct {
	themes     [5]widget.Clickable
	fonts      [2]widget.Clickable
	fullScreen widget.Bool
	reset      widget.Clickable
}

var (
	helpFullScreen = infoTopic{title: "Full screen", sections: []infoSection{
		{head: headWhat, text: "The editor fills the screen, and starts that way. There is no title bar then: press Esc to close the editor."},
	}}
	helpReset = infoTopic{title: "Reset to vanilla", sections: []infoSection{
		{head: headWhat, text: "Sets every page to the values the game ships (1.17.3), including the few Network settings the page does not show; the summary before saving lists each one it changes. Nothing is written until you save, and Discard takes it back."},
		{head: "Skipped", text: "A page the file does not let the editor write, a Rewards role that is read-only, and the hostile runes when a hostile row holds another effect. The status names what was skipped."},
	}}
)

// settingsWidth is the widest the Settings column goes.
const settingsWidth = unit.Dp(1048)

// Sizes of the Settings tiles, in dp.
const (
	tileMaxWidth = unit.Dp(200)
	tileHeight   = unit.Dp(56)
	tileGap      = unit.Dp(12)
)

// layoutSettings is the Settings page, one column on one left edge: how the
// window looks, then what can be done to the open save.
func (s *State) layoutSettings(gtx C) D {
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(settingsWidth))
	// Five tiles and four gaps fill the column up to 200 dp a tile.
	tileW := min(gtx.Dp(tileMaxWidth), (gtx.Constraints.Max.X-4*gtx.Dp(tileGap))/5)
	var themes, fonts []layout.FlexChild
	for i, key := range themeKeys {
		p := palettes[key]
		tile := s.tile(&s.prefs.themes[i], tileW, themeNames[i], p.panel, p.fg, p.accent, "", s.settings.Theme == key)
		if s.prefs.themes[i].Clicked(gtx) {
			s.settings.Theme = key
			s.applySettings()
		}
		if i > 0 {
			themes = append(themes, layout.Rigid(gap(tileGap)))
		}
		themes = append(themes, layout.Rigid(tile))
	}
	for i, key := range fontKeys {
		tile := s.tile(&s.prefs.fonts[i], tileW, fontNames[i], colorCard, colorText, color.NRGBA{}, typefaceFor(key), s.settings.Font == key)
		if s.prefs.fonts[i].Clicked(gtx) {
			s.settings.Font = key
			s.applySettings()
		}
		if i > 0 {
			fonts = append(fonts, layout.Rigid(gap(tileGap)))
		}
		fonts = append(fonts, layout.Rigid(tile))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(label(s.th, 13, "Theme", colorMuted).Layout),
		layout.Rigid(gap(8)),
		layout.Rigid(func(gtx C) D { return layout.Flex{}.Layout(gtx, themes...) }),
		layout.Rigid(gap(24)),
		layout.Rigid(label(s.th, 13, "Font", colorMuted).Layout),
		layout.Rigid(gap(8)),
		layout.Rigid(func(gtx C) D { return layout.Flex{}.Layout(gtx, fonts...) }),
		layout.Rigid(gap(24)),
		layout.Rigid(label(s.th, 13, "Window", colorMuted).Layout),
		layout.Rigid(gap(8)),
		layout.Rigid(s.fullScreenRow),
		layout.Rigid(gap(32)),
		layout.Rigid(label(s.th, 13, "This save", colorMuted).Layout),
		layout.Rigid(gap(8)),
		layout.Rigid(s.resetRow),
	)
}

// tile is a choice drawn as itself: a ground, a name in an ink and, for a
// theme, a strip of its accent along the bottom. The chosen one has a ring in
// the current accent. face, when set, is the typeface the name is set in.
func (s *State) tile(clk *widget.Clickable, width int, name string, ground, ink, strip color.NRGBA, face font.Typeface, selected bool) layout.Widget {
	return func(gtx C) D {
		return clk.Layout(gtx, func(gtx C) D {
			size := image.Pt(width, gtx.Dp(tileHeight))
			rr := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(6))
			paint.FillShape(gtx.Ops, ground, rr.Op(gtx.Ops))
			if strip.A != 0 {
				clipped := rr.Push(gtx.Ops)
				paint.FillShape(gtx.Ops, strip, clip.Rect(image.Rect(0, size.Y-gtx.Dp(4), size.X, size.Y)).Op())
				clipped.Pop()
			}
			edge, edgeWidth := colorCardEdge, unit.Dp(1)
			if selected {
				edge, edgeWidth = colorAccent, 2
			}
			paint.FillShape(gtx.Ops, edge, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(edgeWidth))}.Op())
			l := label(s.th, 15, name, ink)
			if face != "" {
				l.Font.Typeface = face
			}
			gtx.Constraints = layout.Exact(image.Pt(size.X, size.Y-gtx.Dp(4)))
			layout.W.Layout(gtx, func(gtx C) D {
				return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx C) D { return layout.Center.Layout(gtx, oneLine(l).Layout) })
			})
			return D{Size: size}
		})
	}
}

// fullScreenRow is the full screen switch, its name and its "?".
func (s *State) fullScreenRow(gtx C) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(s.fullScreenControl),
		layout.Rigid(gap(12)),
		layout.Rigid(label(s.th, 15, "Full screen", colorText).Layout),
		layout.Rigid(gap(8)),
		layout.Rigid(s.helpMark("setting-full-screen", helpFullScreen)),
	)
}

// fullScreenControl is applied at once and kept, so the next start opens the
// same way.
func (s *State) fullScreenControl(gtx C) D {
	if s.prefs.fullScreen.Update(gtx) {
		s.settings.FullScreen = s.prefs.fullScreen.Value
		s.applySettings()
		s.applyWindowMode()
	}
	return switchStyle(s.th, &s.prefs.fullScreen, "Full screen").Layout(gtx)
}

// switchStyle is a switch in the palette's colours.
func switchStyle(th *material.Theme, b *widget.Bool, desc string) material.SwitchStyle {
	sw := material.Switch(th, b, desc)
	// A track clearly off the ground, and an off knob bright enough that a
	// disabled one (which Gio dims) reads differently.
	sw.Color.Track, sw.Color.Disabled, sw.Color.Enabled = mix(colorControl, colorMuted, 0.4), mix(colorMuted, colorText, 0.5), colorAccent
	return sw
}

// resetRow is the button that stages the shipped values on every page, after
// a confirm, and its "?". It needs an open file.
func (s *State) resetRow(gtx C) D {
	enabled := s.file != nil && !s.busy
	if s.prefs.reset.Clicked(gtx) && enabled {
		s.askReset()
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(button(s.th, &s.prefs.reset, "Reset to vanilla", buttonPlain, enabled)),
		layout.Rigid(gap(8)),
		layout.Rigid(s.helpMark("setting-reset", helpReset)),
	)
}
