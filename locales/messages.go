// Package locales provides the Simplified Chinese workbench messages.
package locales

import (
	"embed"

	"github.com/BeyondXinXin/Hush/internal/mygo/i18n"
)

//go:embed zh-Hans.json
var files embed.FS

var Catalog = func() *i18n.Catalog {
	catalog, err := i18n.NewCatalog(files, "zh-Hans")
	if err != nil {
		panic(err)
	}
	return catalog
}()

func BannerRecoveredDraft() string {
	return Catalog.Format("zh-Hans", "bannerRecoveredDraft", nil)
}

func DraftRestoreFailed(error string) string {
	return Catalog.Format("zh-Hans", "draftRestoreFailed", map[string]any{"error": error})
}

func DraftWriteFailed(error string) string {
	return Catalog.Format("zh-Hans", "draftWriteFailed", map[string]any{"error": error})
}

func DraftOpenConflict(name string) string {
	return Catalog.Format("zh-Hans", "draftOpenConflict", map[string]any{"name": name})
}

func WorkspaceDraftsInUse(path string) string {
	return Catalog.Format("zh-Hans", "workspaceDraftsInUse", map[string]any{"path": path})
}

func StandaloneDraftsInUse() string {
	return Catalog.Format("zh-Hans", "standaloneDraftsInUse", nil)
}

func SaveAsCopyStillOpen(name string) string {
	return Catalog.Format("zh-Hans", "saveAsCopyStillOpen", map[string]any{"name": name})
}

func ActionFileSaveAs() string {
	return Catalog.Format("zh-Hans", "actionFileSaveAs", nil)
}

func SaveAsCopyName(name string) string {
	return Catalog.Format("zh-Hans", "saveAsCopyName", map[string]any{"name": name})
}

func SaveAsDestinationExists() string {
	return Catalog.Format("zh-Hans", "saveAsDestinationExists", nil)
}

func BannerLossyDecode() string {
	return Catalog.Format("zh-Hans", "bannerLossyDecode", nil)
}

func FileOperationBusy() string {
	return Catalog.Format("zh-Hans", "fileOperationBusy", nil)
}

func ActionWindowNew() string {
	return Catalog.Format("zh-Hans", "actionWindowNew", nil)
}

func ActionInstallShellCommand() string {
	return Catalog.Format("zh-Hans", "actionInstallShellCommand", nil)
}

func ActionUninstallShellCommand() string {
	return Catalog.Format("zh-Hans", "actionUninstallShellCommand", nil)
}

func WindowTitle(file string, folder string) string {
	return Catalog.Format("zh-Hans", "windowTitle", map[string]any{"file": file, "folder": folder})
}

func CliPathMissing(path string) string {
	return Catalog.Format("zh-Hans", "cliPathMissing", map[string]any{"path": path})
}

func CliFolderSkipped(path string) string {
	return Catalog.Format("zh-Hans", "cliFolderSkipped", map[string]any{"path": path})
}

func CliFolderBusy(path string) string {
	return Catalog.Format("zh-Hans", "cliFolderBusy", map[string]any{"path": path})
}

func ShellCommandInstalled() string {
	return Catalog.Format("zh-Hans", "shellCommandInstalled", nil)
}

func ShellCommandUninstalled() string {
	return Catalog.Format("zh-Hans", "shellCommandUninstalled", nil)
}

func ShellAppNotInstalled() string {
	return Catalog.Format("zh-Hans", "shellAppNotInstalled", nil)
}

func ShellCommandConflict(path string) string {
	return Catalog.Format("zh-Hans", "shellCommandConflict", map[string]any{"path": path})
}

func ShellCommandNotOurs(path string) string {
	return Catalog.Format("zh-Hans", "shellCommandNotOurs", map[string]any{"path": path})
}

func ShellInstallFailed(error string) string {
	return Catalog.Format("zh-Hans", "shellInstallFailed", map[string]any{"error": error})
}

func ShellUninstallFailed(error string) string {
	return Catalog.Format("zh-Hans", "shellUninstallFailed", map[string]any{"error": error})
}

func AppName() string {
	return Catalog.Format("zh-Hans", "appName", nil)
}

func TooltipWithShortcut(name string, keys string) string {
	return Catalog.Format("zh-Hans", "tooltipWithShortcut", map[string]any{"name": name, "keys": keys})
}

func TitleSwitchProject() string {
	return Catalog.Format("zh-Hans", "titleSwitchProject", nil)
}

func ViewFiles() string {
	return Catalog.Format("zh-Hans", "viewFiles", nil)
}

func ViewSearch() string {
	return Catalog.Format("zh-Hans", "viewSearch", nil)
}

func NavigationConsole() string { return Catalog.Format("zh-Hans", "navigationConsole", nil) }

func NavigationSettings() string {
	return Catalog.Format("zh-Hans", "navigationSettings", nil)
}

func ActionNewFile() string {
	return Catalog.Format("zh-Hans", "actionNewFile", nil)
}

func ActionNewFolder() string {
	return Catalog.Format("zh-Hans", "actionNewFolder", nil)
}

func ActionCollapseAll() string {
	return Catalog.Format("zh-Hans", "actionCollapseAll", nil)
}

func ActionRefresh() string {
	return Catalog.Format("zh-Hans", "actionRefresh", nil)
}

func ActionClearResults() string {
	return Catalog.Format("zh-Hans", "actionClearResults", nil)
}

func ActionMore() string {
	return Catalog.Format("zh-Hans", "actionMore", nil)
}

func FilesEmptyTitle() string {
	return Catalog.Format("zh-Hans", "filesEmptyTitle", nil)
}

func FilesEmptyHint() string {
	return Catalog.Format("zh-Hans", "filesEmptyHint", nil)
}

func SearchEmptyTitle() string {
	return Catalog.Format("zh-Hans", "searchEmptyTitle", nil)
}

func SearchEmptyHint() string {
	return Catalog.Format("zh-Hans", "searchEmptyHint", nil)
}

func ActionGoBack() string {
	return Catalog.Format("zh-Hans", "actionGoBack", nil)
}

func ActionGoForward() string {
	return Catalog.Format("zh-Hans", "actionGoForward", nil)
}

func ActionFind() string {
	return Catalog.Format("zh-Hans", "actionFind", nil)
}

func ActionToggleLeftPanel() string {
	return Catalog.Format("zh-Hans", "actionToggleLeftPanel", nil)
}

func ActionToggleBottomPanel() string {
	return Catalog.Format("zh-Hans", "actionToggleBottomPanel", nil)
}

func ActionToggleTerminal() string {
	return Catalog.Format("zh-Hans", "actionToggleTerminal", nil)
}

func PanelSections() string {
	return Catalog.Format("zh-Hans", "panelSections", nil)
}

func PanelTerminal() string {
	return Catalog.Format("zh-Hans", "panelTerminal", nil)
}

func PanelProblems() string {
	return Catalog.Format("zh-Hans", "panelProblems", nil)
}

func PanelOutput() string {
	return Catalog.Format("zh-Hans", "panelOutput", nil)
}

func ActionMaximizePanel() string {
	return Catalog.Format("zh-Hans", "actionMaximizePanel", nil)
}

func ActionClosePanel() string {
	return Catalog.Format("zh-Hans", "actionClosePanel", nil)
}

func TerminalEmpty(action string) string {
	return Catalog.Format("zh-Hans", "terminalEmpty", map[string]any{"action": action})
}

func ProblemsEmpty(action string) string {
	return Catalog.Format("zh-Hans", "problemsEmpty", map[string]any{"action": action})
}

