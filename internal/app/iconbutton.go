package app

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// ButtonSize is the size of an IconButton.
type ButtonSize int

// Button sizes.
const (
	// Small is the toolbars' 24 DIPs.
	Small ButtonSize = iota
	// Regular is the title bar's 26 DIPs.
	Regular
	// Compact fits within tabs and menu search fields.
	Compact
)

// IconButton is a button showing only an icon. Every button of only an icon
// is one.
type IconButton struct {
	Icon *ui.SVG
	// Label names the button: its tooltip, with Keys, and its name for
	// assistive technology. It is required.
	Label string
	// Keys is the shortcut of the button's action, shown in its tooltip.
	Keys Shortcut
	// Description tells assistive technology more, as what Badge counts.
	Description string
	// On lights the icon in the accent, without a background.
	On bool
	// Disabled dims the button, which takes no clicks.
	Disabled bool
	// Danger colors a destructive action.
	Danger bool
	// Quiet starts the icon fainter, for secondary controls.
	Quiet bool
	Size  ButtonSize
	// Badge is a count shown over the button's top corner, "" for none.
	Badge string
	// Tint, when set, draws the icon in it, for buttons on a colored bar.
	Tint ui.Color
}

// Build creates the button; give it a key with c.Key and an action with
// OnClick.
func (b IconButton) Build(c *ui.Context) ui.Element {
	if b.Label == "" {
		panic("app: IconButton needs a Label")
	}
	p := theme.Current()
	side, iconSize := theme.IconButtonSmall, theme.IconSize
	switch b.Size {
	case Regular:
		side = theme.IconButtonRegular
	case Compact:
		side, iconSize = theme.TabCloseSize, theme.IconSmall
	}
	e := ui.ButtonBase(c).Size(side, side).Radius(theme.RadiusS).Shrink(0).Label(b.Label)
	tip := b.Label
	if !b.Keys.IsZero() {
		tip = locales.TooltipWithShortcut(b.Label, b.Keys.Text)
		if b.Keys.Single {
			e.KeyShortcuts(b.Keys.Mods, b.Keys.Key)
		}
	}
	e.Tooltip(tip)
	if b.Description != "" {
		e.Description(b.Description)
	}
	e.Disabled(b.Disabled)
	if !b.Disabled {
		e.Cursor(ui.CursorPointer)
	} else {
		e.Cursor(ui.CursorDefault)
	}

	idle, hot := p.Text2, p.Text
	if b.Quiet {
		idle, hot = p.Text3, p.Text2
	}
	if b.Danger {
		idle, hot = p.Deleted, p.Deleted
	}
	color := idle
	if !b.Disabled && (e.Hovered() || e.Pressed()) {
		hover := p.Hover
		e.Background(hover)
		color = hot
	}
	if b.On {
		color = p.AccentText
	}
	if b.Tint.A != 0 {
		color = b.Tint
	}
	e.Children(func() {
		ui.Icon(c, b.Icon).FontSize(iconSize).TextColor(color)
		if b.Badge != "" {
			badge(c, p, b.Badge, b.Description)
		}
	})
	return e
}

// badge draws a count over the top corner of the element being built, in
// the accent, ringed in the chrome it sits on.
func badge(c *ui.Context, p *theme.Palette, text, description string) {
	ui.Row(c).Absolute().Top(-theme.Space1).Right(-theme.Space3).
		MinWidth(theme.BadgeHeight).Height(theme.BadgeHeight).Padding(0, theme.Space3).Justify(ui.Center).
		Radius(theme.RadiusFull).Background(p.Accent).Shadow(0, 0, 0, theme.BadgeRing, p.Chrome).
		Label(description).PassThrough().Children(func() {
		ui.Text(c, text).FontSize(theme.FontBadge).FontWeight(theme.WeightBold).TextColor(p.OnAccent).SingleLine()
	})
}
