package ui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// The Network page: the four roles as tables of sliders and number boxes, and
// the explanation panel of the selected field. Wide, the tables are a 2x2 grid
// of equal cells; compact, they are stacked in a scrolling column.

// The measures of the tables, in dp.
const (
	toolbarHeight = 36  // the All roles / Vanilla line
	toolbarGap    = 12  // toolbar to the tables
	gridGutter    = 16  // between the tables
	cellHeight    = 318 // a wide table: padding, header, its hairline, seven slots
	rowPitch      = 36  // a row's slot; its box is 28
	tablePadX     = 16
	tablePadY     = 12
	headerHeight  = 32 // the role name and its presets
	headerRule    = 1  // the hairline under the header
	headerGap     = 9  // hairline to the first row
	headerLift    = 4  // the header sits this much higher, off its hairline
)

// networkUI is the widget state of the Network page.
type networkUI struct {
	all          [3]widget.Clickable
	roles        [4][3]widget.Clickable
	vanilla      widget.Clickable // the selected field back to vanilla
	vanillaHover bool             // the pointer is over that button, disabled or not
	selected     string           // the key of the field the panel explains; "" shows the presentation
	reveal       bool             // the selected row is to be scrolled into view (stacked layout)
	lastSel      string           // the selection when the last frame ended
	wasWide      bool             // the layout was wide last frame
	fields       map[string]*fieldUI
	typedBad     map[string]string // keys of boxes holding text that cannot be saved, with the message
	stack        widget.List       // the stacked column
	panel        panelUI
}

type fieldUI struct {
	edit    widget.Editor
	row     gesture.Click
	press   gesture.Click // the value box's whole area
	slide   widget.Float
	focused bool // the box had the keyboard last frame
}

func newNetworkUI() networkUI {
	n := networkUI{fields: map[string]*fieldUI{}, typedBad: map[string]string{}}
	n.stack.Axis = layout.Vertical
	for _, f := range netparam.Fields {
		ui := &fieldUI{}
		ui.edit.SingleLine, ui.edit.Submit = true, true
		ui.edit.Filter = "0123456789.-"
		n.fields[f.Key] = ui
	}
	return n
}

// problem is what is typed in the Network page that cannot be saved, worded
// for the footer, or "". Only boxes on show count.
func (n *networkUI) problem() string {
	for _, f := range netparam.Fields {
		if msg := n.typedBad[f.Key]; msg != "" && !f.Hidden {
			return msg
		}
	}
	return ""
}

var presetNames = []string{"Vanilla", "Fast", "Aggressive"}

// networkIntro is the panel while no parameter is selected.
var networkIntro = panelDoc{title: "Network", blocks: []panelBlock{
	shortBlock("In short", "How your game looks for other players: how many candidates it asks the servers for, how often, and how long it waits, for each multiplayer role."),
	ruleBlock(),
	sectionBlock("In full", splitParagraphs("The four tables are the roles: invading, finding signs as a host, placing your own sign, and hunting with the Blue Cipher Ring. "+
		"Each has three presets: Vanilla, the game's values; Fast, a noticeable improvement at a moderate request rate; and Aggressive, the fastest values the editor recommends, within its safe ranges. All roles sets every table at once.\n\n"+
		"Select a parameter to see what it does, its vanilla value and its range; the Vanilla button at the top right puts the selected one back. Change one table at a time: some combinations can stop a session from forming.")...),
}}

// current is the field the panel explains: the selected one if it is on show,
// else the first of its role's table. None while nothing is selected.
func (n *networkUI) current() (field netparam.Field, ok bool) {
	for _, f := range netparam.Fields {
		if f.Key == n.selected {
			if !f.Hidden {
				return f, true
			}
			return netparam.FieldsOf(f.View)[0], true
		}
	}
	return netparam.Field{}, false
}

// move selects the row step places from the selected one in its table; the
// first and last rows stay. With none selected, the first Invader row.
func (n *networkUI) move(step int) {
	cur, ok := n.current()
	if !ok {
		n.selected, n.reveal = netparam.FieldsOf(netparam.Invader)[0].Key, true
		return
	}
	fields := netparam.FieldsOf(cur.View)
	for i, f := range fields {
		if f.Key == cur.Key {
			n.selected = fields[min(max(i+step, 0), len(fields)-1)].Key
			n.reveal = true
		}
	}
}

