package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

func TestCompassSnapAndText(t *testing.T) {
	for _, c := range []struct {
		in, want float32
		text     string
	}{
		{0, 0, "Always shown"}, {2.4, 0, "Always shown"}, {2.5, 5, "5 m"},
		{32.5, 35, "35 m"}, {99, 100, "100 m"}, {140, 100, "100 m"}, {-8, 0, "Always shown"},
	} {
		got := snapCompass(c.in)
		if got != c.want || compassText(got) != c.text {
			t.Errorf("snap(%v) = %v %q, want %v %q", c.in, got, compassText(got), c.want, c.text)
		}
	}
	if onGrid(32.5) || !onGrid(30) || compassText(32.5) != "32.5 m" {
		t.Error("an off-grid value must show as read")
	}
}

// reward3 is three entries at 40 / 35 / 25%, as slots 0, 1 and 2.
func reward3() rewards.Slots {
	return rewards.Slots{{Item: 190, Count: 1, Weight: 4000}, {Item: 150, Count: 1, Weight: 3500}, {Item: 151, Count: 1, Weight: 2500}}
}

// Typing or dragging a chance sets that entry alone and locks it: nothing else
// moves, so the total may go off.
func TestSetChanceMovesOnlyThatEntryAndLocksIt(t *testing.T) {
	got, lk := setChance(reward3(), locked{}, 0, 7000)
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{7000, 3500, 2500}) || lk != (locked{true}) {
		t.Errorf("70 into one of three: %v, locks %v", w, lk)
	}
	if got, _ = setChance(got, lk, 1, 0); got[1].Weight != 1 {
		t.Errorf("a chance below 0.01%% stays at one unit: %v", weightsOf(got))
	}
}

// Equal, Random and Auto-correct spread only the unlocked entries over what the
// locked ones leave; with nothing free, or no room, every entry takes part and
// the locks clear.
func TestEqualRandomAndAutoCorrectOnLockedAndUnlockedMixes(t *testing.T) {
	got, _ := equalChances(reward3(), locked{})
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{3334, 3333, 3333}) {
		t.Errorf("equal on three: %v", w)
	}
	got, lk := equalChances(reward3(), locked{true})
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{4000, 3000, 3000}) || !lk[0] {
		t.Errorf("equal beside a lock: %v, locks %v", w, lk)
	}
	got, lk = equalChances(reward3(), locked{true, true, true}) // all locked: everyone shares, locks clear
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{3334, 3333, 3333}) || lk != (locked{}) {
		t.Errorf("equal on all locked: %v, locks %v", w, lk)
	}
	tight := rewards.Slots{{Item: 190, Count: 1, Weight: 9999}, {Item: 150, Count: 1, Weight: 1}, {Item: 151, Count: 1, Weight: 1}}
	got, lk = equalChances(tight, locked{true}) // 1 unit for two free entries: no room
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{3334, 3333, 3333}) || lk != (locked{}) {
		t.Errorf("equal with no room: %v, locks %v", w, lk)
	}

	counter := 0
	got, lk = randomChances(reward3(), locked{false, true}, func(n int) int { counter++; return counter * 100 % n })
	if w := weightsOf(got); w[1] != 3500 || chanceSum(got) != chanceTotal || w[0] == 0 || w[2] == 0 || !lk[1] {
		t.Errorf("random beside a lock: %v", w)
	}

	off := rewards.Slots{{Item: 190, Count: 1, Weight: 6000}, {Item: 150, Count: 1, Weight: 3000}, {Item: 151, Count: 1, Weight: 3000}}
	got, _ = autoCorrect(off, locked{})
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{5000, 2500, 2500}) {
		t.Errorf("auto-correct, none locked: %v", w)
	}
	got, lk = autoCorrect(off, locked{true}) // 60% stays, the others share 40%
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{6000, 2000, 2000}) || !lk[0] {
		t.Errorf("auto-correct beside a lock: %v", w)
	}
	over := rewards.Slots{{Item: 190, Count: 1, Weight: 7000}, {Item: 150, Count: 1, Weight: 6000}, {Item: 151, Count: 1, Weight: 3000}}
	got, lk = autoCorrect(over, locked{true, true}) // the locks leave 0 for one free entry: everyone scales
	if w := weightsOf(got)[:3]; chanceSum(got) != chanceTotal || w[0] <= w[1] || lk != (locked{}) {
		t.Errorf("auto-correct with no room: %v, locks %v", w, lk)
	}
}

