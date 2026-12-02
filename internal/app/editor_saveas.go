package app

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/fsutil"
	"github.com/BeyondXinXin/Hush/locales"
)

const actionSaveAs = "file.saveAs"

func (t *docTab) canSaveAs() bool {
	return t != nil && t.kind == kindText && t.st != nil
}

func (w *Workbench) saveAsActive() {
	w.saveAs(w.activeTab())
}

func (w *Workbench) saveAs(t *docTab) {
	if !t.canSaveAs() || w.savingTab(t) != nil || w.win == nil {
		return
	}
	t.saving = true
	w.saveAsQueue = append(w.saveAsQueue, t)
	if len(w.saveAsQueue) == 1 {
		w.pickSaveAs(t)
	}
}

func (w *Workbench) pickSaveAs(t *docTab) {
	win, source := w.win, snapshotReload(t)
	dir, name := filepath.Dir(source.path), t.name()
	if t.untitled == 0 {
		ext := filepath.Ext(name)
		name = locales.SaveAsCopyName(strings.TrimSuffix(name, ext)) + ext
	} else if w.ws != nil {
		dir = w.ws.Root()
	}
	opts := mygo.SaveDialogOptions{
		Parent: win, Title: locales.ActionFileSaveAs(), ButtonLabel: locales.ActionSave(),
		DefaultPath: filepath.Join(dir, name), CreateDirectories: true,
	}
	go func() {
		path, err := mygo.Dialog.Save(opts)
		w.update(func() {
			remaining := w.saveAsQueue[1:]
			w.saveAsQueue = remaining
			if err != nil || path == "" {
				w.saveAsQueue = nil
				for _, queued := range remaining {
					w.abortClose(queued)
					w.endSaveAs(queued)
				}
			}
			w.saveAsPicked(t, source, path, err)
			if len(w.saveAsQueue) != 0 {
				w.pickSaveAs(w.saveAsQueue[0])
			}
		})
	}()
}

func (w *Workbench) saveAsPicked(t *docTab, source reloadSnapshot, path string, err error) {
	if err != nil || path == "" || !w.isSameDocument(t, source) {
		w.abortClose(t)
		w.endSaveAs(t)
		if err != nil {
			w.reportSaveAsFailure(t.name(), err)
		}
		return
	}
	path = filepath.Clean(path)
	if fsutil.EqualPath(path, source.path) || w.tabForPath(path) != nil {
		w.abortClose(t)
		w.endSaveAs(t)
		w.reportSaveAsFailure(filepath.Base(path), document.ErrConflict)
		return
	}
	finish := w.beginFileChange([]string{path})
	if finish == nil {
		w.abortClose(t)
		w.endSaveAs(t)
		return
	}
	before := snapshotReload(t)
	result := w.prepareSave(t, before)
	dest := document.File{Path: path}
	if t.untitled != 0 && w.ws != nil && filepath.IsLocal(w.relPath(path)) {
		dest.Workspace = w.ws
	}
	opts := document.SaveOptions{TrimTrailingSpace: w.set.FilesTrimTrailing, FinalNewline: w.set.FilesFinalNewline}
	go func() {
		result = result.writeFile(dest, document.Stamp{}, opts)
		w.update(func() {
			defer finish()
			w.savedAs(t, path, result)
		})
	}()
}

func (w *Workbench) endSaveAs(t *docTab) {
	recheck := t.recheck
	t.saving, t.recheck, t.saveAgain = false, false, false
	if recheck && w.hasTab(t) {
		w.check(t)
	}
	w.continueClose()
}

func (w *Workbench) reportSaveAsFailure(name string, err error) {
	reason := err.Error()
	if errors.Is(err, document.ErrConflict) {
		reason = locales.SaveAsDestinationExists()
	}
	msg := locales.SaveFailed(name, reason)
	w.logf(outputApp, true, msg)
	w.toast(msg)
}

func (w *Workbench) savedAs(t *docTab, path string, result saveResult) {
	defer w.endSaveAs(t)
	if result.err != nil {
		w.abortClose(t)
		w.reportSaveAsFailure(filepath.Base(path), result.err)
		return
	}
	if result.verifyErr != nil {
		w.abortClose(t)
		w.reportSaveAsFailure(filepath.Base(path), result.verifyErr)
		return
	}
	if result.diskState != document.Unchanged {
		w.abortClose(t)
		w.reportSaveAsFailure(filepath.Base(path), document.ErrConflict)
		return
	}
	if !w.isSameDocument(t, result.before) {
		return
	}
	if w.tabForPath(path) != nil {
		w.toast(locales.SaveAsCopyStillOpen(filepath.Base(path)))
		return
	}
	views := []*docTab{t}
	for _, peer := range w.peerTabs(t) {
		if peer.st != nil && peer.st.Buffer == result.before.st.Buffer {
			views = append(views, peer)
		}
	}
	if !t.langOverride {
		t.st.Buffer.SetLanguage(editor.LanguageFor(path))
	}
	for _, tab := range views {
		releaseMedia(tab)
		w.lspCloseTab(tab)
		tab.path, tab.lossy, tab.preview = path, false, false
		tab.scope = nil
		if tab.untitled != 0 && result.stamp.WorkspaceTarget != "" {
			tab.scope, tab.access = w.ws, workspaceDocument
		} else if tab.access == workspaceDocument {
			tab.access = externalDocument
		}
		tab.untitled = 0
		tab.pathGen++
		tab.st.Label = tab.name()
		tab.st.ReadOnly = tab.info == infoLongLine || tab.info == infoLarge
		if tab.info == infoReadOnly {
			tab.info = infoNone
		}
	}
	result.before.path = path
	w.applySavedDocument(t, result)
	for _, tab := range views {
		w.lspOpenTab(tab)
	}
	w.syncOpenDocuments()
}