// arrowStep is the net of the Up and Down presses this frame: -1, 0 or 1 per
// press. The events are always read, so none waits for later.
func arrowStep(gtx C) (step int) {
	for {
		ev, ok := gtx.Event(key.Filter{Name: key.NameUpArrow}, key.Filter{Name: key.NameDownArrow})
		if !ok {
			return step
		}
		if e, isKey := ev.(key.Event); isKey && e.State == key.Press {
			if e.Name == key.NameUpArrow {
				step--
			} else {
				step++
			}
		}
	}
}

// layoutNetwork is the page: the tables on the left, the panel on the right.
func (s *State) layoutNetwork(gtx C) D {
	f, n := s.file, &s.network
	if cur, ok := n.current(); ok {
		n.selected = cur.Key
	}
	if step := arrowStep(gtx); step != 0 && s.dialog == nil && !n.boxFocused(gtx) {
		for ; step < 0; step++ {
			n.move(-1)
		}
		for ; step > 0; step-- {
			n.move(1)
		}
	}
	enabled := gtx.Enabled()
	for _, v := range netparam.Views {
		for i := range n.roles[v] {
			if n.roles[v][i].Clicked(gtx) && enabled {
				f.net = netparam.Presets[v][i].Apply(v, f.net)
			}
		}
	}
	for i := range n.all {
		if n.all[i].Clicked(gtx) && enabled {
			for _, v := range netparam.Views {
				f.net = netparam.Presets[v][i].Apply(v, f.net)
			}
		}
	}
	if field, ok := n.current(); n.vanilla.Clicked(gtx) && enabled && ok && s.canResetField(field) {
		f.net[field.Key] = field.Default
	}

	var pr *netparam.Problem
	if !errors.As(netparam.Validate(f.net, f.netWas), &pr) {
		pr = nil
	}
	labelW, wide := s.networkLabelWidth(gtx), isWide(gtx)
	if n.wasWide && !wide { // the stacked column starts at the top: bring the selection back
		n.reveal = true
	}
	n.wasWide = wide
	left := func(gtx C) D {
		bar := func(gtx C) D {
			gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(toolbarHeight))
			gtx.Constraints.Max.Y = gtx.Dp(toolbarHeight)
			return s.networkToolbar(gtx)
		}
		tables := s.networkStack
		if wide {
			tables = s.networkGrid
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(bar),
			layout.Rigid(gap(toolbarGap)),
			layout.Flexed(1, func(gtx C) D { return tables(gtx, labelW, pr) }),
		)
	}
	panel := func(gtx C) D {
		if field, ok := n.current(); ok {
			return n.panel.layout(gtx, s.th, field.Key, s.networkDoc(field, pr))
		}
		return n.panel.layout(gtx, s.th, "", networkIntro)
	}
	dims := withPanel(gtx, left, panel)
	if n.selected != n.lastSel { // a click, a key or a focus changed it during this frame
		n.lastSel, n.reveal = n.selected, true
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}

// boxFocused reports whether any value box has the keyboard.
func (n *networkUI) boxFocused(gtx C) bool {
	for _, ui := range n.fields {
		if gtx.Focused(&ui.edit) {
			return true
		}
	}
	return false
}

// networkLabelWidth is the label column's width in pixels: the longest label
// of every role, so the columns line up across the grid.
func (s *State) networkLabelWidth(gtx C) int {
	w := 0
	for _, f := range netparam.Fields {
		if !f.Hidden {
			w = max(w, textWidth(gtx, s.th, 15, f.Label))
		}
	}
	return w + gtx.Dp(2)
}

// canResetField reports whether the toolbar's Vanilla has something to do: the
// field differs from vanilla.
func (s *State) canResetField(field netparam.Field) bool {
	return s.file.net[field.Key] != field.Default
}

