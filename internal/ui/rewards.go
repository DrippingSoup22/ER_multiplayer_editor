package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The Rewards page: one role at a time. Under the role row, the slot list at
// the left shows the role's rewards and the card beside it edits the selected
// one.

// The page's measures, in dp.
const (
	rewardsRoleH     = toolbarHeight              // the role row, as high as Network's toolbar
	rewardsTop       = toolbarHeight + toolbarGap // the cards' top, where Network's tables start
	rewardsGap       = 16                         // slot list to editor
	rewardsCardH     = 412                        // the most the cards are high: the editor of eight entries
	rewardsSlotMin   = 200                        // the slot list's width, at least and at most
	rewardsSlotMax   = 420
	rewardsEditMin   = 2*rewardsPadX + rewardsGridFixed + rewardsItemMin + rewardsBarMin // the least the editor is wide
	rewardsHeadH     = 40
	rewardsColH      = 28
	rewardsRowH      = 36
	rewardsToolsH    = 48 // the rule to the card's bottom edge
	rewardsPadX      = 16
	rewardsPadY      = 8
	rewardsField     = 28 // the item field and the number boxes
	rewardsBox       = 72 // the chance box, and a plain chance
	rewardsItemMin   = 160
	rewardsItemMax   = 280
	rewardsBarMin    = 64
	rewardsGridFixed = 256 // the entry row's other columns and gaps: count, lock, box, remove
	rewardsBarH      = 6
	rewardsIcon      = 24
	rewardsReasonW   = 600 // the read-only reason wraps at most this wide
)

// entryUI is the widget state of one entry row of the editor; the row shows
// slot k of the selected reward.
type entryUI struct {
	item, dec, inc, lock, remove widget.Clickable
	peek                         gesture.Hover // the pointer over a read-only role's item
	count, chance                widget.Editor
	countPress, chancePress      gesture.Click
	countFocus, chanceFocus      bool // the box had the keyboard last frame
	countDirty, chanceDirty      bool // the user typed in it since it took the keyboard
	bar                          dragBar
	from                         struct { // the entry when the bar's drag began
		role, reward int // the reward it is on
		weight       int
		locked       bool
	}
}

// rewardsUI is the widget state of the Rewards page.
type rewardsUI struct {
	role    int                 // the selected role: an index into the file's panels
	sel     [6]int              // the selected reward of each role
	roles   [6]widget.Clickable // the role row
	vanilla widget.Clickable    // the role back to vanilla
	rows    [rewards.MaxRewards]widget.Clickable
	addRow  widget.Clickable // "+ Add reward" in the slot list
	remove  widget.Clickable // the selected reward
	entry   [rewards.SlotCount]entryUI
	slots   widget.List // the entry rows (they scroll when the card is short)
	shown   [2]int      // the role and reward the entry rows were last laid out for
	addItem widget.Clickable
	equal   widget.Clickable
	random  widget.Clickable
	auto    widget.Clickable
	card    gesture.Click // the editor's own surface

	typedBad map[string]string // boxes holding text that cannot be saved, with the message
}

func newRewardsUI() rewardsUI {
	r := rewardsUI{typedBad: map[string]string{}}
	r.slots.Axis = layout.Vertical
	for k := range r.entry {
		ui := &r.entry[k]
		ui.count.SingleLine, ui.count.Submit, ui.count.Filter = true, true, "0123456789"
		ui.chance.SingleLine, ui.chance.Submit, ui.chance.Filter = true, true, "0123456789.,"
	}
	return r
}

// problem is what the Rewards page itself reports that cannot be saved, for
// the footer: a box that has the keyboard and holds text that is no value,
// which is marked on its box and never written.
func (r *rewardsUI) problem() string {
	for _, msg := range r.typedBad {
		return msg
	}
	return ""
}

// randomBelow picks the numbers Random spreads by; tests replace it.
var randomBelow = rand.IntN

func (s *State) roleIndex(name string) int {
	return slices.IndexFunc(s.file.rew.Panels, func(p rewards.Panel) bool { return p.Name == name })
}

// rewardCount is how many rewards the list shows for a role: its chain, and
// for a role that is read-only because rewards are missing, those as well.
func (s *State) rewardCount(p rewards.Panel) int {
	n := len(s.file.chains[p.Name])
	if p.ReadOnly != "" {
		for _, l := range p.Lots {
			if l.Missing {
				n++
			}
		}
	}
	return n
}

// rewardsLayout is the page's structure in pixels: the cards' top and common
// height, the slot list's width and the editor's place.
type rewardsLayout struct {
	w, top, cardH int
	slotW         int
	editX, editW  int
}

// newRewardsLayout measures the page. The cards are as tall as the content
// allows, up to the editor of eight entries; the slot list is a third of the
// width, giving way where the editor needs its least.
func newRewardsLayout(gtx C) rewardsLayout {
	size := gtx.Constraints.Max
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	l := rewardsLayout{w: size.X, top: dp(rewardsTop)}
	l.cardH = min(size.Y-l.top, dp(rewardsCardH))
	l.slotW = min(max(int(0.34*float64(size.X)), dp(rewardsSlotMin)), dp(rewardsSlotMax))
	l.slotW = max(min(l.slotW, size.X-dp(rewardsGap+rewardsEditMin)), dp(rewardsSlotMin))
	l.editX = l.slotW + dp(rewardsGap)
	l.editW = size.X - l.editX
	return l
}

// layoutRewards is the whole page.
func (s *State) layoutRewards(gtx C) D {
	f, r := s.file, &s.rewards
	if f.rewErr != nil {
		return s.rewardsReadOnly(gtx)
	}
	clear(r.typedBad) // the boxes on show report again
	s.rewardsInput(gtx)
	lay := newRewardsLayout(gtx)
	p := f.rew.Panels[r.role]
	s.roleRow(gtx, lay, p)
	cell(gtx, 0, lay.top, lay.slotW, lay.cardH, layout.NW, func(gtx C) D { return s.slotCard(gtx, p, lay) })
	cell(gtx, lay.editX, lay.top, lay.editW, lay.cardH, layout.NW, func(gtx C) D { return s.editorCard(gtx, p) })
	return D{Size: gtx.Constraints.Max}
}

