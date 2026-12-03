package app

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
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
		ui.Row(c).Gap(theme.Space12).Children(func() {
			u := w.opts.updates
			label := locales.SettingsCheckUpdates()
			if u != nil && u.pending != nil {
				label = "重启并更新"
			} else if u != nil && u.available != nil {
				label = "下载更新"
			}
			button := textButton(c.Key("check-update"), p, label, buttonNormal)
			if u != nil {
				button.Disabled(u.busy || u.restarting).OnClick(u.advance)
				if u.status != "" {
					ui.Text(c, u.status).FontSize(theme.FontSmall).TextColor(p.Text2).MinWidth(0)
				}
			}
		})
	})
}