// networkToolbar is "All roles" and its presets at the left, the selected
// field's Vanilla button at the right: enabled while the field differs from
// vanilla, its tooltip naming the field.
func (s *State) networkToolbar(gtx C) D {
	n := &s.network
	enabled := gtx.Enabled()
	all := allPresetOf(s.file.net)
	field, picked := n.current()
	ink := colorMuted
	if !enabled {
		ink = colorDim
	}
	// The All roles control sets the toolbar's height; the Vanilla button takes it.
	presets := segmented(s.th, n.all[:], presetNames, all, nil, enabled)
	probe, measure := op.Record(gtx.Ops), gtx
	measure.Constraints.Min = image.Point{}
	height := presets(measure).Size.Y
	probe.Stop()
	vanilla := func(gtx C) D {
		active := enabled && picked && s.canResetField(field)
		dims := buttonHeight(s.th, &n.vanilla, "Vanilla", buttonPlain, active, height)(gtx)
		tip := field.Label + " is at vanilla"
		switch {
		case !picked:
			tip = "Select a parameter to reset it to vanilla"
		case active:
			tip = field.Label + " to vanilla"
		}
		// The button is disabled at vanilla, and a disabled control hears no
		// pointer: the hover is read from an area over it, outside that.
		tooltip(gtx, s.th, hoverOver(gtx, &n.vanillaHover, dims.Size), dims.Size, tip)
		return dims
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(natural(label(s.th, 13, "All roles", ink).Layout)),
		layout.Rigid(gap(6)),
		layout.Rigid(natural(presets)),
		layout.Flexed(1, flexSpacer),
		layout.Rigid(natural(vanilla)),
	)
}

// hoverOver reports whether the pointer is over the size-sized area at the
// origin, remembered in *hovered between frames. The area lets presses through
// to the control under it.
func hoverOver(gtx C, hovered *bool, size image.Point) bool {
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, hovered)
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: hovered, Kinds: pointer.Enter | pointer.Leave})
		if !ok {
			return *hovered
		}
		if e, isPointer := ev.(pointer.Event); isPointer {
			*hovered = e.Kind == pointer.Enter
		}
	}
}

// natural lays w out at its own height: a row's minimum height is for the row
// to centre it in, not for w to stretch to.
func natural(w layout.Widget) layout.Widget {
	return func(gtx C) D {
		gtx.Constraints.Min.Y = 0
		return w(gtx)
	}
}

// networkGrid is the four tables in a 2x2 grid of equal columns; the rows share
// the height, so the grid ends where the content does (a table is at least
// cellHeight high, which seven rows fill).
func (s *State) networkGrid(gtx C, labelW int, pr *netparam.Problem) D {
	size := gtx.Constraints.Max
	gutter := gtx.Dp(gridGutter)
	top := max((size.Y-gutter)/2, gtx.Dp(cellHeight))
	heights := [2]int{top, max(size.Y-gutter-top, gtx.Dp(cellHeight))}
	for i, v := range netparam.Views {
		row := i / 2
		cell := image.Pt((size.X-gutter)/2, heights[row])
		off := op.Offset(image.Pt(i%2*(cell.X+gutter), row*(heights[0]+gutter))).Push(gtx.Ops)
		gtx.Constraints = layout.Exact(cell)
		s.networkTable(gtx, v, labelW, pr)
		off.Pop()
	}
	return D{Size: size}
}

// networkStack is the tables one under another in a scrolling column, each as
// tall as its rows.
func (s *State) networkStack(gtx C, labelW int, pr *netparam.Problem) D {
	n := &s.network
	if n.reveal {
		n.reveal = false
		n.scrollToSelected(gtx)
		gtx.Execute(op.InvalidateCmd{})
	}
	ls := material.List(s.th, &n.stack)
	ls.AnchorStrategy = material.Overlay
	ls.Indicator.Color, ls.Indicator.HoverColor = colorDim, colorMuted
	// The list runs on into the 16 dp gap to the panel, just far enough for its
	// scroll bar to sit centred there, so the tables keep their edge.
	gapW := gtx.Dp(gridGutter)
	ext := gapW - (gapW-gtx.Dp(ls.Width()))/2
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Constraints.Max.X+ext, gtx.Constraints.Max.X+ext
	return ls.Layout(gtx, 1, func(gtx C, _ int) D {
		var kids []layout.FlexChild
		for i, v := range netparam.Views {
			if i > 0 {
				kids = append(kids, layout.Rigid(gap(toolbarGap)))
			}
			kids = append(kids, layout.Rigid(func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return s.networkTable(gtx, v, labelW, pr)
			}))
		}
		gtx.Constraints.Max.X -= ext
		dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		dims.Size.X += ext
		return dims
	})
}

// tableTop is the offset in dp of the first row of the view's table in the
// stacked column.
func tableTop(view netparam.View) unit.Dp {
	top := unit.Dp(0)
	for _, v := range netparam.Views[:view] {
		top += unit.Dp(2*tablePadY+headerHeight+headerRule+headerGap+len(netparam.FieldsOf(v))*rowPitch) + toolbarGap
	}
	return top + tablePadY + headerHeight + headerRule + headerGap
}