func OutputEmpty() string {
	return Catalog.Format("zh-Hans", "outputEmpty", nil)
}

func ResizeLeftPanel() string {
	return Catalog.Format("zh-Hans", "resizeLeftPanel", nil)
}

func ResizeBottomPanel() string {
	return Catalog.Format("zh-Hans", "resizeBottomPanel", nil)
}

func StatusErrors(count int) string {
	return Catalog.Format("zh-Hans", "statusErrors", map[string]any{"count": count})
}

func StatusWarnings(count int) string {
	return Catalog.Format("zh-Hans", "statusWarnings", map[string]any{"count": count})
}

func StatusCursor(line int, column int) string {
	return Catalog.Format("zh-Hans", "statusCursor", map[string]any{"line": line, "column": column})
}

func StatusIndent(size int) string {
	return Catalog.Format("zh-Hans", "statusIndent", map[string]any{"size": size})
}

func StatusEOLLF() string {
	return Catalog.Format("zh-Hans", "statusEOLLF", nil)
}

func StatusPlainText() string {
	return Catalog.Format("zh-Hans", "statusPlainText", nil)
}

func TitleNoFolder() string {
	return Catalog.Format("zh-Hans", "titleNoFolder", nil)
}

func ActionOpenFolder() string {
	return Catalog.Format("zh-Hans", "actionOpenFolder", nil)
}

func ActionOpenFolderEllipsis() string {
	return Catalog.Format("zh-Hans", "actionOpenFolderEllipsis", nil)
}

func OpenFolderTitle() string {
	return Catalog.Format("zh-Hans", "openFolderTitle", nil)
}

func ActionOpen() string {
	return Catalog.Format("zh-Hans", "actionOpen", nil)
}

func OpenFolderFailed(error string) string {
	return Catalog.Format("zh-Hans", "openFolderFailed", map[string]any{"error": error})
}

func ListFailed(error string) string {
	return Catalog.Format("zh-Hans", "listFailed", map[string]any{"error": error})
}

func WatchDegraded() string {
	return Catalog.Format("zh-Hans", "watchDegraded", nil)
}

func ActionRename() string {
	return Catalog.Format("zh-Hans", "actionRename", nil)
}

func ActionDelete() string {
	return Catalog.Format("zh-Hans", "actionDelete", nil)
}

func ActionCopyPath() string {
	return Catalog.Format("zh-Hans", "actionCopyPath", nil)
}

func ActionCopyRelativePath() string {
	return Catalog.Format("zh-Hans", "actionCopyRelativePath", nil)
}

func ActionRevealFinder() string {
	return Catalog.Format("zh-Hans", "actionRevealFinder", nil)
}

func ActionRevealExplorer() string {
	return Catalog.Format("zh-Hans", "actionRevealExplorer", nil)
}

func ActionRevealFileManager() string {
	return Catalog.Format("zh-Hans", "actionRevealFileManager", nil)
}

func ActionRevealInFiles() string {
	return Catalog.Format("zh-Hans", "actionRevealInFiles", nil)
}

func ActionOpenInTerminal() string {
	return Catalog.Format("zh-Hans", "actionOpenInTerminal", nil)
}

func MovedToTrash() string {
	return Catalog.Format("zh-Hans", "movedToTrash", nil)
}

func TrashFailed(error string) string {
	return Catalog.Format("zh-Hans", "trashFailed", map[string]any{"error": error})
}

func CreateFailed(error string) string {
	return Catalog.Format("zh-Hans", "createFailed", map[string]any{"error": error})
}

func RenameFailed(error string) string {
	return Catalog.Format("zh-Hans", "renameFailed", map[string]any{"error": error})
}

func MoveFailed(error string) string {
	return Catalog.Format("zh-Hans", "moveFailed", map[string]any{"error": error})
}

func ErrorExists() string {
	return Catalog.Format("zh-Hans", "errorExists", nil)
}

func ErrorOutsideWorkspace() string {
	return Catalog.Format("zh-Hans", "errorOutsideWorkspace", nil)
}

func ErrorIntoSelf() string {
	return Catalog.Format("zh-Hans", "errorIntoSelf", nil)
}

func ActionCloseTab() string {
	return Catalog.Format("zh-Hans", "actionCloseTab", nil)
}

func ActionCloseOtherTabs() string {
	return Catalog.Format("zh-Hans", "actionCloseOtherTabs", nil)
}

func ActionCloseAllTabs() string {
	return Catalog.Format("zh-Hans", "actionCloseAllTabs", nil)
}

func UntitledFile() string {
	return Catalog.Format("zh-Hans", "untitledFile", nil)
}

func TabUnsaved() string {
	return Catalog.Format("zh-Hans", "tabUnsaved", nil)
}

func PathBar() string {
	return Catalog.Format("zh-Hans", "pathBar", nil)
}

func BreadcrumbLoading() string    { return Catalog.Format("zh-Hans", "breadcrumbLoading", nil) }
func BreadcrumbSymbols() string    { return Catalog.Format("zh-Hans", "breadcrumbSymbols", nil) }
func BreadcrumbNoSymbols() string  { return Catalog.Format("zh-Hans", "breadcrumbNoSymbols", nil) }
func BreadcrumbNoProvider() string { return Catalog.Format("zh-Hans", "breadcrumbNoProvider", nil) }
func BreadcrumbSymbolError(reason string) string {
	return Catalog.Format("zh-Hans", "breadcrumbSymbolError", map[string]any{"error": reason})
}

func BannerChangedOnDisk() string {
	return Catalog.Format("zh-Hans", "bannerChangedOnDisk", nil)
}

func ActionCompare() string {
	return Catalog.Format("zh-Hans", "actionCompare", nil)
}

func ActionUseDisk() string {
	return Catalog.Format("zh-Hans", "actionUseDisk", nil)
}

func ActionKeepMine() string {
	return Catalog.Format("zh-Hans", "actionKeepMine", nil)
}

func BannerLongLine() string {
	return Catalog.Format("zh-Hans", "bannerLongLine", nil)
}

func BannerLarge() string {
	return Catalog.Format("zh-Hans", "bannerLarge", nil)
}

func BannerNoHighlight() string {
	return Catalog.Format("zh-Hans", "bannerNoHighlight", nil)
}

func BannerReadOnly() string {
	return Catalog.Format("zh-Hans", "bannerReadOnly", nil)
}

func NoticeBinaryTitle() string {
	return Catalog.Format("zh-Hans", "noticeBinaryTitle", nil)
}

func NoticeBinaryHint() string {
	return Catalog.Format("zh-Hans", "noticeBinaryHint", nil)
}

func NoticeTooLargeTitle() string {
	return Catalog.Format("zh-Hans", "noticeTooLargeTitle", nil)
}

func NoticeTooLargeHint() string {
	return Catalog.Format("zh-Hans", "noticeTooLargeHint", nil)
}

func NoticeImageTitle() string {
	return Catalog.Format("zh-Hans", "noticeImageTitle", nil)
}

func NoticeImageHint() string {
	return Catalog.Format("zh-Hans", "noticeImageHint", nil)
}

func NoticeFailedTitle() string {
	return Catalog.Format("zh-Hans", "noticeFailedTitle", nil)
}

func ActionOpenExternally() string {
	return Catalog.Format("zh-Hans", "actionOpenExternally", nil)
}

func ImageSize(width int, height int) string {
	return Catalog.Format("zh-Hans", "imageSize", map[string]any{"width": width, "height": height})
}

