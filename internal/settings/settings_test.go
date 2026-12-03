package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestDefaultsAndKeys(t *testing.T) {
	keys := Keys()
	want := []string{
		`editor.fontSize=20`, `editor.fontFamily=""`, `editor.tabSize=4`, `editor.insertSpaces=true`,
		`editor.detectIndentation=true`, `editor.wordWrap=false`,
		`editor.lineNumbers=true`, `editor.selectionMode="line"`, `editor.wordWrapColumn=0`,
		`editor.renderWhitespace="all"`, `editor.cursorShape="bar"`, `editor.indentGuides=true`, `editor.scrollPastEnd=false`,
		`files.encoding="utf-8"`, `files.eol="auto"`, `files.trimTrailingWhitespace=false`,
		`files.insertFinalNewline=false`, `files.autoSave="off"`, `files.autoSaveDelay=1000`,
		`files.exclude=["**/.git","**/.svn","**/.hg","**/.jj","**/.DS_Store","**/Thumbs.db"]`, `search.exclude=["**/node_modules","**/bower_components","**/*.code-search"]`,
		`search.useIgnoreFiles=true`, `terminal.shell="cmd"`,
		`terminal.fontSize=14`, `terminal.env={}`, `lsp.servers={}`, `lsp.enabled=true`,
		`update.autoInstall=true`,
	}
	enums := map[string][]string{
		"editor.selectionMode":    {"line", "column"},
		"editor.renderWhitespace": {"selection", "none", "all", "trailing", "boundary"},
		"editor.cursorShape":      {"bar", "block", "underline"},
		"files.encoding":          {"utf-8", "utf-8-bom", "utf-16le", "utf-16be", "gbk", "gb18030", "big5", "shift_jis", "latin1"},
		"files.eol":               {"auto", "lf", "crlf"},
		"files.autoSave":          {"off", "afterDelay", "onFocusChange"},
	}
	var got []string
	for _, key := range keys {
		got = append(got, key.Key+"="+key.Default)
		if !slices.Equal(enums[key.Key], key.Enum) {
			t.Errorf("%s enum = %v, want %v", key.Key, key.Enum, enums[key.Key])
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Keys defaults = %v, want %v", got, want)
	}
	keys[slices.IndexFunc(keys, func(k KeyInfo) bool { return k.Key == "editor.cursorShape" })].Enum[0] = "mutated"
	if Keys()[slices.IndexFunc(keys, func(k KeyInfo) bool { return k.Key == "editor.cursorShape" })].Enum[0] != "bar" {
		t.Fatal("Keys returned a shared enum")
	}
	settings := Defaults()
	settings.FilesExclude[0] = "mutated"
	settings.SearchExclude[0] = "mutated"
	settings.LSPServers["go"] = []string{"gopls"}
	settings.TerminalEnv["PATH"] = "changed"
	if defaults := Defaults(); defaults.FilesExclude[0] != "**/.git" || defaults.SearchExclude[0] != "**/node_modules" || len(defaults.LSPServers) != 0 || len(defaults.TerminalEnv) != 0 {
		t.Fatalf("Defaults returned shared data: %+v", defaults)
	}
}

func TestLoadJSONC(t *testing.T) {
	path := writeSettings(t, `// heading
{
  /* block
     comment */
  "editor.cursorShape": "block", // inline
  "workbench.colorTheme": "user:my-theme",
  "workbench.colorCustomizations": {
    // Do not interpret comment delimiters in strings.
    "editor.background": "#123456", /* color note */
    "custom.color": "literal null // /* */",
  },
  "editor.fontFamily": "https://example.test/\"/*mono*/",
  "editor.fontSize": 14.5,
  "files.exclude": ["**/out", "literal null",],
  "lsp.servers": { "go": ["gopls",], },
}
`)
	got, warnings, err := Load(path)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Load warnings = %v, error = %v", warnings, err)
	}
	want := Defaults()
	want.EditorCursorShape = "block"
	want.EditorFontFamily = `https://example.test/"/*mono*/`
	want.EditorFontSize = 14.5
	want.FilesExclude = []string{"**/out", "literal null"}
	want.LSPServers["go"] = []string{"gopls"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %+v, want %+v", got, want)
	}
	got.FilesExclude[0] = "changed"
	got.LSPServers["go"][0] = "changed"
	if again, _, _ := Load(path); !reflect.DeepEqual(again, want) {
		t.Fatalf("Load returned shared data: %+v", again)
	}
}

