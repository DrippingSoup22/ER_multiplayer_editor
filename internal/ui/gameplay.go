package ui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/widget"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
)

// gameplayUI is the widget state of the Gameplay page.
type gameplayUI struct {
	sliders        [3]widget.Float
	switches       [3]widget.Bool
	rows           [6]widget.Clickable // a click anywhere on a row selects it
	compassVanilla widget.Clickable
	rulesVanilla   widget.Clickable
	selected       int // 0-2 the compass rows, 3-5 the rules; noRow while none is
	panel          panelUI
}

// noRow is the selection of a page that shows its presentation.
const noRow = -1

// gameplayMode is what the page lets the user do.
type gameplayMode int

const (
	gameplayEditable gameplayMode = iota
	gameplayDimmed                // the values were read, but nothing may change now
	gameplayUnread                // nothing was read: the values are "—"
)

// gameplayMissing stands for a value that was not read.
const gameplayMissing = "—"

// gameplayMode is the page's mode and, when it is not editable, the reason.
func (s *State) gameplayMode() (gameplayMode, string) {
	switch {
	case s.file.playErr != nil:
		return gameplayUnread, pageReason(s.file.playErr)
	case s.busy:
		return gameplayDimmed, "A save is running."
	}
	return gameplayEditable, ""
}

// gameplayText is a row's panel text: In short (the sentence, then the key
// lines) and In full (paragraphs, blank-line separated).
type gameplayText struct{ short, full string }

var gameplayIntro = gameplayText{
	short: "Changes to how multiplayer plays: how far your compass marks other players, and three rules for Colosseum wins, Phantom fingers and invaders' runes.",
	full: "Select an entry to see what it does, its vanilla value and its range. Each card's Vanilla button puts its entries back to the game's values (hostile runes keep another tool's effect).\n\n" +
		"Your changes are written only when you save the file, and they act only in your own game: other players keep their own.",
}

var gameplayCompassText = [3]gameplayText{
	{short: "How close the host may come before your compass stops marking them while you invade.\n" +
		"Raise → the host's mark disappears from farther away.\n" +
		"Lower → the mark stays until the host is closer; at 0 it never disappears.",
		full: "When you invade another world, your compass marks the host. In vanilla that mark disappears once the host is within 30 m, so at close range you can lose track of a host who is out of sight, behind a wall or on another level.\n\n" +
			"This setting is that radius. At 0 the host stays on your compass at every distance, close or far. A larger value hides the host from farther away.\n\n" +
			"While you invade, the host is the only player your compass marks: their cooperators and hunters never appear on it, whatever this value."},
	{short: "How close the host may come before your compass stops marking them, as a cooperator or hunter.\n" +
		"Raise → the host's mark disappears from farther away.\n" +
		"Lower → the mark stays until you are closer; at 0 it never disappears.",
		full: "When you are summoned into a host's world to help, as a cooperator through your summon sign or as a hunter through the Blue Cipher Ring, your compass marks the host so you can find them.\n\n" +
			"In vanilla this distance is 0: the host is marked at every distance. A larger value hides the host's mark while you are within that radius of them, and shows it again once you are farther away."},
	{short: "How close a cooperator or hunter may come before the host's compass stops marking them.\n" +
		"Raise → their marks disappear once they are within this distance.\n" +
		"Lower → the marks stay until they are closer; at 0 they never disappear.",
		full: "When you host, your compass marks the cooperators you summoned and any hunter who comes to help you against an invader. In vanilla this distance is 0: they are marked at every distance. A larger value hides a helper's mark while they are within that radius of you, and shows it again once they are farther away.\n\n" +
			"Invaders never appear on this compass, whatever the value."},
}

