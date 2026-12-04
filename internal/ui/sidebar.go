package ui

import (
	"image"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

const (
	sidebarWidth = unit.Dp(200)
	navRowHeight = unit.Dp(40)
	sidebarPad   = unit.Dp(20) // the app name and the row labels start here, the dot ends here
)

// mark is what the dot after a sidebar item says.
type mark int

const (
	markNone    mark = iota
	markChanged      // unsaved changes
	markError        // values that cannot be saved
)

// pageMark is the dot of a page: red when it holds a value that cannot be
// saved, the glow colour when it holds unsaved changes.
func (s *State) pageMark(p page) mark {
	switch {
	case s.file == nil:
		return markNone
	case s.pageProblem(p) != "":
		return markError
	case s.file.changed(p):
		return markChanged
	}
	return markNone
}

// layoutSidebar is the app's name in the top band, the three pages under it,
// and Settings centred in the bottom band. The selected row has the accent bar
// and wash; a dot marks a page with unsaved changes or values that cannot be
// saved.
func (s *State) layoutSidebar(gtx C) D {
	size := image.Pt(gtx.Dp(sidebarWidth), gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	paint.FillShape(gtx.Ops, colorBg, clip.Rect{Max: size}.Op())
	band := gtx.Dp(barHeight)

	// "Multiplayer" is centred in its band and shares the file name's baseline.
	title := shifted(baselineOffset(gtx, s.th, 15)-baselineOffset(gtx, s.th, 18),
		label(s.th, 18, "Multiplayer", colorText).Layout)
	func() {
		defer op.Offset(image.Pt(gtx.Dp(sidebarPad), 0)).Push(gtx.Ops).Pop()
		bandGtx := gtx // a copy: the rows below need the sidebar's own constraints
		bandGtx.Constraints = layout.Exact(image.Pt(size.X-gtx.Dp(sidebarPad), band))
		middle(title)(bandGtx)
	}()

	pages := []page{pageGameplay, pageNetwork, pageRewards}
	y := band + gtx.Dp(12)
	for _, p := range pages {
		s.navRow(gtx, y, p)
		y += gtx.Dp(navRowHeight)
	}
	s.navRow(gtx, size.Y-band+(band-gtx.Dp(navRowHeight))/2, pageSettings)
	return D{Size: size}
}

// navRow draws the sidebar row of page p with its top at y.
func (s *State) navRow(gtx C, y int, p page) {
	defer op.Offset(image.Pt(0, y)).Push(gtx.Ops).Pop()
	width := gtx.Constraints.Max.X
	gtx.Constraints = layout.Exact(image.Pt(width, gtx.Dp(navRowHeight)))
	clk := &s.nav[p]
	if clk.Clicked(gtx) {
		s.gameplay.selected, s.network.selected = noRow, "" // a page opens on its presentation
		if s.page != p {
			s.page = p
			// A box left holding bad text must not keep reporting from a page
			// that is no longer drawn: drop the focus and what the boxes said.
			gtx.Execute(key.FocusCmd{})
			clear(s.network.typedBad)
			clear(s.rewards.typedBad)
		}
	}
	clk.Layout(gtx, func(gtx C) D {
		selected := s.page == p
		return selectRow(gtx, selected, func(gtx C) D {
			ink := colorMuted
			switch {
			case selected:
				ink = colorText
			case clk.Hovered():
				paint.FillShape(gtx.Ops, colorControl, clip.Rect{Max: gtx.Constraints.Max}.Op())
				ink = colorText
			}
			layout.Inset{Left: sidebarPad, Right: sidebarPad}.Layout(gtx, middle(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, label(s.th, 15, pageNames[p], ink).Layout),
					layout.Rigid(func(gtx C) D { return markDot(gtx, s.pageMark(p)) }),
				)
			}))
			return D{Size: gtx.Constraints.Max}
		})
	})
}

// markDot is a small dot after a sidebar item; none reserves no room.
func markDot(gtx C, m mark) D {
	if m == markNone {
		return D{}
	}
	size := gtx.Dp(7)
	c := colorGlow
	if m == markError {
		c = colorError
	}
	paint.FillShape(gtx.Ops, c, clip.Ellipse{Max: image.Pt(size, size)}.Op(gtx.Ops))
	return D{Size: image.Pt(size, size)}
}
