package editor

import "github.com/BeyondXinXin/Hush/internal/mygo/ui"

// Command is something a code editor does, which a key binding runs:
// st.Run(ui.ToggleComment).
type Command uint16

// Commands of code editors, as Zed's editor actions.
const (
	NoCommand Command = iota
	// Moving the carets, and with Select, extending the selections.
	MoveLeft
	MoveRight
	MoveUp
	MoveDown
	MoveWordLeft
	MoveWordRight
	MoveSubwordLeft
	MoveSubwordRight
	MoveLineStart
	MoveLineEnd
	MoveDocStart
	MoveDocEnd
	MoveParagraphUp
	MoveParagraphDown
	MovePageUp
	MovePageDown
	MoveToBracket
	SelectLeft
	SelectRight
	SelectUp
	SelectDown
	SelectWordLeft
	SelectWordRight
	SelectSubwordLeft
	SelectSubwordRight
	SelectLineStart
	SelectLineEnd
	SelectDocStart
	SelectDocEnd
	SelectParagraphUp
	SelectParagraphDown
	SelectPageUp
	SelectPageDown
	SelectToBracket
	// Selections.
	SelectAll
	SelectLine
	SelectNext
	SelectPrevious
	SelectAllMatches
	AddCursorAbove
	AddCursorBelow
	SelectLarger
	SelectSmaller
	UndoSelection
	RedoSelection
	SplitSelectionIntoLines
	Cancel
	// Editing.
	Undo
	Redo
	Cut
	Copy
	Paste
	Backspace
	Delete
	DeleteWordLeft
	DeleteWordRight
	DeleteSubwordLeft
	DeleteSubwordRight
	DeleteToLineStart
	DeleteToLineEnd
	CutToLineEnd
	DeleteLine
	Newline
	NewlineAbove
	NewlineBelow
	MoveLinesUp
	MoveLinesDown
	DuplicateLinesUp
	DuplicateLinesDown
	DuplicateSelection
	JoinLines
	Transpose
	Indent
	Outdent
	Tab
	Backtab
	ToggleComment
	ToggleBlockComment
	SortLines
	SortLinesCaseInsensitive
	ReverseLines
	UniqueLines
	Uppercase
	Lowercase
	TitleCase
	SnakeCase
	KebabCase
	CamelCase
	PascalCase
	TrimTrailingWhitespace
	// Folding.
	Fold
	Unfold
	ToggleFold
	FoldAll
	UnfoldAll
	FoldRecursive
	UnfoldRecursive
	FoldSelection
	FoldLevel1
	FoldLevel2
	FoldLevel3
	FoldLevel4
	FoldLevel5
	FoldLevel6
	FoldLevel7
	FoldLevel8
	FoldLevel9
	// Finding.
	Find
	FindReplace
	FindNext
	FindPrevious
	UseSelectionForFind
	FindInSelection
	// Going places.
	GoToLine
	ScrollCursorCenter
	ScrollLineUp
	ScrollLineDown
	GoToDefinition
	ShowCompletions
	ShowHover
	// Navigation in a file comparison.
	NextHunk
	PreviousHunk
	RevertHunk
	// The view.
	ToggleSoftWrap
	ToggleLineNumbers
	commandCount
)

var commandNames = [...]string{
	"none", "moveLeft", "moveRight", "moveUp", "moveDown", "moveWordLeft", "moveWordRight", "moveSubwordLeft", "moveSubwordRight",
	"moveLineStart", "moveLineEnd", "moveDocStart", "moveDocEnd", "moveParagraphUp", "moveParagraphDown", "movePageUp", "movePageDown", "moveToBracket",
	"selectLeft", "selectRight", "selectUp", "selectDown", "selectWordLeft", "selectWordRight", "selectSubwordLeft", "selectSubwordRight",
	"selectLineStart", "selectLineEnd", "selectDocStart", "selectDocEnd", "selectParagraphUp", "selectParagraphDown", "selectPageUp", "selectPageDown", "selectToBracket",
	"selectAll", "selectLine", "selectNext", "selectPrevious", "selectAllMatches", "addCursorAbove", "addCursorBelow", "selectLarger", "selectSmaller",
	"undoSelection", "redoSelection", "splitSelectionIntoLines", "cancel",
	"undo", "redo", "cut", "copy", "paste", "backspace", "delete", "deleteWordLeft", "deleteWordRight", "deleteSubwordLeft", "deleteSubwordRight",
	"deleteToLineStart", "deleteToLineEnd", "cutToLineEnd", "deleteLine", "newline", "newlineAbove", "newlineBelow", "moveLinesUp", "moveLinesDown",
	"duplicateLinesUp", "duplicateLinesDown", "duplicateSelection", "joinLines", "transpose", "indent", "outdent", "tab", "backtab",
	"toggleComment", "toggleBlockComment", "sortLines", "sortLinesCaseInsensitive", "reverseLines", "uniqueLines",
	"uppercase", "lowercase", "titleCase", "snakeCase", "kebabCase", "camelCase", "pascalCase", "trimTrailingWhitespace",
	"fold", "unfold", "toggleFold", "foldAll", "unfoldAll", "foldRecursive", "unfoldRecursive", "foldSelection",
	"foldLevel1", "foldLevel2", "foldLevel3", "foldLevel4", "foldLevel5", "foldLevel6", "foldLevel7", "foldLevel8", "foldLevel9",
	"find", "findReplace", "findNext", "findPrevious", "useSelectionForFind", "findInSelection",
	"goToLine", "scrollCursorCenter", "scrollLineUp", "scrollLineDown", "goToDefinition", "showCompletions", "showHover",
	"nextHunk", "previousHunk", "revertHunk", "toggleSoftWrap", "toggleLineNumbers",
}

// String returns the command's name, as "toggleComment".
func (c Command) String() string {
	if int(c) < len(commandNames) {
		return commandNames[c]
	}
	return "unknown"
}

// CommandNamed returns the command of a name String returns.
func CommandNamed(name string) (Command, bool) {
	for i, n := range commandNames {
		if n == name {
			return Command(i), true
		}
	}
	return NoCommand, false
}

// textKeys handles typing and caret movement after the application's user bindings.
var textKeys = [...]struct{ plain, selecting Command }{
	ui.KeyLeft:      {MoveLeft, SelectLeft},
	ui.KeyRight:     {MoveRight, SelectRight},
	ui.KeyUp:        {MoveUp, SelectUp},
	ui.KeyDown:      {MoveDown, SelectDown},
	ui.KeyHome:      {MoveLineStart, SelectLineStart},
	ui.KeyEnd:       {MoveLineEnd, SelectLineEnd},
	ui.KeyPageUp:    {MovePageUp, SelectPageUp},
	ui.KeyPageDown:  {MovePageDown, SelectPageDown},
	ui.KeyBackspace: {Backspace, NoCommand},
	ui.KeyDelete:    {Delete, NoCommand},
	ui.KeyEnter:     {Newline, NoCommand},
	ui.KeyTab:       {Tab, NoCommand},
	ui.KeyEscape:    {Cancel, NoCommand},
}

// isMac reports whether the keys are those of macOS, as ui's shortcuts
// decide.
func isMac() bool { return ui.Cmd == ui.Super }