var gameplayRuleText = [3]struct {
	gameplayText
	caution string
}{
	{gameplayText{short: "A Colosseum win pays you 50,000 runes.\n" +
		"On → every win pays 50,000 runes once, with a short glow on your character.\n" +
		"Off → vanilla: a win gives no runes and no items.",
		full: "The Colosseums are the game's arenas for matches between players. In vanilla a win there earns nothing: the game shows the victory banner and sends the players home.\n\n" +
			"With this rule on, your game adds 50,000 runes the moment a match ends in your win. The amount shows at the victory banner, your character glows for a few seconds, and the runes stay with you after you return home. Every win pays again, the same amount whatever your level or your opponent's. A loss or a draw pays nothing.\n\n" +
			"The runes are paid by the winner's own game from their own save: you get them only when your save has this rule, and your opponent's game is not affected."}, ""},
	{gameplayText{short: "The Phantom fingers the game hands you as an invader stay in your inventory, not in a quick slot.\n" +
		"On → put one in a quick slot yourself if you want it.\n" +
		"Off → vanilla: they go straight into your quick items.",
		full: "When you invade, the game hands you three Phantom fingers for the finger you used: Phantom Bloody Fingers for the Bloody Finger or a Festering Bloody Finger, Phantom Recusant Fingers for the Recusant Finger. They work only while you are an invader, and let you invade again. The Phantom Great Rune, handed out the same way, is covered too.\n\n" +
			"In vanilla these items equip themselves: they take a place among your quick items as soon as you receive them. With this rule on they go only to your inventory, so your quick items stay as you arranged them. You can still move one into a quick slot by hand and use it as usual."}, ""},
	{gameplayText{short: "You keep your runes when you die as an invader, as with a Sacrificial Twig, and no Twig is used up.\n" +
		"On → no runes lost on a death in another world.\n" +
		"Off → vanilla: a dead invader loses the runes they carry.",
		full: "In vanilla, the host's cooperators and hunters keep their runes when they die in another world, but an invader loses the runes they carry unless a Sacrificial Twig is equipped.\n\n" +
			"With this rule on, every hostile phantom carries the Sacrificial Twig's rune-keeping effect: Bloody Finger and Recusant invaders, and Duelists summoned through a red sign. The Colosseum duel is not affected (a file saved by an earlier version of this editor gave it the Twig too: opening such a file stages its removal, listed when you save). You keep your runes when you die, and the Twigs you own are neither needed nor used up. The Twig's icon shows on your HUD while you are in the other world and is gone once you are home.\n\n" +
			"Other players see the same as with any invader who has a Twig equipped."},
		"If another tool has given a hostile phantom role a different effect in the place this rule uses, the editor does not overwrite it: the rule cannot be saved, and the file keeps that effect."},
}

const (
	gameplayCustomCaution  = "This file holds other values for this rule, neither vanilla nor the editor's. Saving keeps them unless you change this rule."
	gameplayOffGridCaution = "This file holds a distance the slider does not offer. Saving keeps it unless you move the slider."
)

// compassPtr is the setting a slider edits.
func compassPtr(c *gameplay.Compass, i int) *float32 {
	return [3]*float32{&c.EnemyHost, &c.FriendHost, &c.FriendGuest}[i]
}

// gameplayMeasure holds the page's vertical sizes in pixels: the spec's Full
// values when the content is at least gameplayFullHeight dp high, its Min
// values below. A row's pitch includes its hairline; its content is centred in it.
type gameplayMeasure struct{ pad, header, pitch, cardGap int }

// gameplayPadX is a card's horizontal padding in dp, Network's, wide and compact.
const gameplayPadX = 16

const gameplayFullHeight = 508

func gameplayMeasures(gtx C) gameplayMeasure {
	if gtx.Constraints.Max.Y >= gtx.Dp(gameplayFullHeight) {
		return gameplayMeasure{gtx.Dp(20), gtx.Dp(44), gtx.Dp(60), gtx.Dp(20)}
	}
	return gameplayMeasure{gtx.Dp(12), gtx.Dp(36), gtx.Dp(52), gtx.Dp(12)}
}

func (m gameplayMeasure) cardHeight() int { return m.pad + m.header + 3*m.pitch }
func (m gameplayMeasure) height() int     { return 2*m.cardHeight() + m.cardGap }

// layoutGameplay is the page: the two cards and, at the same x and width as
// Network's, the panel that explains the selected row (the page's presentation
// while none is), running to the bottom of the content.
func (s *State) layoutGameplay(gtx C) D {
	m := gameplayMeasures(gtx)
	return withPanel(gtx, func(gtx C) D { return s.gameplayCards(gtx, m) }, s.gameplayPanel)
}

