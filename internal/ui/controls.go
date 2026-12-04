package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The controls the views share, so every page's slider and number box look and
// behave alike.

// sliderMin is the narrowest a slider is drawn: a shorter track is hidden
// rather than cramped, and the row keeps its columns.
const sliderMin = unit.Dp(80)

// slider draws a track with a knob and a muted tick at the vanilla position
// (0 to 1). The fill is accent only while the value differs from the file's
// (changed). Under 80 dp wide nothing is drawn and the value cannot be dragged.
func slider(fl *widget.Float, vanilla float32, changed, enabled bool) layout.Widget {
	return func(gtx C) D {
		thumb := gtx.Dp(8)
		height := gtx.Dp(28)
		width := gtx.Constraints.Max.X
		if width < gtx.Dp(sliderMin) {
			return D{Size: image.Pt(width, height)}
		}
		inner := width - 2*thumb
		off := op.Offset(image.Pt(thumb, 0)).Push(gtx.Ops)
		gtx.Constraints.Min = image.Pt(inner, height)
		fl.Layout(gtx, layout.Horizontal, unit.Dp(8))
		off.Pop()

		track, fillC, knob := colorInputEdge, alpha(colorMuted, 0x90), colorAccent
		switch {
		case !enabled:
			fillC, knob = colorDim, colorDim
		case changed:
			fillC = colorAccent
		}
		mid, trackH := height/2, gtx.Dp(4)
		x := thumb + int(min(max(fl.Value, 0), 1)*float32(inner))
		rect := func(x0, x1 int) clip.Op {
			return clip.UniformRRect(image.Rect(x0, mid-trackH/2, x1, mid+trackH/2), trackH/2).Op(gtx.Ops)
		}
		paint.FillShape(gtx.Ops, track, rect(thumb, thumb+inner))
		if x > thumb {
			paint.FillShape(gtx.Ops, fillC, rect(thumb, x))
		}
		// A vanilla value at an end of the track is drawn inside its rounded cap,
		// so the mark never reads as a bracket closing the track.
		inset := gtx.Dp(3)
		tick := min(max(thumb+int(vanilla*float32(inner)), thumb+inset), thumb+inner-inset)
		paint.FillShape(gtx.Ops, colorMuted, clip.Rect(image.Rect(tick-1, mid-gtx.Dp(7), tick+1, mid+gtx.Dp(7))).Op())
		paint.FillShape(gtx.Ops, knob, clip.Ellipse(image.Rect(x-thumb, mid-thumb, x+thumb, mid+thumb)).Op(gtx.Ops))
		return D{Size: image.Pt(width, height)}
	}
}

// boxWidth is every number box's width.
const boxWidth = unit.Dp(64)

// inputBox is a single-line number box, 64 dp wide and height dp tall, its
// digits right-aligned in ink. A suffix such as "%" sits inside at the right.
// invalid draws the error edge; an editor with the keyboard has the accent
// one. It is disabled when the context is.
func inputBox(th *material.Theme, ed *widget.Editor, ink color.NRGBA, suffix string, invalid bool, height unit.Dp) layout.Widget {
	return func(gtx C) D {
		w, h := gtx.Dp(boxWidth), gtx.Dp(height)
		gtx.Constraints.Min, gtx.Constraints.Max = image.Pt(w, h), image.Pt(w, h)
		edge := colorInputEdge
		switch {
		case invalid:
			edge = colorError
		case gtx.Focused(ed):
			edge = colorAccent
		}
		if !gtx.Enabled() {
			ink = colorDim
		}
		ed.Alignment, ed.SingleLine = text.End, true
		return surface(gtx, colorInput, edge, 4, func(gtx C) D {
			return layout.Inset{Left: 8, Right: 8}.Layout(gtx, middle(func(gtx C) D {
				kids := []layout.FlexChild{layout.Flexed(1, func(gtx C) D {
					e := material.Editor(th, ed, "")
					e.Color, e.TextSize = ink, 15
					return e.Layout(gtx)
				})}
				if suffix != "" {
					kids = append(kids, layout.Rigid(gap(2)), layout.Rigid(label(th, 13, suffix, colorMuted).Layout))
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
			}))
		})
	}
}