// regulationNumbers matches the " (123)" figures of a regulation message.
var regulationNumbers = regexp.MustCompile(` \(\d+\)`)

// pageReason is why a page cannot be read, as the page says it: the version
// figures stay in the file bar's note.
func pageReason(err error) string {
	return sentence(regulationNumbers.ReplaceAllString(err.Error(), ""))
}

// rewardsReadOnly is the page when the file's rewards cannot be read: the
// roles are not known without the file, so a centred heading and the reason
// once. The file bar's note carries the detail.
func (s *State) rewardsReadOnly(gtx C) D {
	reason := pageReason(s.file.rewErr) + " Network stays editable."
	if strings.Contains(s.file.rewErr.Error(), "regulation") {
		reason = "This save holds a different regulation from the one the editor knows, so Rewards can only be viewed. Network stays editable."
	}
	return layout.Center.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		note := label(s.th, 15, reason, colorMuted)
		note.Alignment = text.Middle
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(heading(s.th, 22, "Rewards are read-only").Layout),
			layout.Rigid(gap(8)),
			layout.Rigid(note.Layout),
		)
	})
}

// --- input ---

// arrowKeys is the net of the Up and Down presses the focused box took this
// frame: +1 for Up, -1 for Down.
func arrowKeys(gtx C, tag any) (step int) {
	for {
		ev, ok := gtx.Event(key.Filter{Focus: tag, Name: key.NameUpArrow}, key.Filter{Focus: tag, Name: key.NameDownArrow})
		if !ok {
			return step
		}
		if e, isKey := ev.(key.Event); isKey && e.State == key.Press {
			if e.Name == key.NameUpArrow {
				step++
			} else {
				step--
			}
		}
	}
}

// percentStep is a chance in units as the bar's whole percent, 1 to 100.
func percentStep(units int) int { return min(max(int(math.Round(float64(units)/100)), 1), 100) }

