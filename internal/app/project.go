package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/fsutil"
	"github.com/BeyondXinXin/Hush/internal/workspace"
	"github.com/BeyondXinXin/Hush/locales"
)

// chooseFolder asks the user for a folder with the system's dialog, and
// opens it.
func (w *Workbench) chooseFolder() {
	if w.opening || w.win == nil {
		return
	}
	w.opening = true
	win := w.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: locales.OpenFolderTitle(), ButtonLabel: locales.ActionOpen(),
			Directory: true, CreateDirectories: true,
		})
		w.update(func() {
			w.opening = false
			if err != nil || len(paths) == 0 {
				return
			}
			w.openFolder(paths[0])
		})
	}()
}

// openFolder prepares the destination before asking to close the old tabs.
func (w *Workbench) openFolder(dir string) {
	if w.openingWorkspace || w.shutDown || w.pendingClose() != nil {
		return
	}
	dir = canonicalFolder(dir)
	if w.host != nil && w.host.folderOpenElsewhere(w, dir) {
		w.toast(locales.WorkspaceDraftsInUse(dir))
		return
	}
	w.loadFolder(dir)
}

type folderResult struct {
	folder loadedFolder
	err    error
}

func (w *Workbench) loadFolder(dir string) {
	currentRoot := ""
	if w.ws != nil {
		currentRoot = w.ws.Root()
	}
	w.folderLoad++
	load := w.folderLoad
	result := make(chan folderResult, 1)
	w.folderResult = result
	w.openingRoot = dir
	w.openingWorkspace = true
	stateDir := w.stateDir()
	fallback := w.fallbackEncoding()
	o := workspace.Options{
		Exclude: slices.Clone(w.set.FilesExclude), Trasher: w.opts.Trasher, Quarantine: w.opts.Quarantine, Watcher: w.opts.Watcher,
	}
	go func() {
		folder, err := loadFolder(dir, currentRoot, stateDir, fallback, o)
		result <- folderResult{folder: folder, err: err}
		w.update(func() {
			if w.folderResult == result {
				w.folderResult = nil
				got := <-result
				w.finishFolderLoad(load, got.folder, got.err)
			}
		})
	}()
}

type loadedFolder struct {
	ws     *workspace.Workspace
	same   bool
	drafts loadedDrafts
}

func loadFolder(dir, currentRoot, stateDir string, fallback document.Encoding, o workspace.Options) (loadedFolder, error) {
	ws, err := workspace.Open(dir, o)
	if err != nil {
		return loadedFolder{}, err
	}
	folder := loadedFolder{ws: ws, same: currentRoot != "" && fsutil.EqualPath(ws.Root(), currentRoot)}
	if !folder.same && stateDir != "" {
		folder.drafts = openWorkspaceDrafts(stateDir, ws, fallback)
	}
	return folder, nil
}

func (f loadedFolder) close() {
	if f.ws != nil {
		f.ws.Close()
	}
	closeDraftOwner(f.drafts.owner)
}

func (w *Workbench) finishFolderLoad(load uint64, folder loadedFolder, err error) {
	if load != w.folderLoad || w.shutDown {
		folder.close()
		return
	}
	if err != nil {
		w.toast(locales.OpenFolderFailed(err.Error()))
		w.finishFolderRequest(false)
		return
	}
	if msg := w.draftOpenError(folder.ws.Root(), folder.drafts); msg != "" {
		folder.close()
		w.logf(outputApp, true, msg)
		w.toast(msg)
		w.finishFolderRequest(false)
		return
	}
	if w.pendingClose() != nil {
		folder.close()
		w.finishFolderRequest(false)
		return
	}
	if !folder.same && (w.ws != nil || len(w.tabs) > 0 && w.closeStandaloneOnSwitch) {
		w.requestClose(&closeRequest{saveSession: true, then: func() {
			w.activateFolder(folder)
			w.finishFolderRequest(true)
		}, cancel: func() {
			folder.close()
			w.finishFolderRequest(false)
		}})
		return
	}
	w.activateFolder(folder)
	w.finishFolderRequest(true)
}

func (w *Workbench) cancelFolderLoad(wait bool) {
	w.folderLoad++
	if result := w.folderResult; result != nil {
		w.folderResult = nil
		closeResult := func() { (<-result).folder.close() }
		if wait {
			closeResult()
		} else {
			go closeResult()
		}
	}
	w.folderQueue = nil
	w.finishFolderRequest(false)
}

