package ui

import (
	"image"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The window carries no explanatory lines. A thing that needs explaining has a
// "?" after its name, and the "?" opens one popup: a title, then short labelled
// sections, only those that apply.

// infoSection is one labelled part of a popup. A caution section's head is in
// the warning colour; an empty head makes the text span the popup.
type infoSection struct {
	head, text string
	caution    bool
}

// infoTopic is one popup.
type infoTopic struct {
	title    string
	sections []infoSection
}

// The section heads, in the order they appear.
const (
	headWhat    = "What it does"
	headVanilla = "Vanilla"
	headInGame  = "In game"
	headCaution = "Caution"
)

// showInfo opens a popup.
func (s *State) showInfo(t infoTopic) {
	s.dialog = &dialog{title: t.title, width: 560, body: infoBody(s.th, &widget.List{}, t)}
}

// infoHeadWidth is the popup's column of section heads.
const infoHeadWidth = unit.Dp(120)

// infoBody is a popup's sections in a scrolling list: the head in a column on
// the left, the text beside it, a hairline between sections.
func infoBody(th *material.Theme, list *widget.List, t infoTopic) layout.Widget {
	list.Axis = layout.Vertical
	return func(gtx C) D {
		return scrollingList(gtx, th, list, len(t.sections), 12, func(gtx C, i int) D {
			sec := t.sections[i]
			row := func(gtx C) D {
				body := paragraph(th, sec.text, colorText)
				if sec.head == "" {
					return body.Layout(gtx)
				}
				headColor := colorMuted
				if sec.caution {
					headColor = colorWarn
				}
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(infoHeadWidth), gtx.Dp(infoHeadWidth)
						return label(th, 13, sec.head, headColor).Layout(gtx)
					}),
					layout.Flexed(1, body.Layout),
				)
			}
			kids := []layout.FlexChild{layout.Rigid(row)}
			if i > 0 {
				kids = []layout.FlexChild{layout.Rigid(gap(12)), layout.Rigid(hline), layout.Rigid(gap(12)), layout.Rigid(row)}
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
	}
}

// helpRing draws the round "?" in a square of the given size; lit is the pointer
// being over it.
func helpRing(gtx C, th *material.Theme, size unit.Dp, lit bool) D {
	side := gtx.Dp(size)
	ring := image.Rectangle{Max: image.Pt(side, side)}
	ink := colorMuted
	if lit {
		ink = colorAccent
	}
	paint.FillShape(gtx.Ops, ink, clip.Stroke{Path: clip.Ellipse(ring).Path(gtx.Ops), Width: float32(gtx.Dp(1.2))}.Op())
	pointer.CursorPointer.Add(gtx.Ops)
	mark := label(th, 12, "?", ink)
	mark.Alignment = text.Middle
	gtx.Constraints = layout.Exact(ring.Max)
	layout.Center.Layout(gtx, mark.Layout)
	return D{Size: ring.Max}
}

// helpMark is a "?" that opens the popup t; key tells its clickable apart.
func (s *State) helpMark(key string, t infoTopic) layout.Widget {
	return func(gtx C) D {
		clk := s.mark(key)
		if clk.Clicked(gtx) {
			s.showInfo(t)
		}
		return clk.Layout(gtx, func(gtx C) D { return helpRing(gtx, s.th, ringSize, clk.Hovered()) })
	}
}

// mark is the clickable behind a "?" key.
func (s *State) mark(key string) *widget.Clickable {
	clk, ok := s.marks[key]
	if !ok {
		clk = &widget.Clickable{}
		s.marks[key] = clk
	}
	return clk
}