// rewardsInput reads everything the user did this frame and changes the
// screen's rewards: typed boxes first (they apply when Enter is pressed or
// they lose the keyboard, and before any press that changes what they edit),
// then the bars and the presses. A change that moves the selection or rewrites
// the boxes lets go of the keyboard and ends the pass; the frame after it reads
// the rest.
func (s *State) rewardsInput(gtx C) {
	f, r := s.file, &s.rewards
	for i, p := range f.rew.Panels {
		r.sel[i] = min(max(r.sel[i], 0), max(s.rewardCount(p)-1, 0))
	}
	p := f.rew.Panels[r.role]
	name, reward := p.Name, r.sel[r.role]
	chain := f.chains[name]
	have := reward < len(chain) // the reward exists (it may be a missing one)
	enabled := gtx.Enabled()
	edits := enabled && p.ReadOnly == ""
	done := func() { // let go of the keyboard and draw again
		gtx.Execute(key.FocusCmd{})
		gtx.Execute(op.InvalidateCmd{})
	}
	most := func(k int) int { return f.rew.MaxCount(chain[reward][k].Key()) }
	set := func(k, units int) { // entry k exactly units, locked
		rw, lk := setChance(chain[reward], f.lockedOf(name, reward), k, units)
		chain[reward] = rw
		f.setLocked(name, reward, lk)
	}

	commitChance := func(k int) {
		ui := &r.entry[k]
		units, ok := parseChance(ui.chance.Text())
		dirty := ui.chanceDirty
		ui.chanceDirty = false
		if dirty && ok && edits && have && isEntry(chain[reward][k]) {
			set(k, units)
		}
	}
	commitCount := func(k int) {
		ui := &r.entry[k]
		n, err := strconv.Atoi(ui.count.Text())
		dirty := ui.countDirty
		ui.countDirty = false
		if dirty && err == nil && edits && have && isEntry(chain[reward][k]) && n >= 1 && n <= most(k) {
			chain[reward][k].Count = n
		}
	}
	flush := func() {
		for k := range r.entry {
			commitChance(k)
			commitCount(k)
		}
	}

	anyFocus := false
	for k := range r.entry {
		anyFocus = anyFocus || gtx.Focused(&r.entry[k].count) || gtx.Focused(&r.entry[k].chance)
	}
	esc := anyFocus && escaped(gtx) // Esc in a box restores it; the quit question is for Esc without one
	for k := range r.entry {
		ui := &r.entry[k]
		focused := gtx.Focused(&ui.count)
		if step := arrowKeys(gtx, &ui.count); focused && step != 0 && edits && have && isEntry(chain[reward][k]) {
			chain[reward][k].Count = min(max(chain[reward][k].Count+step, 1), max(most(k), 1))
			ui.countDirty = false
			ui.count.SetText(strconv.Itoa(chain[reward][k].Count))
		}
		for {
			ev, ok := ui.count.Update(gtx)
			if !ok {
				break
			}
			switch ev.(type) {
			case widget.ChangeEvent:
				ui.countDirty = ui.countDirty || focused
			case widget.SubmitEvent:
				commitCount(k)
			}
		}
		switch {
		case esc && focused:
			ui.countDirty = false
			done()
		case !focused && ui.countFocus:
			commitCount(k)
		}
		ui.countFocus = focused

		focused = gtx.Focused(&ui.chance)
		for {
			ev, ok := ui.chance.Update(gtx)
			if !ok {
				break
			}
			switch ev.(type) {
			case widget.ChangeEvent:
				ui.chanceDirty = ui.chanceDirty || focused
			case widget.SubmitEvent:
				commitChance(k)
			}
		}
		switch {
		case esc && focused:
			ui.chanceDirty = false
			done()
		case !focused && ui.chanceFocus:
			commitChance(k)
		}
		ui.chanceFocus = focused
	}

	// Up and Down walk the rewards when no box has the keyboard.
	if step := arrowStep(gtx); step != 0 && s.dialog == nil && !anyFocus && enabled {
		if to := min(max(reward+step, 0), s.rewardCount(p)-1); to != reward && s.rewardCount(p) > 0 {
			r.sel[r.role] = to
			gtx.Execute(op.InvalidateCmd{})
			return
		}
	}
	for {
		ev, ok := r.card.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress {
			gtx.Execute(key.FocusCmd{}) // a press on the card's own surface
		}
	}

	for i := range r.roles {
		if r.roles[i].Clicked(gtx) && enabled && i != r.role {
			flush()
			r.role = i
			done()
			return
		}
	}
	if r.vanilla.Clicked(gtx) && edits && !f.atVanilla(name) {
		flush()
		f.resetRole(name)
		r.sel[r.role] = 0
		done()
		return
	}
	for i := range s.rewardCount(p) {
		if r.rows[i].Clicked(gtx) && enabled && i != reward {
			flush()
			r.sel[r.role] = i
			done()
			return
		}
	}
	if r.addRow.Clicked(gtx) && edits && len(chain) < rewards.MaxRewards {
		flush()
		s.openPicker(pickTarget{role: name, reward: len(chain), kind: pickAddReward})
		return
	}
	if r.remove.Clicked(gtx) && edits && have {
		flush()
		f.chains[name] = slices.Delete(chain, reward, reward+1)
		f.dropLocks(name, reward)
		r.sel[r.role] = max(min(reward, len(f.chains[name])-1), 0)
		done()
		return
	}
	if !have {
		return
	}
	idx := entries(chain[reward])
	for _, k := range idx { // the bars: a drag sets that entry and no other
		ui := &r.entry[k]
		frac, started, moved := ui.bar.update(gtx)
		if !edits || len(idx) < 2 {
			ui.bar.cancel()
			continue
		}
		if started {
			flush()
			gtx.Execute(key.FocusCmd{})
			ui.from.role, ui.from.reward = r.role, reward
			ui.from.weight, ui.from.locked = chain[reward][k].Weight, f.lockedOf(name, reward)[k]
		}
		if moved && (ui.from.role != r.role || ui.from.reward != reward) { // the selection moved under the drag
			ui.bar.cancel()
		} else if moved {
			if step := min(max(int(math.Round(float64(frac)*100)), 1), 100); step != percentStep(ui.from.weight) {
				set(k, step*100)
			} else { // back on the step it began on: as it was
				chain[reward][k].Weight = ui.from.weight
				lk := f.lockedOf(name, reward)
				lk[k] = ui.from.locked
				f.setLocked(name, reward, lk)
			}
		}
	}
	for _, k := range idx {
		ui := &r.entry[k]
		sl := chain[reward][k]
		switch {
		case ui.item.Clicked(gtx) && edits:
			flush()
			s.openPicker(pickTarget{role: name, reward: reward, slot: k})
			return
		case ui.dec.Clicked(gtx) && edits && sl.Count > 1:
			flush()
			chain[reward][k].Count = min(sl.Count-1, max(most(k), 1)) // a count past the cap drops to it
			done()
			return
		case ui.inc.Clicked(gtx) && edits && sl.Count < most(k):
			flush()
			chain[reward][k].Count++
			done()
			return
		case ui.lock.Clicked(gtx) && edits && len(idx) > 1:
			lk := f.lockedOf(name, reward)
			lk[k] = !lk[k]
			f.setLocked(name, reward, lk)
			done()
			return
		case ui.remove.Clicked(gtx) && edits && len(idx) > 1:
			flush()
			rw, lk := removeEntry(chain[reward], f.lockedOf(name, reward), k)
			chain[reward] = rw
			f.setLocked(name, reward, lk)
			done()
			return
		}
	}
	if r.addItem.Clicked(gtx) && edits && len(idx) < rewards.SlotCount {
		flush()
		s.openPicker(pickTarget{role: name, reward: reward, slot: firstFree(chain[reward]), kind: pickAddItem})
		return
	}
	tool := func(clk *widget.Clickable, ok bool, rule func(rewards.Slots, locked) (rewards.Slots, locked)) bool {
		if !clk.Clicked(gtx) || !edits || !ok {
			return false
		}
		flush()
		rw, lk := rule(chain[reward], f.lockedOf(name, reward))
		chain[reward] = rw
		f.setLocked(name, reward, lk)
		done()
		return true
	}
	several, off := len(idx) > 1, chanceSum(chain[reward]) != chanceTotal
	_ = tool(&r.equal, several, equalChances) || tool(&r.random, several, func(s rewards.Slots, lk locked) (rewards.Slots, locked) {
		return randomChances(s, lk, randomBelow)
	}) || tool(&r.auto, several && off, autoCorrect)
}

// firstFree is the first slot with no entry, or 0 when every slot has one.
func firstFree(s rewards.Slots) int {
	for k, sl := range s {
		if !isEntry(sl) {
			return k
		}
	}
	return 0
}

// --- drawing ---

// cell lays wd in the box (x, y, w, h) of the current coordinates, placed in it
// by dir.
func cell(gtx C, x, y, w, h int, dir layout.Direction, wd layout.Widget) D {
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(w, h))
	return dir.Layout(gtx, wd)
}

func unitDp(n int) unit.Dp { return unit.Dp(n) }

// roleSegments is the six roles, each with its sentence as a tooltip. A role's
// name is in the accent colour when its rewards changed, in the error colour
// when one of them cannot be saved.
func (s *State) roleSegments(gtx C) layout.Widget {
	f, r := s.file, &s.rewards
	names := make([]string, len(f.rew.Panels))
	tips := make([]string, len(names))
	inks := make([]color.NRGBA, len(names))
	for i, p := range f.rew.Panels {
		names[i], tips[i] = roleShort(p.Name), roleTips[p.Name]
		switch {
		case i == r.role: // the selected segment keeps its normal text
		case f.offReward(p) >= 0:
			inks[i] = colorError
		case f.roleChanged(p.Name):
			inks[i] = colorAccent
		}
	}
	return natural(segmentedTips(s.th, r.roles[:], names, tips, r.role, inks, gtx.Enabled()))
}

