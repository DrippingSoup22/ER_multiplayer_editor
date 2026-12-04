package ui

import (
	"bytes"
	"image/png"
	"sync"

	"gioui.org/op/paint"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/icons"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

var (
	iconMu    sync.Mutex
	iconCache = map[rewards.Key]*paint.ImageOp{} // nil: the item has no icon
)

// iconOp decodes an item's icon once.
func iconOp(item rewards.Key) *paint.ImageOp {
	iconMu.Lock()
	defer iconMu.Unlock()
	if op, ok := iconCache[item]; ok {
		return op
	}
	var op *paint.ImageOp
	if b, ok := icons.PNG(item); ok {
		if img, err := png.Decode(bytes.NewReader(b)); err == nil {
			o := paint.NewImageOp(img)
			op = &o
		}
	}
	iconCache[item] = op
	return op
}
