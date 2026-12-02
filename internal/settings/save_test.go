package settings

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestSaveNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	settings := Defaults()
	settings.EditorLineNumbers = false
	settings.FilesFinalNewline = true
	settings.LSPServers["go"] = []string{"gopls", "serve"}
	settings.EditorCursorShape = "block"
	settings.EditorWordWrap = true
	saveAndCheck(t, path, settings, `{
  "editor.cursorShape": "block",
  "editor.lineNumbers": false,
  "editor.wordWrap": true,
  "files.insertFinalNewline": true,
  "lsp.servers": {
    "go": [
      "gopls",
      "serve"
    ]
  }
}
`)
	assertLoadedSettings(t, path, settings, nil)
}

func TestSaveThemeRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	settings := Defaults()
	for _, step := range []struct {
		shape string
		want  string
	}{
		{"bar", "{}\n"},
		{"underline", "{\n  \"editor.cursorShape\": \"underline\"\n}\n"},
		{"block", "{\n  \"editor.cursorShape\": \"block\"\n}\n"},
		{"bar", "{\n}\n"},
	} {
		settings.EditorCursorShape = step.shape
		saveAndCheck(t, path, settings, step.want)
		assertLoadedSettings(t, path, settings, nil)
	}
}

func TestSavePreservesCommentsAndUnknownKeys(t *testing.T) {
	path := writeSettings(t, `/* file note */
{
  /* theme */ "editor.cursorShape" : "underline" /* theme suffix */,
  "editor.wordWrap": true, // remove this setting
  "external.option": {"x": [1, 2,],}, // preserve this setting
  "terminal.shell": "/bin/zsh" // shell note
  // closing note
}
`)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o640); err != nil {
			t.Fatal(err)
		}
	}
	settings := Defaults()
	settings.EditorCursorShape = "block"
	settings.TerminalShell = "/bin/zsh"
	settings.SearchUseIgnore = false
	settings.LSPEnabled = false
	saveAndCheck(t, path, settings, `/* file note */
{
  /* theme */ "editor.cursorShape" : "block" /* theme suffix */,
  "external.option": {"x": [1, 2,],}, // preserve this setting
  "terminal.shell": "/bin/zsh", // shell note
  // closing note
  "search.useIgnoreFiles": false,
  "lsp.enabled": false
}
`)
	assertLoadedSettings(t, path, settings, []string{"external.option"})
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o640 {
			t.Errorf("Save changed existing permissions to %o", info.Mode().Perm())
		}
	}
}

func TestSaveCommaAndLineBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
		change func(*Settings)
	}{
		{
			name:   "remove last entry without a trailing comma",
			source: "{\n  \"files.insertFinalNewline\": true, // keep\n  \"editor.wordWrap\": true\n}\n",
			want:   "{\n  \"files.insertFinalNewline\": true // keep\n}\n",
			change: func(s *Settings) { s.FilesFinalNewline = true },
		},
		{
			name:   "remove last entry with a trailing comma",
			source: "{\n  \"files.insertFinalNewline\": true, // keep\n  \"editor.wordWrap\": true,\n}\n",
			want:   "{\n  \"files.insertFinalNewline\": true, // keep\n}\n",
			change: func(s *Settings) { s.FilesFinalNewline = true },
		},
		{
			name:   "remove all entries and add a new entry",
			source: "{\n  // note\n  \"files.insertFinalNewline\": true,\n  \"editor.wordWrap\": true\n}\n",
			want:   "{\n  // note\n  \"editor.tabSize\": 8\n}\n",
			change: func(s *Settings) { s.EditorTabSize = 8 },
		},
		{
			name:   "delete manual default",
			source: "{\n  \"editor.tabSize\": 4,\n  // note\n}\n",
			want:   "{\n  // note\n}\n",
		},
		{
			name:   "separate line comma",
			source: "{\n  \"files.insertFinalNewline\": true\n  , // keep\n  \"editor.wordWrap\": true\n}\n",
			want:   "{\n   // keep\n  \"editor.wordWrap\": true\n}\n",
			change: func(s *Settings) { s.EditorWordWrap = true },
		},
		{
			name:   "compact object with inline comment",
			source: `{ /* before */ "editor.cursorShape": "block" /* after */}`,
			want:   "{ /* before */ \"editor.cursorShape\": \"underline\", /* after */\n  \"editor.wordWrap\": true\n}",
			change: func(s *Settings) { s.EditorCursorShape, s.EditorWordWrap = "underline", true },
		},
		{
			name:   "compact object with end offset shared by two insertions",
			source: `{"editor.cursorShape":"block"}`,
			want:   "{\"editor.cursorShape\":\"block\",\n  \"editor.wordWrap\": true\n}",
			change: func(s *Settings) { s.EditorCursorShape, s.EditorWordWrap = "block", true },
		},
		{
			name:   "empty object with CRLF and indentation",
			source: "{\r\n\t// note\r\n\t}\r\n",
			want:   "{\r\n\t// note\r\n  \"editor.tabSize\": 8\r\n\t}\r\n",
			change: func(s *Settings) { s.EditorTabSize = 8 },
		},
		{
			name:   "remove and append entries with CR line breaks",
			source: "{\r  // note\r  \"editor.cursorShape\": \"block\"\r}\r",
			want:   "{\r  // note\r  \"editor.tabSize\": 8\r}\r",
			change: func(s *Settings) { s.EditorTabSize = 8 },
		},
		{
			name:   "append after trailing comma",
			source: "{\n  \"files.insertFinalNewline\": true,\n}\n",
			want:   "{\n  \"files.insertFinalNewline\": true,\n  \"lsp.enabled\": false,\n}\n",
			change: func(s *Settings) { s.FilesFinalNewline, s.LSPEnabled = true, false },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeSettings(t, test.source)
			settings := Defaults()
			if test.change != nil {
				test.change(&settings)
			}
			saveAndCheck(t, path, settings, test.want)
			assertLoadedSettings(t, path, settings, nil)
		})
	}
}