// roleVanilla is the button that puts the role back to vanilla.
func (s *State) roleVanilla(gtx C, p rewards.Panel) layout.Widget {
	edits := gtx.Enabled() && p.ReadOnly == ""
	return natural(button(s.th, &s.rewards.vanilla, "Vanilla", buttonPlain, edits && !s.file.atVanilla(p.Name)))
}

// roleRow is the six roles and, at the right as Network's toolbar has it, the
// role's Vanilla.
func (s *State) roleRow(gtx C, lay rewardsLayout, p rewards.Panel) {
	cell(gtx, 0, 0, lay.w, gtx.Dp(rewardsRoleH), layout.W, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(s.roleSegments(gtx)), layout.Flexed(1, flexSpacer), layout.Rigid(s.roleVanilla(gtx, p)))
	})
}

// rewardInk is the colour of a reward's number: the accent when it changed, the
// error colour when its chances do not add up.
func (s *State) rewardInk(p rewards.Panel, i int) color.NRGBA {
	f := s.file
	switch {
	case i >= len(f.chains[p.Name]):
		return colorMuted
	case f.rewardChanged(p.Name, i) && p.ReadOnly == "" && chanceSum(f.chains[p.Name][i]) != chanceTotal:
		return colorError
	case f.rewardChanged(p.Name, i):
		return colorAccent
	}
	return colorMuted
}

// slotCard is the slot list: the editor's header, then nine rows that fill the
// card from the header rule to the bottom padding, the rewards, then
// "+ Add reward", then numbers only.
func (s *State) slotCard(gtx C, p rewards.Panel, lay rewardsLayout) D {
	size := image.Pt(lay.slotW, lay.cardH)
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	head := dp(rewardsPadY) + dp(rewardsHeadH) + dp(rewardsColH) // the rule's y, rounded per part as in the editor
	pitch := float64(size.Y-head-dp(rewardsPadY)) / rewards.MaxRewards
	top := func(i int) int { return head + int(math.Round(float64(i)*pitch)) }
	return surface(gtx, colorCard, colorCardEdge, 6, func(gtx C) D {
		gtx.Constraints.Min = size
		x, y := dp(rewardsPadX), dp(rewardsPadY)
		cell(gtx, x, y, size.X-2*x, dp(rewardsHeadH), layout.W, s.cardTitle("Rewards", "rewards", slotsInfo))
		columnHead(gtx, s.th, x, y+dp(rewardsHeadH), dp(28), dp(rewardsColH), "#")
		columnHead(gtx, s.th, x+dp(28+8+rewardsIcon+8), y+dp(rewardsHeadH), dp(100), dp(rewardsColH), "Items")
		headRule(gtx, head, size.X)
		for i := range rewards.MaxRewards {
			cell(gtx, 0, top(i), size.X, top(i+1)-top(i), layout.W, s.slotRow(p, i))
		}
		return D{Size: size}
	})
}

// cardTitle is a card's title and, after it, its "?".
func (s *State) cardTitle(title, key string, info infoTopic) layout.Widget {
	return func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(natural(label(s.th, 18, title, colorText).Layout)), layout.Rigid(gap(8)), layout.Rigid(s.helpMark(key, info)))
	}
}

// columnHead is the muted name of a column, w wide and h high at (x, y).
func columnHead(gtx C, th *material.Theme, x, y, w, h int, txt string) {
	cell(gtx, x, y, w, h, layout.W, label(th, 13, txt, colorMuted).Layout)
}

// headRule is the rule under a card's column headers, ending at y.
func headRule(gtx C, y, width int) {
	paint.FillShape(gtx.Ops, colorRule, clip.Rect(image.Rect(0, y-1, width, y)).Op())
}

// slotRow is slot i of the list: a reward, the Add row, or a bare number.
func (s *State) slotRow(p rewards.Panel, i int) layout.Widget {
	f, r := s.file, &s.rewards
	n := s.rewardCount(p)
	number := func(ink color.NRGBA) layout.Widget {
		return func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(28), gtx.Dp(28)
			if !gtx.Enabled() {
				ink = colorDim
			}
			return label(s.th, 15, strconv.Itoa(i+1), ink).Layout(gtx)
		}
	}
	return func(gtx C) D {
		size := gtx.Constraints.Max
		pad := layout.Inset{Left: rewardsPadX, Right: rewardsPadX}
		switch {
		case i < n:
			var kids []layout.FlexChild
			var names []string
			ink := colorMuted // the names' ink: dim while the page is busy
			if !gtx.Enabled() {
				ink = colorDim
			}
			kids = append(kids, layout.Rigid(number(s.rewardInk(p, i))), layout.Rigid(gap(8)))
			if i >= len(f.chains[p.Name]) {
				kids = append(kids, layout.Rigid(gap(rewardsIcon+8)), layout.Rigid(label(s.th, 15, "Missing", ink).Layout))
			} else {
				var first rewards.Key
				names, first = rewardNames(f.chains[p.Name][i])
				if first.ID != 0 && gtx.Enabled() {
					ink = colorText
				}
				kids = append(kids, layout.Rigid(entryIcon(first, rewardsIcon)), layout.Rigid(gap(8)),
					layout.Flexed(1, oneLine(label(s.th, 15, strings.Join(names, ", "), ink)).Layout))
			}
			dims := r.rows[i].Layout(gtx, func(gtx C) D {
				return selectRow(gtx, i == r.sel[r.role], func(gtx C) D {
					gtx.Constraints.Min = size
					return pad.Layout(gtx, middle(func(gtx C) D { return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...) }))
				})
			})
			room := dims.Size.X - gtx.Dp(2*rewardsPadX+28+8+rewardsIcon+8)
			if len(names) > 0 && textWidth(gtx, s.th, 15, strings.Join(names, ", ")) > room {
				tooltip(gtx, s.th, r.rows[i].Hovered(), dims.Size, strings.Join(names, "\n"))
			}
			return dims
		case i == n && n < rewards.MaxRewards && p.ReadOnly == "":
			enabled := gtx.Enabled()
			return r.addRow.Layout(gtx, func(gtx C) D {
				ink := colorMuted
				switch {
				case !enabled:
					ink = colorDim
				case r.addRow.Hovered():
					paint.FillShape(gtx.Ops, colorControl, clip.Rect{Max: size}.Op())
				}
				gtx.Constraints.Min = size
				return layout.Inset{Left: rewardsPadX}.Layout(gtx, middle(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(number(colorDim)), layout.Rigid(gap(8+rewardsIcon+8)),
						layout.Rigid(oneLine(label(s.th, 15, "+ Add reward", ink)).Layout))
				}))
			})
		}
		gtx.Constraints.Min = size
		return pad.Layout(gtx, middle(number(colorDim)))
	}
}

