// Package fileicons embeds the dark file and folder icons from Material Icon Theme 5.40.0 (MIT).
package fileicons

import (
	"embed"
	"strings"
	"sync"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

// The default icons.
const (
	defaultFile       = "file"
	defaultFolder     = "folder"
	defaultFolderOpen = "folder-open"
)

var (
	mu     sync.Mutex
	parsed = map[string]*ui.SVG{}
)

// Lookup resolves path-qualified associations before the base name and extensions.
func Lookup(path string, isDir, open bool) *ui.SVG {
	return icon(lookupName(strings.ToLower(strings.ReplaceAll(path, "\\", "/")), isDir, open))
}

func Root() *ui.SVG { return icon("folder-root-open") }

func lookupName(path string, isDir, open bool) string {
	names := fileNames
	if isDir {
		names = folderNames
	}
	last := strings.LastIndexByte(path, '/') + 1
	start := last
	for depth := 0; start > 0 && depth < maxParentComponents; depth++ {
		start = strings.LastIndexByte(path[:start-1], '/') + 1
	}
	for {
		if id, ok := names[path[start:]]; ok {
			if isDir && open {
				return id + "-open"
			}
			return id
		}
		if start == last {
			break
		}
		start += strings.IndexByte(path[start:], '/') + 1
	}
	if isDir {
		if open {
			return defaultFolderOpen
		}
		return defaultFolder
	}
	name := path[last:]
	for i := 0; i < len(name); i++ {
		if name[i] == '.' {
			if id, ok := fileExtensions[name[i+1:]]; ok {
				return id
			}
		}
	}
	return defaultFile
}

func icon(name string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := parsed[name]; ok {
		return s
	}
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic("fileicons: " + err.Error())
	}
	s := ui.MustParseSVG(data)
	parsed[name] = s
	return s
}