func TestSaveMultilineValues(t *testing.T) {
	const source = `{
  "lsp.servers": {
    "ts": ["typescript-language-server"], // keep unless the map changes
    "go": ["gopls"],
  },
  "future.option": [ "preserved", ],
}
`
	path := writeSettings(t, source)
	settings := Defaults()
	settings.LSPServers["go"] = []string{"gopls"}
	settings.LSPServers["ts"] = []string{"typescript-language-server"}
	saveAndCheck(t, path, settings, source)
	settings.LSPServers = map[string][]string{"go": {"gopls", "serve"}}
	saveAndCheck(t, path, settings, `{
  "future.option": [
    "preserved"
  ],
  "lsp.servers": {
    "go": [
      "gopls",
      "serve"
    ]
  }
}
`)
	assertLoadedSettings(t, path, settings, []string{"future.option"})
}

func TestSaveRewritesMalformedDocument(t *testing.T) {
	path := writeSettings(t, "{ invalid JSONC\n")
	settings := Defaults()
	settings.EditorCursorShape = "underline"
	settings.EditorWordWrap = true
	saveAndCheck(t, path, settings, `{
  "editor.cursorShape": "underline",
  "editor.wordWrap": true
}
`)
	assertLoadedSettings(t, path, settings, nil)
}

func TestSaveRemovalDoesNotExposeCommentedSettings(t *testing.T) {
	path := writeSettings(t, `{
  "editor.tabSize": 4, /* note
  "commented.option": true,
  // */
  "future.option": true,
  "editor.cursorShape": "block"
}
`)
	settings := Defaults()
	settings.EditorCursorShape = "block"
	saveAndCheck(t, path, settings, "{\n  \"editor.cursorShape\": \"block\",\n  \"future.option\": true\n}\n")
	assertLoadedSettings(t, path, settings, []string{"future.option"})
}

func TestSaveValidatesValuesBeforeWriting(t *testing.T) {
	const source = "{\n  // note\n  \"editor.cursorShape\": \"block\"\n}\n"
	path := writeSettings(t, source)
	tests := map[string]func(*Settings){
		"editor.tabSize":          func(s *Settings) { s.EditorTabSize = 30 },
		"editor.fontSize":         func(s *Settings) { s.EditorFontSize = float32(math.NaN()) },
		"editor.selectionMode":    func(s *Settings) { s.EditorSelectionMode = "block" },
		"editor.wordWrapColumn":   func(s *Settings) { s.EditorWordWrapColumn = 20 },
		"editor.renderWhitespace": func(s *Settings) { s.EditorRenderWhitespace = "invalid" },
		"editor.cursorShape":      func(s *Settings) { s.EditorCursorShape = "beam" },
		"terminal.env":            func(s *Settings) { s.TerminalEnv["BAD=NAME"] = "value" },
	}
	for key, change := range tests {
		t.Run(key, func(t *testing.T) {
			settings := Defaults()
			change(&settings)
			if err := Save(path, settings); err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("Save error = %v, want error for %s", err, key)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != source {
				t.Fatalf("file changed after failed Save: %s, %v", data, err)
			}
		})
	}
}

func TestSaveNilCollections(t *testing.T) {
	settings := Defaults()
	settings.FilesExclude = nil
	settings.TerminalEnv = nil
	settings.LSPServers["go"] = nil
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	saveAndCheck(t, path, settings, "{\n  \"files.exclude\": [],\n  \"lsp.servers\": {\n    \"go\": []\n  }\n}\n")
	if settings.FilesExclude != nil || settings.TerminalEnv != nil || settings.LSPServers["go"] != nil {
		t.Fatal("Save mutated input collections")
	}
	settings.FilesExclude = []string{}
	settings.TerminalEnv = map[string]string{}
	settings.LSPServers["go"] = []string{}
	assertLoadedSettings(t, path, settings, nil)
}

func saveAndCheck(t *testing.T, path string, settings Settings, want string) {
	t.Helper()
	if err := Save(path, settings); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("Save wrote:\n%s\nwant:\n%s", data, want)
	}
}

func assertLoadedSettings(t *testing.T, path string, want Settings, warningKeys []string) {
	t.Helper()
	got, warnings, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %+v, error = %v, want %+v", got, err, want)
	}
	if len(warnings) != len(warningKeys) {
		t.Fatalf("Load warnings = %v, want keys %v", warnings, warningKeys)
	}
	for i, key := range warningKeys {
		if warnings[i].Key != key {
			t.Errorf("warning %d = %+v, want key %s", i, warnings[i], key)
		}
	}
}

func TestSaveRetiresAppearanceAndPreset(t *testing.T) {
	path := writeSettings(t, `{
   "workbench.colorTheme":"hush-light",
   "workbench.colorCustomizations":{"editor.background":"#fff"},
   "workbench.tabsWrap":true,
   "workbench.keymap":"jetbrains",
   "editor.fontSize":16,
   "external.option":2
 }`)
	current, warnings, err := Load(path)
	if err != nil || len(warnings) != 1 || warnings[0].Key != "external.option" {
		t.Fatalf("old settings: %v, %v", warnings, err)
	}
	if err := Save(path, current); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "workbench.") || !strings.Contains(string(data), "external.option") || current.EditorFontSize != 16 {
		t.Fatalf("retired settings: %s, %v", data, err)
	}
}