func (w *Workbench) activateFolder(folder loadedFolder) {
	w.wsGen++
	w.closeWorkspace()
	if !folder.same {
		w.closeDrafts()
		w.tree.forgetAll()
		w.nav = navHistory{}
		w.search.query = ""
	}
	w.setWorkspace(folder.ws, w.wsGen, folder.same)
	if folder.drafts.owner != nil {
		w.installDrafts(folder.drafts, false)
	}
}

// setWorkspace makes ws the workspace: restores its session state, lists its
// folder, and watches for changes on disk.
func (w *Workbench) setWorkspace(ws *workspace.Workspace, gen uint64, same bool) {
	w.ws = ws
	w.wsCtx, w.wsCancel = context.WithCancel(context.Background())
	w.degraded = false
	w.tree.reset()
	if !same {
		w.showView(viewFiles)
		w.logf(outputApp, false, locales.OutputWorkspaceOpened(ws.Root()))
	}
	for _, tab := range w.tabs {
		w.lspOpenTab(tab)
	}
	if ws.Root() != "" {
		w.listDir(ws.Root())
		for dir := range w.tree.state.Open.All() {
			w.listDir(dir)
		}
	}
	if w.opts.Watcher == nil {
		return
	}
	ctx, stop := context.WithCancel(w.wsCtx)
	w.wsStop = stop
	err := ws.Watch(ctx, func(changes []workspace.Change) {
		w.update(func() {
			if gen == w.wsGen {
				w.applyChanges(changes)
			}
		})
	})
	if err != nil {
		stop()
		w.wsStop = nil
	}
}

// closeWorkspace stops the workspace open, if any.
func (w *Workbench) closeWorkspace() {
	if w.wsCancel != nil {
		w.wsCancel()
		w.wsCtx, w.wsCancel = nil, nil
	}
	w.stopLSP()
	w.dropResults()
	if w.wsStop != nil {
		w.wsStop()
		w.wsStop = nil
	}
	if ws := w.ws; ws != nil {
		w.ws = nil
		go ws.Close()
	}
}

// projectName is the name of the folder open, "" for none.
func (w *Workbench) projectName() string {
	if w.ws == nil {
		return ""
	}
	return filepath.Base(w.ws.Root())
}

// relPath returns path relative to the folder open, with slashes, or path
// itself outside it.
func (w *Workbench) relPath(path string) string {
	if w.ws == nil {
		return path
	}
	rel, err := filepath.Rel(w.ws.Root(), path)
	if err != nil || rel == ".." || len(rel) > 2 && rel[:3] == ".."+string(filepath.Separator) {
		return path
	}
	return filepath.ToSlash(rel)
}

// applyChanges follows changes on disk: the folders of the tree they are
// in list again, and the tabs of files changed check them.
func (w *Workbench) applyChanges(changes []workspace.Change) {
	dirs := map[string]bool{}
	files := map[string]bool{}
	for _, ch := range changes {
		switch ch.Op {
		case workspace.Renamed:
			w.moveBookmarks(ch.OldPath, ch.Path)
		case workspace.Degraded:
			if !w.degraded {
				w.degraded = true
				w.toast(locales.WatchDegraded())
			}
			continue
		case workspace.Hint:
			dirs[ch.Path] = true
			for _, t := range w.tabs {
				if inside(t.path, ch.Path) {
					files[t.path] = true
				}
			}
			continue
		}
		for _, p := range []string{ch.Path, ch.OldPath} {
			if p == "" {
				continue
			}
			dirs[filepath.Dir(p)] = true
			if ch.Op == workspace.Removed || ch.Op == workspace.Renamed {
				w.tree.forget(p)
			}
			for _, t := range w.tabs {
				if inside(t.path, p) {
					files[t.path] = true
				}
			}
		}
	}
	for dir := range dirs {
		if w.tree.loaded(dir) {
			w.listDir(dir)
		}
	}
	for _, t := range w.tabs {
		if t.diff != nil && files[t.diff.file] {
			w.loadDiff(t)
		}
		if files[t.path] {
			w.check(t)
		}
	}
}

// opError is the message of an error of a file operation.
func opError(err error) string {
	switch {
	case errors.Is(err, workspace.ErrExists):
		return locales.ErrorExists()
	case errors.Is(err, workspace.ErrOutsideWorkspace):
		return locales.ErrorOutsideWorkspace()
	case errors.Is(err, workspace.ErrIntoSelf):
		return locales.ErrorIntoSelf()
	}
	return err.Error()
}
