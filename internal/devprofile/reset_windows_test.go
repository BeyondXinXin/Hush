package devprofile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestResetDevProfile(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	other := filepath.Join(local, "BeyondXinXin", "OtherApp")
	t.Setenv("HUSH_USER_DATA", other)
	profile := filepath.Join(local, "BeyondXinXin", "Hush")
	put := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(other, "settings.json"))
	put(filepath.Join(profile, "settings.json"))
	put(filepath.Join(profile, "state", "onboarding.json"))
	put(filepath.Join(profile, "themes", "custom.json"))
	if err := Reset(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(profile); err != nil || len(entries) != 0 {
		t.Fatalf("clean profile: %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(other, "settings.json")); err != nil {
		t.Fatal(err)
	}
	put(filepath.Join(profile, "state", "standalone-drafts", "snapshot.json"))
	put(filepath.Join(profile, "Hush-Recovery", "example", "payload"))
	if err := Reset(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(profile, "state")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("active session still present: %v", err)
	}
	archives, err := filepath.Glob(filepath.Join(local, "BeyondXinXin", "Hush-Recovery", "archived-session-*", "standalone-drafts", "snapshot.json"))
	if err != nil || len(archives) != 1 {
		t.Fatalf("archived draft: %v, %v", archives, err)
	}
	if _, err := os.Stat(filepath.Join(profile, "Hush-Recovery", "example", "payload")); err != nil {
		t.Fatal(err)
	}
}
