package app

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

func (w *Workbench) titleBar(c *ui.Context, p *theme.Palette) {
	bar := c.TitleBar()
	start := theme.Space6
	if bar.Left > 0 {
		start = bar.Left + theme.Space6
	}
	end := theme.Space10 + bar.Right
	ui.Row(c).Height(theme.TitleBarHeight).Shrink(0).Padding(0, end, 0, start).
		Background(p.Chrome).BorderWidth(0, 0, theme.Hairline, 0).BorderColor(p.Line).
		DragWindow().Children(func() {
		w.titleNavigation(c.Key("navigation"))
	})
}

// titleNavigation keeps the panel controls in the title bar at every window width.
func (w *Workbench) titleNavigation(c *ui.Context) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.Space4).Role(ui.RoleToolbar).Children(func() {
		ui.Image(c.Key("logo"), icons.Logo).Size(theme.TitleLogoSize, theme.TitleLogoSize).
			Shrink(0).Margin(0, theme.Space6, 0, 0).Label(locales.AppName())
		IconButton{
			Icon: icons.Files, Label: locales.ViewFiles(), Keys: w.shortcut("view.files"),
			Size: Regular, On: w.leftOpen && w.view == viewFiles,
		}.Build(c.Key("files")).OnClick(func() { w.pickView(viewFiles) })
		IconButton{
			Icon: icons.Search, Label: locales.ViewSearch(), Keys: w.shortcut("view.search"),
			Size: Regular, On: w.leftOpen && w.view == viewSearch,
		}.Build(c.Key("search")).OnClick(func() { w.pickView(viewSearch) })
		IconButton{
			Icon: icons.Bookmark, Label: "书签",
			Size: Regular, On: w.leftOpen && w.view == viewBookmarks,
		}.Build(c.Key("bookmarks")).OnClick(func() { w.pickView(viewBookmarks) })
		IconButton{
			Icon: icons.Terminal, Label: locales.NavigationConsole(), Keys: w.shortcut("terminal.toggle"),
			Size: Regular, On: w.bottomOpen && w.section == sectionTerminal,
		}.Build(c.Key("console")).OnClick(w.toggleTerminal)
		tab := w.activeTab()
		IconButton{
			Icon: icons.Settings, Label: locales.NavigationSettings(), Keys: w.shortcut("settings.open"),
			Size: Regular, On: tab != nil && tab.kind == kindSettings && !w.bottomMax,
		}.Build(c.Key("settings")).OnClick(w.openSettingsPage)
	})
}
