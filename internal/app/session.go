package app

import (
	"log/slog"
	"path/filepath"

	"github.com/BeyondXinXin/Hush/locales"
)

func (w *Workbench) stateDir() string {
	if w.opts.StateDir != "" {
		return w.opts.StateDir
	}
	if w.opts.UserData != "" {
		return filepath.Join(w.opts.UserData, "state")
	}
	return ""
}

// shutdown flushes drafts and stops the folder and editor services. It is safe to call more than once.
func (w *Workbench) shutdown() {
	if w.shutDown {
		return
	}
	w.shutDown = true
	w.syncBookmarks()
	w.saveBookmarks()
	w.stopWindowCallbacks()
	for _, t := range w.tabs {
		releaseMedia(t)
	}
	if err := w.flushDrafts(); err != nil {
		slog.Error(locales.DraftWriteFailed(err.Error()))
	}
	w.pendingClose().cancelClose()
	w.cancelFolderLoad(true)
	w.stopAutoSaveTimers()
	w.closeAllSessions()
	w.closeDrafts()
	w.closeStandaloneDrafts()
	w.closeWorkspace()
	w.lsp.stopping.Wait()
	w.lsp.wordIdx.stop()
}

// closeFolder closes the active workspace and its tabs (asking about unsaved
// changes first), returning to the empty editor.
func (w *Workbench) closeFolder() {
	if w.ws == nil {
		return
	}
	if len(w.tabs) > 0 || w.draftsNeedClose() {
		w.askCloseWithSave(w.tabIDs(), true, func() { w.finishCloseFolder() })
		return
	}
	w.finishCloseFolder()
}

func (w *Workbench) finishCloseFolder() {
	w.cancelFolderLoad(false)
	w.wsGen++
	w.closeDrafts()
	w.closeWorkspace()
	w.tree.forgetAll()
	w.nav = navHistory{}
	w.search.query = ""
	w.bottomMax = false
	w.layout = editorLayout{}
	w.groups = map[int]*tabGroupUI{0: {}}
	w.activeGroup = 0
	w.pendingDrop = nil
	w.focusGroupPending = 0
	w.active = 0
}