// rewardNames are the names of a reward's entries and its first entry's item,
// so every row's names start on one column. A lot another tool left without
// weights reads Nothing.
func rewardNames(reward rewards.Slots) (names []string, first rewards.Key) {
	idx := entries(reward)
	if len(idx) == 0 {
		return []string{"Nothing"}, rewards.Key{}
	}
	for _, k := range idx {
		names = append(names, slotName(reward[k].Key()))
	}
	return names, reward[idx[0]].Key()
}

// entryIcon is an item's icon in a square of size dp; Nothing, and an item the
// game has no icon for, is a dim ring.
func entryIcon(item rewards.Key, size int) layout.Widget {
	return func(gtx C) D {
		px := gtx.Dp(unitDp(size))
		if item.ID != 0 && iconOp(item) != nil {
			itemImage(gtx, item, px)
			return D{Size: image.Pt(px, px)}
		}
		ring := image.Rect(0, 0, px, px).Inset(gtx.Dp(3))
		paint.FillShape(gtx.Ops, colorDim, clip.Stroke{Path: clip.Ellipse(ring).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
		return D{Size: image.Pt(px, px)}
	}
}

// entryGrid is the editor's columns in pixels, from its inner left edge: the
// item field takes the spare width, 160 to 280 dp, and the bar the rest; and
// the rows' pitch, 36 dp unless the card is too short for eight of them.
type entryGrid struct {
	inner, rowH, itemW, stepX, barX, barW, lockX, boxX, removeX int
}

func newEntryGrid(gtx C, inner, cardH int) entryGrid {
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	// The chrome summed part by part, as editorCard lays it out, so the rows fit
	// at any scale.
	chrome := dp(rewardsPadY) + dp(rewardsHeadH) + dp(rewardsColH) + dp(rewardsToolsH)
	g := entryGrid{inner: inner, rowH: max(0, min(dp(rewardsRowH), (cardH-chrome)/rewards.SlotCount))}
	g.removeX = inner - dp(24)
	g.boxX = g.removeX - dp(8) - dp(rewardsBox)
	g.lockX = g.boxX - dp(8) - dp(24)
	spare := g.lockX - dp(3*8+96) // for the item and the bar
	g.itemW = min(max(spare-dp(96), dp(rewardsItemMin)), dp(rewardsItemMax))
	g.stepX = g.itemW + dp(8)
	g.barX = g.stepX + dp(96+8)
	g.barW = g.lockX - dp(8) - g.barX
	return g
}

// editorCard is the selected reward's editor, as tall as the slot list: its
// header, the entry rows, and the tools pinned to the bottom. A role that is
// read-only shows its entries without controls and, where the tools are, why.
func (s *State) editorCard(gtx C, p rewards.Panel) D {
	f, r := s.file, &s.rewards
	size := gtx.Constraints.Max
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	reward := r.sel[r.role]
	chain := f.chains[p.Name]
	readOnly := p.ReadOnly != ""
	edits := gtx.Enabled() && !readOnly
	return surface(gtx, colorCard, colorCardEdge, 6, func(gtx C) D {
		gtx.Constraints.Min = size
		area := clip.Rect{Max: size}.Push(gtx.Ops)
		r.card.Add(gtx.Ops)
		area.Pop()
		missing := reward >= len(chain) && s.rewardCount(p) > 0
		if reward >= len(chain) && !missing {
			cell(gtx, 0, 0, size.X, size.Y, layout.Center, label(s.th, 15, "No rewards", colorMuted).Layout)
			return D{Size: size}
		}
		inner := size.X - 2*dp(rewardsPadX)
		g := newEntryGrid(gtx, inner, size.Y)
		x, y := dp(rewardsPadX), dp(rewardsPadY)

		// the header: "Reward 2" and Remove reward
		cell(gtx, x, y, inner, dp(rewardsHeadH), layout.W, func(gtx C) D {
			kids := []layout.FlexChild{layout.Rigid(s.cardTitle(fmt.Sprintf("Reward %d", reward+1), "reward", rewardInfo)), layout.Flexed(1, flexSpacer)}
			if !readOnly {
				kids = append(kids, layout.Rigid(button(s.th, &r.remove, "Remove reward", buttonPlain, edits)))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
		})
		y += dp(rewardsHeadH)

		// below the rows: the tools, or the reason the role is read-only
		bottom := size.Y - dp(rewardsPadY)
		var below func()
		if readOnly {
			below = s.readOnlyBlock(gtx, p, size.X, &bottom)
		} else {
			bottom = size.Y - dp(rewardsToolsH)
			below = func() { s.toolsRow(gtx, g, x, bottom, size.X, chain[reward]) }
		}
		defer below()
		if missing {
			cell(gtx, 0, y, size.X, bottom-y, layout.Center, label(s.th, 15, "Missing", colorMuted).Layout)
			return D{Size: size}
		}

		// the column header, its rule, and the rows
		columnHead(gtx, s.th, x, y, g.itemW, dp(rewardsColH), "Item")
		columnHead(gtx, s.th, x+g.stepX, y, dp(96), dp(rewardsColH), "Count")
		columnHead(gtx, s.th, x+g.barX, y, g.barW, dp(rewardsColH), "Chance")
		y += dp(rewardsColH)
		headRule(gtx, y, size.X)

		idx := entries(chain[reward])
		rows := len(idx)
		if !readOnly && rows < rewards.SlotCount {
			rows++ // Add item
		}
		if key := [2]int{r.role, reward}; r.shown != key {
			r.shown, r.slots.Position = key, layout.Position{}
		}
		func(gtx C) {
			defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
			gtx.Constraints = layout.Exact(image.Pt(inner+dp(rewardsPadX), bottom-y))
			ls := material.List(s.th, &r.slots)
			ls.AnchorStrategy = material.Overlay
			ls.Indicator.Color, ls.Indicator.HoverColor = colorDim, colorMuted
			ls.Layout(gtx, rows, func(gtx C, row int) D {
				gtx.Constraints = layout.Exact(image.Pt(inner, g.rowH))
				if row < len(idx) {
					return s.entryRow(gtx, g, p, reward, idx[row], len(idx))
				}
				return s.addItemRow(gtx)
			})
		}(gtx)
		return D{Size: size}
	})
}

// readOnlyBlock is the headed reason a role cannot be edited, over a rule at the
// card's bottom. It lowers *bottom to its top (the rows end there) and returns
// what draws it.
func (s *State) readOnlyBlock(gtx C, p rewards.Panel, width int, bottom *int) func() {
	gtx.Constraints = layout.Constraints{Max: image.Pt(width, 1<<24)}
	macro := op.Record(gtx.Ops)
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(hline),
		layout.Rigid(gap(8)),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: rewardsPadX, Right: rewardsPadX}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(label(s.th, 13, "Read-only", colorMuted).Layout), layout.Rigid(gap(4)),
					layout.Rigid(func(gtx C) D {
						gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(rewardsReasonW))
						return label(s.th, 15, readOnlyReason(p), colorText).Layout(gtx)
					}))
			})
		}))
	call := macro.Stop()
	*bottom -= dims.Size.Y
	top := *bottom
	return func() {
		defer op.Offset(image.Pt(0, top)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
	}
}

