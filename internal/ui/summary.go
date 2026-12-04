package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// The Gameplay names, used by the page, its panel and the summary alike.
var (
	compassNames = [3]string{"Invader compass", "Cooperator compass", "Host compass"}
	ruleNames    = [3]string{"Enable Colosseum reward", "Disable auto-equipping Phantom fingers", "Prevent rune loss after dying as an invader"}
)

// change is one line of the summary: a value the user changed.
type change struct {
	page     page
	name     string
	was, now string
	note     string // stands for was and now when they would read alike
}

// summary is what a save will change, for the dialog shown before the file
// dialog.
type summary struct{ Changes []change }

// summarize lists every difference between the screen and the file.
func (f *file) summarize() summary {
	var s summary
	for _, field := range netparam.Fields {
		if was, now := f.netWas[field.Key], f.net[field.Key]; math.Float64bits(was) != math.Float64bits(now) {
			c := change{page: pageNetwork, name: field.View.String() + ", " + field.Label, was: field.Format(was), now: field.Format(now)}
			if c.was == c.now { // a stale 0 against the shipped bits, say
				c.was, c.now, c.note = "", "", "changed by less than it can show"
				if now == field.Default {
					c.note = "restored to the shipped value"
				}
			}
			s.Changes = append(s.Changes, c)
		}
	}
	if f.playErr == nil {
		s.addGameplay(f)
	}
	if f.rewErr == nil {
		s.addRewards(f)
	}
	return s
}

func (s *summary) addGameplay(f *file) {
	was, now := compassValues(f.playWas.Compass), compassValues(f.play.Compass)
	for i := range was {
		if math.Float32bits(was[i]) != math.Float32bits(now[i]) { // NaN, written elsewhere, equals itself
			s.Changes = append(s.Changes, change{page: pageGameplay, name: compassNames[i],
				was: compassShort(was[i]), now: compassShort(now[i])})
		}
	}
	for i, c := range []struct{ was, want gameplay.State }{
		{f.playWas.Colosseum, f.play.Colosseum},
		{f.playWas.Fingers, f.play.Fingers},
		{f.playWas.HostileRunes, f.play.HostileRunes},
	} {
		if c.was != c.want {
			s.Changes = append(s.Changes, change{page: pageGameplay, name: ruleNames[i], was: stateWord(c.was), now: stateWord(c.want)})
		}
	}
	if f.playWas.FormerTwig && !f.play.FormerTwig {
		s.Changes = append(s.Changes, change{page: pageGameplay, name: formerTwigName, was: stateWord(gameplay.On), now: stateWord(gameplay.Off)})
	}
}

// formerTwigName is the summary's line for the Twig an earlier editor version
// left on the Colosseum duel.
const formerTwigName = "Rune loss prevented in Colosseum duels (left by an earlier version)"

// addRewards lists, per changed role, its number of rewards and each reward
// that differs: the old and the new entries. A vanilla reward the user removed
// reads "Nothing" (the file keeps its row); an added one was "New". A role left
// with no reward has only its count line.
func (s *summary) addRewards(f *file) {
	for _, p := range f.rew.Panels {
		if !f.roleChanged(p.Name) {
			continue
		}
		// Normalised as the model writes them, so a trailing Nothing in a
		// vanilla position is no line of its own.
		was, now := rewards.Normalize(p.Name, f.chainsWas[p.Name]), rewards.Normalize(p.Name, f.chains[p.Name])
		role := roleShort(p.Name)
		if len(was) != len(now) {
			s.Changes = append(s.Changes, change{page: pageRewards, name: role, was: rewardCount(len(was)), now: rewardCount(len(now))})
		}
		if len(now) == 0 {
			continue
		}
		for i := range max(len(was), len(now)) {
			wasText, nowText := "New", "Nothing"
			if i < len(was) {
				wasText = rewardText(was[i])
			}
			switch {
			case i < len(now):
				nowText = rewardText(now[i])
			case i >= rewards.VanillaCount(p.Name):
				nowText = "Removed"
			}
			if wasText != nowText {
				s.Changes = append(s.Changes, change{page: pageRewards, name: fmt.Sprintf("%s, Reward %d", role, i+1), was: wasText, now: nowText})
			}
		}
	}
}

