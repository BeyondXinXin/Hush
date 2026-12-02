package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/keymap"
	"github.com/BeyondXinXin/Hush/internal/workspace"
)

func newTestWorkbench(t *testing.T, goos string) *Workbench {
	t.Helper()
	w := New(Options{})
	t.Cleanup(w.shutdown)
	if goos != "" && w.goos != goos {
		w.goos = goos
		w.rebuildKeymap()
	}
	return w
}

func bindTestKeys(w *Workbench, bindings ...keymap.Binding) {
	w.keys = keymap.New(w.goos, bindings)
	w.keyIdx = indexKeys(w.keys, w.goos)
}

func attachTestWorkspace(t *testing.T, w *Workbench, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	ws, err := workspace.Open(dir, workspace.Options{})
	if err != nil {
		t.Fatalf("workspace.Open: %v", err)
	}
	w.ws = ws
	// Stop language servers before TempDir removes their working directory.
	t.Cleanup(w.shutdown)

	entries, err := ws.List(ws.Root())
	if err != nil {
		t.Fatalf("ws.List: %v", err)
	}
	w.tree.reset()
	w.tree.setEntries(ws.Root(), entries)
	return ws.Root()
}
