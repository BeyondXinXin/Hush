package app

import (
	"slices"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/product"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// closeRequest is tabs to close, some with unsaved changes: the dialog
// asks about those, then closes them all, and then runs what waited for
// them, as closing the window.
type closeRequest struct {
	ids, dirty  []int
	saveSession bool
	then        func()
	cancel      func()
	approve     func(quitApproval)
}

func (req *closeRequest) cancelClose() {
	if req != nil && req.cancel != nil {
		req.cancel()
	}
}

// askClose closes the tabs of ids and runs then, asking first when some
// have unsaved changes.
func (w *Workbench) askClose(ids []int, then func()) {
	w.askCloseWithSave(ids, false, then)
}

// dirtyTabsForClose returns one representative tab ID per dirty buffer that
// would lose unsaved changes if all tabs in ids were closed. When another view
// of the same shared *editor.Buffer remains open outside ids, closing this tab
// does not prompt.
func (w *Workbench) dirtyTabsForClose(ids []int) []int {
	closing := make(map[int]bool, len(ids))
	for _, id := range ids {
		closing[id] = true
	}
	survivingBuf := make(map[*editor.Buffer]bool)
	survivingMetaDirty := make(map[*editor.Buffer]bool)
	for _, t := range w.tabs {
		if !closing[t.id] && t.st != nil && t.st.Buffer != nil {
			survivingBuf[t.st.Buffer] = true
			if t.metaDirty {
				survivingMetaDirty[t.st.Buffer] = true
			}
		}
	}
	seenBuf := make(map[*editor.Buffer]bool)
	var dirty []int
	for _, id := range ids {
		t := w.tab(id)
		if t == nil || !t.needsClosePrompt() {
			continue
		}
		if t.st != nil && t.st.Buffer != nil {
			if survivingBuf[t.st.Buffer] && (!t.metaDirty || survivingMetaDirty[t.st.Buffer]) {
				continue
			}
			if seenBuf[t.st.Buffer] {
				continue
			}
			seenBuf[t.st.Buffer] = true
		}
		dirty = append(dirty, id)
	}
	return dirty
}

// askCloseWithSave closes the tabs of ids and runs then; when saveSession is
// true, the workspace session is flushed before tabs are dropped (used when
// switching folders or closing the window).
func (w *Workbench) askCloseWithSave(ids []int, saveSession bool, then func()) {
	w.requestClose(&closeRequest{ids: ids, saveSession: saveSession, then: then})
}

func (w *Workbench) pendingClose() *closeRequest {
	if w.confirm != nil {
		return w.confirm
	}
	if w.draftClosing != nil {
		return w.draftClosing.closeRequest
	}
	return w.closing
}

func (w *Workbench) requestClose(req *closeRequest) {
	if w.pendingClose() != nil {
		req.cancelClose()
		return
	}
	w.closing = req
	w.continueClose()
}

func (w *Workbench) finishClose(req *closeRequest) {
	if req.approve != nil {
		w.approveQuit(req)
		return
	}
	if w.drafts != nil || w.standaloneDrafts != nil {
		w.closeAfterDrafts(req)
		return
	}
	w.finalizeClose(req)
}

func (w *Workbench) finalizeClose(req *closeRequest) {
	w.dropTabs(req.ids)
	if req.then != nil {
		req.then()
	}
}

// saveAndClose saves the tabs the request asks about, and closes them
// once saved.
func (w *Workbench) saveAndClose(req *closeRequest) {
	w.confirm, w.closing = nil, req
	for _, id := range req.dirty {
		if t := w.tab(id); t != nil {
			w.save(t)
		}
	}
	w.continueClose()
}

// continueClose closes the tabs of the request waiting for its saves,
// once they are all done.
func (w *Workbench) continueClose() {
	req := w.closing
	if req == nil {
		return
	}
	if req.saveSession {
		req.ids = w.tabIDs()
	}
	if w.closeBlockedByIO(req.ids) {
		return
	}
	w.closing = nil
	if req.dirty = w.dirtyTabsForClose(req.ids); len(req.dirty) != 0 {
		w.confirm = req
		w.showSavePrompt(req)
		return
	}
	w.finishClose(req)
}

func (w *Workbench) closeBlockedByIO(ids []int) bool {
	for _, id := range ids {
		if t := w.tab(id); t != nil && (w.savingTab(t) != nil || w.tree.changingPath(t.path)) {
			return true
		}
	}
	return false
}

func (w *Workbench) canCloseImmediately() bool {
	ids := w.tabIDs()
	return len(w.dirtyTabsForClose(ids)) == 0 && !w.closeBlockedByIO(ids) && !w.draftsNeedClose()
}

func (w *Workbench) discardClose(req *closeRequest) {
	if req.saveSession {
		ids := w.tabIDs()
		for _, id := range w.dirtyTabsForClose(ids) {
			if !slices.Contains(req.dirty, id) {
				w.confirm = nil
				w.requestClose(req)
				return
			}
		}
		req.ids = ids
	}
	w.confirm = nil
	w.finishClose(req)
}

// abortClose gives up the request waiting for t's save, which failed.
func (w *Workbench) abortClose(t *docTab) {
	if req := w.closing; req != nil {
		for _, peer := range append(w.peerTabs(t), t) {
			if slices.Contains(req.ids, peer.id) {
				w.closing = nil
				req.cancelClose()
				return
			}
		}
	}
}

// quitWindow and quitApp close the window and quit, once the tabs closed.
func (w *Workbench) quitWindow() {
	w.allowClose = true
	if w.win != nil {
		w.win.Close()
	}
}

func (w *Workbench) quitApp() {
	if w.host != nil {
		w.host.requestQuit()
	}
}

// Queue the modal loop after the current input/build callback has returned.
func (w *Workbench) showSavePrompt(req *closeRequest) {
	w.updateLive(func() {
		if w.confirm != req {
			return
		}
		result, err := mygo.Dialog.Message(w.savePrompt(req))
		if w.shutDown || w.confirm != req {
			return
		}
		if err != nil {
			w.toast(locales.SavePromptFailed(err.Error()))
			result.Button = closeCancel
		}
		w.answerSavePrompt(req, result.Button)
	})
}

const (
	closeSave = iota
	closeDiscard
	closeCancel
)

func (w *Workbench) canSaveForClose(req *closeRequest) bool {
	for _, id := range req.dirty {
		if t := w.tab(id); t != nil && (!t.canSaveOriginal() || t.conflict && !t.deleted) {
			return false
		}
	}
	return true
}

func (w *Workbench) savePrompt(req *closeRequest) mygo.MessageOptions {
	p := mygo.MessageOptions{
		Parent: w.win, Type: mygo.MessageWarning, Title: product.Name,
		Detail: locales.ConfirmCloseHint(), DefaultButton: closeSave, CancelButton: closeCancel,
		Buttons: []string{locales.ActionSave() + "(&S)", locales.ActionDontSave() + "(&N)", locales.ActionCancel()},
	}
	if !w.canSaveForClose(req) {
		p.DisabledButtons = []int{closeSave}
		p.DefaultButton = closeCancel
	}
	const visibleFiles = 10
	var names []string
	count := 0
	for _, id := range req.dirty {
		if t := w.tab(id); t != nil {
			count++
			if count <= visibleFiles {
				names = append(names, t.name())
			}
		}
	}
	if count == 1 {
		p.Message = locales.ConfirmCloseOne(names[0])
	} else {
		p.Message = locales.ConfirmCloseMany(count)
		if count > visibleFiles {
			names = append(names, locales.ConfirmCloseRemaining(count-visibleFiles))
		}
		p.Detail = strings.Join(names, "\n") + "\n\n" + p.Detail
		p.Buttons[closeSave] = locales.ActionSaveAll() + "(&S)"
	}
	return p
}

func (w *Workbench) answerSavePrompt(req *closeRequest, choice int) {
	switch choice {
	case closeSave:
		// Disk events may have changed a document while the native modal loop was running.
		if w.canSaveForClose(req) {
			w.saveAndClose(req)
			return
		}
		w.confirm = nil
		w.requestClose(req)
	case closeDiscard:
		w.discardClose(req)
	default:
		w.confirm = nil
		req.cancelClose()
	}
}

// askRequest is a dialog asking to confirm an action, or, without do,
// telling of a failure.
type askRequest struct {
	title, body string
	// confirm names the action's button, danger colors it as
	// destructive; Cancel has the focus.
	confirm string
	danger  bool
	do      func()
	open    bool
}

// askDialog shows the dialog of w.ask.
func (w *Workbench) askDialog(c *ui.Context, p *theme.Palette) {
	req := w.ask
	if req == nil {
		return
	}
	ui.DialogBase(c.Key("ask"), &req.open, func(backdrop, panel ui.Element) {
		backdrop.Background(p.Shadow.Alpha(theme.ScrimAlpha))
		theme.ShadowDialog.On(panel, p).Width(theme.DialogWidth).Padding(theme.Space20).Gap(theme.Space8).
			Radius(theme.RadiusXL).Background(p.Elev).Border(theme.Hairline, p.Line).AlignItems(ui.Stretch).
			Role(ui.RoleAlertDialog).Label(req.title)
		panel.Children(func() {
			ui.Text(c, req.title).FontSize(theme.FontTitle).FontWeight(theme.WeightSemibold).TextColor(p.Text)
			if req.body != "" {
				ui.Text(c, req.body).FontSize(theme.FontUI).TextColor(p.Text2)
			}
			ui.Row(c).Gap(theme.Space8).Margin(theme.Space12, 0, 0, 0).Children(func() {
				ui.Spacer(c)
				if req.do == nil {
					textButton(c.Key("ask-ok"), p, locales.ActionOK(), buttonPrimary).AutoFocus().
						OnClick(func() { w.ask = nil })
					return
				}
				textButton(c.Key("ask-cancel"), p, locales.ActionCancel(), buttonNormal).AutoFocus().
					OnClick(func() { w.ask = nil })
				kind := buttonPrimary
				if req.danger {
					kind = buttonDanger
				}
				textButton(c.Key("ask-confirm"), p, req.confirm, kind).OnClick(func() {
					w.ask = nil
					req.do()
				})
			})
		})
	})
	if !req.open && w.ask == req {
		w.ask = nil
	}
}

// buttonKind is the look of a text button.
type buttonKind int

const (
	buttonNormal buttonKind = iota
	buttonPrimary
	buttonDanger
	// buttonSmall and buttonSmallPrimary sit in banners.
	buttonSmall
	buttonSmallPrimary
	buttonSmallDisabled
)

// textButton is a button of text, for the main actions of dialogs, pages
// and banners.
func textButton(c *ui.Context, p *theme.Palette, label string, kind buttonKind) ui.Element {
	b := ui.ButtonBase(c).Height(theme.ButtonHeight).Padding(0, theme.Space12).Radius(theme.RadiusM).
		Border(theme.Hairline, p.Line).Background(p.Elev).Label(label)
	if kind >= buttonSmall {
		b.Height(theme.ButtonSmallHeight).Padding(0, theme.Space8).Radius(theme.RadiusS)
	}
	hover := b.Hovered() || b.Pressed()
	color := p.Text
	switch kind {
	case buttonPrimary, buttonSmallPrimary:
		b.Background(p.Accent).BorderColor(p.Accent)
		color = p.OnAccent
		if hover {
			b.Background(p.Hover.Over(p.Accent))
		}
	case buttonSmallDisabled:
		b.Disabled(true)
		color = p.Text3
		hover = false
	case buttonDanger:
		color = p.Deleted
		if hover {
			b.Background(p.ErrSoft.Over(p.Elev))
		}
	default:
		if hover {
			b.Background(p.Hover.Over(p.Elev))
		}
	}
	if kind != buttonSmallDisabled {
		b.Cursor(ui.CursorPointer)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(theme.FontUI).FontWeight(theme.WeightSemibold).TextColor(color).SingleLine()
	})
	return b
}

// setButtonDisabled sets disabled on a clickable control and keeps its hover
// cursor aligned with its interactive state: CursorDefault when disabled and
// CursorPointer when enabled.
func setButtonDisabled(el ui.Element, disabled bool) ui.Element {
	el.Disabled(disabled)
	if disabled {
		el.Cursor(ui.CursorDefault)
	} else {
		el.Cursor(ui.CursorPointer)
	}
	return el
}
