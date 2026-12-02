package terminalasset

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestEmbeddedLibraryCache(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("HUSH_USER_DATA", profile)
	path := filepath.Join(profile, "cache", "terminal", digest, filename)

	// Concurrent first users must each see the complete, verified library.
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			file, err := Open()
			if err != nil {
				t.Error(err)
				return
			}
			defer file.Close()
			if file.Name() != path {
				t.Errorf("unexpected load path %q", file.Name())
			}
		})
	}
	group.Wait()
	if t.Failed() {
		return
	}

	// An intact cached DLL must not be rewritten on a later launch.
	old := time.Date(2025, 5, 10, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	file, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	stat, err := file.Stat()
	file.Close()
	if err != nil || !stat.ModTime().Equal(old) {
		t.Fatalf("cache reuse: %v, %v", stat, err)
	}

	if err := os.WriteFile(path, []byte("incomplete"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err = Open()
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	restored, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(restored, binary) {
		t.Fatalf("library not restored from executable: %v", err)
	}
}
