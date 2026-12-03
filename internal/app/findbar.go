package app

import (
	"unicode/utf8"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

// Dimensions of VS Code's find widget, in logical pixels.
const findWidth float32 = 419

func renderFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	p := theme.Current()
	available := max(0, f.EditorWidth()-28)
	wanted := ui.Local(bar, "width", func() float32 { return findWidth })
	width := min(*wanted, available)
	showCount := available > findWidth
	showOptions := available > findWidth-69-50
	if !showOptions {
		width = min(width, 170)
	} else if available <= findWidth-69 {
		width = min(width, 257)
	}
	count, _ := f.Matches()
	status := f.Status()
	statusWidth := float32(0)
	if showCount {
		textWidth, _ := c.MeasureText(0, ui.Span{Text: status, Size: 12})
		statusWidth = max(69, textWidth+6)
	}
	const actionWidth = 22
	// Leave room for both borders, right padding, scope and close.
	fieldWidth := width - 6 - 2*actionWidth - statusWidth
	if f.CanReplace() {
		fieldWidth -= 21 // disclosure and its gap
	}
	if showOptions {
		fieldWidth -= 2 * actionWidth
	}
	// The two fields share a left and right edge even as the counter grows.
	field := func(value *string, label string, bind func(ui.Element) ui.Element, options bool) {
		box := ui.Row(c.Key(label+"框")).Width(max(0, fieldWidth)).MinWidth(0).Height(25).AlignItems(ui.Center).
			Padding(0, 2, 0, 4).Radius(4).Background(ui.Hex("#1d1f23")).Border(1, ui.Transparent)
		box.Children(func() {
			in := bind(ui.TextInputBase(c.Key(label), value).Grow(1).MinWidth(0).Height(23).
				FontSize(13).TextColor(p.Text).CaretColor(p.Text).Label(label).Placeholder(label).FocusRing(false))
			if in.Shortcut(ui.Ctrl, ui.KeyA) {
				in.SetTextSelection(0, utf8.RuneCountInString(*value))
			}
			if options && f.Err() != nil {
				box.BorderColor(p.Deleted).Tooltip(f.Err().Error())
			} else if in.Focused() {
				box.BorderColor(p.Line)
			}
			if options && showOptions {
				findOption(c, "Aa", "区分大小写", f.CaseSensitive())
				findOption(c, "ab", "全字匹配", f.WholeWord())
				findOption(c, ".*", "使用正则表达式", f.Regexp())
			}
		})
	}
	button := func(icon *ui.SVG, label string, disabled bool) ui.Element {
		return IconButton{Icon: icon, Label: label, Disabled: disabled}.Build(c.Key(label)).
			Size(actionWidth, actionWidth).KeepFocus()
	}
	bar.OnShortcut(0, ui.KeyEscape, f.Close)
	bar.Row().Width(width).Top(4).Right(14).Margin(0).AlignItems(ui.Stretch).
		Padding(3, 4, 4, 0).Gap(3).Background(p.Elev).Border(1, p.Line).Radius(theme.RadiusL).
		Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, 0.36)).Children(func() {
		if f.CanReplace() {
			chevron := icons.ChevronRight
			if f.Replacing() {
				chevron = icons.ChevronDown
			}
			height := float32(25)
			if f.Replacing() {
				height += 28
			}
			button(chevron, "切换替换", false).Size(18, height).
				OnClick(func() { f.SetReplacing(!f.Replacing()) })
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).Height(25).AlignItems(ui.Center).Children(func() {
				field(f.Query(), "查找", f.QueryInput, true)
				if showCount {
					color := p.Text
					if count == 0 && *f.Query() != "" {
						color = p.Deleted
					}
					ui.Text(c, status).Width(statusWidth).SingleLine().TextAlign(ui.Center).
						FontSize(12).TextColor(color).Role(ui.RoleStatus)
				}
				if showOptions {
					button(icons.ArrowUp, "上一个匹配项", count == 0).OnClick(f.Previous)
					button(icons.ArrowDown, "下一个匹配项", count == 0).OnClick(f.Next)
				}
				scope := button(icons.FindSelection, "在选定内容中查找", false)
				if *f.InSelection() {
					scope.Background(p.Accent)
				}
				scope.OnClick(func() { *f.InSelection() = !*f.InSelection() })
				ui.Spacer(c)
				button(icons.Close, "关闭", false).OnClick(f.Close)
			})
			if f.Replacing() {
				ui.Row(c).Height(25).AlignItems(ui.Center).Children(func() {
					field(f.Replacement(), "替换", f.ReplacementInput, false)
					if showOptions {
						button(icons.Replace, "替换当前匹配项", count == 0).OnClick(f.Replace)
						button(icons.ReplaceAll, "全部替换", count == 0).OnClick(f.ReplaceAll)
					}
				})
			}
		})
		if showCount {
			grip := ui.Box(c.Key("find-resize")).Absolute().Left(0).Top(0).Bottom(0).Width(4).Cursor(ui.CursorResizeEW)
			if dx, _, held := grip.Dragged(); held && dx != 0 {
				*wanted = min(available, max(findWidth, width-dx))
				c.Invalidate()
			}
			if grip.DoubleClicked() {
				*wanted = findWidth
			}
		}
	})
}

func findOption(c *ui.Context, glyph, label string, on *bool) {
	p := theme.Current()
	b := ui.ToggleBase(c.Key(label), on).Size(20, 20).Center().Shrink(0).KeepFocus().
		Radius(4).Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	if *on {
		b.Background(p.Accent)
	} else if b.Hovered() {
		b.Background(p.Hover)
	}
	b.Children(func() {
		text := ui.Text(c, glyph).SingleLine().FontSize(12).TextColor(p.Text)
		if glyph == "ab" {
			text.Underline()
		}
	})
}
