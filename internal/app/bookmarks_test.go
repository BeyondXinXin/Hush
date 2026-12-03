package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
)

func TestBookmarkKeysPanelAndFolder(t *testing.T) {
	profile := t.TempDir()
	w, first := makeColumnTestWorkbench("one\ntwo\nthree", "line")
	root := attachTestWorkspace(t, w, map[string]string{"a.txt": "one\ntwo\nthree", "src/b.txt": "next"})
	w.opts.bookmarks = newBookmarkStore(profile)
	first.path = filepath.Join(root, "a.txt")
	second := makeEditorTab(2, filepath.Join(root, "src", "b.txt"), "next")
	second.st.OnInput = func(ev ui.InputEvent) bool { return w.editorInputFor(second, ev) }
	w.tabs = append(w.tabs, second)
	view := ui.NewTester(w.View, 960, 640)
	w.focusGroupPending = 1
	view.Frame()
	view.Frame()
	first.st.GoTo(editor.Pos{Line: 1})
	toggle := func() { view.Key(ui.Ctrl, ui.KeyK); view.Key(ui.Ctrl, ui.KeyK) }
	toggle()
	if marks := first.st.GutterMarks; len(marks) != 1 || marks[0].Line != 1 || !marks[0].Bookmark {
		t.Fatalf("Ctrl+K Ctrl+K gutter=%v", marks)
	}
	w.activate(second.id, true)
	w.focusGroupPending = 1
	view.Frame()
	view.Frame()
	toggle()
	if got := len(w.folderBookmarks()); got != 2 {
		t.Fatalf("folder contains %d bookmarks", got)
	}
	view.Key(0, ui.KeyF2)
	if w.activeTab() != first || first.st.CursorPos().Line != 1 {
		t.Fatal("F2 did not wrap across files")
	}
	view.Frame()
	view.Key(0, ui.KeyF2)
	if w.activeTab() != second {
		t.Fatal("F2 did not reach the next file")
	}
	if err := view.Click("书签"); err != nil || !w.leftOpen || w.view != viewBookmarks {
		t.Fatalf("navigation: %v", err)
	}
	if err := view.Click("a.txt:2"); err != nil || w.activeTab() != first || first.st.CursorPos().Line != 1 {
		t.Fatalf("row navigation: %v", err)
	}
	view.Frame()
	toggle()
	if len(w.folderBookmarks()) != 1 || len(first.st.GutterMarks) != 0 {
		t.Fatal("second toggle did not remove the mark")
	}

	reopened := New(Options{UserData: profile})
	defer reopened.shutdown()
	reopened.ws = w.ws
	if rows := reopened.folderBookmarks(); len(rows) != 1 || rows[0].label != "src/b.txt:1" {
		t.Fatalf("reopened marks: %+v", rows)
	}
	reopened.openWait = time.Second
	reopened.jumpBookmark(reopened.folderBookmarks()[0])
	if tab := reopened.activeTab(); tab == nil || tab.path != second.path || tab.st == nil || tab.st.Buffer.String() != "next" {
		t.Fatal("persisted bookmark did not reopen its file")
	}
	reopened.ws = nil
	reopened.tabs = []*docTab{makeEditorTab(1, filepath.Join(t.TempDir(), "other.txt"), "")}
	reopened.active = 1
	if rows := reopened.folderBookmarks(); len(rows) != 0 {
		t.Fatalf("marks from a different folder leaked: %+v", rows)
	}
}

func TestBookmarkFollowsSharedBufferAndRenames(t *testing.T) {
	w, tab := makeColumnTestWorkbench("head\nmarked\nend", "line")
	defer w.shutdown()
	root := t.TempDir()
	tab.path = filepath.Join(root, "old.txt")
	tab.st.GoTo(editor.Pos{Line: 1})
	w.toggleBookmark()
	peer := makeEditorTab(2, tab.path, "")
	peer.st.Buffer = tab.st.Buffer
	w.tabs = append(w.tabs, peer)
	w.syncBookmarks()
	tab.st.Buffer.Edit(editor.Edit{Text: "inserted\n"})
	w.syncBookmarks()
	for _, v := range w.tabs {
		if m := v.st.GutterMarks; len(m) != 1 || m[0].Line != 2 {
			t.Fatalf("bad gutter after edit: %v", m)
		}
	}
	if rows := w.folderBookmarks(); len(rows) != 1 || rows[0].Text != "marked" {
		t.Fatalf("bad preview: %v", rows)
	}
	w.moved(tab.path, filepath.Join(root, "new.txt"))
	if rows := w.folderBookmarks(); len(rows) != 1 || rows[0].label != "new.txt:3" {
		t.Fatalf("rename: %v", rows)
	}
	snap := tab.st.Buffer.Snapshot()
	tab.st.Buffer.Edit(editor.Edit{Start: snap.LineStart(2), End: snap.LineStart(3)})
	w.syncBookmarks()
	if len(w.folderBookmarks()) != 0 {
		t.Fatal("fully deleted line retained a bookmark")
	}
}