func TestLoadMissingAndIOError(t *testing.T) {
	dir := t.TempDir()
	got, warnings, err := Load(filepath.Join(dir, "settings.jsonc"))
	if err != nil || len(warnings) != 0 || !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("Load missing file = %+v, %v, %v", got, warnings, err)
	}
	if _, warnings, err := Load(dir); err == nil || len(warnings) != 0 {
		t.Fatalf("Load directory warnings = %v, error = %v", warnings, err)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	path := writeSettings(t, `{
  "editor.tabSize": 16,
  "editor.tabSize": 17,
  "files.autoSaveDelay": 99,
  "editor.fontSize": 40.0000001,
  "terminal.fontSize": 7.9999999,
  "editor.insertSpaces": null,
  "files.exclude": [null],
  "search.exclude": "**/out",
  "lsp.servers": {"go": ["gopls", null]},
  "lsp.servers": {"go": null},
  "editor.wordWrapColumn": -1,
  "files.encoding": "utf8",
  "files.eol": "windows",
  "files.autoSave": "always",
  "files.insertFinalNewline": "on",
  "editor.minimap": true,
  "git.autofetch": true,
  "lsp.enabled": false
}`)
	got, warnings, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Defaults()
	want.LSPEnabled = false
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %+v, want %+v", got, want)
	}
	keys := []string{
		"editor.tabSize", "files.autoSaveDelay", "editor.fontSize", "terminal.fontSize",
		"editor.insertSpaces", "files.exclude", "search.exclude", "lsp.servers", "lsp.servers", "editor.wordWrapColumn",
		"files.encoding", "files.eol", "files.autoSave", "files.insertFinalNewline", "editor.minimap",
	}
	if len(warnings) != len(keys) {
		t.Fatalf("warnings = %v, want %d", warnings, len(keys))
	}
	for i, key := range keys {
		if warning := warnings[i]; warning.Key != key || warning.Line != i+3 || warning.Msg == "" {
			t.Errorf("warning %d = %+v, want key %s on line %d", i, warning, key, i+3)
		}
	}
}

func TestLoadSyntaxWarnings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		line   int
	}{
		{"invalid value", "{\n\"files.insertFinalNewline\": true,\n\"lsp.enabled\": )\n}", 3},
		{"unclosed block comment", "{\n// heading\n/* closing marker missing\n}", 3},
		{"CR line breaks", "{\r// heading\r\"files.eol\": )\r}", 3},
		{"object leading comma", "{\n,\n}", 2},
		{"array leading comma", "{\n\"files.exclude\": [, ]\n}", 2},
		{"object double comma", "{\n\"editor.tabSize\": 8,,\n}", 2},
		{"nested double comma", "{\n\"files.exclude\": [\"a\",,]\n}", 2},
		{"non-object", "// heading\n[1,2,]", 2},
		{"trailing data", "{\"editor.tabSize\": 8}\n{}", 2},
		{"empty", "", 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, warnings, err := Load(writeSettings(t, test.source))
			if err != nil || !reflect.DeepEqual(got, Defaults()) {
				t.Fatalf("Load = %+v, error = %v", got, err)
			}
			if len(warnings) != 1 || warnings[0].Key != "" || warnings[0].Line != test.line || warnings[0].Msg == "" {
				t.Fatalf("warnings = %v, want one syntax warning on line %d", warnings, test.line)
			}
		})
	}
}

func writeSettings(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
