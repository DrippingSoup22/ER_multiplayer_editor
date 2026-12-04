package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// dialog is a card over a dimmed window; nothing behind it takes input. With a
// confirm label it asks (Cancel and the label); without one it only informs
// (Close). noFooter has no buttons at all, and an x in the title row closes it.
type dialog struct {
	title     string
	width     unit.Dp // narrowed to fit the window
	height    unit.Dp // 0 fits the content, else the card is this tall (or the window's height, if less)
	noFooter  bool
	body      layout.Widget // nil for none
	confirm   string
	onConfirm func()
	onClose   func()

	scrim, cardArea, ok, cancel, closeX widget.Clickable
}

// update reports whether the dialog was answered, and whether it was confirmed.
func (d *dialog) update(gtx C) (done, confirmed bool) {
	if d.ok.Clicked(gtx) {
		return true, true
	}
	return d.cancel.Clicked(gtx) || d.closeX.Clicked(gtx) || d.scrim.Clicked(gtx), false
}

func (d *dialog) layout(gtx C, th *material.Theme) {
	size := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, colorScrim, clip.Rect{Max: size}.Op())
	d.scrim.Layout(gtx, func(gtx C) D { return D{Size: size} })
	layout.Center.Layout(gtx, func(gtx C) D {
		width := min(gtx.Dp(d.width), size.X-gtx.Dp(48))
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
		gtx.Constraints.Max.Y = size.Y - gtx.Dp(64)
		if d.height > 0 {
			gtx.Constraints.Max.Y = min(gtx.Dp(d.height), gtx.Constraints.Max.Y)
			gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
		}
		return d.cardArea.Layout(gtx, func(gtx C) D {
			return surface(gtx, colorPanel, colorCardEdge, 6, func(gtx C) D {
				return layout.UniformInset(pagePad).Layout(gtx, func(gtx C) D { return d.content(gtx, th) })
			})
		})
	})
}

// content is the title row, the body in what room is left, and the buttons
// pinned at the bottom right.
func (d *dialog) content(gtx C, th *material.Theme) D {
	title := func(gtx C) D {
		kids := []layout.FlexChild{layout.Flexed(1, heading(th, 18, d.title).Layout)}
		if d.noFooter {
			kids = append(kids, layout.Rigid(iconButton(th, &d.closeX, "×", true)))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	}
	footer := func(gtx C) D {
		buttons := []layout.FlexChild{layout.Rigid(button(th, &d.ok, "Close", buttonPlain, true))}
		if d.confirm != "" {
			buttons = []layout.FlexChild{
				layout.Rigid(button(th, &d.cancel, "Cancel", buttonPlain, true)),
				layout.Rigid(gap(8)),
				layout.Rigid(button(th, &d.ok, d.confirm, buttonMain, true)),
			}
		}
		return layout.E.Layout(gtx, func(gtx C) D { return layout.Flex{Alignment: layout.Middle}.Layout(gtx, buttons...) })
	}
	measure := func(w layout.Widget) int {
		macro := op.Record(gtx.Ops)
		probe := gtx
		probe.Constraints.Min = image.Point{}
		dims := w(probe)
		macro.Stop()
		return dims.Size.Y
	}
	kids := []layout.FlexChild{layout.Rigid(title)}
	used := measure(title)
	if d.body != nil {
		used += gtx.Dp(16)
	}
	if !d.noFooter {
		used += measure(footer) + gtx.Dp(24)
	}
	if d.body != nil {
		body := func(gtx C) D {
			gtx.Constraints.Max.Y = max(gtx.Constraints.Max.Y-used, 0)
			return d.body(gtx)
		}
		if d.height > 0 {
			kids = append(kids, layout.Rigid(gap(16)), layout.Flexed(1, d.body))
		} else {
			kids = append(kids, layout.Rigid(gap(16)), layout.Rigid(body))
		}
	}
	if !d.noFooter {
		kids = append(kids, layout.Rigid(gap(24)), layout.Rigid(footer))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// textBody is a confirm dialog's sentence.
func textBody(th *material.Theme, txt string) layout.Widget {
	return paragraph(th, txt, colorText).Layout
}

// listScrolls reports whether a laid-out list has more than it shows.
func listScrolls(list *widget.List) bool {
	p := list.Position
	return p.BeforeEnd || p.First > 0 || p.Offset > 0
}

// scrollingList is a popup's list of n rows. Only a list that scrolls reserves
// its scroll bar and a gutter of the given width; one that fits keeps its text
// to the card's padding, so the right edge matches the left. It reads whether
// it scrolled in the last frame, and asks for another when that changes.
func scrollingList(gtx C, th *material.Theme, list *widget.List, n int, gutter unit.Dp, row func(gtx C, i int) D) D {
	scrolled := listScrolls(list)
	ls := material.List(th, list)
	ls.Indicator.Color, ls.Indicator.HoverColor = colorDim, colorMuted
	if !scrolled {
		ls.AnchorStrategy = material.Overlay
	}
	dims := ls.Layout(gtx, n, func(gtx C, i int) D {
		if !scrolled {
			return row(gtx, i)
		}
		return layout.Inset{Right: gutter}.Layout(gtx, func(gtx C) D { return row(gtx, i) })
	})
	if listScrolls(list) != scrolled {
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}
