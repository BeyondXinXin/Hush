// Package devprofile resets first-launch preferences after a successful development build.
package devprofile

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/product"
)

// Reset targets the installed Hush profile, independently of HUSH_USER_DATA,
// which may point at an arbitrary directory during tests or a custom launch.
func Reset() error {
	local, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(local) {
		return fmt.Errorf("LOCALAPPDATA must be absolute: %q", local)
	}
	local, err = filepath.EvalSymlinks(local)
	if err != nil {
		return err
	}
	dir := filepath.Join(local, product.Publisher, product.Name)
	resolved, err := filepath.EvalSymlinks(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(resolved, dir) {
		return fmt.Errorf("refusing to reset redirected Hush profile %q", resolved)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := resetSession(root); err != nil {
		return err
	}
	for _, name := range []string{
		"settings.json", "keybindings.json", "window-state.json", "recent-documents.json",
		"restoration.state", "locale", "locales", "themes", "updater.json", "cache", "logs",
	} {
		if err := root.RemoveAll(name); err != nil {
			return err
		}
	}
	return moveRecoveryArchives(dir, root)
}

// Keep draft backups outside the active profile so the next launch sees an empty profile.
func moveRecoveryArchives(dir string, profile *os.Root) error {
	entries, err := fs.ReadDir(profile.FS(), ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !strings.HasPrefix(name, "archived-session-") {
			continue
		}
		if err := moveArchive(dir, name); err != nil {
			return err
		}
	}
	return nil
}

func moveArchive(dir, name string) error {
	publisher, err := os.OpenRoot(filepath.Dir(dir))
	if err != nil {
		return err
	}
	defer publisher.Close()
	const backups = "Hush-Recovery"
	if err := publisher.Mkdir(backups, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := publisher.Lstat(backups)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("expected a local recovery directory in %s", publisher.Name())
	}
	return publisher.Rename(filepath.Join(product.Name, name), filepath.Join(backups, name))
}

func resetSession(profile *os.Root) error {
	info, err := profile.Lstat("state")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("expected a session directory in %s", profile.Name())
	}
	state, err := profile.OpenRoot("state")
	if err != nil {
		return err
	}
	// The session can contain the only copy of an unsaved document or a
	// discarded Git change. Retire that state outside the active session.
	retain, err := hasRecoveryData(state)
	if err = errors.Join(err, state.Close()); err != nil {
		return err
	}
	if retain {
		return profile.Rename("state", "archived-session-"+rand.Text())
	}
	return profile.RemoveAll("state")
}

func hasRecoveryData(state *os.Root) (bool, error) {
	for _, name := range []string{"standalone-drafts/snapshot.json", "discard"} {
		if _, err := state.Lstat(name); err == nil {
			return true, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	entries, err := fs.ReadDir(state.FS(), "drafts")
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			return true, nil
		}
	}
	return false, err
}
