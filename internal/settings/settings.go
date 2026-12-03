// Package settings reads and writes the workbench settings file.
package settings

import (
	"errors"
	"io/fs"
	"os"
	"slices"
)

const (
	DefaultEditorFontSize   float32 = 20
	DefaultTerminalFontSize float32 = 14
)

// Settings is a mutable snapshot for use by one goroutine unless callers synchronize shared access.
type Settings struct {
	AutoUpdate             bool
	EditorFontSize         float32
	EditorFontFamily       string
	EditorTabSize          int
	EditorInsertSpaces     bool
	EditorDetectIndent     bool
	EditorWordWrap         bool
	EditorLineNumbers      bool
	EditorSelectionMode    string
	EditorWordWrapColumn   int // Zero follows the viewport width.
	EditorRenderWhitespace string
	EditorCursorShape      string
	EditorIndentGuides     bool
	EditorScrollPastEnd    bool
	FilesEncoding          string
	FilesEOL               string
	FilesTrimTrailing      bool
	FilesFinalNewline      bool
	FilesAutoSave          string
	FilesAutoSaveDelay     int
	FilesExclude           []string
	SearchExclude          []string
	SearchUseIgnore        bool
	TerminalShell          string
	TerminalFontSize       float32
	TerminalEnv            map[string]string
	LSPServers             map[string][]string
	LSPEnabled             bool
}

// Defaults returns a fresh snapshot with the application's default settings.
func Defaults() Settings {
	return Settings{
		AutoUpdate:             true,
		EditorFontSize:         DefaultEditorFontSize,
		EditorTabSize:          4,
		EditorInsertSpaces:     true,
		EditorDetectIndent:     true,
		EditorLineNumbers:      true,
		EditorSelectionMode:    "line",
		EditorWordWrapColumn:   0,
		EditorRenderWhitespace: "all",
		EditorCursorShape:      "bar",
		EditorIndentGuides:     true,
		EditorScrollPastEnd:    false,
		FilesEncoding:          "utf-8",
		FilesEOL:               "auto",
		FilesAutoSave:          "off",
		FilesAutoSaveDelay:     1000,
		FilesExclude:           []string{"**/.git", "**/.svn", "**/.hg", "**/.jj", "**/.DS_Store", "**/Thumbs.db"},
		SearchExclude:          []string{"**/node_modules", "**/bower_components", "**/*.code-search"},
		SearchUseIgnore:        true,
		TerminalShell:          "cmd",
		TerminalFontSize:       DefaultTerminalFontSize,
		TerminalEnv:            map[string]string{},
		LSPServers:             map[string][]string{},
		LSPEnabled:             true,
	}
}

// Warning describes an ignored setting or a syntax error. Line is one-based,
// or zero if the source location is unavailable.
type Warning struct {
	Key  string
	Line int
	Msg  string
}

// retiredSetting recognizes settings removed from older profiles.
func retiredSetting(key string) bool {
	switch key {
	case "update.autoCheck", "update.checkInterval":
		return true
	case "git.path", "git.autofetch", "workbench.keymap", "workbench.tabsWrap", "workbench.colorTheme", "workbench.colorCustomizations":
		return true
	}
	return false
}

// Load reads settings from path, applying defaults for missing or invalid values.
func Load(path string) (Settings, []Warning, error) {
	defaults := Defaults()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults, nil, nil
	}
	if err != nil {
		return defaults, nil, err
	}
	file, warning := parseDocument(data)
	if warning != nil {
		return defaults, []Warning{*warning}, nil
	}

	settings := defaults
	var warnings []Warning
	for _, property := range file.properties {
		if retiredSetting(property.key) {
			continue
		}
		field, ok := fieldsByKey[property.key]
		message := "unknown setting"
		if ok {
			if err := field.decode(&settings, property.value); err == nil {
				continue
			} else {
				field.reset(&settings, &defaults)
				message = err.Error()
			}
		}
		warnings = append(warnings, Warning{property.key, sourceLine(data, property.start), message})
	}
	return settings, warnings, nil
}

// KeyInfo describes a setting's dotted key, JSON default and supported enum values.
// Callers must synchronize shared access to Enum.
type KeyInfo struct {
	Key     string
	Default string
	Enum    []string
}

// Keys returns settings metadata in a stable order.
func Keys() []KeyInfo {
	defaults := Defaults()
	keys := make([]KeyInfo, 0, len(fields))
	for _, field := range fields {
		keys = append(keys, KeyInfo{field.key, string(defaultJSON(field, &defaults)), slices.Clone(field.enum)})
	}
	return keys
}

func defaultJSON(field settingField, defaults *Settings) []byte {
	data, err := field.encode(defaults)
	if err != nil {
		panic(err)
	}
	return data
}
