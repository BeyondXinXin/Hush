// Package app is Hush's native UI: the workbench and its components.
package app

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	mygomd "github.com/BeyondXinXin/Hush/internal/mygo/ui/markdown"

	"github.com/BeyondXinXin/Hush/internal/cli"
	"github.com/BeyondXinXin/Hush/internal/completion"
	"github.com/BeyondXinXin/Hush/internal/keymap"
	"github.com/BeyondXinXin/Hush/internal/recovery"
	"github.com/BeyondXinXin/Hush/internal/settings"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/internal/workspace"
	"github.com/BeyondXinXin/Hush/locales"
)

// leftView is the view the left panel shows.
type leftView int

const (
	viewFiles leftView = iota
	viewSearch
	viewBookmarks
)

// Sections in the bottom panel's tab order.
const (
	sectionProblems = iota
	sectionOutput
	sectionTerminal
)

// Options are what the workbench needs from the platform, which main
// injects.
type Options struct {
	bookmarks *bookmarkStore
	// UserData is the directory of settings.json and keybindings.json.
	UserData string
	// StateDir is the directory of workspace state and recent folders.
	// When empty and UserData is set, defaults to UserData/state.
	StateDir string
	// HomeDir is the user's home directory, used as default terminal directory
	// and for ~ display in paths.
	HomeDir string
	// Environ returns the process environment; defaults to os.Environ.
	Environ func() []string
	// Trasher and Watcher are the workspace's adapters.
	Trasher    workspace.Trasher
	Quarantine recovery.QuarantineFunc
	Watcher    workspace.WatchFunc
	// Open is a folder to open as the window opens, "" for none.
	Open     string
	DevTools mygo.DevTools
	// AppVersion is the running application's version.
	AppVersion string
	updates    *editorUpdates
}

// Workbench is the state of one window. Its methods run on the main
// thread; goroutines change it through Window.Update.
type Workbench struct {
	win  *mygo.Window
	goos string
	opts Options
	host windowHost
	ctx  context.Context
	stop context.CancelFunc
	// title is the native window title set last.
	title string

	// set is the user's settings; keys the keymap, keyIdx its key
	// presses, cmds the actions they run, pending the first key of a chord
	// waiting for its second.
	set        settings.Settings
	keys       *keymap.Keymap
	keyIdx     keyIndex
	keymapGen  uint64
	cmds       map[string]func()
	pending    keymap.Chord
	pendingAt  time.Time
	rootHandle ui.Handle
	// settingsGen orders reloads of settings.json; watchingSettings tells
	// that its directory is watched.
	settingsGen      uint64
	watchingSettings bool
	// applied is the settings as they were applied last; settingsSaving
	// tells that a write of them runs, settingsResave that they changed
	// since it began.
	applied        settings.Settings
	settingsSaving bool
	settingsResave bool
	// page is the state of the settings page.
	page          settingsPage
	controlsTheme *ui.Theme
	controlsPrefs ui.Preferences

	autoSaveJobs    map[*editor.Buffer]*autoSaveJob
	autoSaveFocused *editor.Buffer
	autoSaveBlurred bool

	view          leftView
	bookmarkList  bookmarkList
	bookmarksSeen uint64
	leftOpen      bool
	// leftWidth and bottomHeight are the panels' sizes, kept while they
	// are hidden.
	leftWidth float32

	bottomOpen   bool
	bottomMax    bool
	bottomHeight float32
	section      int

	// term holds the bottom panel's terminal sessions; termHasFocus reports
	// whether the active terminal view had focus at the start of the frame.
	term         termState
	termHasFocus bool
	output       outputState
	problems     problemsState
	lsp          lspState

	drafts            *draftState
	standaloneDrafts  *draftState
	draftClosing      *draftClose
	standaloneLoad    chan loadedDrafts
	standaloneBusy    bool
	standalonePending []standaloneOpen
	shutDown          bool

	openingWorkspace        bool
	folderLoad              uint64
	folderResult            chan folderResult
	openingRoot             string
	folderFiles             []cli.Target
	closeStandaloneOnSwitch bool
	folderQueue             []cliFolder

	// ws is the folder open, nil for none; wsGen orders the folders
	// opened, and stops the results of one closed since; wsStop stops its
	// watch.
	ws       *workspace.Workspace
	wsGen    uint64
	wsStop   context.CancelFunc
	wsCtx    context.Context
	wsCancel context.CancelFunc
	opening  bool
	// degraded tells that the watch fell back to the folders open in the
	// tree, which the user has heard.
	degraded bool
	tree     fileTree
	// watchSeq and watchMu keep the folders given to WatchDirs in order.
	watchSeq atomic.Uint64
	watchMu  sync.Mutex

	tabs         []*docTab
	active       int // the id of the active tab, 0 for none
	nextID       int
	lastUntitled int
	saveAsQueue  []*docTab // At most one native filename dialog per window.
	gen          uint64    // orders loads and saves
	nav          navHistory
	wrap         bool
	// openWait is how long opening a file into view waits for its read
	// on the UI thread, 0 to show the loading state at once.
	openWait time.Duration

	// Tab bar horizontal scroll and overflow dropdown state.
	tabScroll         ui.ScrollState
	tabRevealID       int
	tabLastActive     int
	tabOverflowSearch string

	// Each leaf of layout owns one editor group.
	layout            editorLayout
	groups            map[int]*tabGroupUI
	activeGroup       int
	pendingDrop       *editorDrop
	focusGroupPending int

	// Markdown split preview ratio and cached theme.
	mdSplitPct    float32
	mdThemeFont   string
	mdThemeCached *mygomd.Theme

	// Status bar language picker search query.
	statusLangSearch string

	// confirm asks about unsaved changes before tabs close; closing
	// follows the saves it asked for. allowClose lets the window close.
	confirm    *closeRequest
	closing    *closeRequest
	allowClose bool

	search searchState

	// ask is a dialog asking to confirm an action, or telling of a
	// failure.
	ask *askRequest

	// menu is the active custom-drawn popup or context menu.
	menu           popupMenuState
	crumbDirectory *crumbDirectory

	// fonts caches installed system font families loaded asynchronously.
	fonts        []ui.FontFamily
	fontsLoaded  bool
	fontsLoading bool

	// toasts wait for the next frame, which has a context to show them;
	// services are the window's, for the actions of toasts.
	toasts   []ui.Toast
	services ui.Services
}

