package app

import (
	"path/filepath"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/lsp"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestEditorHeaderNavigation(t *testing.T) {
	w := newTestWorkbench(t, "")
	w.set.LSPEnabled = false
	root := attachTestWorkspace(t, w, map[string]string{
		"cmd/build/main_windows.go": "package main",
		"cmd/build/version.txt":     "1",
		"notes.txt":                 "notes",
	})
	dir := filepath.Join(root, "cmd", "build")
	entries, err := w.ws.List(dir)
	if err != nil {
		t.Fatal(err)
	}
	w.tree.setEntries(dir, entries)
	w.openFile(filepath.Join(root, "notes.txt"), false)
	active := w.openFile(filepath.Join(dir, "main_windows.go"), true)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
			w.tabBarFor(c, theme.Current(), 0)
			w.pathBarFor(c, theme.Current(), 0)
		})
	}, 800, 400)
	tt.Move(700, 300)
	rect := func(role ui.Role, name string) ui.Rect {
		t.Helper()
		info, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %q (role %v) in %v", name, role, tt.Texts())
		}
		return info.Bounds
	}
	countClose := func() int {
		count := 0
		for _, item := range tt.AccessAll() {
			if item.Role == ui.RoleButton && item.Name == locales.ActionCloseTab() {
				count++
			}
		}
		return count
	}
	first := rect(ui.RoleTab, "notes.txt")
	tab := rect(ui.RoleTab, "main_windows.go")
	cmd := rect(ui.RoleMenuButton, "cmd")
	build := rect(ui.RoleMenuButton, "build")
	file := rect(ui.RoleMenuButton, "main_windows.go")
	if first.X != 0 || tab.H != theme.TabBarHeight || cmd.Y != tab.Y+tab.H || cmd.H != theme.PathBarHeight ||
		build.X <= cmd.X || file.X <= build.X || tt.HasText(filepath.Base(root)) || !tt.HasText("…") {
		t.Fatalf("unexpected header geometry: first %v, tab %v, path %v %v %v; %v", first, tab, cmd, build, file, tt.Texts())
	}
	if n := countClose(); n != 1 {
		t.Fatalf("got %d idle close buttons", n)
	}
	frame := tt.Image()
	for _, sample := range []struct {
		x, y int
		want ui.Color
	}{
		{int(tab.X + tab.W/2), 3, theme.Current().Base},
		{int(tab.X + tab.W/2), int(tab.H) - 1, theme.Current().TabIndicator},
		{600, 8, theme.Current().Elev},
		{600, int(cmd.Y) + 3, theme.Current().Base},
	} {
		got := frame.RGBAAt(sample.x, sample.y)
		if ui.RGB(got.R, got.G, got.B) != sample.want {
			t.Errorf("at (%d,%d) got %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	if n := countClose(); n != 2 {
		t.Fatalf("got %d close buttons on hover", n)
	}
	tt.Move(700, 300)
	active.st.Buffer.Edit(textEdit("package main", "package new"))
	tt.Frame()
	if n := countClose(); n != 0 {
		t.Fatalf("dirty tab should show its dot, found %d close buttons", n)
	}
	tt.ClickAt(build.X+build.W/2, build.Y+build.H/2)
	if w.crumbDirectory == nil {
		t.Fatal("folder click did not open a picker")
	}
	if err := tt.Click("version.txt"); err != nil {
		t.Fatal(err)
	}
	if w.activeTab().path != filepath.Join(dir, "version.txt") || w.crumbDirectory != nil || !active.dirty() {
		t.Fatal("choosing a sibling must open it and preserve the edited tab")
	}
}

func TestSymbolTrailAtCaret(t *testing.T) {
	outline := &tabOutline{loaded: true, caret: -1, items: []lsp.DocumentSymbol{
		{Name: "outer", Range: lsp.Range{Start: 0, End: 20}, Children: []lsp.DocumentSymbol{
			{Name: "inner", Range: lsp.Range{Start: 4, End: 10}},
		}},
	}}
	for _, tc := range []struct{ offset, depth int }{{4, 2}, {4, 2}, {10, 1}, {20, 0}, {0, 1}} {
		if got := len(outline.at(tc.offset)); got != tc.depth {
			t.Errorf("offset %d: got depth %d, want %d", tc.offset, got, tc.depth)
		}
	}
}