// gameplayCards are the Compass and Rules cards, one above the other.
func (s *State) gameplayCards(gtx C, m gameplayMeasure) D {
	f, g := s.file, &s.gameplay
	mode, _ := s.gameplayMode()
	editable := mode == gameplayEditable
	vanilla := gameplay.Vanilla()

	if g.compassVanilla.Clicked(gtx) && editable {
		f.play.Compass = vanilla.Compass
	}
	if g.rulesVanilla.Clicked(gtx) && editable {
		f.play.Colosseum, f.play.Fingers = vanilla.Colosseum, vanilla.Fingers
		if f.playWas.HostileRunes != gameplay.Custom { // Apply refuses to overwrite another effect
			f.play.HostileRunes = vanilla.HostileRunes
		}
	}
	compassAtVanilla := f.play.Compass == vanilla.Compass
	rulesAtVanilla := f.play.Colosseum == vanilla.Colosseum && f.play.Fingers == vanilla.Fingers &&
		(f.play.HostileRunes != gameplay.On || f.playWas.HostileRunes == gameplay.Custom)

	// The label and value columns are as wide as their longest entries in the
	// font in use, so the sliders start and end in the same place on every row.
	cols := gameplayColumns{}
	for _, name := range compassNames {
		cols.label = max(cols.label, textWidth(gtx, s.th, 15, name))
	}
	cols.value = textWidth(gtx, s.th, 15, compassText(0))
	for i := range compassNames {
		cols.value = max(cols.value, textWidth(gtx, s.th, 15, s.gameplayValue(mode, i)))
	}

	var compassRows, ruleRows []layout.Widget
	for i := range compassNames {
		compassRows = append(compassRows, s.gameplayRow(m, i, func(gtx C) D { return s.compassRow(gtx, cols, mode, i, vanilla.Compass) }))
	}
	for i := range ruleNames {
		ruleRows = append(ruleRows, s.gameplayRow(m, 3+i, func(gtx C) D { return s.ruleRow(gtx, mode, i) }))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.gameplayCard(m, "Compass", &g.compassVanilla, mode != gameplayUnread, editable, !compassAtVanilla, compassRows)),
		layout.Rigid(gap2(m.cardGap)),
		layout.Rigid(s.gameplayCard(m, "Rules", &g.rulesVanilla, mode != gameplayUnread, editable, !rulesAtVanilla, ruleRows)),
	)
}

// gap2 is empty vertical space of px pixels.
func gap2(px int) layout.Widget {
	return func(gtx C) D { return D{Size: image.Pt(0, px)} }
}

// gameplayColumns are the widths of a compass row's label and value columns,
// in pixels.
type gameplayColumns struct{ label, value int }

// gameplayCard is one card: a header with the title and its Vanilla button
// (shown but disabled when the page is dimmed), a hairline under it that reads
// plainer than the rows' own, then the rows, the last ending at the card's edge.
func (s *State) gameplayCard(m gameplayMeasure, title string, vanilla *widget.Clickable, shown, editable, canReset bool, rows []layout.Widget) layout.Widget {
	return func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return surface(gtx, colorCard, colorCardEdge, 6, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			head := func(gtx C) D {
				// The header takes the card's top padding too, and the title and
				// button sit centred in it, a fifth of the padding lower, so they
				// stand off the hairline as far as off the card's edge.
				size := image.Pt(gtx.Constraints.Max.X, m.pad+m.header)
				gtx.Constraints = layout.Exact(size)
				layout.Inset{Left: gameplayPadX, Right: gameplayPadX, Top: gtx.Metric.PxToDp(m.pad / 5)}.Layout(gtx, middle(func(gtx C) D {
					kids := []layout.FlexChild{layout.Rigid(heading(s.th, 18, title).Layout), layout.Flexed(1, flexSpacer)}
					if shown {
						kids = append(kids, layout.Rigid(button(s.th, vanilla, "Vanilla", buttonPlain, editable && canReset)))
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
				}))
				defer op.Offset(image.Pt(0, size.Y-gtx.Dp(1))).Push(gtx.Ops).Pop()
				headerHairline(gtx)
				return D{Size: size}
			}
			kids := []layout.FlexChild{layout.Rigid(head)}
			for _, r := range rows {
				kids = append(kids, layout.Rigid(r))
			}
			// The selected last row's wash stays inside the card's rounded corners.
			macro := op.Record(gtx.Ops)
			dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			call := macro.Stop()
			inside := image.Rect(1, 1, dims.Size.X-1, dims.Size.Y-1)
			defer clip.UniformRRect(inside, gtx.Dp(5)).Push(gtx.Ops).Pop()
			call.Add(gtx.Ops)
			return dims
		})
	}
}