// toolsRow is Equal, Random and Auto-correct, the sum of the chances under the
// chance column, centred between the rule at y and the card's bottom edge.
func (s *State) toolsRow(gtx C, g entryGrid, x, y, width int, slots rewards.Slots) {
	r := &s.rewards
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	idx := entries(slots)
	paint.FillShape(gtx.Ops, colorCardEdge, clip.Rect(image.Rect(0, y, width, y+1)).Op())
	off := len(idx) > 0 && chanceSum(slots) != chanceTotal
	edits, several := gtx.Enabled(), len(idx) > 1
	tip := func(clk *widget.Clickable, w layout.Widget, ok bool, txt string) layout.Widget {
		return func(gtx C) D {
			dims := w(gtx)
			tooltip(gtx, s.th, ok && clk.Hovered(), dims.Size, txt)
			return dims
		}
	}
	buttons := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(tip(&r.equal, button(s.th, &r.equal, "Equal", buttonPlain, edits && several), edits && several, "Share 100% equally among the unlocked entries")), layout.Rigid(gap(8)),
			layout.Rigid(tip(&r.random, button(s.th, &r.random, "Random", buttonPlain, edits && several), edits && several, "Split the unlocked entries' share at random")), layout.Rigid(gap(8)),
			layout.Rigid(tip(&r.auto, button(s.th, &r.auto, "Auto-correct", buttonPlain, edits && several && off), edits && several && off, "Scale the unlocked entries so the total is 100%")))
	}
	below := dp(rewardsToolsH) - 1 // under the rule
	cell(gtx, x, y+1, g.inner, below, layout.W, buttons)
	sumInk := colorMuted
	if off {
		sumInk = colorError
	}
	digits := strings.TrimSuffix(percentText(float64(chanceSum(slots))/100), "%")
	cell(gtx, x+g.boxX, y+1, dp(rewardsBox), below, layout.W, plainPercent(s.th, digits, sumInk))
}

// addItemRow is slot N+1 of the entries: "+ Add item".
func (s *State) addItemRow(gtx C) D {
	r := &s.rewards
	size := gtx.Constraints.Max
	return r.addItem.Layout(gtx, func(gtx C) D {
		ink := colorMuted
		switch {
		case !gtx.Enabled():
			ink = colorDim
		case r.addItem.Hovered():
			paint.FillShape(gtx.Ops, colorControl, clip.Rect{Max: size}.Op())
		}
		gtx.Constraints.Min = size
		return layout.Inset{Left: 34}.Layout(gtx, middle(label(s.th, 15, "+ Add item", ink).Layout))
	})
}

// boxText sets an editor's text when it differs, and swallows the change the
// call made, so it is not mistaken for typing.
func boxText(gtx C, ed *widget.Editor, txt string) {
	if ed.Text() == txt {
		return
	}
	ed.SetText(txt)
	for {
		if _, ok := ed.Update(gtx); !ok {
			return
		}
	}
}