// New returns the workbench as a new window opens it, with the user's
// settings and keymap.
func New(o Options) *Workbench {
	w := &Workbench{
		goos:         runtime.GOOS,
		opts:         o,
		leftOpen:     false,
		leftWidth:    theme.LeftPanelWidth,
		bottomOpen:   false,
		section:      sectionTerminal,
		bottomHeight: theme.BottomPanelHeight,
		nextID:       1,
		mdSplitPct:   theme.MarkdownSplitDefault,
		groups:       map[int]*tabGroupUI{0: {}},
		openWait:     openLoadWait,
	}
	w.ctx, w.stop = context.WithCancel(context.Background())
	if w.opts.bookmarks == nil {
		w.opts.bookmarks = newBookmarkStore(o.UserData)
	}
	w.lsp.words = completion.NewWords()
	w.lsp.wordIdx = newWordIndexer(w.lsp.words)
	w.cmds = w.commands()
	w.set = settings.Defaults()
	if o.UserData != "" {
		s, warnings, err := settings.Load(w.settingsPath())
		w.set = s
		if err != nil || len(warnings) > 0 {
			w.toast(locales.SettingsInvalid())
		}
	}
	w.applied = cloneSettings(w.set)
	w.wrap = w.set.EditorWordWrap
	w.rebuildKeymap()
	return w
}

// Attach binds the workbench to its native window, including its close
// confirmation and per-window subscriptions.
func (w *Workbench) Attach(win *mygo.Window) {
	w.win = win
	mygo.Theme.SetSource(mygo.ThemeDark)
	win.SetWindowButtonsTheme(mygo.ThemeDark)
	win.OnFocus(func() {
		w.updateLive(func() {
			w.autoSaveBlurred = false
		})
	})
	win.OnBlur(func() {
		w.updateLive(func() {
			w.autoSaveBlurred = true
			w.autoSaveFocusChanged(nil)
		})
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		if w.shutDown || w.allowClose || w.canCloseImmediately() {
			w.shutdown()
			return
		}
		e.PreventDefault()
		w.updateLive(func() { w.askCloseWithSave(w.tabIDs(), true, w.quitWindow) })
	})
	w.watchSettings()
	w.loadFonts()
	w.watchFileDrops(win)
}

