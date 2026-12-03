package app

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/locales"
)

func dragEditorItem(tt *ui.Tester, source ui.Rect, x, y float32) {
	sx, sy := source.X+source.W/3, source.Y+source.H/2
	tt.Press(sx, sy)
	tt.Move(sx+8, sy)
	tt.Move(x, y)
	tt.Release(x, y)
}

func TestEditorGroupPointerInteractions(t *testing.T) {
	w := newTestWorkbench(t, "")
	root := attachTestWorkspace(t, w, map[string]string{
		"a.txt": "a", "b.txt": "b", "from-tree.txt": "tree",
	})
	w.leftOpen = true
	a := w.openFile(filepath.Join(root, "a.txt"), false)
	b := w.openFile(filepath.Join(root, "b.txt"), false)
	w.activate(a.id, true)
	tt := ui.NewTester(w.View, 1200, 720)
	button := func() ui.Rect {
		t.Helper()
		var buttons []ui.Rect
		for _, item := range tt.AccessAll() {
			if item.Role == ui.RoleButton && (item.Name == splitLabelSplitRight() || item.Name == locales.ActionSplitDown()) {
				buttons = append(buttons, item.Bounds)
			}
			if item.Role == ui.RoleButton && item.Name == locales.ActionMore() {
				t.Fatal("editor toolbar still has a More button")
			}
		}
		if len(buttons) != 1 {
			t.Fatalf("split buttons = %v", buttons)
		}
		return buttons[0]
	}
	tab := func(name string) ui.Rect {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTab, name)
		if !ok {
			t.Fatalf("missing tab %q", name)
		}
		return item.Bounds
	}
	rect := button()
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	peer := w.activeTab()
	if len(w.groups) != 2 || peer.st.Buffer != a.st.Buffer {
		t.Fatal("click did not split right")
	}
	rect = button()
	if rect.X < peer.editorBounds.X || peer.editorBounds.X <= a.editorBounds.X {
		t.Fatal("split button must be on the far right")
	}
	tt.ClickAtWith(ui.Alt, rect.X+rect.W/2, rect.Y+rect.H/2)
	bottom := w.activeTab()
	if len(w.groups) != 3 || !w.layout.second.stacked || bottom.editorBounds.Y <= peer.editorBounds.Y {
		t.Fatalf("Alt+click did not split down: top=%v bottom=%v", peer.editorBounds, bottom.editorBounds)
	}
	button()
	b.st.Buffer.Set("unsaved")
	target := bottom.editorBounds
	dragEditorItem(tt, tab("b.txt"), target.X+target.W/2, target.Y+target.H/2)
	if b.group != bottom.group || w.activeTab() != b || b.st.Buffer.String() != "unsaved" {
		t.Fatal("dropping the tab in the lower group lost its target, focus or edits")
	}
	target = a.editorBounds
	dragEditorItem(tt, tab("b.txt"), target.X+target.W/2, target.Y+target.H/2)
	if b.group != a.group || w.activeTab() != b {
		t.Fatal("could not drag the tab back")
	}
	// Drop from the actual explorer onto the upper edge of an existing editor.
	treeRow, ok := tt.Find("from-tree.txt")
	if !ok {
		t.Fatal("missing explorer row")
	}
	target = peer.editorBounds
	dragEditorItem(tt, treeRow, target.X+target.W/2, target.Y+3)
	file := w.activeTab()
	if len(w.groups) != 4 || file.name() != "from-tree.txt" || file.preview || file.editorBounds.Y >= peer.editorBounds.Y {
		t.Fatalf("explorer edge drop opened %q in group %d, layout=%v, file=%v peer=%v", file.name(), file.group, w.layout.ordered(nil), file.editorBounds, peer.editorBounds)
	}
	if !slices.Equal(w.layout.ordered(nil), []int{a.group, file.group, peer.group, bottom.group}) {
		t.Fatal("edge drop changed the order of unrelated groups")
	}
	// Drop a second copy from the explorer onto the bottom tab strip.
	treeRow, _ = tt.Find("from-tree.txt")
	target = bottom.editorBounds
	var strip ui.Rect
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTabList && item.Bounds.Y > target.Y-100 && item.Bounds.Y < target.Y && item.Bounds.X == target.X {
			strip = item.Bounds
		}
	}
	if strip.W == 0 {
		t.Fatal("missing bottom tab strip")
	}
	dragEditorItem(tt, treeRow, strip.X+strip.W-12, strip.Y+strip.H/2)
	opened := w.activeTab()
	if opened.group != bottom.group || opened == file || opened.st.Buffer != file.st.Buffer {
		t.Fatal("explorer tab-strip drop must open a shared view in the targeted group")
	}
	// Release over the left half of b's tab to place the incoming tab before it.
	var incoming ui.Rect
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTab && item.Name == file.name() && item.Bounds.Y > peer.editorBounds.Y {
			incoming = item.Bounds
		}
	}
	dstTab := tab("b.txt")
	dragEditorItem(tt, incoming, dstTab.X+4, dstTab.Y+dstTab.H/2)
	ids := w.groupTabIDs(b.group)
	if i := slices.Index(ids, opened.id); i < 0 || i+1 >= len(ids) || ids[i+1] != b.id {
		t.Fatalf("tab insertion indicator and order disagree: %v", ids)
	}
	target = b.editorBounds
	// Escape cancels an in-progress split without moving the tab or creating a group.
	src := tab("b.txt")
	tt.Press(src.X+12, src.Y+src.H/2)
	tt.Move(target.X+3, target.Y+target.H/2)
	tt.KeyDown(ui.KeyEscape)
	tt.KeyUp(ui.KeyEscape)
	tt.Release(target.X+3, target.Y+target.H/2)
	if len(w.groups) != 4 || b.group != a.group {
		t.Fatal("Escape committed an editor drop")
	}
}

func TestDragSoleTabToEdgeAndResize(t *testing.T) {
	w := newTestWorkbench(t, "")
	w.newUntitled(0)
	original := w.activeTab()
	original.st.Buffer.Set("draft")
	tt := ui.NewTester(w.View, 900, 600)
	tab, _ := tt.AccessByRole(ui.RoleTab, "Untitled")
	body := original.editorBounds
	dragEditorItem(tt, tab.Bounds, body.X+2, body.Y+body.H/2)
	peer := w.activeTab()
	if peer == original || peer.st.Buffer != original.st.Buffer || peer.editorBounds.X >= original.editorBounds.X {
		t.Fatal("dragging a sole draft to the left edge must create a shared view there")
	}
	divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("split has no divider")
	}
	x, y := divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
	before := peer.editorBounds.W
	tt.Press(x, y)
	tt.Move(x+85, y)
	tt.Release(x+85, y)
	if peer.editorBounds.W < before+60 {
		t.Fatal("dragging the divider did not resize the editors")
	}
	// Closing the primary view promotes the remaining dirty view to the full editor.
	w.closeTabs([]int{original.id})
	tt.Frame()
	if w.isSplit() || w.activeTab() != peer || peer.st.Buffer.String() != "draft" || peer.editorBounds.W < body.W-1 {
		t.Fatal("closing an empty group lost the layout or the remaining draft")
	}
}
