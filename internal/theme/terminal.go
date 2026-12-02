package theme

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/plugins/terminal"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
)

// ANSI is the 16 colors programs print in, in a terminal: black, red,
// green, yellow, blue, magenta, cyan and white, then their bright kinds.
type ANSI [16]ui.Color

// Sizes of the terminal, output log, and recent project lists.
const (
	TerminalPadX        float32 = 24
	TerminalPadY        float32 = 9
	TerminalMinContrast float32 = 4.5
	TermNameMax         float32 = 140
	TermRenameWidth     float32 = 120
	OutputTimeWidth     float32 = 64
	OutputRowHeight     float32 = 20
	OutputChannelWidth  float32 = 104
	RecentRowHeight     float32 = 28
	RecentListMax       int     = 8
	ProjectPickerWidth  float32 = 360
	ProjectListMax      float32 = 280
)

// Terminal returns the terminal's colors in p: its text on the base of the
// panels, the caret in the foreground, the selection in the select tint laid
// over the base, and the palette of the appearance.
func Terminal(p *Palette) *terminal.Theme {
	return &terminal.Theme{
		Foreground: p.Text,
		Background: p.Base,
		Cursor:     p.Text,
		CursorText: p.Base,
		Selection:  p.Select.Over(p.Base),
		Palette:    [16]ui.Color(p.ANSI),
	}
}