// A new entry shares equally with the unlocked ones what the locked leave, and
// when that is too little it takes 1/n and nothing moves; a removed entry's share
// goes back to the unlocked ones by ratio, or nowhere. Locks always stay; an
// entry left alone is certain and unlocked.
func TestAddAndRemoveEntryKeepTheLocks(t *testing.T) {
	two := rewards.Slots{{Item: 190, Count: 1, Weight: 7000}, {Item: 150, Count: 1, Weight: 3000}}
	got, _ := addEntry(two, locked{}, 2, rewards.Key{ID: 152}, 1)
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{3334, 3333, 3333}) {
		t.Errorf("add: %v", w)
	}
	got, lk := addEntry(two, locked{true}, 2, rewards.Key{ID: 152}, 1) // 30% is left for the two unlocked
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{7000, 1500, 1500}) || lk != (locked{true}) {
		t.Errorf("add beside a lock: %v, locks %v", w, lk)
	}
	got, lk = addEntry(rewards.Slots{{Item: 190, Count: 1, Weight: chanceTotal}}, locked{true}, 1, rewards.Key{ID: 152}, 1) // the lock leaves nothing
	if w := weightsOf(got)[:2]; !slices.Equal(w, []int{chanceTotal, 5000}) || lk != (locked{true}) {
		t.Errorf("add with every entry locked at 100%%: %v, locks %v", w, lk)
	}
	got, lk = removeEntry(reward3(), locked{true}, 2) // the unlocked one takes it all back
	if w := weightsOf(got)[:3]; !slices.Equal(w, []int{4000, 6000, 0}) || lk != (locked{true}) {
		t.Errorf("remove beside a lock: %v, locks %v", w, lk)
	}
	got, lk = removeEntry(two, locked{true}, 1)
	if got[0].Weight != chanceTotal || lk != (locked{}) || got[1].Weight != 0 {
		t.Errorf("a lone entry: %v, locks %v", weightsOf(got), lk)
	}
	got, lk = removeEntry(reward3(), locked{true, true}, 2) // every other entry is locked: the total goes off
	if chanceSum(got) != 7500 || lk != (locked{true, true}) {
		t.Errorf("remove with no free entry: %v, locks %v", weightsOf(got), lk)
	}
	if got, _ := addEntry(rewards.Slots{}, locked{}, 0, rewards.Key{ID: 190}, 1); got[0].Weight != chanceTotal {
		t.Errorf("add to an empty reward: %v", weightsOf(got))
	}
}

func TestParseChance(t *testing.T) {
	for in, want := range map[string]int{"40": 4000, "33.33": 3333, "33,3": 3330, " 0.01 ": 1, "100": 10000, ".5": 50} {
		if got, ok := parseChance(in); !ok || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "0", "0.001", "100.01", "150", "1.234", "-5", "a", "1.2.3"} {
		if _, ok := parseChance(in); ok {
			t.Errorf("%q was accepted", in)
		}
	}
}

// The file's weights are scaled to units of 0.01%: a vanilla lot of 1000 is
// 100%, ratios stay, and a reward left as loaded compares equal.
func TestViewRewardScalesTheFilesWeights(t *testing.T) {
	if got := viewReward(rewards.Slots{{Item: 190, Count: 1, Weight: 1000}}); got[0].Weight != chanceTotal {
		t.Errorf("vanilla: %v", weightsOf(got))
	}
	got := viewReward(rewards.Slots{{Item: 190, Count: 1, Weight: 750}, {Item: 150, Count: 1, Weight: 250}, {Item: 151, Count: 1}})
	if w := weightsOf(got); w[0] != 7500 || w[1] != 2500 || w[2] != 0 {
		t.Errorf("750:250: %v", w)
	}
}

func TestPercentText(t *testing.T) {
	for in, want := range map[float64]string{37.5: "37.5%", 50: "50%", 33.33333: "33.33%", 0: "0%", 99.999: "100%"} {
		if got := percentText(in); got != want {
			t.Errorf("%v: %s, want %s", in, got, want)
		}
	}
}