func MediaPlay() string {
	return Catalog.Format("zh-Hans", "mediaPlay", nil)
}

func MediaPause() string {
	return Catalog.Format("zh-Hans", "mediaPause", nil)
}

func MediaMute() string {
	return Catalog.Format("zh-Hans", "mediaMute", nil)
}

func MediaUnmute() string {
	return Catalog.Format("zh-Hans", "mediaUnmute", nil)
}

func MediaLoop() string {
	return Catalog.Format("zh-Hans", "mediaLoop", nil)
}

func MediaSeek() string {
	return Catalog.Format("zh-Hans", "mediaSeek", nil)
}

func MediaTime(position string, duration string) string {
	return Catalog.Format("zh-Hans", "mediaTime", map[string]any{"position": position, "duration": duration})
}

func MediaLoading() string {
	return Catalog.Format("zh-Hans", "mediaLoading", nil)
}

func MediaAudioInfo(format string, duration string) string {
	return Catalog.Format("zh-Hans", "mediaAudioInfo", map[string]any{"format": format, "duration": duration})
}

func NoticeVideoTitle() string {
	return Catalog.Format("zh-Hans", "noticeVideoTitle", nil)
}

func NoticeVideoHint() string {
	return Catalog.Format("zh-Hans", "noticeVideoHint", nil)
}

func NoticeAudioTitle() string {
	return Catalog.Format("zh-Hans", "noticeAudioTitle", nil)
}

func NoticeAudioHint() string {
	return Catalog.Format("zh-Hans", "noticeAudioHint", nil)
}

func SaveFailed(name string, error string) string {
	return Catalog.Format("zh-Hans", "saveFailed", map[string]any{"name": name, "error": error})
}

func SavePromptFailed(reason string) string {
	return Catalog.Format("zh-Hans", "savePromptFailed", map[string]any{"error": reason})
}

func ConfirmCloseOne(name string) string {
	return Catalog.Format("zh-Hans", "confirmCloseOne", map[string]any{"name": name})
}

func ConfirmCloseMany(count int) string {
	return Catalog.Format("zh-Hans", "confirmCloseMany", map[string]any{"count": count})
}

func ConfirmCloseRemaining(count int) string {
	return Catalog.Format("zh-Hans", "confirmCloseRemaining", map[string]any{"count": count})
}

func ConfirmCloseHint() string {
	return Catalog.Format("zh-Hans", "confirmCloseHint", nil)
}

func ActionSave() string {
	return Catalog.Format("zh-Hans", "actionSave", nil)
}

func ActionSaveAll() string {
	return Catalog.Format("zh-Hans", "actionSaveAll", nil)
}

func ActionDontSave() string {
	return Catalog.Format("zh-Hans", "actionDontSave", nil)
}

func ActionCancel() string {
	return Catalog.Format("zh-Hans", "actionCancel", nil)
}

func SettingsInvalid() string {
	return Catalog.Format("zh-Hans", "settingsInvalid", nil)
}

func SettingsSaveFailed() string {
	return Catalog.Format("zh-Hans", "settingsSaveFailed", nil)
}

func KeybindingsInvalid() string {
	return Catalog.Format("zh-Hans", "keybindingsInvalid", nil)
}

func StatusChordPending(keys string) string {
	return Catalog.Format("zh-Hans", "statusChordPending", map[string]any{"keys": keys})
}

func StatusIndentSpaces(size int) string {
	return Catalog.Format("zh-Hans", "statusIndentSpaces", map[string]any{"size": size})
}

func StatusEncoding(encoding string) string {
	return Catalog.Format("zh-Hans", "statusEncoding", map[string]any{"encoding": encoding})
}

func StatusEOLCRLF() string {
	return Catalog.Format("zh-Hans", "statusEOLCRLF", nil)
}

func ActionFileSave() string {
	return Catalog.Format("zh-Hans", "actionFileSave", nil)
}

func ActionFileSaveAll() string {
	return Catalog.Format("zh-Hans", "actionFileSaveAll", nil)
}

func ActionTabClose() string {
	return Catalog.Format("zh-Hans", "actionTabClose", nil)
}

func ActionFileNew() string {
	return Catalog.Format("zh-Hans", "actionFileNew", nil)
}

func ActionFolderOpen() string {
	return Catalog.Format("zh-Hans", "actionFolderOpen", nil)
}

func ActionViewFiles() string {
	return Catalog.Format("zh-Hans", "actionViewFiles", nil)
}

func ActionViewSearch() string {
	return Catalog.Format("zh-Hans", "actionViewSearch", nil)
}

func ActionPanelLeft() string {
	return Catalog.Format("zh-Hans", "actionPanelLeft", nil)
}

func ActionPanelBottom() string {
	return Catalog.Format("zh-Hans", "actionPanelBottom", nil)
}

func ActionTerminalToggle() string {
	return Catalog.Format("zh-Hans", "actionTerminalToggle", nil)
}

func ActionTerminalNew() string {
	return Catalog.Format("zh-Hans", "actionTerminalNew", nil)
}

func ActionEditorFind() string {
	return Catalog.Format("zh-Hans", "actionEditorFind", nil)
}

func ActionEditorReplace() string {
	return Catalog.Format("zh-Hans", "actionEditorReplace", nil)
}

func ActionEditorSplit() string {
	return Catalog.Format("zh-Hans", "actionEditorSplit", nil)
}

func ActionNavBack() string {
	return Catalog.Format("zh-Hans", "actionNavBack", nil)
}

func ActionNavForward() string {
	return Catalog.Format("zh-Hans", "actionNavForward", nil)
}

func ActionEditorSuggest() string {
	return Catalog.Format("zh-Hans", "actionEditorSuggest", nil)
}

func ActionEditorDefinition() string {
	return Catalog.Format("zh-Hans", "actionEditorDefinition", nil)
}

func ActionSettingsOpen() string {
	return Catalog.Format("zh-Hans", "actionSettingsOpen", nil)
}

func ActionTreeRename() string {
	return Catalog.Format("zh-Hans", "actionTreeRename", nil)
}

func ActionTreeOpen() string {
	return Catalog.Format("zh-Hans", "actionTreeOpen", nil)
}

func ActionTreeDelete() string {
	return Catalog.Format("zh-Hans", "actionTreeDelete", nil)
}

func ActionTreeNewFile() string {
	return Catalog.Format("zh-Hans", "actionTreeNewFile", nil)
}

func ActionTreeNewFolder() string {
	return Catalog.Format("zh-Hans", "actionTreeNewFolder", nil)
}

func ActionTreeCollapseAll() string {
	return Catalog.Format("zh-Hans", "actionTreeCollapseAll", nil)
}

func ActionOpenSettingsJSON() string {
	return Catalog.Format("zh-Hans", "actionOpenSettingsJSON", nil)
}

func ActionOpenKeybindingsJSON() string {
	return Catalog.Format("zh-Hans", "actionOpenKeybindingsJSON", nil)
}

func ActionEditInSettingsJSON() string {
	return Catalog.Format("zh-Hans", "actionEditInSettingsJSON", nil)
}

func ToastComingSoon() string {
	return Catalog.Format("zh-Hans", "toastComingSoon", nil)
}

func SearchToggleReplace() string {
	return Catalog.Format("zh-Hans", "searchToggleReplace", nil)
}

func SearchPlaceholder() string {
	return Catalog.Format("zh-Hans", "searchPlaceholder", nil)
}

func SearchReplacePlaceholder() string {
	return Catalog.Format("zh-Hans", "searchReplacePlaceholder", nil)
}

