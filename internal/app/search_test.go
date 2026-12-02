package app

import (
	"slices"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/search"
	"github.com/BeyondXinXin/Hush/internal/settings"
)

func TestTextEdit(t *testing.T) {
	tests := []struct{ old, new string }{
		{"abc", "abc"},
		{"abc  \n", "abc\n"},
		{"abc", "abc\n"},
		{"", "x"},
		{"x", ""},
		{"héllo", "hallo"},
		{"日本語", "日本人語"},
		{"aaa", "aa"},
	}
	for _, tt := range tests {
		e := textEdit(tt.old, tt.new)
		if e.Start < 0 || e.End < e.Start || e.End > len(tt.old) {
			t.Fatalf("textEdit(%q, %q) = %+v: out of range", tt.old, tt.new, e)
		}
		if got := tt.old[:e.Start] + e.Text + tt.old[e.End:]; got != tt.new {
			t.Fatalf("textEdit(%q, %q) = %+v, which gives %q", tt.old, tt.new, e, got)
		}
	}
}

func TestGlobs(t *testing.T) {
	if got := globs(" *.go, ,src/** ,"); !slices.Equal(got, []string{"*.go", "src/**"}) {
		t.Fatalf("globs = %q", got)
	}
	if got := globs(""); got != nil {
		t.Fatalf("globs of nothing = %q", got)
	}
}

func TestPreviewParts(t *testing.T) {
	before, match, after := previewParts(search.Match{Preview: "\t\tx := foo(1)", PreviewCol: 7, Len: 3})
	if before != "x := " || match != "foo" || after != "(1)" {
		t.Fatalf("previewParts = %q, %q, %q", before, match, after)
	}
	long := "0123456789012345678901234567890123456789foo"
	before, match, _ = previewParts(search.Match{Preview: long, PreviewCol: 40, Len: 3})
	if match != "foo" || before != "…"+long[40-previewLead:40] {
		t.Fatalf("previewParts cut %q", before)
	}
	_, match, after = previewParts(search.Match{Preview: "ab", PreviewCol: 1, Len: 9})
	if match != "b" || after != "" {
		t.Fatalf("previewParts past the end = %q, %q", match, after)
	}
}

func TestCategoryOf(t *testing.T) {
	for _, k := range settings.Keys() {
		if _, ok := settingTexts[k.Key]; !ok {
			t.Errorf("setting %s has no name", k.Key)
		}
	}
	if categoryOf("workbench.colorTheme") != catCount || categoryOf("lsp.enabled") != catLSP ||
		categoryOf("files.eol") != catFiles {
		t.Fatal("categoryOf puts keys in the wrong categories")
	}
}

func TestSettingFields(t *testing.T) {
	s := settings.Defaults()
	for _, k := range settings.Keys() {
		kinds := 0
		if boolSetting(&s, k.Key) != nil {
			kinds++
		}
		if stringSetting(&s, k.Key) != nil {
			kinds++
		}
		if listSetting(&s, k.Key) != nil {
			kinds++
		}
		if _, _, _, ok := numberRange(k.Key); ok {
			kinds++
		}
		if kinds > 1 {
			t.Errorf("setting %s has %d kinds", k.Key, kinds)
		}
	}
	setNumberSetting(&s, "editor.tabSize", 8)
	if s.EditorTabSize != 8 || numberSetting(&s, "editor.tabSize") != 8 {
		t.Fatal("setNumberSetting did not set editor.tabSize")
	}
}

func TestCloneSettings(t *testing.T) {
	s := settings.Defaults()
	s.FilesExclude = []string{"a"}
	s.LSPServers = map[string][]string{"go": {"gopls"}}
	c := cloneSettings(s)
	c.FilesExclude[0] = "b"
	c.LSPServers["go"][0] = "x"
	if s.FilesExclude[0] != "a" || s.LSPServers["go"][0] != "gopls" {
		t.Fatal("cloneSettings shares lists with the original")
	}
}
