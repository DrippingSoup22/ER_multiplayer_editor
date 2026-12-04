// Command ermultiplayereditor is the editor's desktop window.
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/ui"
)

func main() {
	go func() {
		w := new(app.Window)
		state := ui.New(w)
		// A window, or full screen if Settings says so (the default). Esc asks
		// to close it: a full screen window has no title bar.
		w.Option(state.WindowOptions()...)
		if path := os.Getenv("ER_EDITOR_SAVE"); path != "" {
			state.Load(path)
		}
		asked := false
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					log.Fatal(e.Err)
				}
				os.Exit(0)
			case app.FrameEvent:
				if !asked { // see EnsureFullScreen
					asked = true
					state.EnsureFullScreen()
				}
				gtx := app.NewContext(&ops, e)
				state.Layout(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