func SearchReplaceAll() string {
	return Catalog.Format("zh-Hans", "searchReplaceAll", nil)
}

func SearchReplaceInFile() string {
	return Catalog.Format("zh-Hans", "searchReplaceInFile", nil)
}

func SearchMatchCase() string {
	return Catalog.Format("zh-Hans", "searchMatchCase", nil)
}

func SearchWholeWord() string {
	return Catalog.Format("zh-Hans", "searchWholeWord", nil)
}

func SearchRegex() string {
	return Catalog.Format("zh-Hans", "searchRegex", nil)
}

func SearchInclude() string {
	return Catalog.Format("zh-Hans", "searchInclude", nil)
}

func SearchExclude() string {
	return Catalog.Format("zh-Hans", "searchExclude", nil)
}

func SearchGlobPlaceholder() string {
	return Catalog.Format("zh-Hans", "searchGlobPlaceholder", nil)
}

func SearchFailed(error string) string {
	return Catalog.Format("zh-Hans", "searchFailed", map[string]any{"error": error})
}

func SearchNoFolder() string {
	return Catalog.Format("zh-Hans", "searchNoFolder", nil)
}

func SearchRunning(count int, files int) string {
	return Catalog.Format("zh-Hans", "searchRunning", map[string]any{"count": count, "files": files})
}

func SearchNoResults() string {
	return Catalog.Format("zh-Hans", "searchNoResults", nil)
}

func SearchSummary(count int, files int) string {
	return Catalog.Format("zh-Hans", "searchSummary", map[string]any{"count": count, "files": files})
}

func SearchTruncated(count int) string {
	return Catalog.Format("zh-Hans", "searchTruncated", map[string]any{"count": count})
}

func SearchResults() string {
	return Catalog.Format("zh-Hans", "searchResults", nil)
}

func ReplaceFailed(error string) string {
	return Catalog.Format("zh-Hans", "replaceFailed", map[string]any{"error": error})
}

func ReplaceDone(count int, files int) string {
	return Catalog.Format("zh-Hans", "replaceDone", map[string]any{"count": count, "files": files})
}

func ReplaceDoneSkipped(count int, files int, skipped int) string {
	return Catalog.Format("zh-Hans", "replaceDoneSkipped", map[string]any{"count": count, "files": files, "skipped": skipped})
}

func ReplaceDoneFailed(count int, files int, failed int) string {
	return Catalog.Format("zh-Hans", "replaceDoneFailed", map[string]any{"count": count, "files": files, "failed": failed})
}

func SettingsTitle() string {
	return Catalog.Format("zh-Hans", "settingsTitle", nil)
}

func SettingsFilter() string {
	return Catalog.Format("zh-Hans", "settingsFilter", nil)
}

func SettingsNoMatch() string {
	return Catalog.Format("zh-Hans", "settingsNoMatch", nil)
}

func SettingsAddGlob() string {
	return Catalog.Format("zh-Hans", "settingsAddGlob", nil)
}

func SettingsCatEditor() string {
	return Catalog.Format("zh-Hans", "settingsCatEditor", nil)
}

func SettingsCatFiles() string {
	return Catalog.Format("zh-Hans", "settingsCatFiles", nil)
}

func SettingsCatSearch() string {
	return Catalog.Format("zh-Hans", "settingsCatSearch", nil)
}

func SettingsCatTerminal() string {
	return Catalog.Format("zh-Hans", "settingsCatTerminal", nil)
}

func SettingsCatLSP() string {
	return Catalog.Format("zh-Hans", "settingsCatLSP", nil)
}

func SettingsCatKeys() string {
	return Catalog.Format("zh-Hans", "settingsCatKeys", nil)
}

func SettingsCatAbout() string {
	return Catalog.Format("zh-Hans", "settingsCatAbout", nil)
}

func SettingsKeysHint() string {
	return Catalog.Format("zh-Hans", "settingsKeysHint", nil)
}

func KeyNone() string {
	return Catalog.Format("zh-Hans", "keyNone", nil)
}

func KeyConflict(actions string) string {
	return Catalog.Format("zh-Hans", "keyConflict", map[string]any{"actions": actions})
}

func KeyConflictShort() string {
	return Catalog.Format("zh-Hans", "keyConflictShort", nil)
}

func ListSeparator() string {
	return Catalog.Format("zh-Hans", "listSeparator", nil)
}

func SettingValueAuto() string {
	return Catalog.Format("zh-Hans", "settingValueAuto", nil)
}

func SettingValueOff() string {
	return Catalog.Format("zh-Hans", "settingValueOff", nil)
}

func SettingValueAfterDelay() string {
	return Catalog.Format("zh-Hans", "settingValueAfterDelay", nil)
}

func SettingValueOnFocusChange() string {
	return Catalog.Format("zh-Hans", "settingValueOnFocusChange", nil)
}

func SettingEditorFontSize() string {
	return Catalog.Format("zh-Hans", "settingEditorFontSize", nil)
}

func SettingEditorFontSizeHint() string {
	return Catalog.Format("zh-Hans", "settingEditorFontSizeHint", nil)
}

func SettingEditorFontFamily() string {
	return Catalog.Format("zh-Hans", "settingEditorFontFamily", nil)
}

func SettingEditorFontFamilyHint() string {
	return Catalog.Format("zh-Hans", "settingEditorFontFamilyHint", nil)
}

func SettingEditorTabSize() string {
	return Catalog.Format("zh-Hans", "settingEditorTabSize", nil)
}

func SettingEditorTabSizeHint() string {
	return Catalog.Format("zh-Hans", "settingEditorTabSizeHint", nil)
}

func SettingEditorInsertSpaces() string {
	return Catalog.Format("zh-Hans", "settingEditorInsertSpaces", nil)
}

func SettingEditorInsertSpacesHint() string {
	return Catalog.Format("zh-Hans", "settingEditorInsertSpacesHint", nil)
}

func SettingEditorDetectIndentation() string {
	return Catalog.Format("zh-Hans", "settingEditorDetectIndentation", nil)
}

func SettingEditorDetectIndentationHint() string {
	return Catalog.Format("zh-Hans", "settingEditorDetectIndentationHint", nil)
}

func SettingEditorWordWrap() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrap", nil)
}

func SettingEditorWordWrapHint() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapHint", nil)
}

func SettingEditorLineNumbers() string {
	return Catalog.Format("zh-Hans", "settingEditorLineNumbers", nil)
}

func SettingEditorLineNumbersHint() string {
	return Catalog.Format("zh-Hans", "settingEditorLineNumbersHint", nil)
}

func SettingFilesEncoding() string {
	return Catalog.Format("zh-Hans", "settingFilesEncoding", nil)
}

func SettingFilesEncodingHint() string {
	return Catalog.Format("zh-Hans", "settingFilesEncodingHint", nil)
}

func SettingFilesEol() string {
	return Catalog.Format("zh-Hans", "settingFilesEol", nil)
}

func SettingFilesEolHint() string {
	return Catalog.Format("zh-Hans", "settingFilesEolHint", nil)
}

func SettingFilesTrimTrailingWhitespace() string {
	return Catalog.Format("zh-Hans", "settingFilesTrimTrailingWhitespace", nil)
}

func SettingFilesTrimTrailingWhitespaceHint() string {
	return Catalog.Format("zh-Hans", "settingFilesTrimTrailingWhitespaceHint", nil)
}

func SettingFilesInsertFinalNewline() string {
	return Catalog.Format("zh-Hans", "settingFilesInsertFinalNewline", nil)
}

