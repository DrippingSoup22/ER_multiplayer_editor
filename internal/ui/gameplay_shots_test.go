package ui

import (
	"errors"
	"testing"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/gameplay"
)

// MPE_SHOTS=<dir> writes the Gameplay page's states at the three sizes in both
// fonts: the presentation, a row selected, a changed row, a value the file holds off the grid, a
// Custom rule selected, and both read-only states.
func TestGameplayShots(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	cases := []struct {
		name  string
		setup func(*State)
	}{
		{"intro", func(s *State) {}},
		{"row-selected", func(s *State) { s.gameplay.selected = 0 }},
		{"changed", func(s *State) {
			s.file.play.Compass.EnemyHost = 45
			s.file.play.Colosseum = gameplay.On
			s.gameplay.selected = 3
		}},
		{"off-grid", func(s *State) {
			s.file.play.Compass.FriendHost, s.file.playWas.Compass.FriendHost = 32.5, 32.5
			s.gameplay.selected = 1
		}},
		{"custom", func(s *State) {
			s.file.play.Fingers, s.file.playWas.Fingers = gameplay.Custom, gameplay.Custom
			s.file.play.HostileRunes, s.file.playWas.HostileRunes = gameplay.Custom, gameplay.Custom
			s.gameplay.selected = 5
		}},
		{"read-only-values", func(s *State) { s.busy = true; s.file.play.Compass.EnemyHost = 45; s.gameplay.selected = 2 }},
		{"read-only-unread", func(s *State) {
			s.file.playErr = errors.New("this regulation (11720000) is not the one the editor knows (11730034)")
		}},
	}
	for _, font := range fontKeys {
		for _, size := range allSizes {
			for _, c := range cases {
				shoot(t, c.name, size, font, func(s *State) { s.page = pageGameplay; c.setup(s) })
			}
		}
	}
}

// MPE_SHOTS=<dir> also writes Gameplay with a changed row (so each card's
// Vanilla button is live) in every palette, to check the header hairline and
// the button read in all of them.
func TestGameplayThemeShots(t *testing.T) {
	if shotsDir() == "" {
		t.Skip("MPE_SHOTS is not set")
	}
	for _, theme := range themeKeys {
		shoot(t, "gameplay-theme-"+theme, sizeFull, "lora", func(s *State) {
			s.settings.Theme = theme
			s.applySettings()
			s.page = pageGameplay
			s.file.play.Compass.EnemyHost = 45
			s.file.play.Colosseum = gameplay.On
		})
	}
}
