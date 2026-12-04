package ui

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The picker's measures, in dp.
const (
	pickerSearchH   = 36
	pickerPaneW     = 248 // the category list
	pickerCategoryH = 32
	pickerRowH      = 40
	pickerIconSize  = 28
	pickerMaxW      = 64 // the "max N" column
)

// pickKind says what the picked item becomes.
type pickKind int

const (
	pickEntry     pickKind = iota // the item of an existing entry
	pickAddItem                   // a new entry of a reward
	pickAddReward                 // the first entry of a new reward
)

// pickTarget is what the picker is choosing for: a reward of a role, and for
// an entry its slot.
type pickTarget struct {
	role         string
	reward, slot int
	kind         pickKind
}

// pickerUI is the item picker's widget state; the catalog never changes, so
// every row has a clickable of its own.
type pickerUI struct {
	target  pickTarget
	search  widget.Editor
	group   string // "" shows every category
	all     widget.Clickable
	cats    map[string]*widget.Clickable
	groups  []string // in the catalog's order
	catList widget.List
	rows    []widget.Clickable
	catalog []rewards.Entry // read once
	list    widget.List
	focus   bool // take the keyboard on the next frame
	reveal  bool // scroll the current item into view on the next frame
}

func newPickerUI() pickerUI {
	p := pickerUI{cats: map[string]*widget.Clickable{}}
	p.search.SingleLine, p.search.Submit = true, true
	p.list.Axis, p.catList.Axis = layout.Vertical, layout.Vertical
	catalog := rewards.Catalog()
	p.catalog = catalog
	p.rows = make([]widget.Clickable, len(catalog))
	for _, e := range catalog {
		if !slices.Contains(p.groups, e.Group) {
			p.groups = append(p.groups, e.Group)
			p.cats[e.Group] = &widget.Clickable{}
		}
	}
	return p
}

// openPicker asks for an item: 760 x 600 dp, as much of it as the window
// leaves.
func (s *State) openPicker(t pickTarget) {
	p := &s.picker
	p.target, p.focus, p.reveal, p.group = t, true, true, ""
	p.search.SetText("")
	s.dialog = &dialog{title: "Choose an item", width: 760, height: 600, noFooter: true, body: s.pickerBody}
}

// filtered lists the catalog entries the filters leave.
func filtered(catalog []rewards.Entry, query, group string) []int {
	query = strings.ToLower(strings.TrimSpace(query))
	var out []int
	for i, e := range catalog {
		if (group != "" && e.Group != group) || !strings.Contains(strings.ToLower(e.Name), query) {
			continue
		}
		out = append(out, i)
	}
	return out
}

func (s *State) pickerBody(gtx C) D {
	p, f := &s.picker, s.file
	catalog := p.catalog
	if p.focus {
		p.focus = false
		gtx.Execute(key.FocusCmd{Tag: &p.search})
	}
	if p.all.Clicked(gtx) {
		p.group = ""
	}
	for name, c := range p.cats {
		if c.Clicked(gtx) {
			p.group = name
		}
	}
	t := p.target
	var current rewards.Key // the entry's item; none when adding
	if t.kind == pickEntry {
		current = f.chains[t.role][t.reward][t.slot].Key()
	}
	pick := func(item rewards.Key) {
		s.applyPick(t, item)
		s.dialog = nil
	}
	list := filtered(catalog, p.search.Text(), p.group)
	for _, i := range list {
		if p.rows[i].Clicked(gtx) {
			pick(catalog[i].Key())
		}
	}
	for { // Enter takes the first match of a search that has text
		ev, ok := p.search.Update(gtx)
		if !ok {
			break
		}
		if _, submit := ev.(widget.SubmitEvent); submit && len(list) > 0 && strings.TrimSpace(p.search.Text()) != "" {
			pick(catalog[list[0]].Key())
		}
	}
	if p.reveal {
		p.reveal = false
		if at := slices.IndexFunc(list, func(i int) bool { return catalog[i].Key() == current }); at >= 0 {
			p.list.ScrollTo(max(at-2, 0))
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.pickerSearch),
		layout.Rigid(gap(12)),
		layout.Flexed(1, func(gtx C) D {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(pickerPaneW), gtx.Dp(pickerPaneW)
					return s.pickerCategories(gtx)
				}),
				layout.Rigid(gap(16)),
				layout.Flexed(1, func(gtx C) D { return s.pickerResults(gtx, list, current) }),
			)
		}),
	)
}

// pickerSearch is the full-width search field, 36 dp tall.
func (s *State) pickerSearch(gtx C) D {
	p := &s.picker
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(pickerSearchH))
	edge := colorInputEdge
	if gtx.Focused(&p.search) {
		edge = colorAccent
	}
	return surface(gtx, colorInput, edge, 4, func(gtx C) D {
		gtx.Constraints.Min.Y = gtx.Dp(pickerSearchH)
		return layout.Inset{Left: 12, Right: 12}.Layout(gtx, middle(func(gtx C) D {
			ed := material.Editor(s.th, &p.search, "Search by name")
			ed.Color, ed.HintColor, ed.TextSize = colorText, colorDim, 15
			return ed.Layout(gtx)
		}))
	})
}

