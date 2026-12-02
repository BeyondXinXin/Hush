package mygo

import (
	"sync/atomic"
	"time"

	"github.com/BeyondXinXin/Hush/internal/mygo/i18n"
	"github.com/BeyondXinXin/Hush/internal/mygo/internal/platform"
)

const uiLocale = "zh-Hans"

type Region = i18n.Region

var systemRegion atomic.Pointer[Region]

func init() { i18n.SetLocaleFunc(App.Locale) }

func (a *Application) Locale() string { return uiLocale }
func appRightToLeft() bool            { return false }
func appDir() string                  { return "ltr" }

// Regional date and time preferences are independent of the interface language.
func (a *Application) Region() Region {
	if r := systemRegion.Load(); r != nil {
		return *r
	}
	return Region{Locale: uiLocale, FirstWeekday: time.Monday, HourCycle: 24}
}

func (a *Application) startLocale() {
	ctl := backend().App()
	a.refreshRegion()
	platform.SetTexts(platformTexts(uiLocale))
	ctl.SetLanguages([]string{uiLocale}, false)
}

func (a *Application) refreshRegion() {
	formats := backend().App().Region()
	locale := i18n.Normalize(formats.Locale)
	if locale == "" {
		locale = uiLocale
	}
	r := Region{Locale: locale, FirstWeekday: i18n.FirstWeekday(locale), HourCycle: formats.HourCycle}
	if formats.FirstWeekday >= 0 && formats.FirstWeekday <= 6 {
		r.FirstWeekday = time.Weekday(formats.FirstWeekday)
	}
	if r.HourCycle != 12 && r.HourCycle != 24 {
		r.HourCycle = i18n.HourCycle(locale)
	}
	before := systemRegion.Swap(&r)
	if before != nil && *before != r {
		contentLocaleChanged()
	}
}

func (a *Application) localeChangedFromSystem() { postMain(a.refreshRegion) }
