package app

import (
	"strings"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/keymap"
)

const (
	actionWindowNew = "window.new"
)

// commands is the workbench's command table: what each action of the
// keymap does. Actions of features still to come say so.
func (w *Workbench) commands() map[string]func() {
	cmds := map[string]func(){
		"window.fullScreen":    w.toggleFullScreen,
		"file.save":            w.saveActive,
		actionSaveAs:           w.saveAsActive,
		"file.saveAll":         w.saveAll,
		"tab.close":            w.closeActive,
		"file.new":             func() { w.newUntitled(w.activeGroup) },
		"file.open":            w.chooseDocument,
		actionWindowNew:        w.newWindow,
		"folder.open":          w.chooseFolder,
		"view.files":           func() { w.pickView(viewFiles) },
		"view.search":          func() { w.pickView(viewSearch) },
		"bookmarks.toggle":     w.toggleBookmark,
		"bookmarks.jumpToNext": w.nextBookmark,
		"panel.left":           func() { w.leftOpen = !w.leftOpen },
		"panel.bottom": func() {
			w.bottomOpen = !w.bottomOpen
			if !w.bottomOpen {
				w.bottomMax = false
			}
		},
		"terminal.toggle":         w.toggleTerminal,
		"terminal.new":            func() { w.newTerminal("") },
		"editor.find":             func() { w.runEditor(editor.Find) },
		"editor.replace":          func() { w.runEditor(editor.FindReplace) },
		"editor.split":            w.splitActiveEditor,
		"editor.moveToOtherGroup": w.moveActiveToOtherGroup,
		"editor.focusOtherGroup":  w.focusOtherGroup,
		"nav.back":                w.goBack,
		"nav.forward":             w.goForward,
		"editor.suggest":          func() { w.runEditor(editor.ShowCompletions) },
		"editor.definition":       func() { w.runEditor(editor.GoToDefinition) },
		"settings.open":           w.openSettingsPage,
		"tree.rename":             func() { w.startRename(w.selectedPath()) },
		"tree.open":               w.openSelected,
		"tree.delete":             func() { w.trash(w.selectedPath()) },
		"tree.newFile":            func() { w.startCreate(false) },
		"tree.newFolder":          func() { w.startCreate(true) },
		"tree.collapseAll":        w.collapseAll,
	}
	for _, action := range keymap.Actions() {
		name, isEditor := strings.CutPrefix(action, "editor.")
		if isEditor && cmds[action] == nil {
			if cmd, ok := editor.CommandNamed(name); ok {
				cmds[action] = func() { w.runEditor(cmd) }
			}
		}
	}
	return cmds
}

func (w *Workbench) toggleFullScreen() {
	if w.win != nil {
		w.win.ToggleFullScreen()
	}
}

func (w *Workbench) newWindow() {
	if w.host != nil {
		w.host.newWindow()
	}
}

// run runs action, as its keys or a control ask.
func (w *Workbench) run(action string) {
	if fn := w.cmds[action]; fn != nil {
		fn()
	}
}

// runEditor runs cmd in the editor of the active tab, if it shows one.
func (w *Workbench) runEditor(cmd editor.Command) {
	t := w.activeTab()
	if t == nil {
		return
	}
	if t.st != nil {
		if (cmd == editor.Find || cmd == editor.FindReplace) && t.mdMode == mdModePreview {
			w.setMarkdownMode(t, mdModeSplit)
		}
		t.st.Run(cmd)
	} else if t.diff != nil && t.diff.st != nil && (cmd == editor.Find || cmd == editor.FindReplace || cmd == editor.FindNext || cmd == editor.FindPrevious) {
		t.diff.st.Run(cmd)
	}
}