// pickerCategories is the category list: All, then each category with the
// number of items the search leaves in it.
func (s *State) pickerCategories(gtx C) D {
	p := &s.picker
	query := p.search.Text()
	rows := []struct {
		name  string
		group string
		clk   *widget.Clickable
	}{{"All", "", &p.all}}
	for _, g := range p.groups {
		rows = append(rows, struct {
			name  string
			group string
			clk   *widget.Clickable
		}{g, g, p.cats[g]})
	}
	return overlayList(s, &p.catList, len(rows), func(gtx C, i int) D {
		row := rows[i]
		n := len(filtered(p.catalog, query, row.group))
		ink := colorText
		if n == 0 {
			ink = colorDim
		}
		return row.clk.Layout(gtx, func(gtx C) D {
			return pickerRow(gtx, p.group == row.group, row.clk.Hovered(), pickerCategoryH, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, oneLine(label(s.th, 15, row.name, ink)).Layout),
					layout.Rigid(gap(8)),
					layout.Rigid(label(s.th, 13, fmt.Sprint(n), colorMuted).Layout),
				)
			})
		})
	})(gtx)
}

// pickerResults is the items the filters leave.
func (s *State) pickerResults(gtx C, list []int, current rewards.Key) D {
	p := &s.picker
	catalog := p.catalog
	return overlayList(s, &p.list, len(list), func(gtx C, i int) D {
		e := catalog[list[i]]
		clk := &p.rows[list[i]]
		return clk.Layout(gtx, func(gtx C) D {
			return s.pickerItemRow(gtx, current == e.Key(), clk.Hovered(), e.Key(), e.Name, fmt.Sprintf("max %d", min(e.MaxNum, rewards.MaxSlotCount)))
		})
	})(gtx)
}

// pickerRow paints a row of the given height: the selection bar and wash when
// selected, the hover colour when under the pointer.
func pickerRow(gtx C, selected, hovered bool, height int, w layout.Widget) D {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = gtx.Dp(unitDp(height)), gtx.Dp(unitDp(height))
	bg := colorPanel
	if hovered && !selected {
		bg = colorControl
	}
	return fill(gtx, bg, func(gtx C) D {
		return selectRow(gtx, selected, func(gtx C) D {
			gtx.Constraints.Min = gtx.Constraints.Max
			return layout.Inset{Left: 12, Right: 12}.Layout(gtx, middle(w))
		})
	})
}

// pickerItemRow is an item: its icon, its name and, muted in a column of its
// own at the right, how many one can hold.
func (s *State) pickerItemRow(gtx C, selected, hovered bool, item rewards.Key, name, most string) D {
	return pickerRow(gtx, selected, hovered, pickerRowH, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(entryIcon(item, pickerIconSize)),
			layout.Rigid(gap(12)),
			layout.Flexed(1, oneLine(label(s.th, 15, name, colorText)).Layout),
			layout.Rigid(func(gtx C) D {
				w := gtx.Dp(pickerMaxW)
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
				l := label(s.th, 13, most, colorMuted)
				l.Alignment = text.End
				return l.Layout(gtx)
			}),
		)
	})
}

// itemImage draws an item's icon in a square of size pixels, if it has one.
func itemImage(gtx C, item rewards.Key, size int) {
	if icon := iconOp(item); icon != nil {
		img := widget.Image{Src: *icon, Fit: widget.Contain, Position: layout.Center}
		gtx.Constraints = layout.Exact(image.Pt(size, size))
		img.Layout(gtx)
	}
}

// overlayList is a plain list with its scroll bar drawn over the rows' right
// edge, so no gutter is left: the rows end where the search field does.
func overlayList(s *State, list *widget.List, n int, row func(gtx C, i int) D) layout.Widget {
	return func(gtx C) D {
		ls := material.List(s.th, list)
		ls.AnchorStrategy = material.Overlay
		ls.Indicator.Color = colorDim
		ls.Indicator.HoverColor = colorMuted
		return ls.Layout(gtx, n, row)
	}
}

// applyPick puts the picked item where the picker was opened for.
func (s *State) applyPick(t pickTarget, item rewards.Key) {
	f := s.file
	switch t.kind {
	case pickAddReward:
		f.chains[t.role] = append(f.chains[t.role], rewards.Slots{{Item: item.ID, Weapon: item.Weapon, Count: 1, Weight: chanceTotal}})
		s.rewards.sel[s.roleIndex(t.role)] = len(f.chains[t.role]) - 1
	case pickAddItem:
		reward, lk := addEntry(f.chains[t.role][t.reward], f.lockedOf(t.role, t.reward), t.slot, item, 1)
		f.chains[t.role][t.reward] = reward
		f.setLocked(t.role, t.reward, lk)
	default:
		f.chains[t.role][t.reward][t.slot] = setItem(f.chains[t.role][t.reward][t.slot], item, f.rew.MaxCount(item))
	}
}
