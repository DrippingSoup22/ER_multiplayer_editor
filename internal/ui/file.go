package ui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/editor"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

// page is one of the tabs: Gameplay opens first. Settings edits no save.
type page int

const (
	pageGameplay page = iota
	pageNetwork
	pageRewards
	pageSettings
)

var pageNames = [...]string{"Gameplay", "Network", "Rewards", "Settings"}

// file is the opened save and the user's edits: each model keeps what the file
// read ("was") beside what the screen holds.
type file struct {
	save *editor.Save

	net, netWas   netparam.Values
	play, playWas gameplay.Settings
	playErr       error // why Gameplay cannot be read or edited; nil when it can
	rew           *rewards.State
	rewErr        error // the same for Rewards

	// Each role's rewards in order, in the view's units of 0.01% (viewChain):
	// as the screen holds them, and as the file read them. A reward is written
	// only when it differs from the file's.
	chains, chainsWas map[string][]rewards.Slots
	locks             map[lockKey]bool // entries whose chance the user typed: view state only
}

// lockKey names one entry of one reward of a role.
type lockKey struct {
	role         string
	reward, slot int
}

// openFile reads a save and every model's state from it.
func openFile(path string) (*file, error) {
	save, err := editor.Open(path)
	if err != nil {
		return nil, err
	}
	net, err := netparam.Read(save.BND4())
	if err != nil {
		return nil, err
	}
	f := &file{save: save, net: net, netWas: net.Clone()}
	if !save.Editable() {
		reason := fmt.Errorf("this regulation (%d) is not the one the editor knows (%d). Network changes are still written, but if this regulation is older than the game's, the game replaces it when it loads and they have no effect", save.Version, editor.BaselineVersion)
		f.playErr, f.rewErr = reason, reason
		return f, nil
	}
	if f.playWas, f.playErr = gameplay.Read(save.BND4()); f.playErr == nil {
		f.play = f.playWas
		f.play.FormerTwig = false // an earlier version's Twig on the Colosseum duel: staged for removal
	}
	if f.rew, f.rewErr = rewards.Read(save.BND4()); f.rewErr == nil {
		f.chainsWas = map[string][]rewards.Slots{}
		for role, chain := range f.rew.Rewards() {
			f.chainsWas[role] = viewChain(chain)
		}
		f.chains, f.locks = cloneChains(f.chainsWas), map[lockKey]bool{}
	}
	return f, nil
}

func cloneChains(m map[string][]rewards.Slots) map[string][]rewards.Slots {
	out := make(map[string][]rewards.Slots, len(m))
	for role, chain := range m {
		out[role] = slices.Clone(chain)
	}
	return out
}

func chainsEqual(a, b map[string][]rewards.Slots) bool {
	return maps.EqualFunc(a, b, func(x, y []rewards.Slots) bool { return slices.Equal(x, y) })
}

// values is a copy of every edited value, to tell whether a frame changed one.
type values struct {
	f      *file
	net    netparam.Values
	play   gameplay.Settings
	chains map[string][]rewards.Slots
}

// snapshot copies the values; a nil file has none.
func (f *file) snapshot() values {
	if f == nil {
		return values{}
	}
	return values{f, f.net.Clone(), f.play, cloneChains(f.chains)}
}

func (v values) same(w values) bool {
	return v.f == w.f && v.net.Equal(w.net) && v.play.Same(w.play) && chainsEqual(v.chains, w.chains)
}

// discard returns every edit to what the file read. An earlier version's Twig
// on the Colosseum duel stays staged for removal: it is a repair, not an edit.
func (f *file) discard() {
	f.net = f.netWas.Clone()
	f.play = f.playWas
	f.play.FormerTwig = false
	f.chains, f.locks = cloneChains(f.chainsWas), map[lockKey]bool{}
}

// changed reports whether the page holds edits (the dot on its tab).
func (f *file) changed(p page) bool {
	switch p {
	case pageNetwork:
		return !f.net.Equal(f.netWas)
	case pageGameplay:
		return f.playErr == nil && !f.play.Same(f.playWas)
	case pageRewards:
		return f.rewErr == nil && slices.ContainsFunc(f.rew.Panels, func(p rewards.Panel) bool { return f.roleChanged(p.Name) })
	}
	return false
}

func (f *file) anyChange() bool {
	return f.changed(pageNetwork) || f.changed(pageGameplay) || f.changed(pageRewards)
}

// roleChanged reports whether a role's rewards differ from the file's, as a
// save would write them: a trailing vanilla reward that reads Nothing is the
// file's own.
func (f *file) roleChanged(role string) bool {
	return !slices.Equal(rewards.Normalize(role, f.chains[role]), rewards.Normalize(role, f.chainsWas[role]))
}

