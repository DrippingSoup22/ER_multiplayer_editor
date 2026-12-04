package ui

import (
	"image"
	"image/color"
	"regexp"
	"slices"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The explanation panel Network and Gameplay share: a scrolling column that
// explains the selected row. A page builds a panelDoc from blocks, in the order
// its spec gives, and the panel sets them out.

type blockKind int

const (
	blockShort   blockKind = iota // a tinted summary: the sentence, then a key column of what to do
	blockSection                  // a head and paragraphs
	blockCaution                  // like a section, the head in the warning colour
	blockError                    // like a section, the head in the error colour
	blockRule                     // a hairline
)

// panelBlock is one block of the panel.
type panelBlock struct {
	kind  blockKind
	head  string
	paras []string // a short block's first is the sentence, the rest "Key → text" lines
}

// shortBlock is the tinted summary: text is the sentence, then one line per
// key ("Raise → ...", "Lower → ..."); keys are single words.
func shortBlock(head, text string) panelBlock {
	return panelBlock{kind: blockShort, head: head, paras: splitLines(text)}
}

func sectionBlock(head string, paras ...string) panelBlock {
	return panelBlock{kind: blockSection, head: head, paras: paras}
}

func cautionBlock(paras ...string) panelBlock {
	return panelBlock{kind: blockCaution, head: headCaution, paras: paras}
}

func errorBlock(paras ...string) panelBlock {
	return panelBlock{kind: blockError, head: "Error", paras: paras}
}

func ruleBlock() panelBlock { return panelBlock{kind: blockRule} }

// splitLines is text's non-empty lines.
func splitLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// splitParagraphs is text's non-empty paragraphs (blank-line separated).
func splitParagraphs(text string) []string {
	var out []string
	for _, p := range strings.Split(text, "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// numberUnit finds a number and its unit (m or s) set apart by a plain space.
var numberUnit = regexp.MustCompile(`(\d) ([ms])\b`)

// tight keeps each number with its unit ("30 m") on one line, with a no-break
// space between them.
func tight(text string) string { return numberUnit.ReplaceAllString(text, "${1}\u00a0${2}") }

// panelDoc is what the panel shows.
type panelDoc struct {
	title  string
	facts  string // one muted line under the title ("Vanilla 20 · Range 4-20"); "" for none
	blocks []panelBlock
}

// panelUI is a panel's widget state; each page that has a panel owns one.
type panelUI struct {
	list  widget.List
	shown string
}

// Spacings of the panel, in dp.
const (
	panelBlockGap = 16 // between blocks
	panelHeadGap  = 8  // head to its text
	panelParaGap  = 10 // between paragraphs
)

// layout draws doc in the constraints' width and height. selection names what
// the panel explains: the list returns to the top when it changes.
func (p *panelUI) layout(gtx C, th *material.Theme, selection string, doc panelDoc) (dims D) {
	if p.shown != selection {
		p.shown = selection
		p.list.Position = layout.Position{}
	}
	p.list.Axis = layout.Vertical
	doc.facts = tight(doc.facts)
	items := []layout.Widget{func(gtx C) D { return p.header(gtx, th, doc) }}
	for _, b := range doc.blocks {
		b.paras = slices.Clone(b.paras)
		for i, para := range b.paras {
			b.paras[i] = tight(para)
		}
		items = append(items, gap(panelBlockGap), panelBlockWidget(th, b))
	}
	ls := material.List(th, &p.list)
	ls.AnchorStrategy = material.Overlay
	ls.Indicator.Color, ls.Indicator.HoverColor = colorDim, colorMuted
	// The list is 12 dp wider than the panel, so its scrollbar sits in the
	// padding beside it and the text ends on the panel's own right edge.
	panelW, bar := gtx.Constraints.Max.X, gtx.Dp(12)
	gtx.Constraints.Max.X += bar
	dims = ls.Layout(gtx, len(items), func(gtx C, i int) D {
		return layout.Inset{Right: 12}.Layout(gtx, items[i])
	})
	if p.list.Position.BeforeEnd { // more below: fade the last lines out, not cut
		fade(gtx, panelW+bar, dims.Size.Y)
	}
	dims.Size.X = panelW
	return dims
}

// header is the title and the facts line.
func (p *panelUI) header(gtx C, th *material.Theme, doc panelDoc) D {
	kids := []layout.FlexChild{layout.Rigid(label(th, 18, doc.title, colorText).Layout)}
	if doc.facts != "" {
		kids = append(kids, layout.Rigid(gap(4)), layout.Rigid(label(th, 13, doc.facts, colorMuted).Layout))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// paragraph is body text: 15 sp on a 20 dp line.
func paragraph(th *material.Theme, txt string, c color.NRGBA) material.LabelStyle {
	l := label(th, 15, txt, c)
	l.LineHeight, l.LineHeightScale = 20, 1 // Gio multiplies LineHeight by a scale of 1.2 otherwise
	return l
}

// panelBlockWidget draws one block.
func panelBlockWidget(th *material.Theme, b panelBlock) layout.Widget {
	return func(gtx C) D {
		if b.kind == blockRule {
			return hline(gtx)
		}
		headColor := colorMuted
		switch b.kind {
		case blockCaution:
			headColor = colorWarn
		case blockError:
			headColor = colorError
		}
		var content layout.Widget
		switch b.kind {
		case blockShort:
			content = shortContent(th, b.paras)
		default:
			content = func(gtx C) D {
				var kids []layout.FlexChild
				for i, para := range b.paras {
					if i > 0 {
						kids = append(kids, layout.Rigid(gap(panelParaGap)))
					}
					kids = append(kids, layout.Rigid(paragraph(th, para, colorText).Layout))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			}
		}
		kids := []layout.FlexChild{layout.Rigid(content)}
		if b.head != "" {
			kids = []layout.FlexChild{layout.Rigid(label(th, 13, b.head, headColor).Layout), layout.Rigid(gap(panelHeadGap)), layout.Rigid(content)}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	}
}

// shortContent is the tinted block: the sentence, then the keyed lines in two
// columns, the key column as wide as its widest key. Where the text would be
// left too narrow, each key sits above its text instead.
func shortContent(th *material.Theme, paras []string) layout.Widget {
	return func(gtx C) D {
		type keyed struct{ key, text string }
		sentence, keys, keyW := "", []keyed(nil), 0
		for i, para := range paras {
			key, text, found := strings.Cut(para, "→")
			if !found {
				if i == 0 {
					sentence = para
				} else {
					keys = append(keys, keyed{"", para})
				}
				continue
			}
			k := keyed{strings.TrimSpace(key), strings.TrimSpace(text)}
			keys = append(keys, k)
			keyW = max(keyW, textWidth(gtx, th, 15, k.key))
		}
		stacked := gtx.Constraints.Max.X-gtx.Dp(24)-keyW-gtx.Dp(12) < gtx.Dp(140)
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return surface(gtx, colorControl, colorCardEdge, 6, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(12).Layout(gtx, func(gtx C) D {
				var kids []layout.FlexChild
				if sentence != "" {
					kids = append(kids, layout.Rigid(paragraph(th, sentence, colorText).Layout))
				}
				for _, k := range keys {
					between := unit.Dp(8)
					if stacked {
						between = 12
					}
					kids = append(kids, layout.Rigid(gap(between)), layout.Rigid(func(gtx C) D {
						if stacked && k.key != "" {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(paragraph(th, k.key, colorMuted).Layout),
								layout.Rigid(paragraph(th, k.text, colorText).Layout),
							)
						}
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								gtx.Constraints.Min.X, gtx.Constraints.Max.X = 0, keyW
								d := paragraph(th, k.key, colorMuted).Layout(gtx)
								return D{Size: image.Pt(keyW+gtx.Dp(12), d.Size.Y), Baseline: d.Baseline}
							}),
							layout.Flexed(1, paragraph(th, k.text, colorText).Layout),
						)
					}))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		})
	}
}

// withPanel lays a page's left column and its explanation panel side by side,
// both from the content's top edge: the panel panelWidth wide, 24 dp from the
// column (16 when compact), so Network and Gameplay put theirs in one place.
func withPanel(gtx C, left, panel layout.Widget) D {
	size := gtx.Constraints.Max
	gapW := gtx.Dp(16)
	if isWide(gtx) {
		gapW = gtx.Dp(24)
	}
	panelW := panelWidth(gtx, size.X)
	leftW := size.X - gapW - panelW
	column := func(w int, c layout.Widget) layout.Widget {
		return func(gtx C) D {
			gtx.Constraints = layout.Exact(image.Pt(w, size.Y))
			return c(gtx)
		}
	}
	layout.Flex{}.Layout(gtx,
		layout.Rigid(column(leftW, left)),
		layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gapW, 0)} }),
		layout.Rigid(column(panelW, panel)),
	)
	return D{Size: size}
}

// fade covers the bottom 24 dp of a width x height area with a gradient to the
// panel ground, so text running off the edge dissolves instead of being cut.
func fade(gtx C, width, height int) {
	h := min(gtx.Dp(24), height)
	top := height - h
	paint.LinearGradientOp{
		Stop1: f32.Pt(0, float32(top)), Stop2: f32.Pt(0, float32(height)),
		Color1: alpha(colorPanel, 0), Color2: colorPanel,
	}.Add(gtx.Ops)
	defer clip.Rect(image.Rect(0, top, width, height)).Push(gtx.Ops).Pop()
	paint.PaintOp{}.Add(gtx.Ops)
}