func SettingFilesInsertFinalNewlineHint() string {
	return Catalog.Format("zh-Hans", "settingFilesInsertFinalNewlineHint", nil)
}

func SettingFilesAutoSave() string {
	return Catalog.Format("zh-Hans", "settingFilesAutoSave", nil)
}

func SettingFilesAutoSaveHint() string {
	return Catalog.Format("zh-Hans", "settingFilesAutoSaveHint", nil)
}

func SettingFilesAutoSaveDelay() string {
	return Catalog.Format("zh-Hans", "settingFilesAutoSaveDelay", nil)
}

func SettingFilesAutoSaveDelayHint() string {
	return Catalog.Format("zh-Hans", "settingFilesAutoSaveDelayHint", nil)
}

func SettingFilesExclude() string {
	return Catalog.Format("zh-Hans", "settingFilesExclude", nil)
}

func SettingFilesExcludeHint() string {
	return Catalog.Format("zh-Hans", "settingFilesExcludeHint", nil)
}

func SettingSearchExclude() string {
	return Catalog.Format("zh-Hans", "settingSearchExclude", nil)
}

func SettingSearchExcludeHint() string {
	return Catalog.Format("zh-Hans", "settingSearchExcludeHint", nil)
}

func SettingSearchUseIgnoreFiles() string {
	return Catalog.Format("zh-Hans", "settingSearchUseIgnoreFiles", nil)
}

func SettingSearchUseIgnoreFilesHint() string {
	return Catalog.Format("zh-Hans", "settingSearchUseIgnoreFilesHint", nil)
}

func SettingTerminalShell() string {
	return Catalog.Format("zh-Hans", "settingTerminalShell", nil)
}

func SettingTerminalShellHint() string {
	return Catalog.Format("zh-Hans", "settingTerminalShellHint", nil)
}

func SettingTerminalFontSize() string {
	return Catalog.Format("zh-Hans", "settingTerminalFontSize", nil)
}

func SettingTerminalFontSizeHint() string {
	return Catalog.Format("zh-Hans", "settingTerminalFontSizeHint", nil)
}

func SettingTerminalEnv() string {
	return Catalog.Format("zh-Hans", "settingTerminalEnv", nil)
}

func SettingTerminalEnvHint() string {
	return Catalog.Format("zh-Hans", "settingTerminalEnvHint", nil)
}

func SettingLspServers() string {
	return Catalog.Format("zh-Hans", "settingLspServers", nil)
}

func SettingLspServersHint() string {
	return Catalog.Format("zh-Hans", "settingLspServersHint", nil)
}

func SettingLspEnabled() string {
	return Catalog.Format("zh-Hans", "settingLspEnabled", nil)
}

func SettingLspEnabledHint() string {
	return Catalog.Format("zh-Hans", "settingLspEnabledHint", nil)
}

func ActionUndo() string {
	return Catalog.Format("zh-Hans", "actionUndo", nil)
}

func ActionOK() string {
	return Catalog.Format("zh-Hans", "actionOK", nil)
}

func RunInTerminal() string {
	return Catalog.Format("zh-Hans", "runInTerminal", nil)
}

func DiffDisk(name string) string {
	return Catalog.Format("zh-Hans", "diffDisk", map[string]any{"name": name})
}

func DiffNotText() string {
	return Catalog.Format("zh-Hans", "diffNotText", nil)
}

func DiffFailed(error string) string {
	return Catalog.Format("zh-Hans", "diffFailed", map[string]any{"error": error})
}

func ActionRestorePanel() string {
	return Catalog.Format("zh-Hans", "actionRestorePanel", nil)
}

func TerminalSessions() string {
	return Catalog.Format("zh-Hans", "terminalSessions", nil)
}

func TerminalLabel(name string) string {
	return Catalog.Format("zh-Hans", "terminalLabel", map[string]any{"name": name})
}

func TerminalEmptyTitle() string {
	return Catalog.Format("zh-Hans", "terminalEmptyTitle", nil)
}

func TerminalStartFailed(error string) string {
	return Catalog.Format("zh-Hans", "terminalStartFailed", map[string]any{"error": error})
}

func TerminalExited(code string) string {
	return Catalog.Format("zh-Hans", "terminalExited", map[string]any{"code": code})
}

func TerminalExitCode(code string) string {
	return Catalog.Format("zh-Hans", "terminalExitCode", map[string]any{"code": code})
}

func ActionTerminalClear() string {
	return Catalog.Format("zh-Hans", "actionTerminalClear", nil)
}

func ActionTerminalSplit() string {
	return Catalog.Format("zh-Hans", "actionTerminalSplit", nil)
}

func ActionTerminalClose() string {
	return Catalog.Format("zh-Hans", "actionTerminalClose", nil)
}

func ProblemsEmptyTitle() string {
	return Catalog.Format("zh-Hans", "problemsEmptyTitle", nil)
}

func OutputChannel() string {
	return Catalog.Format("zh-Hans", "outputChannel", nil)
}

func OutputChannelApp() string {
	return Catalog.Format("zh-Hans", "outputChannelApp", nil)
}

func ActionClearOutput() string {
	return Catalog.Format("zh-Hans", "actionClearOutput", nil)
}

func OutputEmptyTitle() string {
	return Catalog.Format("zh-Hans", "outputEmptyTitle", nil)
}

func OutputTerminalStarted(shell string, dir string) string {
	return Catalog.Format("zh-Hans", "outputTerminalStarted", map[string]any{"shell": shell, "dir": dir})
}

func OutputTerminalExited(name string, code string) string {
	return Catalog.Format("zh-Hans", "outputTerminalExited", map[string]any{"name": name, "code": code})
}

func OutputWorkspaceOpened(dir string) string {
	return Catalog.Format("zh-Hans", "outputWorkspaceOpened", map[string]any{"dir": dir})
}

func OutputSessionRestoreFailed(error string) string {
	return Catalog.Format("zh-Hans", "outputSessionRestoreFailed", map[string]any{"error": error})
}

func OutputSessionSaveFailed(error string) string {
	return Catalog.Format("zh-Hans", "outputSessionSaveFailed", map[string]any{"error": error})
}

func RecentMissing() string {
	return Catalog.Format("zh-Hans", "recentMissing", nil)
}

func RecentMissingToast() string {
	return Catalog.Format("zh-Hans", "recentMissingToast", nil)
}

func ActionOpenInCurrentWindow() string {
	return Catalog.Format("zh-Hans", "actionOpenInCurrentWindow", nil)
}

func ActionOpenInNewWindow() string {
	return Catalog.Format("zh-Hans", "actionOpenInNewWindow", nil)
}

func ActionRemoveRecent() string {
	return Catalog.Format("zh-Hans", "actionRemoveRecent", nil)
}

func ActionClearRecent() string {
	return Catalog.Format("zh-Hans", "actionClearRecent", nil)
}

func ActionCloseFolder() string {
	return Catalog.Format("zh-Hans", "actionCloseFolder", nil)
}

func OutputChannelLSP() string {
	return Catalog.Format("zh-Hans", "outputChannelLSP", nil)
}

func CompletionFooterHint() string {
	return Catalog.Format("zh-Hans", "completionFooterHint", nil)
}

func CompletionWordInFile() string {
	return Catalog.Format("zh-Hans", "completionWordInFile", nil)
}

func CompletionSourceBuiltin() string {
	return Catalog.Format("zh-Hans", "completionSourceBuiltin", nil)
}

func CompletionDocLabel() string {
	return Catalog.Format("zh-Hans", "completionDocLabel", nil)
}