func (w *Workbench) startWindow(startup windowStartup) {
	if startup.first && !startup.skipStandaloneRecovery {
		w.loadStandaloneDrafts(true)
		return
	}
}

func (w *Workbench) stopWindowCallbacks() {
	if w.stop != nil {
		w.stop()
	}
}

// View builds the window's content.
func (w *Workbench) View(c *ui.Context) {
	w.syncBookmarks()
	p := theme.Current()
	prefs := c.Preferences()
	if w.controlsTheme == nil || w.controlsPrefs != prefs {
		w.controlsTheme, w.controlsPrefs = theme.MyGo(p, prefs), prefs
	}
	c.SetTheme(w.controlsTheme)
	w.services = c.Services()
	w.syncWindowTitle()
	for _, t := range w.toasts {
		c.AddToast(t)
	}
	w.toasts = w.toasts[:0]
	w.termHasFocus = w.termFocused(c)
	previousMenu := w.menu.id
	w.menu.anchorSeen = false
	w.declareKeys(c)
	root := ui.Column(c).Fill().AlignItems(ui.Stretch).
		Bind(&w.rootHandle).Focusable().FocusRing(false)
	if !w.hasModalOrOverlay() && !w.rootHandle.FocusWithin(c) {
		root.Focus(ui.FocusOptions{PreventScroll: true})
	}
	root.Children(func() {
		w.titleBar(c, p)
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			if w.leftOpen {
				split := Splitter{
					Value: &w.leftWidth, Min: theme.LeftPanelMin, Max: theme.LeftPanelMax,
					Reset: theme.LeftPanelWidth, Label: locales.ResizeLeftPanel(),
				}
				w.leftPanel(c, p, split.Size())
				split.Build(c.Key("split-left"))
			}
			w.center(c, p)
		})
		w.statusBar(c, p)
	})
	w.askDialog(c, p)
	w.lspInstallDialogView(c, p)
	w.contextMenuView(c, p)
	if previousMenu != "" && w.menu.id == previousMenu && !w.menu.anchorSeen {
		w.closePopupMenu()
	}
	w.syncOpenDocuments()
	w.syncDrafts()
	w.syncAutoSave(c)
}

// hasModalDialog reports whether a modal dialog is currently open.
func (w *Workbench) hasModalDialog() bool {
	return w.confirm != nil || w.ask != nil || w.lsp.installDialog != nil
}

// hasModalOrOverlay reports whether any modal dialog or non-modal overlay is open.
func (w *Workbench) hasModalOrOverlay() bool {
	return w.hasModalDialog() ||
		w.menu.ctx ||
		w.menu.id != "" ||
		w.lsp.defPicker.open
}

// toastActionTime is how long a toast with an action shows, as MyGo's
// own: long enough to take it.
const toastActionTime = 8 * time.Second

// toast shows msg in the next frame.
func (w *Workbench) toast(msg string) { w.toasts = append(w.toasts, ui.Toast{ID: msg, Title: msg}) }

// toastAction shows msg in the next frame with a button of label, which
// runs action, for longer than toast.
func (w *Workbench) toastAction(msg, label string, action func()) {
	w.toasts = append(w.toasts, ui.Toast{ID: msg, Title: msg, Timeout: toastActionTime, Action: label, OnAction: action})
}

// update runs fn on the main thread and builds the window again, as
// results of background work come back.
func (w *Workbench) update(fn func()) {
	if w.win == nil {
		return
	}
	w.win.Update(fn)
}

// updateLive drops results for closed windows. Jobs owning native or file
// resources use update and release those resources in their own completion.
func (w *Workbench) updateLive(fn func()) {
	w.update(func() {
		if !w.shutDown {
			fn()
		}
	})
}

// pickView is a click on a view's title bar button: it shows the view in the
// left panel, or hides the panel when it shows it already.
func (w *Workbench) pickView(v leftView) {
	if w.leftOpen && w.view == v {
		w.leftOpen = false
		w.search.focus = false
		if t := w.activeTab(); t != nil && t.kind == kindText && t.mdMode == mdModeEdit {
			w.focusGroupPending = t.group + 1
		}
		return
	}
	if v == viewSearch {
		w.focusGroupPending = 0
		w.focusSearch()
		return
	}
	w.showView(v)
}

func (w *Workbench) showView(v leftView) { w.view, w.leftOpen = v, true }
