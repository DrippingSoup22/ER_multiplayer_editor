package ui

import (
	_ "embed"
	"fmt"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"
)

// Two faces, one of them chosen: Lora carries the whole window by default and
// Cinzel is the inscriptional alternative, offered in Settings and applied
// everywhere at once. Both are Google Fonts under the SIL Open Font License
// (the licences are beside the files). The collection is additive to Gio's
// system-font lookup, so the glyphs neither face covers, such as the Japanese
// field names in the technical notes, still resolve.
//
// text.Shaper treats the FIRST face as the fallback for an empty typeface, so
// th.Face is always set from typefaceFor, which never returns "", and nothing
// else pins a typeface.

//go:embed fonts/Lora.ttf
var loraTTF []byte

//go:embed fonts/Cinzel.ttf
var cinzelTTF []byte

const (
	bodyFace    font.Typeface = "Lora"
	displayFace font.Typeface = "Cinzel"
)

// fontCollection parses the embedded faces. It panics on a bad parse: the files
// are in the binary, so a failure means the build is broken.
func fontCollection() []font.FontFace {
	var faces []font.FontFace
	for _, ttf := range [][]byte{loraTTF, cinzelTTF} {
		face, err := opentype.Parse(ttf)
		if err != nil {
			panic(fmt.Errorf("parse embedded font: %w", err))
		}
		faces = append(faces, font.FontFace{Font: face.Font(), Face: face})
	}
	return faces
}

// The fonts Settings offers: the stored values and the names shown.
var (
	fontKeys  = []string{"lora", "cinzel"}
	fontNames = []string{"Lora", "Cinzel"}
)

// typefaceFor resolves a stored font to the face th.Face is set to; anything
// unknown is Lora.
func typefaceFor(setting string) font.Typeface {
	if setting == "cinzel" {
		return displayFace
	}
	return bodyFace
}

// newShaper is the text shaper over both faces.
func newShaper() *text.Shaper { return text.NewShaper(text.WithCollection(fontCollection())) }