func StatusLSPStarting(name string) string {
	return Catalog.Format("zh-Hans", "statusLSPStarting", map[string]any{"name": name})
}

func StatusLSPRestarting(name string, attempt int) string {
	return Catalog.Format("zh-Hans", "statusLSPRestarting", map[string]any{"name": name, "attempt": attempt})
}

func StatusLSPReadyVersion(name string, version string) string {
	return Catalog.Format("zh-Hans", "statusLSPReadyVersion", map[string]any{"name": name, "version": version})
}

func StatusLSPCrashed(name string) string {
	return Catalog.Format("zh-Hans", "statusLSPCrashed", map[string]any{"name": name})
}

func StatusLSPMissing(name string) string {
	return Catalog.Format("zh-Hans", "statusLSPMissing", map[string]any{"name": name})
}

func StatusLSPTooltip(name string) string {
	return Catalog.Format("zh-Hans", "statusLSPTooltip", map[string]any{"name": name})
}

func ActionRestartLSP() string {
	return Catalog.Format("zh-Hans", "actionRestartLSP", nil)
}

func ActionOpenLSPOutput() string {
	return Catalog.Format("zh-Hans", "actionOpenLSPOutput", nil)
}

func LspStatusVersion(version string) string {
	return Catalog.Format("zh-Hans", "lspStatusVersion", map[string]any{"version": version})
}

func LspMissingTitle(name string) string {
	return Catalog.Format("zh-Hans", "lspMissingTitle", map[string]any{"name": name})
}

func LspMissingHint(name string) string {
	return Catalog.Format("zh-Hans", "lspMissingHint", map[string]any{"name": name})
}

func LspMissingNoHint(name string) string {
	return Catalog.Format("zh-Hans", "lspMissingNoHint", map[string]any{"name": name})
}

func ActionCopyCommand() string {
	return Catalog.Format("zh-Hans", "actionCopyCommand", nil)
}

func ActionClose() string {
	return Catalog.Format("zh-Hans", "actionClose", nil)
}

func LspCommandCopied() string {
	return Catalog.Format("zh-Hans", "lspCommandCopied", nil)
}

func LspNoDefinition() string {
	return Catalog.Format("zh-Hans", "lspNoDefinition", nil)
}

func LspDefinitionsTitle(count int) string {
	return Catalog.Format("zh-Hans", "lspDefinitionsTitle", map[string]any{"count": count})
}

func OutputLSPStarting(name string) string {
	return Catalog.Format("zh-Hans", "outputLSPStarting", map[string]any{"name": name})
}

func OutputLSPReady(name string) string {
	return Catalog.Format("zh-Hans", "outputLSPReady", map[string]any{"name": name})
}

func OutputLSPReadyVersion(name string, version string) string {
	return Catalog.Format("zh-Hans", "outputLSPReadyVersion", map[string]any{"name": name, "version": version})
}

func OutputLSPCrashed(name string, error string) string {
	return Catalog.Format("zh-Hans", "outputLSPCrashed", map[string]any{"name": name, "error": error})
}

func OutputLSPMissing(name string, error string) string {
	return Catalog.Format("zh-Hans", "outputLSPMissing", map[string]any{"name": name, "error": error})
}

func OutputLSPRestarting(name string) string {
	return Catalog.Format("zh-Hans", "outputLSPRestarting", map[string]any{"name": name})
}

func ProblemsSeverityError() string {
	return Catalog.Format("zh-Hans", "problemsSeverityError", nil)
}

func ProblemsSeverityWarning() string {
	return Catalog.Format("zh-Hans", "problemsSeverityWarning", nil)
}

func ProblemsSeverityInfo() string {
	return Catalog.Format("zh-Hans", "problemsSeverityInfo", nil)
}

func ProblemsSeverityHint() string {
	return Catalog.Format("zh-Hans", "problemsSeverityHint", nil)
}

func ActionCloseTabsToRight() string {
	return Catalog.Format("zh-Hans", "actionCloseTabsToRight", nil)
}

func ActionCloseSavedTabs() string {
	return Catalog.Format("zh-Hans", "actionCloseSavedTabs", nil)
}

func ActionKeepOpen() string {
	return Catalog.Format("zh-Hans", "actionKeepOpen", nil)
}

func SettingFontDefault() string {
	return Catalog.Format("zh-Hans", "settingFontDefault", nil)
}

func SettingFontSearchPlaceholder() string {
	return Catalog.Format("zh-Hans", "settingFontSearchPlaceholder", nil)
}

func SettingFontLoading() string {
	return Catalog.Format("zh-Hans", "settingFontLoading", nil)
}

func SettingFontMonospaced() string {
	return Catalog.Format("zh-Hans", "settingFontMonospaced", nil)
}

func SettingFontOther() string {
	return Catalog.Format("zh-Hans", "settingFontOther", nil)
}

func MenuNoMatch() string {
	return Catalog.Format("zh-Hans", "menuNoMatch", nil)
}

func TreeRootSelect() string {
	return Catalog.Format("zh-Hans", "treeRootSelect", nil)
}

func ActionMarkdownPreview() string {
	return Catalog.Format("zh-Hans", "actionMarkdownPreview", nil)
}

func ActionMarkdownSplit() string {
	return Catalog.Format("zh-Hans", "actionMarkdownSplit", nil)
}

func ActionMarkdownEdit() string {
	return Catalog.Format("zh-Hans", "actionMarkdownEdit", nil)
}

func StatusTooltipIndent() string {
	return Catalog.Format("zh-Hans", "statusTooltipIndent", nil)
}

func StatusTooltipEncoding() string {
	return Catalog.Format("zh-Hans", "statusTooltipEncoding", nil)
}

func StatusTooltipEOL() string {
	return Catalog.Format("zh-Hans", "statusTooltipEOL", nil)
}

func StatusTooltipLanguage() string {
	return Catalog.Format("zh-Hans", "statusTooltipLanguage", nil)
}

func StatusIndentUseSpaces() string {
	return Catalog.Format("zh-Hans", "statusIndentUseSpaces", nil)
}

func StatusIndentUseTabs() string {
	return Catalog.Format("zh-Hans", "statusIndentUseTabs", nil)
}

func StatusIndentSize() string {
	return Catalog.Format("zh-Hans", "statusIndentSize", nil)
}

func StatusIndentConvertSpaces() string {
	return Catalog.Format("zh-Hans", "statusIndentConvertSpaces", nil)
}

func StatusIndentConvertTabs() string {
	return Catalog.Format("zh-Hans", "statusIndentConvertTabs", nil)
}

func StatusEncodingReopen() string {
	return Catalog.Format("zh-Hans", "statusEncodingReopen", nil)
}

func StatusEncodingSave() string {
	return Catalog.Format("zh-Hans", "statusEncodingSave", nil)
}

func ConfirmReopenEncodingTitle(name string, encoding string) string {
	return Catalog.Format("zh-Hans", "confirmReopenEncodingTitle", map[string]any{"name": name, "encoding": encoding})
}

func ConfirmReopenEncodingBody() string {
	return Catalog.Format("zh-Hans", "confirmReopenEncodingBody", nil)
}

func ActionReopen() string {
	return Catalog.Format("zh-Hans", "actionReopen", nil)
}

func StatusEOLChanged(eol string) string {
	return Catalog.Format("zh-Hans", "statusEOLChanged", map[string]any{"eol": eol})
}

func StatusSearchLanguage() string {
	return Catalog.Format("zh-Hans", "statusSearchLanguage", nil)
}