// scrollToSelected moves the stacked column so the selected row is on show.
func (n *networkUI) scrollToSelected(gtx C) {
	cur, ok := n.current()
	if !ok {
		return
	}
	index := 0
	for i, f := range netparam.FieldsOf(cur.View) {
		if f.Key == cur.Key {
			index = i
		}
	}
	top := gtx.Dp(tableTop(cur.View) + unit.Dp(index*rowPitch))
	bottom, view := top+gtx.Dp(rowPitch), gtx.Constraints.Max.Y
	margin := gtx.Dp(toolbarGap)
	off := n.stack.Position.Offset
	switch {
	case top-margin < off:
		off = max(top-margin, 0)
	case bottom+margin > off+view:
		off = bottom + margin - view
	}
	n.stack.Position = layout.Position{Offset: off}
}

// networkTable is one role: its name and presets, then a slot for each row.
// A table with a height (the grid's) keeps its edges whatever it holds.
func (s *State) networkTable(gtx C, view netparam.View, labelW int, pr *netparam.Problem) D {
	f, n := s.file, &s.network
	preset := presetOf(view, f.net)
	enabled := gtx.Enabled()
	fields := netparam.FieldsOf(view)
	titleInk := colorText
	if !enabled {
		titleInk = colorDim
	}
	return surface(gtx, colorCard, colorCardEdge, 6, func(gtx C) D {
		if gtx.Constraints.Min.Y > 0 {
			gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
		}
		header := func(gtx C) D {
			gtx.Constraints.Min.Y = gtx.Dp(headerHeight)
			return layout.Inset{Left: unit.Dp(tablePadX), Right: unit.Dp(tablePadX)}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(natural(label(s.th, 18, view.String(), titleInk).Layout)),
					layout.Flexed(1, flexSpacer),
					layout.Rigid(natural(segmented(s.th, n.roles[view][:], presetNames, preset, nil, enabled))),
				)
			})
		}
		kids := []layout.FlexChild{layout.Rigid(gap(tablePadY - headerLift)), layout.Rigid(header), layout.Rigid(gap(headerLift)), layout.Rigid(headerHairline), layout.Rigid(gap(headerGap))}
		for _, field := range fields {
			kids = append(kids, layout.Rigid(func(gtx C) D { return s.networkRow(gtx, field, labelW, pr) }))
		}
		kids = append(kids, layout.Rigid(gap(tablePadY)))
		dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		dims.Size.X = gtx.Constraints.Max.X
		if gtx.Constraints.Min.Y > 0 {
			dims.Size.Y = gtx.Constraints.Min.Y
		}
		return dims
	})
}

// sliderPos is where a value sits on a field's slider, 0 to 1.
func sliderPos(field netparam.Field, v float64) float32 {
	return float32(min(max((v-field.Min)/(field.Max-field.Min), 0), 1))
}

// sliderValue is the whole-number value at a slider position, within range.
func sliderValue(field netparam.Field, pos float32) float64 {
	v := math.Round(field.Min + float64(pos)*(field.Max-field.Min))
	return min(max(v, field.Min), field.Max)
}

// typedProblem is what is wrong with the text of a field's box, or "". Only
// text that differs from the shown value counts: a shipped value such as the
// sparse-area refresh's tiny float shows as 0, below its range, and is only
// invalid once the user types it.
func typedProblem(field netparam.Field, text, shown string) string {
	if text == shown {
		return ""
	}
	v, err := field.Parse(text)
	switch {
	case err != nil:
		return sentence(err.Error())
	case v < field.Min || v > field.Max:
		return fmt.Sprintf("%s must be %s-%s.", field.Label, field.Format(field.Min), field.Format(field.Max))
	}
	return ""
}

