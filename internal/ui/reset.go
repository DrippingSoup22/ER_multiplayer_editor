package ui

import (
	"strings"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// resetToVanilla puts the game's shipped values on the screen, on every page
// that can be written, and says what it left alone. It stages edits like any
// other: nothing is written until the user saves, and Discard takes it back.
//
// Network gets every field's shipped value, the hidden ones included (the
// presets never touch those), so an old file can be brought back to vanilla.
// Rewards bring every role to its vanilla
// count and entries. Skipped: a Gameplay or Rewards part the
// file does not let the editor write, and hostile runes when a hostile row
// holds another effect (Apply refuses to overwrite one).
func (f *file) resetToVanilla() (skipped []string) {
	f.net = netparam.Defaults()
	if f.playErr != nil {
		skipped = append(skipped, "Gameplay (read-only)")
	} else {
		f.play = gameplay.Vanilla()
		if f.playWas.HostileRunes == gameplay.Custom {
			f.play.HostileRunes = gameplay.Custom
			skipped = append(skipped, "hostile runes (another effect in the file)")
		}
	}
	if f.rewErr != nil {
		return append(skipped, "Rewards (read-only)")
	}
	for _, p := range f.rew.Panels {
		if p.ReadOnly != "" {
			skipped = append(skipped, p.Name+" reward (read-only)")
			continue
		}
		f.resetRole(p.Name)
	}
	return skipped
}

// askReset confirms, then stages the shipped values.
func (s *State) askReset() {
	s.dialog = &dialog{title: "Reset to vanilla?", width: 440, confirm: "Reset",
		body: textBody(s.th, resetBody(s.file != nil && s.file.anyChange())),
		onConfirm: func() {
			skipped := s.file.resetToVanilla()
			msg := "Every page is at the game's shipped values. Save to keep them."
			if !s.file.anyChange() {
				msg = "The file already holds the game's shipped values."
			}
			if len(skipped) > 0 {
				msg = "Staged the game's shipped values. Skipped: " + strings.Join(skipped, ", ") + "."
			}
			s.setStatus(msg, false)
		}}
}

// resetBody is the confirm's sentence. Reset replaces the screen's edits, and
// Discard goes back to the file, not to them.
func resetBody(edited bool) string {
	body := "Every page gets the game's shipped values. Nothing is written until you save."
	if edited {
		body += " Unsaved edits are replaced."
	}
	return body
}
