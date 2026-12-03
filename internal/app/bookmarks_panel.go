package app

import (
	"cmp"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/fileicons"
	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

type bookmarkRow struct {
	path, key, label string
	lineBookmark
}

type bookmarkList struct {
	root     string
	revision uint64
	rows     []bookmarkRow
	list     ui.ListState
}

func (w *Workbench) folderBookmarks() []bookmarkRow {
	root := w.bookmarkRoot()
	s, v := w.opts.bookmarks, &w.bookmarkList
	if v.root == root && v.revision == s.revision {
		return v.rows
	}
	if v.root != root {
		v.list = ui.ListState{}
	}
	v.root, v.revision = root, s.revision
	v.rows = v.rows[:0]
	for key, f := range s.files {
		rel, ok := bookmarkRelative(root, f.Path)
		if !ok {
			continue
		}
		for _, m := range f.Marks {
			v.rows = append(v.rows, bookmarkRow{f.Path, key, filepath.ToSlash(rel) + ":" + strconv.Itoa(m.Line+1), m})
		}
	}
	slices.SortFunc(v.rows, func(a, b bookmarkRow) int {
		return cmp.Or(strings.Compare(a.key, b.key), cmp.Compare(a.Line, b.Line))
	})
	return v.rows
}

func (w *Workbench) nextBookmark() {
	w.syncBookmarks()
	rows := w.folderBookmarks()
	if len(rows) == 0 {
		w.toast("当前文件夹没有书签")
		return
	}
	i := 0
	if t := w.activeTab(); t != nil && t.st != nil && t.path != "" {
		key, line := bookmarkKey(t.path), t.st.CursorPos().Line
		i, _ = slices.BinarySearchFunc(rows, line+1, func(r bookmarkRow, target int) int {
			return cmp.Or(strings.Compare(r.key, key), cmp.Compare(r.Line, target))
		})
	}
	w.jumpBookmark(rows[i%len(rows)])
}

func (w *Workbench) jumpBookmark(r bookmarkRow) {
	t := w.tabForPath(r.path)
	switch {
	case t != nil:
		w.activate(t.id, true)
	case w.ws != nil:
		t = w.openFile(r.path, true)
	default:
		if !w.ensureStandaloneDrafts(func() { w.jumpBookmark(r) }, nil) {
			return
		}
		t = w.openDocument(r.path, true, w.activeGroup, standaloneDocument)
	}
	if t == nil {
		return
	}
	pos := editor.Pos{Line: r.Line}
	t.goLen, t.hasScroll = 0, false
	if t.st != nil && t.kind == kindText {
		if t.mdMode == mdModePreview {
			t.mdMode = mdModeEdit
		}
		t.st.GoTo(pos)
	} else {
		t.goTo = &pos
	}
	w.bottomMax = false
	w.focusGroupPending = t.group + 1
}

func (w *Workbench) bookmarksPanel(c *ui.Context, p *theme.Palette) {
	rows := w.folderBookmarks()
	if len(rows) == 0 {
		msg := "当前文件夹没有书签"
		if err := w.opts.bookmarks.loadErr; err != nil {
			msg = "读取书签失败：" + err.Error()
		}
		ui.Text(c, msg).Padding(theme.Space12).FontSize(theme.FontSmall).TextColor(p.Text2)
		return
	}
	list := &w.bookmarkList.list
	selected := keyboardRows(list)
	list.Key = func(i int) any { return rows[i].label }
	list.Label = func(i int) string { return rows[i].label }
	listTheme(c, p).Children(func() {
		ui.List(c.Key("bookmarks-list"), list, len(rows)).Grow(1).MinHeight(0).
			Padding(0, theme.ScrollbarGutter, theme.Space6, theme.Space6).Label("文件夹书签").OnSubmit(func() {
			if *selected >= 0 && *selected < len(rows) {
				w.jumpBookmark(rows[*selected])
			}
		}).Rows(func(row ui.ListRow) {
			item := rows[row.Index]
			c := row.Context
			r := ui.Row(c).Height(theme.SearchFileRow).Gap(theme.Space6).Padding(0, theme.Space6).
				Radius(theme.RadiusM).Cursor(ui.CursorPointer).Tooltip(item.label)
			if row.Selected() {
				r.Background(p.Select)
			} else if row.Hovered() {
				r.Background(p.Hover)
			}
			r.Children(func() {
				ui.Image(c, fileicons.Lookup(item.path, false, false)).Size(theme.FileIconSize, theme.FileIconSize).Shrink(0)
				ui.Text(c, item.label).FontSize(theme.FontUI).TextColor(p.Text).MinWidth(0).MaxWidth(theme.TabTitleMax).SingleLine()
				ui.Text(c, item.Text).FontSize(theme.FontSmall).TextColor(p.Text3).Grow(1).MinWidth(0).SingleLine()
				if row.Hovered() {
					IconButton{Icon: icons.Close, Label: "移除书签"}.Build(c.Key("remove")).OnClick(func() { w.removeBookmark(item.path, item.Line) })
				}
			})
			if r.RowClicked() {
				w.jumpBookmark(item)
			}
		})
	})
}
