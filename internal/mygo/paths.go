package mygo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/product"
)

// PathName names a well known directory for Application.Path.
type PathName string

// Well known directories.
const (
	PathHome PathName = "home"
	// PathAppData is the Windows user's LocalAppData directory.
	PathAppData PathName = "appData"
	// PathUserData is the Hush profile within the publisher directory. It is
	// created on first use.
	PathUserData PathName = "userData"
	// PathCache is the per-user cache directory of this application. It is
	// created on first use.
	PathCache PathName = "cache"
	// PathLogs is where the application should write logs. It is created on
	// first use.
	PathLogs PathName = "logs"
	// PathResources is the executable's directory. Temporary Go builds
	// use the resources directory in the working directory.
	PathResources PathName = "resources"
	PathTemp      PathName = "temp"
	PathExe       PathName = "exe"
	PathDesktop   PathName = "desktop"
	PathDocuments PathName = "documents"
	PathDownloads PathName = "downloads"
	PathMusic     PathName = "music"
	PathPictures  PathName = "pictures"
	PathVideos    PathName = "videos"
)

// Path returns a well known directory, for example where to store user
// data:
//
//	dir, err := mygo.App.Path(mygo.PathUserData)
func (a *Application) Path(name PathName) (string, error) {
	a.mu.Lock()
	override := a.paths[name]
	a.mu.Unlock()
	if override != "" {
		return override, nil
	}
	p, create, err := defaultPath(name)
	if err != nil {
		return "", err
	}
	if create {
		if err := os.MkdirAll(p, 0o755); err != nil {
			return "", err
		}
	}
	return p, nil
}

// SetPath overrides a directory returned by Path.
func (a *Application) SetPath(name PathName, path string) {
	a.mu.Lock()
	if a.paths == nil {
		a.paths = map[PathName]string{}
	}
	a.paths[name] = path
	a.mu.Unlock()
}

func defaultPath(name PathName) (path string, create bool, err error) {
	home, _ := os.UserHomeDir()
	switch name {
	case PathHome:
		return home, false, nil
	case PathAppData:
		dir, err := os.UserCacheDir()
		return dir, false, err
	case PathUserData, PathCache, PathLogs:
		dir, err := product.DataDir()
		if err != nil {
			return "", false, err
		}
		if name == PathCache {
			dir = filepath.Join(dir, "cache")
		}
		if name == PathLogs {
			dir = filepath.Join(dir, "logs")
		}
		return dir, true, nil
	case PathTemp:
		return os.TempDir(), false, nil
	case PathResources:
		exe, err := os.Executable()
		if err != nil {
			return "", false, err
		}
		wd, err := os.Getwd()
		return resourcesDir(exe, wd), false, err
	case PathExe:
		exe, err := os.Executable()
		return exe, false, err
	case PathDesktop, PathDocuments, PathDownloads, PathMusic, PathPictures, PathVideos:
		return userDir(home, name), false, nil
	}
	return "", false, fmt.Errorf("mygo: unknown path %q", name)
}

// resourcesDir returns the resource directory of the executable exe, given
// the working directory wd.
func resourcesDir(exe, wd string) string {
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	dir := filepath.Dir(exe)
	// go run and go test build into $WORK/b001/exe and $WORK/b001, where
	// $WORK is a temporary go-build directory.
	for d, i := dir, 0; i < 3; d, i = filepath.Dir(d), i+1 {
		if strings.HasPrefix(filepath.Base(d), "go-build") {
			return filepath.Join(wd, "resources")
		}
	}
	return dir
}

// userDir resolves the user's standard folders.
func userDir(home string, name PathName) string {
	folder := map[PathName]string{
		PathDesktop: "Desktop", PathDocuments: "Documents", PathDownloads: "Downloads",
		PathMusic: "Music", PathPictures: "Pictures", PathVideos: "Videos",
	}[name]
	return filepath.Join(home, folder)
}
