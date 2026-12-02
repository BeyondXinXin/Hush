package mygo

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/internal/l10n"
	"github.com/BeyondXinXin/Hush/internal/mygo/internal/platform"
)

// The labels menu items take from their role (MenuItem.Role) are MyGo's
// own strings: they say the language the app shows (App.Locale), and an
// item whose label is its role's says the new language's when it changes.

// menuMessages returns MyGo's own strings, which the labels of roles are,
// in the language the app shows; in its own language before it worked out
// which (App.Locale).
func menuMessages() l10n.Messages { return l10n.In(uiLocale) }

// platformTexts returns the words the backends say of their own in a
// language (platform.Texts).
func platformTexts(locale string) platform.Texts {
	tx := l10n.In(locale)
	return platform.Texts{OK: tx.Ok(), Cancel: tx.Cancel(), Open: tx.Open(), Save: tx.Save(),
		SelectFolder: tx.SelectFolder(), About: tx.MenuAbout("\x00")}
}