// networkRow is a field's slot in its table: the label, the slider and the
// value box, selected by a click on the row, the box or the slider. The row
// spans the table so the selection bar sits on its edge.
func (s *State) networkRow(gtx C, field netparam.Field, labelW int, pr *netparam.Problem) D {
	f, n := s.file, &s.network
	ui := n.fields[field.Key]
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(rowPitch))
	gtx.Constraints = layout.Exact(size)

	// The row's own area lies under the controls, which take their presses first.
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	ui.row.Add(gtx.Ops)
	area.Pop()
	for {
		ev, ok := ui.row.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindClick {
			n.selected = field.Key
			gtx.Execute(key.FocusCmd{}) // the arrow keys move the selection, not a caret
		}
	}
	if ui.slide.Update(gtx) {
		// Pressing the knob must not move an off-grid value: it takes a move
		// of more than half a step.
		if raw := field.Min + float64(ui.slide.Value)*(field.Max-field.Min); math.Abs(raw-f.net[field.Key]) > 0.5 {
			f.net[field.Key] = sliderValue(field, ui.slide.Value)
		}
		n.selected = field.Key
		gtx.Execute(key.FocusCmd{}) // the box must show the slider's value
	}
	ui.slide.Value = sliderPos(field, f.net[field.Key])

	// Only typing changes a value: the box also follows presets and Discard,
	// and rewriting it must not turn an untouched value into its display.
	focused := gtx.Focused(&ui.edit)
	if focused && !ui.focused {
		n.selected, n.reveal = field.Key, true
	}
	ui.focused = focused
	for {
		ev, ok := ui.edit.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent, widget.SubmitEvent:
			if v, err := field.Parse(ui.edit.Text()); focused && err == nil && v >= field.Min && v <= field.Max {
				f.net[field.Key] = v
			}
		}
	}
	shown := field.Format(f.net[field.Key])
	if !focused && ui.edit.Text() != shown {
		ui.edit.SetText(shown)
	}
	msg := typedProblem(field, ui.edit.Text(), shown)
	if msg != "" {
		n.typedBad[field.Key] = msg
	} else {
		delete(n.typedBad, field.Key)
	}
	invalid := msg != "" || (pr != nil && slicesHas(pr.Keys, field.Key))
	changed := math.Float64bits(f.net[field.Key]) != math.Float64bits(f.netWas[field.Key]) // a NaN equals itself
	ink := colorText
	if changed {
		ink = colorAccent
	}
	nameInk := ink
	if !gtx.Enabled() {
		nameInk = colorDim
	}
	return selectRow(gtx, n.selected == field.Key, func(gtx C) D {
		return layout.Inset{Left: unit.Dp(tablePadX), Right: unit.Dp(tablePadX)}.Layout(gtx, func(gtx C) D {
			fixed := gtx.Constraints
			fixed.Min, fixed.Max.X = image.Point{X: labelW}, labelW
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					gtx.Constraints = fixed
					return layout.W.Layout(gtx, label(s.th, 15, field.Label, nameInk).Layout)
				}),
				layout.Rigid(gap(8)),
				layout.Flexed(1, slider(&ui.slide, sliderPos(field, field.Default), changed, gtx.Enabled())),
				layout.Rigid(gap(12)),
				layout.Rigid(networkBox(s.th, &ui.edit, &ui.press, ink, invalid)),
			)
		})
	})
}

// networkBox is the shared inputBox with the whole box taking the press: the
// digits are one line tall, so the box's own editor would miss the rest.
func networkBox(th *material.Theme, ed *widget.Editor, press *gesture.Click, ink color.NRGBA, invalid bool) layout.Widget {
	box := inputBox(th, ed, ink, "", invalid, 28)
	return func(gtx C) D {
		area := clip.Rect{Max: image.Pt(gtx.Dp(boxWidth), gtx.Dp(28))}.Push(gtx.Ops)
		press.Add(gtx.Ops)
		area.Pop()
		for {
			ev, ok := press.Update(gtx.Source)
			if !ok {
				break
			}
			if ev.Kind == gesture.KindPress {
				gtx.Execute(key.FocusCmd{Tag: ed})
			}
		}
		return box(gtx)
	}
}

func slicesHas(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

// networkDoc is the panel's content for a field, in the spec's order: the
// error that involves it, In short, the caution, a rule and In full. The texts
// are the field's own.
func (s *State) networkDoc(field netparam.Field, pr *netparam.Problem) panelDoc {
	n := &s.network
	doc := panelDoc{
		title: field.Label,
		facts: fmt.Sprintf("Vanilla %s · Range %s-%s", field.Format(field.Default), field.Format(field.Min), field.Format(field.Max)),
	}
	switch {
	case n.typedBad[field.Key] != "":
		doc.blocks = append(doc.blocks, errorBlock(n.typedBad[field.Key]))
	case pr != nil && slicesHas(pr.Keys, field.Key):
		doc.blocks = append(doc.blocks, errorBlock(sentence(pr.Message)))
	}
	doc.blocks = append(doc.blocks, shortBlock("In short", field.Short))
	if field.Warning != "" {
		doc.blocks = append(doc.blocks, cautionBlock(field.Warning))
	}
	doc.blocks = append(doc.blocks, ruleBlock(), sectionBlock("In full", splitParagraphs(field.Long)...))
	return doc
}
