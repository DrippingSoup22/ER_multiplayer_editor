package ui

import (
	"image"
	"image/color"
	"math"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The palettes are ER Summoning Editor's five (same author): Spirit, the cold
// default; Light, warm paper; Elden Ring, the game's own menus; and two of an
// old book, Parchment and Leather. Every colour the window draws comes from the
// chosen palette, on every page.
//
// The colours are read during layout on the frame goroutine, and usePalette
// writes them on the same goroutine (from Settings), so nothing guards them.
// Each palette sets every one of them.
var (
	colorBg         color.NRGBA // the window ground
	colorPanel      color.NRGBA // the page panel, the footer and menus: a step off the ground
	colorText       color.NRGBA
	colorMuted      color.NRGBA // secondary text
	colorDim        color.NRGBA // hints and disabled text: the muted colour, fainter
	colorCard       color.NRGBA // a group of controls, a step off the panel
	colorCardEdge   color.NRGBA // dividers and card edges
	colorRule       color.NRGBA // the rule under a card's or table's header: plainer than the rows' own
	colorInput      color.NRGBA // fields and tracks: recessed, below the panel
	colorInputEdge  color.NRGBA
	colorControl    color.NRGBA // a control a player can press sits above its panel
	colorHover      color.NRGBA // a control under the pointer
	colorSelected   color.NRGBA // the chosen row, and the ground of a notice
	colorWash       color.NRGBA // the selected row: the card with a little accent mixed in, opaque
	colorSegment    color.NRGBA // the chosen segment: more accent than the wash, to stand off the track
	colorAccent     color.NRGBA // ink: a knob, a focus ring, a changed value
	colorAccentFill color.NRGBA // a ground behind colorText: the main button, a chosen tab
	colorGlow       color.NRGBA // a lit name, the change dot
	colorWarn       color.NRGBA // cautions
	colorError      color.NRGBA // refusals
	colorScrim      color.NRGBA // dims the window behind a dialog
)

type palette struct {
	bg, panel, fg, muted, divider, inputBg, control, card color.NRGBA
	accent, accentFill, glow, warn, error                 color.NRGBA
	scrim, slotEdge, slotFill                             color.NRGBA
	hover                                                 color.NRGBA // a control under the pointer: readable under the text colour
}

// The themes as Settings offers them: the stored keys, and the names shown.
var (
	themeKeys  = []string{"spirit", "light", "elden", "parchment", "leather"}
	themeNames = []string{"Spirit", "Light", "Elden Ring", "Parchment", "Leather"}
)

var palettes = map[string]palette{
	// Spirit: black with blue in it, ash text, and the pale blue-white of a
	// spirit summon. The accent fill is deep so light text reads on it.
	"spirit": {
		bg: rgb(0x0B0E12), panel: rgb(0x121821), fg: rgb(0xD6E2E8), muted: rgb(0x6E7F8C),
		divider: rgb(0x202A35), inputBg: rgb(0x0E141B), control: rgb(0x1E2836), card: rgb(0x161E28),
		accent: rgb(0x7FD4E0), accentFill: rgb(0x1D5E6E), glow: rgb(0xA8ECF2),
		warn: rgb(0xC9945A), error: rgb(0xC0473E),
		scrim: color.NRGBA{A: 0xD0}, slotEdge: rgb(0x3E6A78), slotFill: rgb(0x16202B), hover: rgb(0x3E6A78),
	},
	// Light: warm paper with a slate-blue accent; a control is a step darker
	// than the panel, since nothing is lighter than paper.
	"light": {
		bg: rgb(0xE9E5DC), panel: rgb(0xF8F6F1), fg: rgb(0x24211D), muted: rgb(0x6B6459),
		divider: rgb(0xD3CBBB), inputBg: rgb(0xEFEBE3), control: rgb(0xE2DCD0), card: rgb(0xF2EEE7),
		accent: rgb(0x2F5D8C), accentFill: rgb(0xC3D5E8), glow: rgb(0x1F6F9A),
		warn: rgb(0x9A5E0A), error: rgb(0xA82A22),
		scrim: color.NRGBA{R: 0x24, G: 0x21, B: 0x1D, A: 0x80}, slotEdge: rgb(0x9DB3C8), slotFill: rgb(0xE1E8EF), hover: rgb(0x9DB3C8),
	},
	// Elden Ring: the game's inventory screen: a near-black warm ground, a dim
	// bronze edge, parchment text and the menu's muted gold.
	"elden": {
		bg: rgb(0x0E0C0A), panel: rgb(0x16130F), fg: rgb(0xD8CDB4), muted: rgb(0x8C7E63),
		divider: rgb(0x3A3122), inputBg: rgb(0x110E0B), control: rgb(0x2A231A), card: rgb(0x1B1712),
		accent: rgb(0xB29353), accentFill: rgb(0x55411F), glow: rgb(0xE2C682),
		warn: rgb(0xD9803A), error: rgb(0xC03A2E),
		scrim: color.NRGBA{A: 0xD0}, slotEdge: rgb(0x6B5634), slotFill: rgb(0x221C14), hover: rgb(0x6B5634),
	},
	// Parchment: an aged page, a mid tone so it is never bright, with umber ink
	// and slate blue for the accent.
	"parchment": {
		bg: rgb(0xB39A6E), panel: rgb(0xC9B283), fg: rgb(0x2A1D12), muted: rgb(0x5E4A30),
		divider: rgb(0xA68B5E), inputBg: rgb(0xBFA677), control: rgb(0xB89D6C), card: rgb(0xCFB98C),
		accent: rgb(0x2E4A78), accentFill: rgb(0x93ABCB), glow: rgb(0x1E3A6A),
		warn: rgb(0x7A3C0E), error: rgb(0x8A1C12),
		scrim: color.NRGBA{R: 0x2A, G: 0x1D, B: 0x12, A: 0x90}, slotEdge: rgb(0x7E6646), slotFill: rgb(0xBEA577), hover: rgb(0xD4C097),
	},
	// Leather: the book's dark binding, worn brown panels, the page's golden
	// colour for text and gold leaf for the accent.
	"leather": {
		bg: rgb(0x1A120C), panel: rgb(0x241911), fg: rgb(0xE2CB98), muted: rgb(0x9C8560),
		divider: rgb(0x3E2E1F), inputBg: rgb(0x1D150E), control: rgb(0x36281B), card: rgb(0x2B1F15),
		accent: rgb(0xC9A24E), accentFill: rgb(0x5C4320), glow: rgb(0xEFD38C),
		warn: rgb(0xD9803A), error: rgb(0xCC4A3A),
		scrim: color.NRGBA{A: 0xD0}, slotEdge: rgb(0x6F5535), slotFill: rgb(0x2A1E14), hover: rgb(0x6F5535),
	},
}

// usePalette makes the named theme the colours every layout reads. An unknown
// name is Spirit's.
func usePalette(theme string) {
	p, known := palettes[theme]
	if !known {
		p = palettes["spirit"]
	}
	colorBg, colorPanel, colorText, colorMuted = p.bg, p.panel, p.fg, p.muted
	colorDim = alpha(p.muted, 0xB0)
	colorCard, colorCardEdge = p.card, p.divider
	colorRule = alpha(p.fg, 0x40)
	colorInput, colorInputEdge = p.inputBg, p.divider
	colorControl, colorHover = p.control, p.hover
	colorWash = mix(p.card, p.accent, 0.14)
	colorSegment = mix(p.card, p.accent, 0.32)
	colorSelected = p.slotFill
	colorAccent, colorAccentFill, colorGlow = p.accent, p.accentFill, p.glow
	colorWarn, colorError, colorScrim = p.warn, p.error, p.scrim
}

// Spirit until Settings says otherwise, so a layout drawn before a State exists
// has colours.
func init() { usePalette("spirit") }

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 0xFF}
}

