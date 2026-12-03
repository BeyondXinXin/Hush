package app

import (
	"maps"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/settings"
	"github.com/BeyondXinXin/Hush/locales"
)

const settingsFile = "settings.json"

func (w *Workbench) settingsPath() string { return filepath.Join(w.opts.UserData, settingsFile) }

// cloneSettings is a copy of s sharing none of its lists and maps.
func cloneSettings(s settings.Settings) settings.Settings {
	s.FilesExclude = slices.Clone(s.FilesExclude)
	s.SearchExclude = slices.Clone(s.SearchExclude)
	s.TerminalEnv = maps.Clone(s.TerminalEnv)
	s.LSPServers = maps.Clone(s.LSPServers)
	for k, v := range s.LSPServers {
		s.LSPServers[k] = slices.Clone(v)
	}
	return s
}

// commitSettings applies the changes made to w.set since the settings
// were applied last, as the settings page or a command changes them, and
// writes them to settings.json.
func (w *Workbench) commitSettings() {
	if reflect.DeepEqual(w.set, w.applied) {
		return
	}
	old := w.applied
	w.applied = cloneSettings(w.set)
	w.settingsChanged(old, w.set)
	w.saveSettings()
}

// saveSettings writes the settings to settings.json in the background, one
// write at a time: a change made during a write is written after it.
func (w *Workbench) saveSettings() {
	if w.opts.UserData == "" {
		return
	}
	if w.settingsSaving {
		w.settingsResave = true
		return
	}
	w.settingsSaving = true
	s := cloneSettings(w.set)
	path := w.settingsPath()
	go func() {
		err := settings.Save(path, s)
		w.update(func() {
			w.settingsSaving = false
			if err != nil && !w.shutDown {
				w.toast(locales.SettingsSaveFailed())
			} else if !w.shutDown {
				// The first save may have made the directory to watch.
				w.watchSettings()
			}
			if w.settingsResave {
				w.settingsResave = false
				w.saveSettings()
			}
		})
	}()
}

// watchSettings follows settings.json, loading it again as it changes on
// disk, as the user edits it elsewhere. It does nothing while the
// directory is watched already, or is not there yet.
func (w *Workbench) watchSettings() {
	if w.opts.UserData == "" || w.watchingSettings || w.shutDown {
		return
	}
	w.watchingSettings = true
	dir, ctx := w.opts.UserData, w.ctx
	go func() {
		fw, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{
			Ignore: func(path string, isDir bool) bool {
				return path != "." && path != settingsFile && path != keybindingsFile
			},
		})
		if err != nil {
			w.updateLive(func() { w.watchingSettings = false })
			return
		}
		defer fw.Close()
		for {
			events, err := fw.Next(ctx)
			if err != nil {
				w.updateLive(func() { w.watchingSettings = false })
				return
			}
			for _, ev := range events {
				switch ev.Path {
				case settingsFile:
					w.updateLive(w.reloadSettings)
				case keybindingsFile:
					w.updateLive(w.rebuildKeymap)
				}
			}
		}
	}()
}

// reloadSettings loads settings.json again in the background and applies
// it, unless a later load overtook it.
func (w *Workbench) reloadSettings() {
	w.settingsGen++
	gen := w.settingsGen
	path := w.settingsPath()
	go func() {
		s, warnings, err := settings.Load(path)
		w.update(func() {
			// A write of the settings changes the file again as it ends,
			// which loads it again.
			if gen != w.settingsGen || w.settingsSaving || w.shutDown {
				return
			}
			if err != nil {
				w.toast(locales.SettingsInvalid())
				return
			}
			if len(warnings) > 0 {
				w.toast(locales.SettingsInvalid())
			}
			w.applySettings(s)
		})
	}()
}

// applySettings makes s, which settings.json gives, the settings.
func (w *Workbench) applySettings(s settings.Settings) {
	old := w.applied
	w.set, w.applied = s, cloneSettings(s)
	w.settingsChanged(old, s)
}

// settingsChanged applies new preferences to open editors, terminals and folder services.
func (w *Workbench) settingsChanged(old, s settings.Settings) {
	if u := w.opts.updates; u != nil && old.AutoUpdate != s.AutoUpdate {
		u.setAutomatic(s.AutoUpdate)
	}
	if s.EditorWordWrap != old.EditorWordWrap {
		w.wrap = s.EditorWordWrap
	}
	if s.EditorFontFamily != old.EditorFontFamily || s.EditorFontSize != old.EditorFontSize {
		f := w.codeFont()
		for _, t := range w.tabs {
			if t.st != nil {
				t.st.Font = f
			}
		}
		if w.win != nil {
			w.win.Invalidate()
		}
	}
	if s.TerminalFontSize != old.TerminalFontSize || s.EditorFontFamily != old.EditorFontFamily {
		w.setTerminalFont()
	}
	if s.LSPEnabled != old.LSPEnabled || !reflect.DeepEqual(s.LSPServers, old.LSPServers) {
		if s.LSPEnabled {
			w.startLSP()
		} else {
			w.stopLSP()
		}
	}
	if w.ws == nil {
		return
	}
	if !slices.Equal(s.FilesExclude, old.FilesExclude) {
		w.openFolder(w.ws.Root())
		return
	}
	if !slices.Equal(s.SearchExclude, old.SearchExclude) || s.SearchUseIgnore != old.SearchUseIgnore {
		if w.search.query != "" {
			w.runSearch()
		}
	}
}

// setEditorFontFamily updates editor.fontFamily and persists it immediately.
func (w *Workbench) setEditorFontFamily(family string) {
	w.set.EditorFontFamily = family
	w.commitSettings()
}

// loadFonts loads installed system font families off the UI thread and caches
// them on the workbench.
func (w *Workbench) loadFonts() {
	if w.fontsLoaded || w.fontsLoading {
		return
	}
	w.fontsLoading = true
	go func() {
		fams := ui.FontFamilies()
		w.updateLive(func() {
			w.fonts = fams
			w.fontsLoaded = true
			w.fontsLoading = false
		})
	}()
}
