package archtest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestChineseInterface(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en-XA")
	dir := t.TempDir()
	t.Setenv("HUSH_USER_DATA", dir)
	if err := os.WriteFile(filepath.Join(dir, "locale"), []byte("en"), 0600); err != nil {
		t.Fatal(err)
	}
	if langs := locales.Catalog.Languages(); !slices.Equal(langs, []string{"zh-Hans"}) {
		t.Fatalf("embedded languages = %v", langs)
	}
	if mygo.App.Locale() != "zh-Hans" || locales.SettingsCatEditor() != "编辑器" {
		t.Fatalf("unexpected interface language: %s, %q", mygo.App.Locale(), locales.SettingsCatEditor())
	}
}