// entryRow is one entry: its item, count, chance bar, lock, chance box and the
// button that removes it. A lone entry is certain: no lock, box or remove, and
// its bar stays still. A read-only role shows plain text and the bar, undrawn
// of any control.
func (s *State) entryRow(gtx C, g entryGrid, p rewards.Panel, reward, k, entryCount int) D {
	f, r := s.file, &s.rewards
	size := gtx.Constraints.Max
	readOnly := p.ReadOnly != ""
	edits := gtx.Enabled() && !readOnly
	dp := func(n int) int { return gtx.Dp(unitDp(n)) }
	ui := &r.entry[k]
	sl := f.chains[p.Name][reward][k]
	var was rewards.Slot
	if was0 := f.chainsWas[p.Name]; reward < len(was0) {
		was = was0[reward][k]
	}
	most := f.rew.MaxCount(sl.Key())
	alone := entryCount == 1
	row := fmt.Sprintf("%s, Reward %d", roleShort(p.Name), reward+1)
	ink := colorText
	if sl.Weight != was.Weight {
		ink = colorAccent
	}

	// Item
	cell(gtx, 0, 0, g.itemW, size.Y, layout.W, s.itemField(ui, sl, sl.Key() != was.Key(), readOnly))
	// Count
	if sl.Item != 0 {
		focused := gtx.Focused(&ui.count)
		if !focused {
			boxText(gtx, &ui.count, strconv.Itoa(sl.Count))
		}
		n, err := strconv.Atoi(ui.count.Text())
		if bad := focused && (err != nil || n < 1 || n > most); bad {
			r.typedBad["count"+strconv.Itoa(k)] = sentence(fmt.Sprintf("%s: the count is 1 to %d", row, most))
		}
		countInk := colorText
		if sl.Count != was.Count {
			countInk = colorAccent
		}
		invalid := r.typedBad["count"+strconv.Itoa(k)] != ""
		cell(gtx, g.stepX, 0, dp(96), size.Y, layout.W, func(gtx C) D {
			if readOnly { // plain digits, where the box is
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(gap(28)), layout.Rigid(countField(s.th, ui, countInk, false, true, sl.Count)))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(iconButton(s.th, &ui.dec, "−", edits && sl.Count > 1)), layout.Rigid(gap(4)),
				layout.Rigid(countField(s.th, ui, countInk, invalid, false, sl.Count)), layout.Rigid(gap(4)),
				layout.Rigid(iconButton(s.th, &ui.inc, "+", edits && sl.Count < most)))
		})
	}
	// the bar
	barInk := colorMuted
	switch {
	case !gtx.Enabled() || alone:
		barInk = colorDim
	case sl.Weight != was.Weight:
		barInk = colorAccent
	}
	cell(gtx, g.barX, 0, g.barW, size.Y, layout.W, ui.bar.layout(sl.Weight, barInk, sl.Item == 0, edits && !alone))
	// Chance
	if alone || readOnly {
		cell(gtx, g.boxX, 0, dp(rewardsBox), size.Y, layout.W, plainPercent(s.th, strings.TrimSuffix(percentText(float64(sl.Weight)/100), "%"), ink))
		return D{Size: size}
	}
	focused := gtx.Focused(&ui.chance)
	if !focused {
		boxText(gtx, &ui.chance, strings.TrimSuffix(percentText(float64(sl.Weight)/100), "%"))
	}
	if _, ok := parseChance(ui.chance.Text()); focused && !ok {
		r.typedBad["chance"+strconv.Itoa(k)] = sentence(row + ": a chance is 0.01 to 100")
	}
	cell(gtx, g.lockX, 0, dp(24), size.Y, layout.W, s.lockButton(ui, f.locks[lockKey{p.Name, reward, k}], edits))
	invalid := r.typedBad["chance"+strconv.Itoa(k)] != ""
	cell(gtx, g.boxX, 0, dp(rewardsBox), size.Y, layout.W, numberBox(s.th, &ui.chance, &ui.chancePress, ink, "%", invalid, rewardsBox, text.End))
	cell(gtx, g.removeX, 0, dp(24), size.Y, layout.W, func(gtx C) D {
		dims := iconButton(s.th, &ui.remove, "×", edits)(gtx)
		tooltip(gtx, s.th, edits && ui.remove.Hovered(), dims.Size, "Remove item")
		return dims
	})
	return D{Size: size}
}

var lockIcon, lockOpenIcon = mustIcon(icons.ActionLock), mustIcon(icons.ActionLockOpen)

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

// lockButton is the entry's lock: locked in the text colour, unlocked muted.
func (s *State) lockButton(ui *entryUI, locked, edits bool) layout.Widget {
	return func(gtx C) D {
		size := gtx.Dp(24)
		tip := "Unlocked: Equal, Random and Auto-correct may change this chance"
		if locked {
			tip = "Locked: Equal, Random and Auto-correct leave this chance alone"
		}
		dims := ui.lock.Layout(gtx, func(gtx C) D {
			gtx.Constraints = layout.Exact(image.Pt(size, size))
			ink, ic := colorMuted, lockOpenIcon
			if locked {
				ink, ic = colorText, lockIcon
			}
			switch {
			case !gtx.Enabled():
				ink = colorDim
			case ui.lock.Hovered():
				paint.FillShape(gtx.Ops, colorControl, clip.UniformRRect(image.Rect(0, 0, size, size), gtx.Dp(4)).Op(gtx.Ops))
				ink = colorText
			}
			return layout.Center.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min = image.Pt(gtx.Dp(18), gtx.Dp(18))
				return ic.Layout(gtx, ink)
			})
		})
		tooltip(gtx, s.th, edits && ui.lock.Hovered(), dims.Size, tip)
		return dims
	}
}

// dragBar is a 6 dp track filled to an entry's chance. A press alone sets
// nothing: the bar acts once the pointer has moved a few pixels while down.
type dragBar struct {
	drag   gesture.Drag
	length float32 // the bar's width in pixels, as last drawn
	start  float32 // where the press began, in pixels
	armed  bool    // the pointer has moved far enough to mean a drag
	dead   bool    // the drag was called off: it does nothing until the next press
}

// cancel calls the drag off, until the pointer is pressed again.
func (b *dragBar) cancel() { b.armed, b.dead = false, true }

