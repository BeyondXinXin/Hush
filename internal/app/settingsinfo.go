package app

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

const (
	hushRepoURL    = "https://github.com/BeyondXinXin/Hush"
	hushIssuesURL  = hushRepoURL + "/issues"
	hushLicenseURL = hushRepoURL + "/blob/main/LICENSE"
)

func (w *Workbench) aboutSettings(c *ui.Context, p *theme.Palette) {
	ui.Column(c).Padding(theme.Space12, 0).Gap(theme.Space12).AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).Gap(theme.Space16).Children(func() {
			ui.Image(c, icons.Logo).Size(theme.AboutLogoSize, theme.AboutLogoSize).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(theme.Space4).Children(func() {
				ui.Text(c, locales.AppName()).FontSize(theme.FontTitle).FontWeight(theme.WeightSemibold).TextColor(p.Text)
				ui.Text(c, locales.SettingsAboutVersion(w.opts.AppVersion)).FontSize(theme.FontSmall).TextColor(p.Text2)
			})
		})
		ui.Text(c, locales.SettingsAboutDescription()).FontSize(theme.FontBody).TextColor(p.Text2)
		ui.Column(c).Gap(theme.Space2).AlignItems(ui.Stretch).Children(func() {
			w.aboutLink(c.Key("report-issue"), p, locales.SettingsReportIssue(), hushIssuesURL, icons.Bug)
			w.aboutLink(c.Key("license"), p, locales.SettingsLicense(), hushLicenseURL, icons.License)
		})
	})
}

func (w *Workbench) aboutLink(c *ui.Context, p *theme.Palette, label, url string, icon *ui.SVG) {
	b := ui.ButtonBase(c).Height(theme.SettingsNavItemH).Padding(0, theme.Space8).Gap(theme.Space8).
		Radius(theme.RadiusS).Label(label).Role(ui.RoleLink).Cursor(ui.CursorPointer)
	if b.Hovered() || b.Pressed() {
		b.Background(p.Hover)
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(theme.IconSize).TextColor(p.Text2).Shrink(0)
		ui.Text(c, label).FontSize(theme.FontUI).TextColor(p.Text).Grow(1).MinWidth(0).SingleLine()
		ui.Icon(c, icons.ExternalLink).FontSize(theme.IconSmall).TextColor(p.Text3).Shrink(0)
	})
	b.OnClick(func() { w.services.OpenURL(url) })
}