func ActionOpenTabs() string {
	return Catalog.Format("zh-Hans", "actionOpenTabs", nil)
}

func TabsSearchPlaceholder() string {
	return Catalog.Format("zh-Hans", "tabsSearchPlaceholder", nil)
}

func EditorMenuCut() string {
	return Catalog.Format("zh-Hans", "editorMenuCut", nil)
}

func EditorMenuCopy() string {
	return Catalog.Format("zh-Hans", "editorMenuCopy", nil)
}

func EditorMenuPaste() string {
	return Catalog.Format("zh-Hans", "editorMenuPaste", nil)
}

func EditorMenuSelectAll() string {
	return Catalog.Format("zh-Hans", "editorMenuSelectAll", nil)
}

func EditorMenuToggleComment() string {
	return Catalog.Format("zh-Hans", "editorMenuToggleComment", nil)
}

func EditorMenuSelection() string {
	return Catalog.Format("zh-Hans", "editorMenuSelection", nil)
}

func EditorMenuSelectNextOccurrence() string {
	return Catalog.Format("zh-Hans", "editorMenuSelectNextOccurrence", nil)
}

func EditorMenuSelectAllOccurrences() string {
	return Catalog.Format("zh-Hans", "editorMenuSelectAllOccurrences", nil)
}

func EditorMenuExpandSelection() string {
	return Catalog.Format("zh-Hans", "editorMenuExpandSelection", nil)
}

func EditorMenuSplitIntoLines() string {
	return Catalog.Format("zh-Hans", "editorMenuSplitIntoLines", nil)
}

func EditorMenuTransform() string {
	return Catalog.Format("zh-Hans", "editorMenuTransform", nil)
}

func EditorMenuUppercase() string {
	return Catalog.Format("zh-Hans", "editorMenuUppercase", nil)
}

func EditorMenuLowercase() string {
	return Catalog.Format("zh-Hans", "editorMenuLowercase", nil)
}

func EditorMenuTitleCase() string {
	return Catalog.Format("zh-Hans", "editorMenuTitleCase", nil)
}

func EditorMenuSnakeCase() string {
	return Catalog.Format("zh-Hans", "editorMenuSnakeCase", nil)
}

func EditorMenuKebabCase() string {
	return Catalog.Format("zh-Hans", "editorMenuKebabCase", nil)
}

func EditorMenuCamelCase() string {
	return Catalog.Format("zh-Hans", "editorMenuCamelCase", nil)
}

func EditorMenuPascalCase() string {
	return Catalog.Format("zh-Hans", "editorMenuPascalCase", nil)
}

func EditorMenuSortLines() string {
	return Catalog.Format("zh-Hans", "editorMenuSortLines", nil)
}

func EditorMenuReverseLines() string {
	return Catalog.Format("zh-Hans", "editorMenuReverseLines", nil)
}

func EditorMenuUniqueLines() string {
	return Catalog.Format("zh-Hans", "editorMenuUniqueLines", nil)
}

func EditorMenuJoinLines() string {
	return Catalog.Format("zh-Hans", "editorMenuJoinLines", nil)
}

func EditorMenuTrimTrailingWhitespace() string {
	return Catalog.Format("zh-Hans", "editorMenuTrimTrailingWhitespace", nil)
}

func EditorMenuFolding() string {
	return Catalog.Format("zh-Hans", "editorMenuFolding", nil)
}

func EditorMenuFold() string {
	return Catalog.Format("zh-Hans", "editorMenuFold", nil)
}

func EditorMenuUnfold() string {
	return Catalog.Format("zh-Hans", "editorMenuUnfold", nil)
}

func EditorMenuFoldAll() string {
	return Catalog.Format("zh-Hans", "editorMenuFoldAll", nil)
}

func EditorMenuUnfoldAll() string {
	return Catalog.Format("zh-Hans", "editorMenuUnfoldAll", nil)
}

func ActionSplitDown() string    { return Catalog.Format("zh-Hans", "actionSplitDown", nil) }
func SplitDirectionHint() string { return Catalog.Format("zh-Hans", "splitDirectionHint", nil) }

func ActionSplitRight() string {
	return Catalog.Format("zh-Hans", "actionSplitRight", nil)
}

func ActionMoveToOtherGroup() string {
	return Catalog.Format("zh-Hans", "actionMoveToOtherGroup", nil)
}

func ActionFocusOtherGroup() string {
	return Catalog.Format("zh-Hans", "actionFocusOtherGroup", nil)
}

func ActionCloseGroup() string {
	return Catalog.Format("zh-Hans", "actionCloseGroup", nil)
}

func MenuActionRedo() string {
	return Catalog.Format("zh-Hans", "menuActionRedo", nil)
}

func MenuActionMoveLineUp() string {
	return Catalog.Format("zh-Hans", "menuActionMoveLineUp", nil)
}

func MenuActionMoveLineDown() string {
	return Catalog.Format("zh-Hans", "menuActionMoveLineDown", nil)
}

func MenuActionDuplicateLineUp() string {
	return Catalog.Format("zh-Hans", "menuActionDuplicateLineUp", nil)
}

func MenuActionDuplicateLineDown() string {
	return Catalog.Format("zh-Hans", "menuActionDuplicateLineDown", nil)
}

func MenuActionToggleFullScreen() string {
	return Catalog.Format("zh-Hans", "menuActionToggleFullScreen", nil)
}

func SettingsAboutVersion(version string) string {
	return Catalog.Format("zh-Hans", "settingsAboutVersion", map[string]any{"version": version})
}

func SettingsAboutDescription() string {
	return Catalog.Format("zh-Hans", "settingsAboutDescription", nil)
}

func SettingsCheckUpdates() string {
	return Catalog.Format("zh-Hans", "settingsCheckUpdates", nil)
}

func SettingAutoUpdate() string {
	return Catalog.Format("zh-Hans", "settingAutoUpdate", nil)
}

func SettingAutoUpdateHint() string {
	return Catalog.Format("zh-Hans", "settingAutoUpdateHint", nil)
}

func SettingEditorSelectionMode() string {
	return Catalog.Format("zh-Hans", "settingEditorSelectionMode", nil)
}

func SettingEditorSelectionModeHint() string {
	return Catalog.Format("zh-Hans", "settingEditorSelectionModeHint", nil)
}

func SettingEditorSelectionLine() string {
	return Catalog.Format("zh-Hans", "settingEditorSelectionLine", nil)
}

func SettingEditorSelectionColumn() string {
	return Catalog.Format("zh-Hans", "settingEditorSelectionColumn", nil)
}

func SettingEditorWordWrapOff() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapOff", nil)
}

func SettingEditorWordWrapOn() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapOn", nil)
}

func SettingEditorWordWrapColumn() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapColumn", nil)
}

func SettingEditorWordWrapColumnHint() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapColumnHint", nil)
}

func SettingEditorWordWrapViewport() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapViewport", nil)
}

func SettingEditorWordWrapAtColumn() string {
	return Catalog.Format("zh-Hans", "settingEditorWordWrapAtColumn", nil)
}

func SettingEditorRenderWhitespace() string {
	return Catalog.Format("zh-Hans", "settingEditorRenderWhitespace", nil)
}

func SettingEditorRenderWhitespaceHint() string {
	return Catalog.Format("zh-Hans", "settingEditorRenderWhitespaceHint", nil)
}

func SettingEditorWhitespaceSelection() string {
	return Catalog.Format("zh-Hans", "settingEditorWhitespaceSelection", nil)
}

func SettingEditorWhitespaceNone() string {
	return Catalog.Format("zh-Hans", "settingEditorWhitespaceNone", nil)
}

