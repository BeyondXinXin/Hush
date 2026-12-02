package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestDoubleClickEmptyTabStripCreatesFocusedDocument(t *testing.T) {
	w := newTestWorkbench(t, "")
	w.leftOpen = false
	tt := ui.NewTester(w.View, 900, 550)
	strip, ok := tt.AccessByRole(ui.RoleTabList, "")
	if !ok || tt.HasText(locales.OpenDocumentTitle()) {
		t.Fatalf("unexpected empty editor: %v", tt.Texts())
	}
	y := strip.Bounds.Y + strip.Bounds.H/2
	tt.ClickAt(32, y+100)
	tt.ClickAt(32, y+100)
	tt.ClickAt(32, y)
	if len(w.tabs) != 0 {
		t.Fatal("only a double click on the tab strip should create a document")
	}
	tt.ClickAt(32, y)
	first := w.activeTab()
	if first == nil || first.name() != "Untitled" || first.path != "" || first.preview || first.dirty() {
		t.Fatal("double click did not open a clean, pinned untitled tab")
	}
	tt.Type("第一份")
	if first.st.Buffer.String() != "第一份" {
		for _, item := range tt.AccessAll() {
			if item.Focused || item.Role == ui.RoleTextField {
				t.Logf("role %v name %q bounds %v focused %v", item.Role, item.Name, item.Bounds, item.Focused)
			}
		}
		t.Fatalf("new document did not immediately receive keyboard input: %q (editor focus %t, pending %d)", first.st.Buffer.String(), first.st.Focused(), w.focusGroupPending)
	}
	tt.ClickAt(470, y)
	tt.ClickAt(470, y)
	second := w.activeTab()
	if len(w.tabs) != 2 || second.untitled != 2 || second.st.Buffer.Len() != 0 {
		t.Fatal("double clicking the unused strip did not create an independent document")
	}
	second.preview = true
	var selected ui.Rect
	count := 0
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleTab && item.Name == "Untitled" {
			count++
			if item.Selected {
				selected = item.Bounds
			}
		}
	}
	if count != 2 || selected.W == 0 {
		t.Fatalf("expected two Untitled tabs with the second selected: %v", tt.Texts())
	}
	tt.ClickAt(selected.X+12, y)
	tt.ClickAt(selected.X+12, y)
	if len(w.tabs) != 2 || second.preview {
		t.Fatal("double clicking a preview tab should only pin that tab")
	}
	w.closeTabs([]int{first.id})
	if w.confirm == nil {
		t.Fatal("closing a dirty untitled document must prompt to save")
	}
	w.discardClose(w.confirm)
	w.closeTabs([]int{second.id})
	tt.Frame()
	if len(w.tabs) != 0 || tt.HasText(locales.OpenDocumentTitle()) {
		t.Fatal("closing the last tab should return to the empty editor")
	}
	tt.ClickAt(32, y)
	tt.ClickAt(32, y)
	if len(w.tabs) != 1 || w.activeTab().untitled != 3 {
		t.Fatal("double click must still work after closing all tabs")
	}
}

func TestUntitledSplitDraftRecoveryAndFirstSave(t *testing.T) {
	store := t.TempDir()
	w := newTestWorkbench(t, "")
	w.newUntitled(0)
	first := w.activeTab()
	first.st.Buffer.Set("one")
	w.splitTab(first.id)
	peer := w.activeTab()
	w.newUntitled(1)
	second := w.activeTab()
	second.st.Buffer.Set("two")
	w.splitTab(second.id)
	if other := w.activeTab(); other == first || other.st.Buffer != second.st.Buffer || peer.st.Buffer != first.st.Buffer {
		t.Fatal("independent untitled documents collided across editor groups")
	}
	drafts := openStandaloneDrafts(store, document.UTF8, false)
	if drafts.err != nil {
		t.Fatal(drafts.err)
	}
	w.installDrafts(drafts, true)
	if err := w.flushDrafts(); err != nil {
		t.Fatal(err)
	}
	w.shutdown()

	w = newTestWorkbench(t, "")
	recovered := openStandaloneDrafts(store, document.UTF8, true)
	if recovered.err != nil || len(recovered.records) != 2 {
		t.Fatalf("failed to recover both untitled documents: %v, %d", recovered.err, len(recovered.records))
	}
	w.installDrafts(recovered, true)
	first = w.activeTab()
	if first.untitled != 1 || first.name() != "Untitled" || first.st.Buffer.String() != "one" || !first.dirty() || first.deleted || first.conflict {
		t.Fatalf("incorrect recovered document %q", first.name())
	}
	w.newUntitled(0)
	if w.activeTab().untitled != 3 {
		t.Fatal("new draft ID collided with restored documents")
	}
	w.splitTab(first.id)
	result := w.prepareSave(first, snapshotReload(first))
	path := filepath.Join(t.TempDir(), "saved.txt")
	result = result.write(path, document.Stamp{}, document.SaveOptions{})
	w.savedAs(first, path, result)
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "one" || first.path != path || first.untitled != 0 || first.dirty() || w.activeTab().path != path {
		t.Fatalf("first save did not bind both views to the new file: %q, %v", got, err)
	}
	if left := w.draftViews(nil, true); len(left) != 1 || left[0].data.Untitled != 2 {
		t.Fatal("saving one document affected another draft")
	}
}