func TestPresetOf(t *testing.T) {
	values := netparam.Defaults()
	if presetOf(netparam.Invader, values) != 0 || allPresetOf(values) != 0 {
		t.Fatal("the defaults are Vanilla")
	}
	for i := 1; i < 3; i++ {
		for _, v := range netparam.Views {
			values = netparam.Presets[v][i].Apply(v, values)
		}
		if got := allPresetOf(values); got != i {
			t.Errorf("preset %d applied to every role reads as %d", i, got)
		}
	}
	values["maxBreakInTargetListCount"] = 7
	if presetOf(netparam.Invader, values) != -1 || allPresetOf(values) != -1 {
		t.Error("a value outside every preset matches none")
	}
}

func TestSetItemKeepsCountWithinTheItem(t *testing.T) {
	slot := rewards.Slot{Item: 190, Count: 50, Weight: 4000}
	if got := setItem(slot, rewards.Key{ID: 150}, 10); got.Count != 10 || got.Weight != 4000 {
		t.Errorf("picked %+v", got)
	}
	if got := setItem(rewards.Slot{Weight: 100}, rewards.Key{ID: 150}, 99); got.Count != 1 {
		t.Errorf("an entry that was Nothing starts at 1, got %d", got.Count)
	}

}

func TestFilteredCatalog(t *testing.T) {
	catalog := rewards.Catalog()
	all := filtered(catalog, "", "")
	if len(all) != len(catalog) {
		t.Fatalf("%d of %d without a filter", len(all), len(catalog))
	}
	for _, i := range filtered(catalog, "  RUNE ", "") {
		if !strings.Contains(strings.ToLower(catalog[i].Name), "rune") {
			t.Errorf("%q does not match", catalog[i].Name)
		}
	}
	group := catalog[0].Group
	for _, i := range filtered(catalog, "", group) {
		if catalog[i].Group != group {
			t.Errorf("%q is in %q", catalog[i].Name, catalog[i].Group)
		}
	}
}

// Changes are detected per page, Discard restores them, and the model list
// follows the file: Network always, the others only when editable.
func TestChangeDetectionDiscardAndModels(t *testing.T) {
	f := openBaseline(t)
	if f.anyChange() {
		t.Fatal("a fresh file has no changes")
	}
	f.net["maxBreakInTargetListCount"] = 12
	f.play.Colosseum = gameplay.On
	f.chains["Cooperator"][0][0].Count = 2
	for _, p := range []page{pageGameplay, pageNetwork, pageRewards} {
		if !f.changed(p) {
			t.Errorf("%s: change not seen", pageNames[p])
		}
	}
	models, err := f.models()
	if err != nil || len(models) != 3 {
		t.Fatalf("models: %d, %v", len(models), err)
	}
	if sum := f.summarize(); len(sum.Changes) != 3 {
		t.Errorf("summary %+v", sum)
	}
	f.discard()
	if f.anyChange() {
		t.Error("Discard left changes")
	}

	// A reward whose chances do not add up stops the save.
	f.chains["Cooperator"][0][0].Weight = 9000
	f.chains["Cooperator"][0][1] = rewards.Slot{Item: 150, Count: 1, Weight: 2000}
	if _, err := f.models(); err == nil {
		t.Error("chances adding up to 110% were accepted")
	}

	// Another regulation leaves only Network.
	f.playErr, f.rewErr = errReadOnly, errReadOnly
	f.discard()
	if models, err := f.models(); err != nil || len(models) != 1 || f.changed(pageGameplay) || f.changed(pageRewards) {
		t.Errorf("read-only file: %d models, %v", len(models), err)
	}
}

var errReadOnly = errString("read-only")

type errString string

func (e errString) Error() string { return string(e) }

// Each role button shows its own role's tooltip, whatever the panels' order.
func TestRoleTipsMatchPanels(t *testing.T) {
	f := openBaseline(t)
	if len(roleTips) != len(f.rew.Panels) || len(roleTips) != len(State{}.rewards.roles) {
		t.Fatalf("%d tips, %d panels, %d role buttons", len(roleTips), len(f.rew.Panels), len(State{}.rewards.roles))
	}
	words := map[string]string{"Host": "the host, when you kill", "Cooperator": "to help them", "Duelist": "red summon sign",
		"Bloody Finger invader": "Bloody Finger.", "Recusant invader": "Recusant Finger.", "Hunter": "Blue Cipher Ring"}
	for _, p := range f.rew.Panels {
		if !strings.Contains(roleTips[p.Name], words[p.Name]) || words[p.Name] == "" {
			t.Errorf("%s's tooltip is %q", p.Name, roleTips[p.Name])
		}
	}
}
