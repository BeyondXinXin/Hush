package app

import (
	"path/filepath"
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/locales"
)

// newUntitled opens an empty buffer. Only saving it establishes a file path.
func (w *Workbench) newUntitled(group int) {
	if w.shutDown || w.pendingClose() != nil ||
		!w.ensureStandaloneDrafts(func() { w.newUntitled(group) }, nil) {
		return
	}
	if w.groups[group] == nil {
		group = w.activeGroup
	}
	w.lastUntitled++
	t := &docTab{id: w.nextID, group: group, access: standaloneDocument, untitled: w.lastUntitled}
	w.nextID++
	w.tabs = slices.Insert(w.tabs, w.insertIndexForGroup(group), t)
	doc := document.Doc{Encoding: effectiveEncoding(w.fallbackEncoding()), EOL: w.newEOL()}
	w.loaded(t, &doc, nil, false, nil, false)
	w.activate(t.id, true)
	w.focusGroupPending = group + 1
}

func (w *Workbench) chooseDocument() {
	if w.opening || w.win == nil {
		return
	}
	w.opening = true
	opts := mygo.OpenDialogOptions{Parent: w.win, Title: locales.OpenDocumentTitle(), Multiple: true}
	if w.ws != nil {
		opts.DefaultPath = w.ws.Root()
	}
	go func() {
		paths, err := mygo.Dialog.Open(opts)
		w.update(func() {
			w.opening = false
			if err != nil {
				w.toast(locales.OpenDocumentFailed(err.Error()))
				return
			}
			for _, path := range paths {
				w.openExternalFile(path, false)
			}
		})
	}()
}

func openDocumentExternally(file document.File, stamp document.Stamp) error {
	path := file.Path
	if file.Workspace != nil {
		root, target, err := file.Workspace.FileRoot(path)
		if err != nil {
			return err
		}
		defer root.Close()
		if target != stamp.WorkspaceTarget {
			return document.ErrConflict
		}
		path = filepath.Join(file.Workspace.Root(), target)
	}
	return mygo.Shell.OpenPath(path)
}