// mix is a blended with b, t of the way, in sRGB.
func mix(a, b color.NRGBA, t float64) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + t*(float64(y)-float64(x)))) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 0xFF}
}

// alpha is c at the given opacity.
func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// The chrome's measures, in dp. Spacing keeps to a 4 dp grid.
const (
	barHeight     = unit.Dp(56) // the file bar, the footer and the sidebar's bands
	pagePad       = unit.Dp(24) // around the content, and between the chrome's edges and its text
	controlHeight = unit.Dp(32) // buttons, fields, switches
	ringSize      = unit.Dp(18) // the "?" ring
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// surface paints w on a rounded background with an optional 1 px edge.
func surface(gtx C, bg, edge color.NRGBA, radius unit.Dp, w layout.Widget) D {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	rr := clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(radius))
	paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
	if edge.A != 0 {
		paint.FillShape(gtx.Ops, edge, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	}
	call.Add(gtx.Ops)
	return dims
}

// fill paints the area w takes with a flat colour.
func fill(gtx C, bg color.NRGBA, w layout.Widget) D {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	paint.FillShape(gtx.Ops, bg, clip.Rect{Max: dims.Size}.Op())
	call.Add(gtx.Ops)
	return dims
}

// gap is empty space.
func gap(dp unit.Dp) layout.Widget {
	return func(gtx C) D { return D{Size: image.Pt(gtx.Dp(dp), gtx.Dp(dp))} }
}

// flexSpacer is an empty Flexed child that claims the space it was given.
func flexSpacer(gtx C) D { return D{Size: gtx.Constraints.Min} }

// hline is a one-pixel divider across the available width.
func hline(gtx C) D { return rule(gtx, colorCardEdge) }

// headerHairline is the hairline under a card's header, the same on every page.
func headerHairline(gtx C) D { return rule(gtx, colorRule) }

func rule(gtx C, c color.NRGBA) D {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
	return D{Size: size}
}

func label(th *material.Theme, size float32, txt string, c color.NRGBA) material.LabelStyle {
	l := material.Label(th, unit.Sp(size), txt)
	l.Color = c
	return l
}

// heading is a card or dialog title. It does not pin a typeface: the window
// has one face at a time and Settings chooses it.
func heading(th *material.Theme, size float32, txt string) material.LabelStyle {
	return label(th, size, txt, colorText)
}

type buttonKind int

const (
	buttonPlain buttonKind = iota
	buttonMain
)

// button is a rounded 32 dp button; a disabled one ignores input and draws
// dim. The main one has an accent edge, so it reads as the main one in every
// palette and never as a disabled one.
func button(th *material.Theme, clk *widget.Clickable, txt string, kind buttonKind, enabled bool) layout.Widget {
	return buttonHeight(th, clk, txt, kind, enabled, 0)
}

// buttonHeight is a button height pixels high (0: the 32 dp control height).
func buttonHeight(th *material.Theme, clk *widget.Clickable, txt string, kind buttonKind, enabled bool, height int) layout.Widget {
	return func(gtx C) D {
		if !enabled {
			gtx = gtx.Disabled()
		}
		return clk.Layout(gtx, func(gtx C) D {
			bg, fg, edge := colorControl, colorText, color.NRGBA{}
			switch {
			case !enabled:
				bg, fg = colorInput, colorDim
			case kind == buttonMain:
				bg, edge = colorAccentFill, colorAccent
				if clk.Hovered() {
					bg = colorHover
				}
			case clk.Hovered():
				bg = colorHover
			}
			return surface(gtx, bg, edge, 4, func(gtx C) D {
				gtx.Constraints.Min.Y = gtx.Dp(controlHeight)
				if height > 0 {
					gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = height, height
				}
				return layout.Center.Layout(gtx, func(gtx C) D {
					return layout.Inset{Left: 16, Right: 16}.Layout(gtx, label(th, 15, txt, fg).Layout)
				})
			})
		})
	}
}

// segmented is a row of mutually exclusive buttons; selected is -1 when none
// is chosen. inks, when given, has one text colour per segment (the zero colour
// keeps the default), for a segment that is a state: accent or error.
func segmented(th *material.Theme, clicks []widget.Clickable, names []string, selected int, inks []color.NRGBA, enabled bool) layout.Widget {
	return segmentedTips(th, clicks, names, nil, selected, inks, enabled)
}

// segmentedTips is segmented with a tooltip per segment (tips may be shorter
// than names), shown while the control is enabled.
func segmentedTips(th *material.Theme, clicks []widget.Clickable, names, tips []string, selected int, inks []color.NRGBA, enabled bool) layout.Widget {
	return func(gtx C) D {
		cell := func(gtx C, bg, fg color.NRGBA, name string) D {
			return surface(gtx, bg, color.NRGBA{}, 3, func(gtx C) D {
				return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, label(th, 13, name, fg).Layout)
			})
		}
		return surface(gtx, colorInput, colorInputEdge, 4, func(gtx C) D {
			return layout.UniformInset(2).Layout(gtx, func(gtx C) D {
				var kids []layout.FlexChild
				for i, name := range names {
					kids = append(kids, layout.Rigid(func(gtx C) D {
						if !enabled {
							gtx = gtx.Disabled()
						}
						dims := clicks[i].Layout(gtx, func(gtx C) D {
							bg, fg := color.NRGBA{}, colorMuted
							switch {
							case !enabled: // a disabled control reads as one: neutral fill, dim ink
								fg = colorDim
								if i == selected {
									bg = colorControl
								}
							case i == selected:
								bg, fg = colorSegment, colorText
							case clicks[i].Hovered() && enabled:
								bg, fg = colorControl, colorText
							}
							if enabled && i < len(inks) && inks[i].A != 0 {
								fg = inks[i]
							}
							return cell(gtx, bg, fg, name)
						})
						if i < len(tips) {
							tooltip(gtx, th, enabled && clicks[i].Hovered(), dims.Size, tips[i])
						}
						return dims
					}))
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
			})
		})
	}
}

// oneLine keeps a label on one line, cut with an ellipsis.
func oneLine(l material.LabelStyle) material.LabelStyle {
	l.MaxLines = 1
	l.Truncator = "..."
	return l
}

// iconButton is a small square button, 24 dp, for steppers, removal and close.
func iconButton(th *material.Theme, clk *widget.Clickable, txt string, enabled bool) layout.Widget {
	return func(gtx C) D {
		if !enabled {
			gtx = gtx.Disabled()
		}
		return clk.Layout(gtx, func(gtx C) D {
			bg, fg := colorControl, colorText
			switch {
			case !enabled:
				bg, fg = colorInput, colorDim
			case clk.Hovered():
				bg = colorHover
			}
			size := gtx.Dp(24)
			gtx.Constraints.Min, gtx.Constraints.Max = image.Pt(size, size), image.Pt(size, size)
			return surface(gtx, bg, color.NRGBA{}, 4, func(gtx C) D {
				return layout.Center.Layout(gtx, label(th, 15, txt, fg).Layout)
			})
		})
	}
}

// textWidth is how wide txt sets at size, in pixels, for sizing a column to
// its longest entry. It records nothing.
func textWidth(gtx C, th *material.Theme, size float32, txt string) int {
	macro := op.Record(gtx.Ops)
	probe := gtx
	probe.Constraints = layout.Constraints{Max: image.Pt(1<<24, 1<<24)}
	w := label(th, size, txt, colorText).Layout(probe).Size.X
	macro.Stop()
	return w
}

// isWide reports whether the content area is big enough for the wide layout
// (at least 1240 x 700 dp); every view has that and a compact one.
func isWide(gtx C) bool {
	size := gtx.Constraints.Max
	return size.X >= gtx.Dp(1240) && size.Y >= gtx.Dp(700)
}

// panelWidth is the explanation panel's width in pixels for a content area
// contentW pixels wide (gtx is the content's context): the same on every page
// that has one. Wide it is 27.3% of the content, 240 to 352 dp; compact it takes
// what the left column's toolbar leaves (480 dp at least, and a 16 dp gap).
func panelWidth(gtx C, contentW int) int {
	content := float64(contentW) / float64(gtx.Metric.PxPerDp)
	dp := content - 16 - 480
	if isWide(gtx) {
		dp = math.Round(0.273 * content)
	}
	return gtx.Dp(unit.Dp(min(max(dp, 240), 352)))
}

// selectRow paints the selection under w, a 3 dp accent bar on its left edge
// over a soft accent wash; unselected, w is as it was.
func selectRow(gtx C, selected bool, w layout.Widget) D {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	if selected {
		paint.FillShape(gtx.Ops, selectionWash(), clip.Rect{Max: dims.Size}.Op())
		paint.FillShape(gtx.Ops, colorAccent, clip.Rect{Max: image.Pt(gtx.Dp(3), dims.Size.Y)}.Op())
	}
	call.Add(gtx.Ops)
	return dims
}

// selectionWash is the calm tint behind the selected row. Gio blends in linear
// light, so a translucent accent would show brighter than 14%: it is the card
// with 14% accent mixed in as sRGB, opaque, the same in every palette.
func selectionWash() color.NRGBA { return colorWash }

// screen is the window's size and pointer where the pointer last was, both in
// pixels, kept by State.Layout so a tooltip can keep inside the window.
var screen struct{ size, pointer image.Point }

// tooltipOffset is where a tooltip of size tip goes, from the top left of the
// control of size ctrl it explains: under it, left edges level, unless the
// pointer (somewhere over the control) is so near the right or bottom edge of
// the window that it would be cut: then right edges level, or above.
func tooltipOffset(win, pointer, ctrl, tip image.Point, gap int) image.Point {
	off := image.Pt(0, ctrl.Y+gap)
	if win == (image.Point{}) {
		return off
	}
	if pointer.X+tip.X > win.X {
		off.X = ctrl.X - tip.X
	}
	if pointer.Y+ctrl.Y+gap+tip.Y > win.Y {
		off.Y = -tip.Y - gap
	}
	return off
}

// tooltip is a small note under a control of the given size, shown while it is
// hovered, and above or left of it near the window's bottom and right edges.
// Call it inside the control's own coordinates; it is deferred, so it is drawn
// over whatever follows.
func tooltip(gtx C, th *material.Theme, hovered bool, size image.Point, txt string) {
	if !hovered {
		return
	}
	macro := op.Record(gtx.Ops)
	gtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(320), gtx.Dp(200))}
	// Measured first, then placed.
	inner := op.Record(gtx.Ops)
	dims := surface(gtx, colorControl, colorCardEdge, 4, func(gtx C) D {
		return layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, label(th, 13, txt, colorText).Layout)
	})
	body := inner.Stop()
	off := op.Offset(tooltipOffset(screen.size, screen.pointer, size, dims.Size, gtx.Dp(4))).Push(gtx.Ops)
	body.Add(gtx.Ops)
	off.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