func SettingEditorWhitespaceAll() string {
	return Catalog.Format("zh-Hans", "settingEditorWhitespaceAll", nil)
}

func SettingEditorWhitespaceTrailing() string {
	return Catalog.Format("zh-Hans", "settingEditorWhitespaceTrailing", nil)
}

func SettingEditorWhitespaceBoundary() string {
	return Catalog.Format("zh-Hans", "settingEditorWhitespaceBoundary", nil)
}

func SettingEditorCursorShape() string {
	return Catalog.Format("zh-Hans", "settingEditorCursorShape", nil)
}

func SettingEditorCursorShapeHint() string {
	return Catalog.Format("zh-Hans", "settingEditorCursorShapeHint", nil)
}

func SettingEditorCursorBar() string {
	return Catalog.Format("zh-Hans", "settingEditorCursorBar", nil)
}

func SettingEditorCursorBlock() string {
	return Catalog.Format("zh-Hans", "settingEditorCursorBlock", nil)
}

func SettingEditorCursorUnderline() string {
	return Catalog.Format("zh-Hans", "settingEditorCursorUnderline", nil)
}

func SettingEditorIndentGuides() string {
	return Catalog.Format("zh-Hans", "settingEditorIndentGuides", nil)
}

func SettingEditorIndentGuidesHint() string {
	return Catalog.Format("zh-Hans", "settingEditorIndentGuidesHint", nil)
}

func SettingEditorScrollPastEnd() string {
	return Catalog.Format("zh-Hans", "settingEditorScrollPastEnd", nil)
}

func SettingEditorScrollPastEndHint() string {
	return Catalog.Format("zh-Hans", "settingEditorScrollPastEndHint", nil)
}

func FilesFolderEmpty() string {
	return Catalog.Format("zh-Hans", "filesFolderEmpty", nil)
}

func SearchInvalidRegex() string {
	return Catalog.Format("zh-Hans", "searchInvalidRegex", nil)
}

func ActionRetry() string {
	return Catalog.Format("zh-Hans", "actionRetry", nil)
}

func FileReadHint() string {
	return Catalog.Format("zh-Hans", "fileReadHint", nil)
}

func FileReadPermission() string {
	return Catalog.Format("zh-Hans", "fileReadPermission", nil)
}

func FileReadMissing() string {
	return Catalog.Format("zh-Hans", "fileReadMissing", nil)
}

func FileReadError(name string, error string) string {
	return Catalog.Format("zh-Hans", "fileReadError", map[string]any{"name": name, "error": error})
}

func SavePermissionHint() string {
	return Catalog.Format("zh-Hans", "savePermissionHint", nil)
}

func SaveRetryHint() string {
	return Catalog.Format("zh-Hans", "saveRetryHint", nil)
}

func BannerDeletedOnDisk() string {
	return Catalog.Format("zh-Hans", "bannerDeletedOnDisk", nil)
}

func ActionRecreateFile() string {
	return Catalog.Format("zh-Hans", "actionRecreateFile", nil)
}

func TabUnsavedDeleted() string {
	return Catalog.Format("zh-Hans", "tabUnsavedDeleted", nil)
}

func ProblemCount(count int) string {
	return Catalog.Format("zh-Hans", "problemCount", map[string]any{"count": count})
}

func SearchCaseGlyph() string {
	return Catalog.Format("zh-Hans", "searchCaseGlyph", nil)
}

func SearchWordGlyph() string {
	return Catalog.Format("zh-Hans", "searchWordGlyph", nil)
}

func SearchRegexGlyph() string {
	return Catalog.Format("zh-Hans", "searchRegexGlyph", nil)
}

func ConfirmTrashTitle(name string) string {
	return Catalog.Format("zh-Hans", "confirmTrashTitle", map[string]any{"name": name})
}

func ConfirmTrashBody() string {
	return Catalog.Format("zh-Hans", "confirmTrashBody", nil)
}

func ConfirmUseDisk(name string) string {
	return Catalog.Format("zh-Hans", "confirmUseDisk", map[string]any{"name": name})
}

func StatusDiagnosticCounts(errors string, warnings string) string {
	return Catalog.Format("zh-Hans", "statusDiagnosticCounts", map[string]any{"errors": errors, "warnings": warnings})
}

func ProblemSeverityMessage(severity string, message string) string {
	return Catalog.Format("zh-Hans", "problemSeverityMessage", map[string]any{"severity": severity, "message": message})
}

func WorkspacePathOutside() string {
	return Catalog.Format("zh-Hans", "workspacePathOutside", nil)
}

func OpenDocumentTitle() string {
	return Catalog.Format("zh-Hans", "openDocumentTitle", nil)
}

func OpenDocumentFailed(error string) string {
	return Catalog.Format("zh-Hans", "openDocumentFailed", map[string]any{"error": error})
}

func ReplaceDonePartial(count int, files int, changed int, failed int) string {
	return Catalog.Format("zh-Hans", "replaceDonePartial", map[string]any{"count": count, "files": files, "changed": changed, "failed": failed})
}

func ReplaceFileFailed(path string, error string) string {
	return Catalog.Format("zh-Hans", "replaceFileFailed", map[string]any{"path": path, "error": error})
}

func ReplaceStopped(summary string, error string) string {
	return Catalog.Format("zh-Hans", "replaceStopped", map[string]any{"summary": summary, "error": error})
}

func ActionEditorToggleBlockComment() string {
	return Catalog.Format("zh-Hans", "actionEditorToggleBlockComment", nil)
}

func ActionEditorDeleteLine() string {
	return Catalog.Format("zh-Hans", "actionEditorDeleteLine", nil)
}

func ActionEditorDuplicateSelection() string {
	return Catalog.Format("zh-Hans", "actionEditorDuplicateSelection", nil)
}

func ActionEditorAddCursorAbove() string {
	return Catalog.Format("zh-Hans", "actionEditorAddCursorAbove", nil)
}

func ActionEditorAddCursorBelow() string {
	return Catalog.Format("zh-Hans", "actionEditorAddCursorBelow", nil)
}

func ActionEditorSelectSmaller() string {
	return Catalog.Format("zh-Hans", "actionEditorSelectSmaller", nil)
}

func ActionEditorSelectLine() string {
	return Catalog.Format("zh-Hans", "actionEditorSelectLine", nil)
}

func ActionEditorIndent() string {
	return Catalog.Format("zh-Hans", "actionEditorIndent", nil)
}

func ActionEditorOutdent() string {
	return Catalog.Format("zh-Hans", "actionEditorOutdent", nil)
}

func ActionEditorNewlineBelow() string {
	return Catalog.Format("zh-Hans", "actionEditorNewlineBelow", nil)
}

func ActionEditorNewlineAbove() string {
	return Catalog.Format("zh-Hans", "actionEditorNewlineAbove", nil)
}

func ActionEditorFindNext() string {
	return Catalog.Format("zh-Hans", "actionEditorFindNext", nil)
}

func ActionEditorFindPrevious() string {
	return Catalog.Format("zh-Hans", "actionEditorFindPrevious", nil)
}

func ActionEditorShowHover() string {
	return Catalog.Format("zh-Hans", "actionEditorShowHover", nil)
}

func ActionEditorMoveToBracket() string {
	return Catalog.Format("zh-Hans", "actionEditorMoveToBracket", nil)
}

func ActionEditorToggleSoftWrap() string {
	return Catalog.Format("zh-Hans", "actionEditorToggleSoftWrap", nil)
}
