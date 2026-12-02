package app

import (
	"context"
	"strconv"
	"time"

	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/lsp"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

type tabOutline struct {
	buffer    *editor.Buffer
	version   uint64
	path      string
	due       time.Time
	cancel    context.CancelFunc
	loaded    bool
	err       error
	items     []lsp.DocumentSymbol
	caret     int
	trail     []*lsp.DocumentSymbol
	menuFirst *lsp.DocumentSymbol
	menuItems []menuEntry
}

func (t *docTab) discardOutline() {
	if t.outline != nil && t.outline.cancel != nil {
		t.outline.cancel()
	}
	t.outline = nil
}

// Only visible documents with a ready provider request an outline. Cursor
// movement uses cached ranges, and typing defers the next request.
func (w *Workbench) documentOutline(c *ui.Context, t *docTab) *tabOutline {
	status, ok := selectLSPStatusForLang(w.lsp.statuses, t.lspLang)
	if !t.lspOpen || w.lsp.mgr == nil || !ok || status.State != lsp.Ready || !status.DocumentSymbols {
		t.discardOutline()
		return nil
	}
	buf := t.st.Buffer
	version := buf.Version()
	o := t.outline
	if o == nil || o.buffer != buf || o.version != version || o.path != t.path {
		t.discardOutline()
		t.outline = &tabOutline{buffer: buf, version: version, path: t.path, caret: -1}
		if o != nil {
			t.outline.due = time.Now().Add(300 * time.Millisecond)
		}
		o = t.outline
	}
	if o.loaded || o.cancel != nil {
		return o
	}
	if wait := time.Until(o.due); wait > 0 {
		c.After(wait)
		return o
	}
	w.syncTabDocument(t)
	mgr := w.lsp.mgr
	ctx, cancel := context.WithTimeout(w.ctx, 5*time.Second)
	o.cancel = cancel
	go func() {
		defer cancel()
		items, err := mgr.DocumentSymbols(ctx, o.path)
		w.updateLive(func() {
			if t.outline == o && t.path == o.path && buf.Version() == version {
				o.loaded, o.items, o.err, o.cancel = true, items, err, nil
			}
		})
	}()
	return o
}

func (o *tabOutline) at(offset int) []*lsp.DocumentSymbol {
	if !o.loaded || offset == o.caret {
		return o.trail
	}
	o.caret, o.trail = offset, o.trail[:0]
	for items := o.items; len(items) > 0; {
		var current *lsp.DocumentSymbol
		for i := range items {
			r := items[i].Range
			if offset >= r.Start && offset < r.End {
				current = &items[i]
				break
			}
		}
		if current == nil {
			break
		}
		o.trail = append(o.trail, current)
		items = current.Children
	}
	return o.trail
}

func (w *Workbench) symbolCrumbs(c *ui.Context, p *theme.Palette, t *docTab) {
	if !lspEligible(t) || lsp.LanguageForPath(t.path) == "" {
		return
	}
	o := w.documentOutline(c, t)
	var trail []*lsp.DocumentSymbol
	var items []lsp.DocumentSymbol
	if o != nil {
		trail = o.at(t.st.Cursor())
		items = o.items
	}
	for depth := 0; depth < max(1, len(trail)); depth++ {
		crumbSeparator(c, p)
		label, shown := locales.BreadcrumbSymbols(), "…"
		if len(trail) > 0 {
			label, shown = trail[depth].Name, trail[depth].Name
		}
		id := "symbols-" + strconv.Itoa(t.id) + "-" + t.path + "-" + strconv.Itoa(depth)
		b := crumbButton(c.Key(id), p, label, locales.BreadcrumbSymbols())
		b.Children(func() {
			if len(trail) > 0 {
				ui.Icon(c, symbolIcon(trail[depth].Kind)).FontSize(theme.PathIconSize)
			}
			ui.Text(c, shown).SingleLine()
		})
		w.popupMenu(c, p, b, popupMenuOptions{ID: id, MaxHeight: theme.MenuMaxHeight}, func() []menuEntry {
			return w.symbolMenuEntries(t, o, items)
		})
		if len(trail) > 0 {
			items = trail[depth].Children
		}
	}
}

func (w *Workbench) symbolMenuEntries(t *docTab, o *tabOutline, items []lsp.DocumentSymbol) []menuEntry {
	switch {
	case o == nil:
		return []menuEntry{{Label: locales.BreadcrumbNoProvider(), Disabled: true}}
	case !o.loaded:
		return []menuEntry{{Label: locales.BreadcrumbLoading(), Disabled: true}}
	case o.err != nil:
		return []menuEntry{{Label: locales.BreadcrumbSymbolError(o.err.Error()), Disabled: true}}
	case len(items) == 0:
		return []menuEntry{{Label: locales.BreadcrumbNoSymbols(), Disabled: true}}
	case o.menuFirst == &items[0]:
		return o.menuItems
	}
	var entries []menuEntry
	var add func([]lsp.DocumentSymbol, string)
	add = func(symbols []lsp.DocumentSymbol, parent string) {
		for _, symbol := range symbols {
			entries = append(entries, menuEntry{
				Icon: symbolIcon(symbol.Kind), Label: symbol.Name, InlineNote: parent,
				Do: func() {
					if t.outline != o || t.st.Buffer.Version() != o.version {
						return
					}
					w.activate(t.id, true)
					t.st.GoTo(t.st.Buffer.Pos(symbol.Selection.Start))
					w.focusGroupPending = t.group + 1
				},
			})
			add(symbol.Children, symbol.Name)
		}
	}
	add(items, "")
	o.menuFirst, o.menuItems = &items[0], entries
	return entries
}

func symbolIcon(kind int) *ui.SVG {
	switch kind {
	case 2, 3, 4:
		return icons.KindModule
	case 6, 9, 12:
		return icons.KindFunction
	case 5, 10, 23, 26:
		return icons.KindType
	case 11:
		return icons.KindInterface
	case 7, 8:
		return icons.KindField
	case 13:
		return icons.KindVariable
	case 14, 22:
		return icons.KindConstant
	default:
		return icons.Code
	}
}
