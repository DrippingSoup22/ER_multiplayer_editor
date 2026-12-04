package ui

import (
	"fmt"
	"image"
	"slices"
	"testing"

	"gioui.org/io/pointer"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/editor"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// reward builds a reward from (catalog index, count, units) triples; a catalog
// index of -1 is Nothing.
func reward(entries ...[3]int) (s rewards.Slots) {
	for k, e := range entries {
		var item rewards.Entry
		if e[0] >= 0 {
			item = rewards.Catalog()[e[0]]
		}
		s[k] = rewards.Slot{Item: item.ID, Weapon: item.Weapon, Count: e[1], Weight: e[2]}
		if item.ID == 0 {
			s[k].Count = 0
		}
	}
	return s
}

// MPE_SHOTS=<dir> writes the Rewards page's states and the item picker at the
// three window sizes in both fonts, to look at.
func TestRewardsShots(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	onRewards := func(setup func(*State)) func(*State) {
		return func(s *State) {
			s.page = pageRewards
			if setup != nil {
				setup(s)
			}
		}
	}
	several := func(s *State) { // four rewards; the first has three entries, one locked
		f := s.file
		f.chains["Cooperator"] = []rewards.Slots{
			reward([3]int{20, 3, 4000}, [3]int{30, 1, 3500}, [3]int{-1, 0, 2500}),
			f.chains["Cooperator"][1],
			reward([3]int{12, 2, 5000}, [3]int{40, 5, 5000}),
			reward([3]int{-1, 0, 10000}),
		}
		f.setLocked("Cooperator", 0, locked{true})
	}
	nine := func(s *State) {
		var chain []rewards.Slots
		for i := range 9 {
			chain = append(chain, reward([3]int{10 + 7*i, 1 + i, 10000}))
		}
		chain[3] = reward([3]int{5, 1, 5000}, [3]int{15, 2, 5000})
		s.file.chains["Cooperator"] = chain
		s.rewards.sel[coopAt] = 3
	}
	eight := func(s *State) {
		var entries [][3]int
		for k := range 8 {
			entries = append(entries, [3]int{10 * (k + 1), 1 + k, 1250})
		}
		s.file.chains["Cooperator"][0] = reward(entries...)
		s.file.setLocked("Cooperator", 0, locked{false, true, false, false, true})
	}
	off := func(s *State) {
		s.file.chains["Cooperator"][1] = reward([3]int{20, 3, 6000}, [3]int{30, 1, 4450})
		s.rewards.sel[coopAt] = 1
	}
	missing := func(s *State) {
		p := &s.file.rew.Panels[hunterAt]
		p.ReadOnly = "lot 5451 is missing"
		p.Lots = append(p.Lots[:1], rewards.Lot{ID: 5451, Missing: true})
		s.file.chains["Hunter"] = s.file.chains["Hunter"][:1]
		s.file.chainsWas["Hunter"] = s.file.chainsWas["Hunter"][:1]
		s.rewards.role, s.rewards.sel[hunterAt] = hunterAt, 1 // the missing reward selected
	}
	readOnlyRole := func(s *State) {
		s.file.rew.Panels[bloodyAt].ReadOnly = "lot 5430 slot 2 holds an item the editor does not write"
		s.file.chains["Bloody Finger invader"] = []rewards.Slots{reward([3]int{20, 3, 6000}, [3]int{30, 1, 4000}), s.file.chains["Bloody Finger invader"][1]}
		s.file.chainsWas["Bloody Finger invader"] = s.file.chains["Bloody Finger invader"]
		s.rewards.role = bloodyAt
	}
	arrows := func(s *State) { // an arrow and a bolt among goods
		ammo := slices.IndexFunc(rewards.Catalog(), func(e rewards.Entry) bool { return e.Weapon })
		s.file.chains["Cooperator"][0] = reward([3]int{20, 3, 4000}, [3]int{ammo, 99, 3500}, [3]int{ammo + 40, 20, 2500})
	}
	for _, font := range fontKeys {
		for _, size := range allSizes {
			shoot(t, "rewards-arrows", size, font, onRewards(arrows))
			shoot(t, "rewards-picker-arrows", size, font, onRewards(func(s *State) {
				arrows(s)
				s.openPicker(pickTarget{role: "Cooperator", reward: 0, slot: 1})
				s.picker.group = "Arrows and bolts"
			}))
			shoot(t, "rewards-vanilla", size, font, onRewards(nil))
			shoot(t, "rewards-several", size, font, onRewards(several))
			shoot(t, "rewards-nine", size, font, onRewards(nine))
			shoot(t, "rewards-none", size, font, onRewards(func(s *State) { s.file.chains["Cooperator"] = nil }))
			shoot(t, "rewards-eight", size, font, onRewards(eight))
			shoot(t, "rewards-off-total", size, font, onRewards(off))
			shoot(t, "rewards-role-readonly", size, font, onRewards(readOnlyRole))
			shoot(t, "rewards-missing", size, font, onRewards(missing))
			shoot(t, "rewards-file-readonly", size, font, onRewards(func(s *State) {
				s.file.rewErr = fmt.Errorf("this regulation (%d) is not the one the editor knows (%d)", editor.BaselineVersion-4, editor.BaselineVersion)
			}))
			shoot(t, "rewards-busy", size, font, onRewards(func(s *State) { several(s); s.busy = true }))
			shoot(t, "rewards-picker", size, font, onRewards(func(s *State) {
				several(s)
				s.openPicker(pickTarget{role: "Cooperator", reward: 0, slot: 1})
				s.picker.search.SetText("e")
				s.picker.reveal = false
			}))
			shoot(t, "rewards-picker-add-item", size, font, onRewards(func(s *State) {
				several(s)
				s.openPicker(pickTarget{role: "Cooperator", reward: 0, slot: 4, kind: pickAddItem})
			}))
			shoot(t, "rewards-info-slots", size, font, onRewards(func(s *State) { s.showInfo(slotsInfo) }))
			shoot(t, "rewards-info-reward", size, font, onRewards(func(s *State) { s.showInfo(rewardInfo) }))
			shoot(t, "rewards-summary", size, font, onRewards(func(s *State) {
				several(s)
				s.file.chains["Duelist"] = nil
				s.askSave()
			}))
			shoot(t, "rewards-reset-confirm", size, font, onRewards(func(s *State) { several(s); s.askReset() }))
		}
	}
	for _, theme := range []string{"light", "parchment"} {
		shoot(t, "rewards-theme-"+theme, sizeFull, "lora", onRewards(func(s *State) { s.settings.Theme = theme; s.applySettings(); several(s) }))
		shoot(t, "rewards-theme-"+theme+"-compact", sizeApp, "lora", onRewards(func(s *State) { s.settings.Theme = theme; s.applySettings(); off(s) }))
	}
}

// shootTyped renders a chance box that holds 150 and has the keyboard: the red
// box and the footer's sentence.
func TestRewardsTypedShot(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	for _, font := range fontKeys {
		for _, size := range allSizes {
			v := newRewardsPage(t, size)
			v.s.settings.Font = font
			v.s.applySettings()
			v.setReward(5000, 5000)
			v.typeChance(0, "150")
			ops, _ := v.r.frame()
			writeShot(t, "rewards-typed-invalid", size, font, v.r.size, ops)
		}
	}
}

// The role row with the pointer on one of its segments, and its tooltip.
func TestRewardsTooltipShot(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	for _, font := range fontKeys {
		for _, size := range allSizes {
			v := newRewardsPage(t, size)
			v.s.settings.Font = font
			v.s.applySettings()
			over := image.Pt(v.roles().Min.X+v.r.px(280), v.roles().Min.Y)
			v.r.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at(over)})
			v.r.settle()
			ops, _ := v.r.frame()
			writeShot(t, "rewards-role-tooltip", size, font, v.r.size, ops)
		}
	}
}
