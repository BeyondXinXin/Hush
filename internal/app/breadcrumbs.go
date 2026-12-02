package app

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/BeyondXinXin/Hush/internal/fileicons"
	"github.com/BeyondXinXin/Hush/internal/fsutil"
	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/internal/workspace"
	"github.com/BeyondXinXin/Hush/locales"
)

// crumbPaths omits the open folder itself. Standalone files use their full path.
func crumbPaths(file, root string) []string {
	if file == "" {
		return nil
	}
	var paths []string
	for path := filepath.Clean(file); root == "" || !fsutil.EqualPath(path, root); {
		paths = append(paths, path)
		parent := filepath.Dir(path)
		if parent == path || parent == "." {
			break
		}
		path = parent
	}
	slices.Reverse(paths)
	return paths
}

type breadcrumbPath struct {
	file, root string
	paths      []string
}

func (w *Workbench) pathBarFor(c *ui.Context, p *theme.Palette, gi int) {
	t := w.activeTabIn(gi)
	if t == nil || t.untitled != 0 {
		return
	}
	ui.ScrollHorizontal(c.Key("breadcrumbs")).Shrink(0).MinWidth(0).Height(theme.PathBarHeight).
		Scrollbars(false).AlignItems(ui.Center).Padding(0, theme.Space8, 0, theme.Space16).
		Background(p.Base).Role(ui.RoleNavigation).Label(locales.PathBar()).Children(func() {
		file := t.file()
		if file == "" {
			ui.Text(c, t.name()).FontSize(theme.FontBody).TextColor(p.BreadcrumbText).SingleLine()
			return
		}
		root := ""
		if w.ws != nil {
			root = w.ws.Root()
		}
		saved := &w.tabGroup[gi].breadcrumbs
		reveal := saved.file != file || saved.root != root
		if reveal {
			*saved = breadcrumbPath{file: file, root: root, paths: crumbPaths(file, root)}
		}
		paths := saved.paths
		if root != "" && len(paths) > 0 && !fsutil.EqualPath(filepath.Dir(paths[0]), root) {
			root = ""
		}
		for i, path := range paths {
			if i > 0 {
				crumbSeparator(c, p)
			}
			last := i == len(paths)-1
			label := filepath.Base(path)
			if filepath.Dir(path) == path {
				label = path
			}
			id := "crumb-" + strconv.Itoa(t.id) + "-" + path
			b := crumbButton(c.Key(id), p, label, path)
			b.Children(func() {
				if last {
					ui.Image(c, fileicons.Lookup(file, false, false)).Size(theme.FileIconSize, theme.FileIconSize).Shrink(0)
				}
				ui.Text(c, label).SingleLine()
			})
			if last && reveal {
				b.ScrollIntoView()
			}
			w.popupMenu(c, p, b, popupMenuOptions{
				ID: id, MaxHeight: theme.MenuMaxHeight,
				OnClose: func() { w.crumbDirectory = nil },
			}, func() []menuEntry {
				if w.crumbDirectory == nil || w.crumbDirectory.id != id {
					dir := path
					if last {
						dir = filepath.Dir(path)
					}
					w.loadCrumbDirectory(id, t, dir, root)
				}
				return w.crumbDirectory.entries
			})
		}
		w.symbolCrumbs(c, p, t)
	})
}

func crumbSeparator(c *ui.Context, p *theme.Palette) {
	ui.Icon(c, icons.ChevronRight).FontSize(theme.PathIconSize).TextColor(p.BreadcrumbText).Shrink(0)
}

func crumbButton(c *ui.Context, p *theme.Palette, label, tip string) ui.Element {
	b := ui.ButtonBase(c).Height(theme.PathBarHeight).Shrink(0).Padding(0, theme.Space2).Gap(theme.Space4).
		FontSize(theme.FontBody).TextColor(p.BreadcrumbText).Role(ui.RoleMenuButton).Label(label).Tooltip(tip).Cursor(ui.CursorPointer)
	if b.Hovered() || b.FocusWithin() {
		b.TextColor(p.TabText)
	}
	return b
}

// Only the open breadcrumb picker owns a directory listing.
type crumbDirectory struct {
	id      string
	entries []menuEntry
}

func (w *Workbench) loadCrumbDirectory(id string, t *docTab, dir, root string) {
	picker := &crumbDirectory{id: id, entries: []menuEntry{{Label: locales.BreadcrumbLoading(), Disabled: true}}}
	w.crumbDirectory = picker
	ws := w.ws
	if root != "" && w.tree.loaded(dir) && !w.tree.loading[dir] {
		picker.entries = w.crumbDirectoryEntries(id, t, dir, root, w.tree.entries[dir], nil)
		return
	}
	go func() {
		var files []workspace.Entry
		var err error
		if root != "" {
			files, err = ws.List(dir)
		} else {
			files, err = standaloneCrumbFiles(dir)
		}
		w.updateLive(func() {
			if w.crumbDirectory != picker || w.activeTabIn(t.group) != t || w.ws != ws {
				return
			}
			picker.entries = w.crumbDirectoryEntries(id, t, dir, root, files, err)
		})
	}()
}

func (w *Workbench) crumbDirectoryEntries(id string, t *docTab, dir, root string, files []workspace.Entry, err error) []menuEntry {
	browse := func(path string) {
		w.openAnchoredMenu(id, func() { w.crumbDirectory = nil })
		w.loadCrumbDirectory(id, t, path, root)
	}
	var entries []menuEntry
	if parent := filepath.Dir(dir); parent != dir && (root == "" || !fsutil.EqualPath(dir, root)) {
		entries = append(entries, menuEntry{Icon: icons.FolderOpen, Label: "..", Do: func() { browse(parent) }})
	}
	switch {
	case err != nil:
		entries = append(entries, menuEntry{Label: locales.ListFailed(err.Error()), Disabled: true})
	case len(files) == 0:
		entries = append(entries, menuEntry{Label: locales.FilesFolderEmpty(), Disabled: true})
	}
	for _, file := range files {
		entries = append(entries, menuEntry{
			Label: file.Name, Image: fileicons.Lookup(file.Path, file.IsDir, false), Checked: fsutil.EqualPath(file.Path, t.file()),
			Do: func() {
				w.setActiveGroup(t.group)
				switch {
				case file.Outside:
					w.openLinkedPath(file.Path)
				case file.IsDir:
					browse(file.Path)
				case root != "":
					w.openFile(file.Path, true)
				default:
					w.openExternalFile(file.Path, true)
				}
			},
		})
	}
	return entries
}

func standaloneCrumbFiles(dir string) ([]workspace.Entry, error) {
	names, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := make([]workspace.Entry, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name.Name())
		isDir := name.IsDir()
		if name.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(path); err == nil {
				isDir = info.IsDir()
			}
		}
		files = append(files, workspace.Entry{Name: name.Name(), Path: path, IsDir: isDir})
	}
	slices.SortFunc(files, workspace.CompareEntries)
	return files, nil
}
