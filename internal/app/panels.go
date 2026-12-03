package app

import (
	"strconv"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// leftPanel is the left panel, width wide: a head with the view's title
// and actions, and the view.
func (w *Workbench) leftPanel(c *ui.Context, p *theme.Palette, width float32) {
	background := p.Base
	if w.view == viewFiles {
		background = p.Elev
	}
	ui.Column(c).Width(width).Shrink(0).MinHeight(0).AlignItems(ui.Stretch).Background(background).
		Role(ui.RoleComplementary).Children(func() {
		ui.Row(c).Height(theme.DockHeadHeight).Shrink(0).Padding(0, theme.Space8, 0, theme.Space10).Gap(theme.Space4).
			Children(func() {
				ui.Text(c, w.viewTitle()).FontSize(theme.FontBody).FontWeight(theme.WeightSemibold).
					TextColor(p.Text).Padding(0, 0, 0, theme.Space4).SingleLine()
				ui.Spacer(c)
				ui.Row(c).Children(func() { w.viewActions(c, p) })
			})
		switch w.view {
		case viewFiles:
			w.filesView(c, p)
		case viewSearch:
			w.searchView(c, p)
		case viewBookmarks:
			w.bookmarksPanel(c, p)
		}
	})
}

func (w *Workbench) viewTitle() string {
	switch w.view {
	case viewSearch:
		return locales.ViewSearch()
	case viewBookmarks:
		return "书签"
	}
	return locales.ViewFiles()
}

// viewActions are the buttons of the left panel's head, for its view.
func (w *Workbench) viewActions(c *ui.Context, p *theme.Palette) {
	type action struct {
		key   string
		icon  *ui.SVG
		label string
		keys  Shortcut
		do    func()
	}
	var actions []action
	switch w.view {
	case viewFiles:
		if w.ws == nil {
			return
		}
		actions = []action{
			{"files-new-file", icons.NewFile, locales.ActionNewFile(), w.shortcut("tree.newFile"), func() { w.startCreate(false) }},
			{"files-new-folder", icons.NewFolder, locales.ActionNewFolder(), Shortcut{}, func() { w.startCreate(true) }},
			{"files-collapse", icons.CollapseAll, locales.ActionCollapseAll(), Shortcut{}, w.collapseAll},
		}
	case viewSearch:
		actions = []action{
			{"search-refresh", icons.Refresh, locales.ActionRefresh(), Shortcut{}, w.runSearch},
			{"search-clear", icons.Clear, locales.ActionClearResults(), Shortcut{}, w.clearSearch},
		}
	}
	for _, a := range actions {
		b := IconButton{Icon: a.icon, Label: a.label, Keys: a.keys}.Build(c.Key(a.key))
		if a.do != nil {
			b.OnClick(a.do)
		}
	}
}

// emptyState fills the rest of a panel with what it shows once it has
// content.
func emptyState(c *ui.Context, p *theme.Palette, icon *ui.SVG, title, hint string) {
	ui.Column(c).Grow(1).MinHeight(0).Center().Gap(theme.Space6).Padding(theme.Space24).Children(func() {
		ui.Icon(c, icon).FontSize(theme.EmptyIconSize).TextColor(p.Text3).Margin(0, 0, theme.Space4, 0)
		ui.Text(c, title).FontSize(theme.FontBody).FontWeight(theme.WeightSemibold).TextColor(p.Text2).TextAlign(ui.Center)
		ui.Text(c, hint).FontSize(theme.FontSmall).TextColor(p.Text3).TextAlign(ui.Center)
	})
}

func keyboardRows(list *ui.ListState) *int {
	if list.Selected == nil {
		selected := -1
		list.Selected = &selected
	}
	return list.Selected
}

func listTheme(c *ui.Context, p *theme.Palette) ui.Element {
	return ui.Themed(c, theme.Tree(c.Theme(), p)).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
}

// center is the editor area: the editor group(s) (tab bar, path bar, editor)
// and the bottom panel under them.
func (w *Workbench) center(c *ui.Context, p *theme.Palette) {
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Background(p.Base).Role(ui.RoleMain).
		Children(func() {
			w.editorSplitArea(c, p)
			if w.bottomOpen {
				if w.bottomMax {
					w.bottomPanel(c, p, 0, true)
					return
				}
				_, height := c.Size()
				split := Splitter{
					Value: &w.bottomHeight, Min: theme.BottomPanelMin,
					Max: max(theme.BottomPanelMin, height-theme.TitleBarHeight-theme.StatusBarHeight-
						theme.TabBarHeight-theme.PathBarHeight-theme.BottomPanelEditorMin-theme.SplitterGrip),
					Reset: theme.BottomPanelHeight, Across: true, Reverse: true, Label: locales.ResizeBottomPanel(),
				}
				split.Build(c.Key("split-bottom"))
				w.bottomPanel(c, p, split.Size(), false)
			}
		})
}

// separator is a short upright hairline between groups of a bar.
func separator(c *ui.Context, p *theme.Palette) {
	ui.Box(c).Size(theme.Hairline, theme.SeparatorH).Margin(0, theme.Space4).Background(p.Line)
}

// bottomPanel is the bottom panel, height high (or filling the editor area
// when maximized): Terminal, Problems and Output.
func (w *Workbench) bottomPanel(c *ui.Context, p *theme.Palette, height float32, maximized bool) {
	panel := ui.Column(c).AlignItems(ui.Stretch).Background(p.Base).Role(ui.RoleRegion).
		Label(locales.PanelSections())
	if maximized {
		panel.Grow(1).MinHeight(0)
	} else {
		panel.Height(height).Shrink(0)
	}
	panel.Children(func() {
		ui.Row(c).Height(theme.PanelHeadHeight).Shrink(0).Padding(0, theme.Space2, 0, theme.Space4).
			Background(p.Elev).Radius(theme.RadiusM, theme.RadiusM, 0, 0).Children(func() {
			ui.ScrollHorizontal(c.Key("panel-tab-strip")).Shrink(1).MinWidth(0).Height(theme.PanelHeadHeight).
				AlignItems(ui.Center).Scrollbars(false).Children(func() {
				w.panelTabs(c, p)
			})
			ui.Spacer(c)
			if w.section != sectionProblems {
				ui.ScrollHorizontal(c.Key("panel-actions")).Shrink(1).MinWidth(0).Height(theme.PanelHeadHeight).
					AlignItems(ui.Center).Scrollbars(false).Children(func() {
					if w.section == sectionTerminal {
						w.terminalControls(c, p)
					} else {
						w.outputControls(c, p)
					}
				})
				separator(c, p)
			}
			ui.Row(c).Shrink(0).Children(func() {
				maxIcon, maxLabel := icons.Maximize, locales.ActionMaximizePanel()
				if maximized {
					maxIcon, maxLabel = icons.Restore, locales.ActionRestorePanel()
				}
				IconButton{Icon: maxIcon, Label: maxLabel}.Build(c.Key("panel-maximize")).
					OnClick(func() { w.bottomMax = !w.bottomMax })
				IconButton{Icon: icons.Close, Label: locales.ActionClosePanel(), Keys: w.shortcut("panel.bottom")}.
					Build(c.Key("panel-close")).OnClick(func() { w.bottomOpen, w.bottomMax = false, false })
			})
		})
		switch w.section {
		case sectionTerminal:
			w.terminalView(c, p)
		case sectionProblems:
			w.problemsView(c, p)
		case sectionOutput:
			w.outputView(c, p)
		}
	})
}

func (w *Workbench) panelTabs(c *ui.Context, p *theme.Palette) {
	labels := [...]string{
		sectionProblems: locales.PanelProblems(),
		sectionOutput:   locales.PanelOutput(),
		sectionTerminal: locales.PanelTerminal(),
	}
	tabs := ui.TabsBase(c.Key("panel-sections"), &w.section, len(labels))
	tabs.List.Label(locales.PanelSections()).Height(theme.PanelHeadHeight).Children(func() {
		for i, label := range labels {
			tab := tabs.Tab(i).Height(theme.PanelHeadHeight).AlignItems(ui.Center).Padding(0, theme.Space14).
				Gap(theme.Space4).Radius(theme.RadiusM, theme.RadiusM, 0, 0).Label(label).Cursor(ui.CursorPointer)
			color := p.BreadcrumbText
			switch {
			case w.section == i:
				tab.Background(p.Base)
				color = p.TabText
			case tab.Hovered():
				tab.Background(p.Hover)
				color = p.TabText
			}
			tab.Children(func() {
				if i+1 < len(labels) && i != w.section && i+1 != w.section {
					ui.Box(c).Absolute().Right(0).Top((theme.PanelHeadHeight-theme.SeparatorH)/2).
						Size(theme.Hairline, theme.SeparatorH).Background(p.Line.Alpha(0.5)).PassThrough()
				}
				ui.Text(c, label).FontSize(theme.FontBody).TextColor(color).SingleLine()
				if i == sectionProblems {
					if n := w.problemCount(); n > 0 {
						tab.Description(locales.ProblemCount(n))
						ui.Text(c, strconv.Itoa(n)).FontSize(theme.FontCount).TextColor(color).SingleLine()
					}
				}
			})
		}
	})
	if tabs.List.Changed() && w.section == sectionTerminal && len(w.term.sessions) > 0 {
		w.term.focus = true
	}
}
