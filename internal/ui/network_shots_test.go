package ui

import (
	"fmt"
	"testing"

	"gioui.org/io/key"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/netparam"
)

// TestNetworkShots renders the Network page's states at the three sizes in
// both fonts, when MPE_SHOTS names a folder.
func TestNetworkShots(t *testing.T) {
	states := []struct {
		name  string
		setup func(*State)
	}{
		{"network-intro", nil},
		{"network-error", func(s *State) {
			s.file.net["reloadSignCellCount"], s.file.net["reloadSignTotalCount"] = 20, 10
			s.network.selected = "reloadSignCellCount"
		}},
		{"network-changed", func(s *State) {
			s.file.net = netparam.Presets[netparam.Hunter][1].Apply(netparam.Hunter, s.file.net)
			s.file.net["maxBreakInTargetListCount"] = 12
		}},
		{"network-readonly", func(s *State) { s.busy = true }},
		{"network-hunter-selected", func(s *State) {
			hunter := netparam.FieldsOf(netparam.Hunter)
			s.network.selected = hunter[len(hunter)-1].Key
		}},
	}
	for _, font := range fontKeys {
		for _, dp := range allSizes {
			for _, c := range states {
				t.Run(fmt.Sprintf("%s-%d-%s", c.name, dp.X, font), func(t *testing.T) {
					shoot(t, c.name, dp, font, func(s *State) {
						s.page = pageNetwork
						if c.setup != nil {
							c.setup(s)
						}
					})
				})
			}
		}
	}
}

// TestNetworkTypedOutOfRangeShots renders a box holding a number past its
// range, which has to be focused to keep its text.
func TestNetworkTypedOutOfRangeShots(t *testing.T) {
	const field = "maxBreakInTargetListCount"
	for _, font := range fontKeys {
		for _, dp := range allSizes {
			t.Run(fmt.Sprintf("%d-%s", dp.X, font), func(t *testing.T) {
				if shotsDir() == "" {
					t.Skip("MPE_SHOTS is not set")
				}
				s := newState(t)
				s.settings.Font = font
				s.applySettings()
				s.page = pageNetwork
				s.network.selected = field
				r := newRig(s, dp)
				r.settle()
				ed := &s.network.fields[field].edit
				r.router.Source().Execute(key.FocusCmd{Tag: ed})
				r.settle()
				ed.SetText("500")
				r.settle()
				r.frame()
				ops, _ := r.frame()
				writeShot(t, "network-typed-out-of-range", dp, font, r.size, ops)
			})
		}
	}
}