func rewardCount(n int) string { return fmt.Sprintf("%d %s", n, plural(n, "reward", "rewards")) }

// rewardText is a reward's entries for a summary line: the item, its count
// when more than one, and its chance when the reward has several entries.
func rewardText(slots rewards.Slots) string {
	idx := entries(slots)
	var parts []string
	for _, k := range idx {
		sl := slots[k]
		text := slotName(sl.Key())
		if sl.Item != 0 && sl.Count > 1 {
			text += " x" + strconv.Itoa(sl.Count)
		}
		if len(idx) > 1 {
			text += " " + percentText(float64(sl.Weight)/100)
		}
		parts = append(parts, text)
	}
	if len(parts) == 0 {
		return "No entry"
	}
	return strings.Join(parts, ", ")
}

func stateWord(s gameplay.State) string { return [...]string{"Off", "On", "Custom"}[s] }

// compassValues lists the three distances in the order of compassNames.
func compassValues(c gameplay.Compass) [3]float32 {
	return [3]float32{c.EnemyHost, c.FriendHost, c.FriendGuest}
}

// compassShort is a distance in a summary line.
func compassShort(metres float32) string {
	if metres <= 0 {
		return "Always shown"
	}
	return metresText(metres) + " m"
}

// summaryBody lists the changes under a header per page, each as its name
// and "was -> now", the old value muted and the new in accent; long values wrap.
func summaryBody(s *State, sum summary) layout.Widget {
	list := &widget.List{List: layout.List{Axis: layout.Vertical}}
	var items []layout.Widget
	// The names' column and the old values' are as wide as their widest text,
	// so every arrow follows its old value closely instead of standing at the
	// start of a wide new column.
	widest := func(gtx C) (name, was int) {
		for _, c := range sum.Changes {
			name, was = max(name, textWidth(gtx, s.th, 15, c.name)), max(was, textWidth(gtx, s.th, 15, c.was))
		}
		return name, was
	}
	for _, p := range []page{pageGameplay, pageNetwork, pageRewards} {
		first := true
		for _, c := range sum.Changes {
			if c.page != p {
				continue
			}
			if first {
				top := unit.Dp(0)
				if len(items) > 0 {
					top = 12
				}
				items = append(items, func(gtx C) D {
					return layout.Inset{Top: top, Bottom: 8}.Layout(gtx, label(s.th, 13, pageNames[p], colorMuted).Layout)
				})
				first = false
			}
			items = append(items, func(gtx C) D { return layout.Inset{Bottom: 8}.Layout(gtx, s.changeRow(c, widest)) })
		}
	}
	return func(gtx C) D {
		return scrollingList(gtx, s.th, list, len(items), 12, func(gtx C, i int) D { return items[i](gtx) })
	}
}

// changeRow is one line of the summary: the name, then "was -> now", or the
// note when the two would read alike.
func (s *State) changeRow(c change, widest func(gtx C) (name, was int)) layout.Widget {
	return func(gtx C) D {
		nameW, wasW := widest(gtx)
		nameW = min(nameW, gtx.Constraints.Max.X/2)
		name := layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = nameW, nameW
			return paragraph(s.th, c.name, colorText).Layout(gtx)
		})
		if c.note != "" {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				name, layout.Rigid(gap(16)), layout.Flexed(1, paragraph(s.th, c.note, colorAccent).Layout))
		}
		arrowW := textWidth(gtx, s.th, 15, "→")
		wasW = min(wasW, (gtx.Constraints.Max.X-nameW-gtx.Dp(32)-arrowW)/2) // a longer value wraps
		return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
			name,
			layout.Rigid(gap(16)),
			layout.Rigid(func(gtx C) D {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = wasW, wasW
				return paragraph(s.th, c.was, colorMuted).Layout(gtx)
			}),
			layout.Rigid(gap(8)),
			layout.Rigid(paragraph(s.th, "→", colorMuted).Layout),
			layout.Rigid(gap(8)),
			layout.Flexed(1, paragraph(s.th, c.now, colorAccent).Layout),
		)
	}
}
