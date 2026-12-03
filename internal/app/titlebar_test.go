package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestTitleBarNavigation(t *testing.T) {
	for _, width := range []int{theme.WindowMinWidth, theme.WindowWidth} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w := New(Options{UserData: t.TempDir()})
			t.Cleanup(w.shutdown)
			tt := ui.NewTester(w.View, width, 720)
			const controls = 138
			captionHeight := float32(windowOptions(mygo.DevToolsDisabled).TitleBarHeight)
			tt.SetTitleBar(ui.TitleBar{Height: captionHeight, Right: controls})
			if width == theme.WindowWidth {
				tt.SetScale(1.75)
			}
			tt.Frame()
			right := float32(0)
			for _, label := range []string{locales.AppName(), locales.ViewFiles(), locales.ViewSearch(), "书签", locales.NavigationConsole(), locales.NavigationSettings()} {
				r, ok := tt.Find(label)
				if !ok || r.W <= 0 || r.X < right || r.Y < 0 || r.Y+r.H > theme.TitleBarHeight {
					t.Fatalf("title bar item %s has unexpected bounds %+v, previous right %f", label, r, right)
				}
				if math.Abs(float64(r.Y+r.H/2-captionHeight/2)) > 0.5 {
					t.Fatalf("%s center %g does not match native caption center %g", label, r.Y+r.H/2, captionHeight/2)
				}
				right = r.X + r.W
			}
			if right > float32(width-controls) {
				t.Fatal("navigation overlaps native caption buttons")
			}
			if _, ok := tt.AccessByRole(ui.RoleMenuButton, "文件"); ok {
				t.Fatal("obsolete File menu is visible")
			}
			if _, ok := tt.Find("应用菜单"); ok {
				t.Fatal("obsolete menu is visible")
			}
			for _, removed := range []string{"跳转到文件、命令、符号…", "检查更新…"} {
				if _, ok := tt.Find(removed); ok {
					t.Fatalf("removed title bar control %q is visible", removed)
				}
			}
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			click(locales.ViewFiles())
			if !w.leftOpen || w.view != viewFiles {
				t.Fatal("file panel did not open")
			}
			panel, ok := tt.AccessByRole(ui.RoleComplementary, "")
			if !ok || panel.Bounds.X != 0 {
				t.Fatalf("left panel does not start at the window edge: %+v", panel.Bounds)
			}
			click(locales.ViewSearch())
			if !w.leftOpen || w.view != viewSearch {
				t.Fatal("file panel did not switch to search")
			}
			click(locales.ViewSearch())
			if w.leftOpen {
				t.Fatal("search panel did not close")
			}
			w.term.sessions = []*termSession{{id: 1, dir: t.TempDir()}}
			w.term.active = 1
			click(locales.NavigationConsole())
			if !w.bottomOpen || w.section != sectionTerminal {
				t.Fatal("console did not open")
			}
			click(locales.NavigationConsole())
			if w.bottomOpen {
				t.Fatal("console did not close")
			}
			click(locales.NavigationSettings())
			settingsTab := w.activeTab()
			if settingsTab == nil || settingsTab.kind != kindSettings || w.menu.id != "" {
				t.Fatal("settings button did not open the page directly")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, locales.ActionOpenSettingsJSON()); !ok {
				t.Fatal("settings page is missing its JSON button")
			}
			click(locales.NavigationSettings())
			if w.activeTab() != settingsTab || len(w.tabs) != 1 {
				t.Fatal("clicking settings again did not reuse the tab")
			}
		})
	}
}