// gameplayRow is one row at the pitch: a hairline on top (but the first), the
// selection tint, and the content between the card's padding. Any click on it
// selects the row.
func (s *State) gameplayRow(m gameplayMeasure, i int, content layout.Widget) layout.Widget {
	return func(gtx C) D {
		g := &s.gameplay
		first := i%3 == 0
		if g.rows[i].Clicked(gtx) {
			g.selected = i
		}
		size := image.Pt(gtx.Constraints.Max.X, m.pitch)
		gtx.Constraints = layout.Exact(size)
		selectRow(gtx, g.selected == i, func(gtx C) D {
			g.rows[i].Layout(gtx, func(gtx C) D {
				if !first {
					hline(gtx)
				}
				layout.Inset{Left: gameplayPadX, Right: gameplayPadX}.Layout(gtx, content)
				return D{Size: size}
			})
			return D{Size: size}
		})
		return D{Size: size}
	}
}

// nameColumn is a row's name, centred in the row. A name too long for its
// column wraps to a second line, never cut.
func (s *State) nameColumn(name string, ink bool) layout.Widget {
	c := colorText
	if ink {
		c = colorAccent
	}
	l := label(s.th, 15, name, c)
	l.MaxLines = 2
	return middle(l.Layout)
}

// gameplayValue is the text of a compass row's value column.
func (s *State) gameplayValue(mode gameplayMode, i int) string {
	if mode == gameplayUnread {
		return gameplayMissing
	}
	cur := *compassPtr(&s.file.play.Compass, i)
	if !onGrid(cur) {
		return compassText(cur) + " (file)"
	}
	return compassText(cur)
}

func (s *State) compassRow(gtx C, cols gameplayColumns, mode gameplayMode, i int, vanilla gameplay.Compass) D {
	g, f := &s.gameplay, s.file
	cur, was := compassPtr(&f.play.Compass, i), *compassPtr(&f.playWas.Compass, i)
	fl := &g.sliders[i]
	if fl.Update(gtx) && mode == gameplayEditable {
		// Pressing the knob must not move an off-grid value: it takes a move
		// of more than half a step.
		if raw := fl.Value * compassMax; math.Abs(float64(raw-*cur)) > compassStep/2 {
			*cur = snapCompass(raw)
		}
		g.selected = i
	}
	if fl.Dragging() {
		g.selected = i
	}
	fl.Value = *cur / compassMax
	changed := mode != gameplayUnread && math.Float32bits(*cur) != math.Float32bits(was)

	valueInk := colorText
	switch {
	case mode != gameplayEditable:
		valueInk = colorMuted
	case changed:
		valueInk = colorAccent
	}
	value := func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = cols.value, cols.value
		l := label(s.th, 15, s.gameplayValue(mode, i), valueInk)
		l.Alignment = text.End
		return l.Layout(gtx)
	}
	track := layout.Widget(flexSpacer)
	if mode != gameplayUnread {
		track = slider(fl, *compassPtr(&vanilla, i)/compassMax, changed, mode == gameplayEditable && gtx.Enabled())
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = cols.label, cols.label
			return s.nameColumn(compassNames[i], changed && mode == gameplayEditable)(gtx)
		}),
		layout.Rigid(gap(12)),
		layout.Flexed(1, track),
		layout.Rigid(gap(12)),
		layout.Rigid(middle(value)),
	)
}

