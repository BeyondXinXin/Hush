package app

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

func TestFileTreeSelectionFollowsEditor(t *testing.T) {
	w := newTestWorkbench(t, "windows")
	root := attachTestWorkspace(t, w, map[string]string{".gitignore": "", "src/Main.go": ""})
	first := makeEditorTab(1, filepath.Join(root, ".gitignore"), "")
	second := makeEditorTab(2, filepath.Join(root, "SRC", "main.go"), "")
	second.group = 1
	w.tabs = []*docTab{first, second}
	w.groups[1] = &tabGroupUI{active: second.id}
	w.activate(first.id, false)
	// Deliver the subfolder listing explicitly to simulate a slow directory.
	dir := filepath.Join(root, "src")
	w.tree.loading[dir] = true
	p := theme.Current()
	const width = 280
	view := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() { w.leftPanel(c, p, width) })
	}, width, 220)
	checkRow := func(path string, selected bool) {
		t.Helper()
		r, ok := view.Find(filepath.Base(path))
		if !ok {
			t.Fatalf("row %s missing", path)
		}
		if got := w.selectedPath() == path; got != selected {
			t.Fatalf("selected path = %q, expected %q selected=%t", w.selectedPath(), path, selected)
		}
		bg := p.Elev
		if selected {
			bg = p.TreeSelection
		}
		want := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
		for _, x := range []int{5, width - 10} {
			if got := view.Image().RGBAAt(x, int(r.Y+r.H/2)); got != want {
				t.Fatalf("%s at x=%d: color %v, want %v", path, x, got, want)
			}
		}
	}
	checkRow(first.path, true)
	w.setActiveGroup(1)
	view.Frame()
	if !w.tree.state.Open.Has(dir) {
		t.Fatal("switching panes did not open the file's directory")
	}
	entries, err := w.ws.List(dir)
	if err != nil {
		t.Fatal(err)
	}
	delete(w.tree.loading, dir)
	w.tree.setEntries(dir, entries)
	view.Frame()
	checkRow(filepath.Join(dir, "Main.go"), true)
	checkRow(first.path, false)
	w.activate(first.id, false)
	view.Frame()
	view.SetWindowActive(false)
	checkRow(first.path, true)
	view.SetWindowActive(true)
	if err := view.Click("src"); err != nil {
		t.Fatal(err)
	}
	view.Move(0, 210)
	view.Frame()
	checkRow(dir, true)
	if w.tree.state.Open.Has(dir) {
		t.Fatal("the active tab reopened a manually collapsed directory")
	}
	if err := view.Click(".gitignore"); err != nil {
		t.Fatal(err)
	}
	view.Move(0, 210)
	checkRow(first.path, true)
}
