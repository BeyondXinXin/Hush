package app

import (
	"strconv"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// Pill is a segment of Pills: its text, and a count after it unless 0.
type Pill struct {
	Text  string
	Count int
}

// Pills creates text segments choosing *selected among items in settings.
// A click chooses one, as do the arrow
// keys while it has the focus. label names the group for assistive
// technology. Give it a key with c.Key.
func Pills(c *ui.Context, label string, selected *int, items []Pill) ui.Element {
	p := theme.Current()
	parts := ui.SegmentedBase(c, selected, len(items))
	parts.Track.Label(label).Gap(theme.Space2).Padding(theme.Space2).
		Radius(theme.RadiusM).Background(p.Chrome).Border(theme.Hairline, p.Line)
	parts.Track.Children(func() {
		for i, it := range items {
			seg := parts.Segment(i).Height(theme.PillHeight).Padding(0, theme.Space10).Gap(theme.Space5).
				Radius(theme.RadiusS).Cursor(ui.CursorPointer).Label(it.Text)
			on := i == *selected
			color := p.Text2
			if seg.Hovered() || seg.Pressed() {
				seg.Background(p.Hover)
			}
			if on {
				seg.Background(p.Select)
				color = p.AccentText
			}
			if it.Count > 0 {
				seg.Description(locales.ProblemCount(it.Count))
			}
			seg.Children(func() {
				t := ui.Text(c, it.Text).FontSize(theme.FontSmall).TextColor(color).SingleLine()
				if on {
					t.FontWeight(theme.WeightSemibold)
				}
				if it.Count > 0 {
					ui.Text(c, strconv.Itoa(it.Count)).FontSize(theme.FontCount).
						FontWeight(theme.WeightSemibold).TextColor(p.Deleted).SingleLine()
				}
			})
		}
	})
	return parts.Track
}