func (s *State) ruleRow(gtx C, mode gameplayMode, i int) D {
	g, f := &s.gameplay, s.file
	states := [3]*gameplay.State{&f.play.Colosseum, &f.play.Fingers, &f.play.HostileRunes}
	state, was := states[i], [3]gameplay.State{f.playWas.Colosseum, f.playWas.Fingers, f.playWas.HostileRunes}[i]
	b := &g.switches[i]
	if b.Update(gtx) && mode == gameplayEditable {
		// A switch drawn off for a Custom row turns the rule on; the file's
		// own values stay until then.
		if b.Value {
			*state = gameplay.On
		} else {
			*state = gameplay.Off
		}
		g.selected = 3 + i
	}
	b.Value = *state == gameplay.On
	changed := mode != gameplayUnread && *state != was
	if i == 2 && f.playWas.FormerTwig && !f.play.FormerTwig { // an earlier version's Twig is staged for removal
		changed = true
	}

	var control layout.Widget
	if mode == gameplayUnread {
		control = middle(label(s.th, 15, gameplayMissing, colorMuted).Layout)
	} else {
		control = func(gtx C) D {
			if mode != gameplayEditable {
				gtx = gtx.Disabled()
			}
			sw := func(gtx C) D { return switchStyle(s.th, b, ruleNames[i]).Layout(gtx) }
			if *state != gameplay.Custom {
				return sw(gtx)
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(natural(label(s.th, 14, "Custom", colorMuted).Layout)), layout.Rigid(gap(8)), layout.Rigid(sw))
		}
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, s.nameColumn(ruleNames[i], changed && mode == gameplayEditable)),
		layout.Rigid(gap(12)),
		layout.Rigid(control),
	)
}

// gameplayPanel explains the selected row, or presents the page.
func (s *State) gameplayPanel(gtx C) D {
	g := &s.gameplay
	mode, reason := s.gameplayMode()
	doc := s.gameplayDoc(g.selected, mode, reason)
	return g.panel.layout(gtx, s.th, doc.title, doc)
}

// gameplayDoc is the panel's text for row i (the page's presentation for
// noRow), in Network's shape: Read-only when nothing was read, In short, the
// cautions, a rule, In full. The facts line holds the vanilla value. A dimmed
// page adds nothing: the panel stays as it is.
func (s *State) gameplayDoc(i int, mode gameplayMode, reason string) panelDoc {
	var doc panelDoc
	var text gameplayText
	var caution []string
	switch {
	case i == noRow:
		text, doc.title = gameplayIntro, "Gameplay"
	case i < 3:
		text, doc.title = gameplayCompassText[i], compassNames[i]
		vc := gameplay.Vanilla().Compass
		vanilla := compassText(*compassPtr(&vc, i))
		doc.facts = fmt.Sprintf("Vanilla %s · Range 0-%s", strings.ToLower(vanilla[:1])+vanilla[1:], compassText(compassMax))
		if !onGrid(*compassPtr(&s.file.play.Compass, i)) {
			caution = append(caution, gameplayOffGridCaution)
		}
	default:
		r := i - 3
		t := gameplayRuleText[r]
		text, doc.title, doc.facts = t.gameplayText, ruleNames[r], "Vanilla off"
		if [3]gameplay.State{s.file.play.Colosseum, s.file.play.Fingers, s.file.play.HostileRunes}[r] == gameplay.Custom {
			caution = append(caution, gameplayCustomCaution)
			if t.caution != "" {
				caution = append(caution, t.caution)
			}
		}
	}
	if mode == gameplayUnread {
		doc.facts, caution = "", nil
		doc.blocks = append(doc.blocks, sectionBlock("Read-only", reason, "Network stays editable."))
	}
	doc.blocks = append(doc.blocks, shortBlock("In short", text.short))
	if len(caution) > 0 {
		doc.blocks = append(doc.blocks, cautionBlock(caution...))
	}
	doc.blocks = append(doc.blocks, ruleBlock(), sectionBlock("In full", splitParagraphs(text.full)...))
	return doc
}