// baselineOffset is how far below the middle of a line of the given size its
// baseline sits, in pixels. The chrome centres its lines in their bands and
// lines texts of different sizes up on one baseline by the difference.
func baselineOffset(gtx C, th *material.Theme, size float32) int {
	macro := op.Record(gtx.Ops)
	probe := gtx
	probe.Constraints = layout.Constraints{Max: image.Pt(1<<24, 1<<24)}
	dims := label(th, size, "Ag", colorText).Layout(probe)
	macro.Stop()
	return dims.Size.Y - dims.Baseline - dims.Size.Y/2
}

// middle centres w vertically in the height it is given. A label made to fill
// a minimum height keeps its text at the top, so the minimum is lifted first.
func middle(w layout.Widget) layout.Widget {
	return func(gtx C) D {
		height := gtx.Constraints.Min.Y
		gtx.Constraints.Min.Y = 0
		macro := op.Record(gtx.Ops)
		dims := w(gtx)
		call := macro.Stop()
		top := max(height-dims.Size.Y, 0) / 2
		defer op.Offset(image.Pt(0, top)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		dims.Size.Y = max(dims.Size.Y, height)
		return dims
	}
}

// shifted draws w dy pixels lower, without changing its size.
func shifted(dy int, w layout.Widget) layout.Widget {
	return func(gtx C) D {
		defer op.Offset(image.Pt(0, dy)).Push(gtx.Ops).Pop()
		return w(gtx)
	}
}
