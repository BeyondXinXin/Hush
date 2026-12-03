package keymap

// Binding maps a shortcut to an action, optionally limited by a context expression.
type Binding struct {
	Action string
	Keys   string
	When   string
}

// actions lists the commands available for user bindings. Terminal input
// may only be intercepted by actions marked passToApp.
var actions = [...]struct {
	name      string
	passToApp bool
}{
	{"file.save", false},
	{"file.saveAs", false},
	{"file.saveAll", false},
	{"tab.close", false},
	{"file.new", false},
	{"window.new", false},
	{"file.open", false},
	{"folder.open", false},
	{"view.files", true},
	{"view.search", true},
	{"bookmarks.toggle", false},
	{"bookmarks.jumpToNext", false},
	{"panel.left", true},
	{"panel.bottom", true},
	{"terminal.toggle", true},
	{"terminal.new", true},
	{"editor.find", false},
	{"editor.replace", false},
	{"editor.split", false},
	{"editor.moveToOtherGroup", false},
	{"editor.focusOtherGroup", false},
	{"nav.back", false},
	{"nav.forward", false},
	{"editor.suggest", false},
	{"editor.definition", false},
	{"settings.open", true},
	{"tree.rename", false},
	{"tree.open", false},
	{"tree.delete", false},
	{"tree.newFile", false},
	{"tree.newFolder", false},
	{"tree.collapseAll", false},
	{"editor.toggleComment", false},
	{"editor.toggleBlockComment", false},
	{"editor.deleteLine", false},
	{"editor.duplicateLinesDown", false},
	{"editor.duplicateSelection", false},
	{"editor.moveLinesUp", false},
	{"editor.moveLinesDown", false},
	{"editor.selectNext", false},
	{"editor.selectAllMatches", false},
	{"editor.addCursorAbove", false},
	{"editor.addCursorBelow", false},
	{"editor.selectLarger", false},
	{"editor.selectSmaller", false},
	{"editor.selectLine", false},
	{"editor.joinLines", false},
	{"editor.indent", false},
	{"editor.outdent", false},
	{"editor.newlineBelow", false},
	{"editor.newlineAbove", false},
	{"editor.fold", false},
	{"editor.unfold", false},
	{"editor.foldAll", false},
	{"editor.unfoldAll", false},
	{"editor.findNext", false},
	{"editor.findPrevious", false},
	{"editor.showHover", false},
	{"editor.moveToBracket", false},
	{"editor.toggleSoftWrap", false},
	{"editor.undo", false},
	{"editor.redo", false},
	{"editor.cut", false},
	{"editor.copy", false},
	{"editor.paste", false},
	{"editor.selectAll", false},
	{"editor.duplicateLinesUp", false},
	{"window.fullScreen", false},
}

// Actions returns the registered actions in default table order.
func Actions() []string {
	names := make([]string, 0, len(actions))
	for _, action := range actions {
		names = append(names, action.name)
	}
	return names
}

func actionProperties(name string) (known, passToApp bool) {
	for _, action := range actions {
		if action.name == name {
			return true, action.passToApp
		}
	}
	return false, false
}
