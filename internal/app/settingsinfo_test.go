package app

import (
	"slices"
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/locales"
)

func TestAboutSettingsLinks(t *testing.T) {
	w := New(Options{AppVersion: "1.2.3"})
	t.Cleanup(w.shutdown)
	w.openSettingsPage()
	tt := ui.NewTester(w.View, 1000, 720)
	tt.Frame()
	if err := tt.Click(locales.SettingsCatAbout()); err != nil {
		t.Fatal(err)
	}
	for _, link := range []struct{ label, url string }{
		{locales.SettingsReportIssue(), hushIssuesURL},
		{locales.SettingsLicense(), hushLicenseURL},
	} {
		if _, ok := tt.AccessByRole(ui.RoleLink, link.label); !ok {
			t.Fatalf("missing accessible link %q", link.label)
		}
		if err := tt.Click(link.label); err != nil {
			t.Fatal(err)
		}
		if urls := tt.OpenedURLs(); !slices.Contains(urls, link.url) {
			t.Errorf("opened URLs = %v, want %q", urls, link.url)
		}
	}
}

func TestSettingsFilterIncludesAbout(t *testing.T) {
	const version = "1.2.3"
	w := New(Options{AppVersion: version})
	t.Cleanup(w.shutdown)
	w.page.cat = catEditor
	w.openSettingsPage()
	tt := ui.NewTester(w.View, 1000, 720)
	for _, filter := range []string{locales.AppName(), version, locales.SettingsReportIssue()} {
		w.page.filter = filter
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleLink, locales.SettingsReportIssue()); !ok {
			t.Errorf("filter %q did not show About", filter)
		}
	}

	w.page.filter = "update."
	tt.Frame()
	if _, ok := tt.Find(locales.SettingsNoMatch()); !ok {
		t.Fatal("removed update settings still match the filter")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, locales.SettingsReportIssue()); ok {
		t.Errorf("filter %q unexpectedly showed About", w.page.filter)
	}
}
