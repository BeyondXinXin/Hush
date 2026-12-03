package app

import (
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/update"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestSettingsAboutUpdate(t *testing.T) {
	quits := 0
	u := &editorUpdates{refresh: func() {}, quit: func() { quits++ }}
	w := New(Options{AppVersion: "1.2.3", updates: u})
	t.Cleanup(w.shutdown)
	w.openSettingsPage()
	tt := ui.NewTester(w.View, 1000, 720)
	tt.Frame()
	if err := tt.Click(locales.SettingsCatAbout()); err != nil {
		t.Fatal(err)
	}
	for _, filter := range []string{"", locales.AppName(), "1.2.3", locales.SettingsCheckUpdates()} {
		w.page.filter = filter
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, locales.SettingsCheckUpdates()); !ok {
			t.Fatalf("missing update button for filter %q", filter)
		}
	}
	u.available = &update.Release{Version: "1.2.4"}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "下载更新"); !ok || u.busy || quits != 0 {
		t.Fatal("showing an available release must wait for a manual download")
	}
	u.pending = &update.Pending{}
	tt.Frame()
	if quits != 0 || u.restarting {
		t.Fatal("downloaded release must wait for a manual restart")
	}
	if err := tt.Click("重启并更新"); err != nil || quits != 1 || !u.restarting {
		t.Fatalf("restart click: %v, quits %d", err, quits)
	}
	u.cancelRestart()
	if u.restarting || u.pending == nil {
		t.Fatal("canceling quit should retain the downloaded update for retry")
	}
}
