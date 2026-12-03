package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/keymap"
)

func TestKeymapActionCommands(t *testing.T) {
	w := newTestWorkbench(t, "")
	// The first three names are app aliases; the last three manage tab groups.
	legacy := []string{"replace", "suggest", "definition", "split", "moveToOtherGroup", "focusOtherGroup"}
	for _, action := range keymap.Actions() {
		if actionNames[action] == nil || actionName(action) == action {
			t.Errorf("%s is missing a localized name", action)
		}
		if w.cmds[action] == nil {
			t.Errorf("%s is missing a command or a localized name", action)
		}
		name, isEditor := strings.CutPrefix(action, "editor.")
		if !isEditor {
			continue
		}
		_, native := editor.CommandNamed(name)
		if !native && !slices.Contains(legacy, name) {
			t.Errorf("%s has no corresponding MyGo editor command", action)
		}
	}
}

func TestDefaultSaveAndUserBinding(t *testing.T) {
	dir := t.TempDir()
	w, tab := makeColumnTestWorkbench("package demo\n", "line")
	t.Cleanup(w.shutdown)
	w.opts.UserData = dir
	w.rebuildKeymap()
	want := map[string]string{"file.save": "Ctrl+S", "view.files": "Ctrl+O", "view.search": "Ctrl+Shift+F", "editor.find": "Ctrl+F", "terminal.toggle": "Ctrl+`"}
	want["bookmarks.toggle"] = "Ctrl+K Ctrl+K"
	want["bookmarks.jumpToNext"] = "F2"
	if len(w.keys.Bindings()) != len(want) {
		t.Fatalf("unexpected default bindings: %v", w.keys.Bindings())
	}
	for action, keys := range want {
		if got := w.shortcut(action).Text; got != keys {
			t.Fatalf("%s = %s, want %s", action, got, keys)
		}
	}
	tab.path = filepath.Join(dir, "main.go")
	var err error
	tab.stamp, err = document.Save(tab.path, "old\n", document.UTF8, document.LF, document.Stamp{}, document.SaveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	tab.st.Buffer.Set("package demo\n// edited\n")
	if !w.editorInputFor(tab, ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Ctrl, Key: ui.KeyS}) {
		t.Fatal("default Save shortcut did not run")
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(tab.path)
		if err == nil && string(data) == tab.st.Buffer.String() {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Ctrl+S did not write the edited file: data=%q, err=%v", data, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	tab.st.Buffer.Set("package demo\n")
	tab.st.Buffer.SetLanguage(editor.LanguageFor("main.go"))
	key := ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Ctrl, Key: ui.KeySlash}
	if w.editorInputFor(tab, key) {
		t.Fatal("unbound shortcut ran")
	}
	path := filepath.Join(dir, keybindingsFile)
	if err := os.WriteFile(path, []byte(`[{"key":"ctrl+/","command":"editor.toggleComment","when":"editorFocus"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	w.rebuildKeymap()
	if !w.editorInputFor(tab, key) || tab.st.Buffer.String() != "// package demo\n" {
		t.Fatal("user shortcut did not edit the document")
	}
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	w.rebuildKeymap()
	if w.editorInputFor(tab, key) {
		t.Fatal("deleted shortcut still active")
	}
}