// update reads the pointer: started is the moment the press became a drag,
// moved that it is one, and frac is where it is now (0 to 1 of the bar).
func (b *dragBar) update(gtx C) (frac float32, started, moved bool) {
	for {
		e, ok := b.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			return frac, started, moved
		}
		switch e.Kind {
		case pointer.Press:
			b.start, b.armed, b.dead = e.Position.X, false, false
		case pointer.Drag:
			if b.dead {
				continue
			}
			if !b.armed && math.Abs(float64(e.Position.X-b.start)) > float64(gtx.Dp(4)) {
				b.armed, started = true, true
			}
			if b.armed && b.length > 0 {
				frac, moved = min(max(e.Position.X/b.length, 0), 1), true
			}
		}
	}
}

// layout draws the track and, over it, the fill for a chance of weight units in
// ink (an outline for Nothing), in the cell it is given, which is the whole
// drag target when draggable.
func (b *dragBar) layout(weight int, ink color.NRGBA, outline, draggable bool) layout.Widget {
	return func(gtx C) D {
		width, height := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
		b.length = float32(width)
		if draggable {
			area := clip.Rect(image.Rect(0, 0, width, height)).Push(gtx.Ops)
			b.drag.Add(gtx.Ops)
			pointer.CursorColResize.Add(gtx.Ops)
			area.Pop()
		}
		bar := gtx.Dp(rewardsBarH)
		top := (height - bar) / 2
		rect := func(x1 int) clip.RRect { return clip.UniformRRect(image.Rect(0, top, x1, top+bar), bar/2) }
		paint.FillShape(gtx.Ops, colorCardEdge, rect(width).Op(gtx.Ops))
		if x := weight * width / chanceTotal; x > 0 {
			fill := rect(min(max(x, bar), width))
			if outline {
				paint.FillShape(gtx.Ops, ink, clip.Stroke{Path: fill.Path(gtx.Ops), Width: 1.5 * gtx.Metric.PxPerDp}.Op())
			} else {
				paint.FillShape(gtx.Ops, ink, fill.Op(gtx.Ops))
			}
		}
		return D{Size: image.Pt(width, height)}
	}
}

// plainPercent is a chance that cannot be typed (a lone entry's 100%, a
// read-only role's): laid out as a chance box without its surface, so the
// digits and the % line up with the boxed values.
func plainPercent(th *material.Theme, digits string, ink color.NRGBA) layout.Widget {
	return func(gtx C) D {
		if !gtx.Enabled() {
			ink = colorDim
		}
		w, h := gtx.Dp(rewardsBox), gtx.Dp(rewardsField)
		gtx.Constraints = layout.Exact(image.Pt(w, h))
		return layout.Inset{Left: 8, Right: 8}.Layout(gtx, middle(func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D {
					l := label(th, 15, digits, ink)
					l.Alignment = text.End
					return l.Layout(gtx)
				}),
				layout.Rigid(gap(2)), layout.Rigid(label(th, 13, "%", colorMuted).Layout))
		}))
	}
}

// numberBox is a single-line box w dp wide and 28 dp tall that takes typing; a
// press anywhere in it gives it the keyboard. An invalid one has the error edge.
func numberBox(th *material.Theme, ed *widget.Editor, press *gesture.Click, ink color.NRGBA, suffix string, invalid bool, w int, align text.Alignment) layout.Widget {
	return func(gtx C) D {
		size := image.Pt(gtx.Dp(unitDp(w)), gtx.Dp(rewardsField))
		area := clip.Rect{Max: size}.Push(gtx.Ops)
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
		gtx.Constraints = layout.Exact(size)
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
		ed.Alignment, ed.SingleLine = align, true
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

// itemField is the entry's item: a field with its icon and name, whose click
// opens the picker; in a read-only role the icon and name without the field. A
// name cut short shows in full under the pointer.
func (s *State) itemField(ui *entryUI, sl rewards.Slot, changed, readOnly bool) layout.Widget {
	name := slotName(sl.Key())
	return func(gtx C) D {
		edits := gtx.Enabled() && !readOnly
		ink := colorText
		switch {
		case !gtx.Enabled():
			ink = colorDim
		case sl.Item == 0:
			ink = colorMuted
		case changed:
			ink = colorAccent
		}
		h := gtx.Dp(rewardsField)
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, h)
		gtx.Constraints.Max.Y = h
		body := func(gtx C, hovered bool) D {
			bg, edge := colorInput, colorInputEdge
			switch {
			case readOnly:
				bg, edge = color.NRGBA{}, color.NRGBA{}
			case edits && hovered:
				bg = colorHover
			}
			return surface(gtx, bg, edge, 4, func(gtx C) D {
				gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, h)
				return layout.Inset{Left: 2, Right: 10}.Layout(gtx, middle(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(entryIcon(sl.Key(), rewardsIcon)),
						layout.Rigid(gap(8)),
						layout.Flexed(1, oneLine(label(s.th, 15, name, ink)).Layout))
				}))
			})
		}
		var dims D
		var hovered bool
		if readOnly { // not a button: no hand cursor, the pointer is only watched
			area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, h)}.Push(gtx.Ops)
			ui.peek.Add(gtx.Ops)
			area.Pop()
			hovered = ui.peek.Update(gtx.Source)
			dims = body(gtx, false)
		} else {
			hovered = ui.item.Hovered()
			dims = ui.item.Layout(gtx, func(gtx C) D { return body(gtx, hovered) })
		}
		room := dims.Size.X - gtx.Dp(2+10+8+rewardsIcon)
		tooltip(gtx, s.th, hovered && textWidth(gtx, s.th, 15, name) > room, dims.Size, name)
		return dims
	}
}

// countField is the count box, or its plain number where the role is read-only
// and nothing may take the keyboard.
func countField(th *material.Theme, ui *entryUI, ink color.NRGBA, invalid, readOnly bool, n int) layout.Widget {
	if !readOnly {
		return numberBox(th, &ui.count, &ui.countPress, ink, "", invalid, 40, text.Middle)
	}
	return func(gtx C) D {
		if !gtx.Enabled() {
			ink = colorDim
		}
		gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(40), gtx.Dp(rewardsField)))
		return layout.Center.Layout(gtx, label(th, 15, strconv.Itoa(n), ink).Layout)
	}
}
