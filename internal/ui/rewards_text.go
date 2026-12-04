package ui

import "github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"

// roleTips are the six roles' sentences, by panel name: what the role is and
// when its reward is drawn. They are the role row's tooltips.
var roleTips = map[string]string{
	"Host":                  "You, the host, when you kill an invader. The reward is drawn when the invader dies.",
	"Cooperator":            "A player summoned into a host's world to help them. The reward is drawn when the host defeats the area's boss.",
	"Duelist":               "A player summoned through a red summon sign to fight the host. The reward is drawn when the Duelist wins.",
	"Bloody Finger invader": "A player who invades another world with the Bloody Finger. The reward is drawn when the host dies.",
	"Recusant invader":      "A player who invades another world with the Recusant Finger. The reward is drawn when the host dies.",
	"Hunter":                "A player with the Blue Cipher Ring, summoned into a world an invader has entered, to help the host. The reward is drawn when the invader dies.",
}

// The popups of the "?" on the slot list and on the editor.
var (
	slotsInfo = infoTopic{title: "Rewards", sections: []infoSection{{text: "What a role receives each time it wins. Every reward in the list is drawn on each win, in order, and gives one item, so a role with three rewards gives three items per win.\n\n" +
		"A role holds up to 9 rewards. Add one with + Add reward; select one to edit its items on the right.\n\n" +
		"The draw happens in your own game: it decides only what you receive."}}}
	rewardInfo = infoTopic{title: "Reward", sections: []infoSection{
		{head: "Items", text: "A reward holds up to 8 items. On each win exactly one of them is picked by its chance, and you receive it in its count."},
		{head: "Chance", text: "Drag an item's bar or type its chance in the box: only that item changes, and it locks. A reward's chances must add up to 100% before the file can be saved; the sum under the chances turns red until they do."},
		{head: "Equal, Random, Auto-correct", text: "Equal gives the unlocked items the same chance, Random spreads their chances at random, and Auto-correct scales them so the sum is 100%. Locked items stay as they are; click a lock to free its item."},
	}}
)

// Why a role is read-only, as the editor says it.
const (
	readOnlyChanged = "Another tool has changed this role's rewards in a way the editor does not handle, so they can only be viewed. Saving keeps them as they are."
	readOnlyMissing = "One of this role's rewards is missing from this save, so the role can only be viewed."
)

// readOnlyReason is why a role cannot be edited.
func readOnlyReason(p rewards.Panel) string {
	for _, l := range p.Lots {
		if l.Missing {
			return readOnlyMissing
		}
	}
	return readOnlyChanged
}