// rewardChanged reports whether reward i of a role is new or differs from the
// file's.
func (f *file) rewardChanged(role string, i int) bool {
	was := f.chainsWas[role]
	return i >= len(was) || f.chains[role][i] != was[i]
}

// rewardsToWrite is what the model gets for the roles that changed: each reward
// as the screen holds it, except the ones left alone, which stay as the file
// holds them (the model writes only what differs). Read-only roles are left out.
func (f *file) rewardsToWrite() map[string][]rewards.Slots {
	raw, out := f.rew.Rewards(), map[string][]rewards.Slots{}
	for _, p := range f.rew.Panels {
		if p.ReadOnly != "" || !f.roleChanged(p.Name) {
			continue
		}
		want := slices.Clone(f.chains[p.Name])
		for i := range want {
			if !f.rewardChanged(p.Name, i) {
				want[i] = raw[p.Name][i]
			}
		}
		out[p.Name] = want
	}
	return out
}

// rewardsProblem is the first reward of an editable role, changed by the
// user, that cannot be saved as it stands: its chances do not add up to
// exactly 100.00%. It is worded for the footer, or "".
func (f *file) rewardsProblem() string {
	if f.rewErr != nil {
		return ""
	}
	for _, p := range f.rew.Panels {
		if i := f.offReward(p); i >= 0 {
			return f.offMessage(p, i)
		}
	}
	return ""
}

// offMessage words the problem of reward i of a role: "Cooperator, Reward 2:
// the chances add up to 104.5%."
func (f *file) offMessage(p rewards.Panel, i int) string {
	return sentence(fmt.Sprintf("%s, Reward %d: the chances add up to %s", roleShort(p.Name), i+1,
		percentText(float64(chanceSum(f.chains[p.Name][i]))/100)))
}

// offReward is the index of the first changed reward of an editable role whose
// chances do not total 100%, or -1.
func (f *file) offReward(p rewards.Panel) int {
	if p.ReadOnly != "" {
		return -1
	}
	for i, r := range f.chains[p.Name] {
		if f.rewardChanged(p.Name, i) && chanceSum(r) != chanceTotal {
			return i
		}
	}
	return -1
}

// resetRole puts a role back to its vanilla rewards: their number and every
// entry. The model removes the rewards the editor inserted.
func (f *file) resetRole(role string) {
	f.chains[role] = viewChain(rewards.VanillaRewards(role))
	f.clearLocks(role)
}

// lockedOf is which entries of a reward are locked.
func (f *file) lockedOf(role string, reward int) (lk locked) {
	for k := range lk {
		lk[k] = f.locks[lockKey{role, reward, k}]
	}
	return lk
}

func (f *file) setLocked(role string, reward int, lk locked) {
	for k, on := range lk {
		if on {
			f.locks[lockKey{role, reward, k}] = true
		} else {
			delete(f.locks, lockKey{role, reward, k})
		}
	}
}

// clearLocks forgets the locks of a role's rewards.
func (f *file) clearLocks(role string) {
	maps.DeleteFunc(f.locks, func(k lockKey, _ bool) bool { return k.role == role })
}

// dropLocks forgets the locks of a role's reward that was removed; the locks
// of the later rewards move up with them.
func (f *file) dropLocks(role string, reward int) {
	var later []lockKey
	for k := range f.locks {
		if k.role == role && k.reward >= reward {
			later = append(later, k)
		}
	}
	for _, k := range later {
		delete(f.locks, k)
	}
	for _, k := range later {
		if k.reward > reward {
			f.locks[lockKey{role, k.reward - 1, k.slot}] = true
		}
	}
}

// atVanilla reports whether a role holds its vanilla rewards.
func (f *file) atVanilla(role string) bool {
	return slices.Equal(f.chains[role], viewChain(rewards.VanillaRewards(role)))
}

// roleShort is a role's name on the role row and in messages.
func roleShort(role string) string { return strings.TrimSuffix(role, " invader") }

// models is what a save writes: Network always, Gameplay and Rewards when the
// file lets them be edited. It refuses values the models would refuse.
func (f *file) models() ([]editor.Model, error) {
	if err := netparam.Validate(f.net, f.netWas); err != nil {
		return nil, err
	}
	models := []editor.Model{editor.Network(f.net.Clone())}
	if f.playErr == nil {
		models = append(models, editor.Gameplay(f.play, f.playWas))
	}
	if f.rewErr == nil {
		if msg := f.rewardsProblem(); msg != "" {
			return nil, errors.New(msg)
		}
		want := f.rewardsToWrite()
		for role, chain := range want {
			if err := f.rew.ValidateRewards(role, chain); err != nil {
				return nil, err
			}
		}
		models = append(models, rewards.NewChainModel(want, f.rew.Rewards()))
	}
	return models, nil
}
