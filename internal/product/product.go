// Package product defines the Windows application's identity and local profile.
package product

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	Name       = "Hush"
	Publisher  = "BeyondXinXin"
	Identifier = "BeyondXinXin.Hush"
	Version    = "0.0.3"
)

// DataDir returns the profile directory without creating it.
func DataDir() (string, error) {
	dir := os.Getenv("HUSH_USER_DATA")
	if dir == "" {
		local, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(local, Publisher, Name)
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("Hush profile path must be absolute: %q", dir)
	}
	return filepath.Clean(dir), nil
}
