package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/workspace"
)

func openTestFolder(t *testing.T, data, root string) *Workbench {
	t.Helper()
	w := New(Options{UserData: data})
	t.Cleanup(w.shutdown)
	folder, err := loadFolder(root, "", w.stateDir(), "", workspace.Options{})
	if err != nil || folder.drafts.err != nil {
		t.Fatalf("load folder: %v, %v", err, folder.drafts.err)
	}
	w.finishFolderLoad(w.folderLoad, folder, nil)
	return w
}

func TestFolderOpensWithoutSetupOrRestoringLayout(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Folder"), 0600); err != nil {
		t.Fatal(err)
	}
	w := openTestFolder(t, data, root)
	if w.ask != nil || w.ws == nil || w.wsCtx == nil || len(w.tabs) != 0 {
		t.Fatal("opening a directory must only show its files")
	}
	if _, err := os.Stat(filepath.Join(w.stateDir(), "trust")); !os.IsNotExist(err) {
		t.Fatalf("unexpected trust data: %v", err)
	}
}

func TestStandaloneDocumentRegistersWithLSP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.go")
	tab := makeEditorTab(1, path, "package main")
	tab.access = standaloneDocument
	w := setupSplitWorkbench(tab)
	// Select an intentionally absent executable rather than a developer's installed gopls.
	w.set.LSPServers = map[string][]string{"gopls": {"hush-test-absent-gopls.exe"}}
	t.Cleanup(w.shutdown)
	w.lspOpenTab(tab)
	if w.ws != nil || !tab.lspOpen || w.lsp.mgr == nil || tab.lspLang != "go" {
		t.Fatal("standalone Go document did not register with the language server")
	}
}
