package app

import (
	"slices"
	"strconv"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/fsutil"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// tabGroupUI holds per-group tab bar UI state for one editor group.
type tabGroupUI struct {
	active            int
	pane              ui.Handle
	focused           bool
	tabScroll         ui.ScrollState
	tabRevealID       int
	tabLastActive     int
	breadcrumbs       breadcrumbPath
	tabOverflowSearch string
}

// Split-editor localized label accessors.
func splitLabelSplitRight() string     { return locales.ActionSplitRight() }
func splitLabelMoveOtherGroup() string { return locales.ActionMoveToOtherGroup() }
func splitLabelCloseGroup() string     { return locales.ActionCloseGroup() }

// groupTabs returns all tabs belonging to editor group gi in slice order.
func (w *Workbench) groupTabs(gi int) []*docTab {
	var out []*docTab
	for _, t := range w.tabs {
		if t.group == gi {
			out = append(out, t)
		}
	}
	return out
}

// groupTabIDs returns the IDs of all tabs belonging to editor group gi.
func (w *Workbench) groupTabIDs(gi int) []int {
	var ids []int
	for _, t := range w.tabs {
		if t.group == gi {
			ids = append(ids, t.id)
		}
	}
	return ids
}

// tabForInGroup returns the tab showing path in editor group gi, or nil.
func (w *Workbench) tabForInGroup(path string, gi int) *docTab {
	for _, t := range w.tabs {
		if t.group == gi && t.path == path {
			return t
		}
	}
	return nil
}

// tabForPathInGroup returns the tab matching path (via fsutil.EqualPath) in
// editor group gi, or nil.
func (w *Workbench) tabForPathInGroup(path string, gi int) *docTab {
	if path == "" {
		return nil
	}
	for _, t := range w.tabs {
		if t.group == gi && t.path != "" && fsutil.EqualPath(t.path, path) {
			return t
		}
	}
	return nil
}

// activeTabIDIn returns the active tab ID in editor group gi, or 0 for none.
func (w *Workbench) activeTabIDIn(gi int) int {
	group := w.groups[gi]
	if group == nil {
		return 0
	}
	if t := w.tab(group.active); t != nil && t.group == gi {
		return t.id
	}
	if t := w.tab(w.active); t != nil && t.group == gi {
		return t.id
	}
	return 0
}

func (w *Workbench) activeTabIn(gi int) *docTab { return w.tab(w.activeTabIDIn(gi)) }

func (w *Workbench) setActiveGroup(gi int) {
	if group := w.groups[gi]; group != nil {
		id := w.activeTabIDIn(gi)
		if id == 0 {
			if tabs := w.groupTabs(gi); len(tabs) > 0 {
				id = tabs[0].id
			}
		}
		group.active, w.activeGroup, w.active = id, gi, id
	}
}

// Remove empty leaves and their divider while retaining each surviving group's tabs and UI state.
func (w *Workbench) reconcileGroups() {
	order := w.layout.ordered(nil)
	for gi, group := range w.groups {
		if t := w.tab(group.active); t != nil && t.group == gi {
			continue
		}
		if tabs := w.groupTabs(gi); len(tabs) > 0 {
			group.active = tabs[0].id
		} else {
			delete(w.groups, gi)
		}
	}
	root := w.layout.prune(w.groups)
	if root == nil {
		w.layout = editorLayout{}
		w.groups[0] = &tabGroupUI{}
	} else {
		w.layout = *root
	}
	if !w.isSplit() && w.layout.group != 0 {
		old := w.layout.group
		w.groups[0] = w.groups[old]
		delete(w.groups, old)
		for _, t := range w.tabs {
			t.group = 0
		}
		w.layout.group = 0
	}
	if w.groups[w.activeGroup] == nil {
		previous := slices.Index(order, w.activeGroup)
		w.activeGroup = 0
		for offset := 1; offset <= len(order); offset++ {
			gi := order[(previous+offset)%len(order)]
			if w.groups[gi] != nil {
				w.activeGroup = gi
				break
			}
		}
	}
	if w.focusGroupPending != 0 && w.groups[w.focusGroupPending-1] == nil {
		w.focusGroupPending = w.activeGroup + 1
	}
	w.setActiveGroup(w.activeGroup)
}

// peerTabs returns all other tabs in w.tabs that represent the same file path
// (or share the same text buffer) as t.
func (w *Workbench) peerTabs(t *docTab) []*docTab {
	if t == nil {
		return nil
	}
	var peers []*docTab
	for _, o := range w.tabs {
		if o == t {
			continue
		}
		sameBuf := t.st != nil && t.st.Buffer != nil && o.st != nil && o.st.Buffer == t.st.Buffer
		samePath := t.path != "" && o.path == t.path && o.access == t.access
		if sameBuf || samePath {
			peers = append(peers, o)
		}
	}
	return peers
}

// textPeerTab returns an already-loaded text peer tab for t (same path, kindText,
// non-nil editor state), or nil if none exists.
func (w *Workbench) textPeerTab(t *docTab) *docTab {
	if t == nil || t.path == "" {
		return nil
	}
	for _, o := range w.tabs {
		if o != t && o.path == t.path && o.access == t.access && o.kind == kindText && o.st != nil && o.st.Buffer != nil {
			return o
		}
	}
	return nil
}

// hasSurvivingPeer reports whether another tab outside closingIDs represents
// the same file path as t and is an open text document.
func (w *Workbench) hasSurvivingPeer(t *docTab, closing map[int]bool) bool {
	if t == nil || t.path == "" {
		return false
	}
	for _, o := range w.tabs {
		if o == t || closing[o.id] {
			continue
		}
		if o.path == t.path && o.access == t.access && o.kind == kindText && o.st != nil {
			return true
		}
	}
	return false
}

func (dst *docTab) copyFileState(src *docTab) {
	dst.enc, dst.eol, dst.indent = src.enc, src.eol, src.indent
	dst.stamp, dst.size = src.stamp, src.size
	dst.savedEnc, dst.savedEOL = src.savedEnc, src.savedEOL
	dst.savedText, dst.lossy, dst.recovered = src.savedText, src.lossy, src.recovered
	dst.metaDirty, dst.metaVer = src.metaDirty, src.metaVer
	dst.deleted, dst.conflict, dst.force = src.deleted, src.conflict, src.force
	dst.info, dst.err, dst.saveErr = src.info, src.err, src.saveErr
}

func canSharePeer(t *docTab) bool {
	return t != nil && (t.kind == kindText && t.st != nil && t.st.Buffer != nil ||
		t.kind == kindImage && !t.animated)
}

// populatePeerTab copies the document into a separate editor view with its own
// caret, selection and scroll position.
func (w *Workbench) populatePeerTab(dst, src *docTab) {
	releaseMedia(dst)
	dst.path, dst.scope, dst.access = src.path, src.scope, src.access
	dst.untitled = src.untitled
	dst.copyFileState(src)
	dst.indentOverride = src.indentOverride
	dst.langOverride = src.langOverride
	dst.customLang = src.customLang
	dst.loadGen = src.loadGen

	switch src.kind {
	case kindText:
		if src.st != nil && src.st.Buffer != nil {
			dst.kind = kindText
			dst.st = &editor.State{
				Buffer:   src.st.Buffer,
				OnInput:  func(ev ui.InputEvent) bool { return w.editorInputFor(dst, ev) },
				Label:    src.name(),
				ReadOnly: src.st.ReadOnly,
			}
			dst.st.GoTo(src.st.CursorPos())
			dst.st.SetScrollY(src.st.ScrollY())
			w.attachEditorLSP(dst)
			dst.lspOpen = src.lspOpen
			dst.lspLang = src.lspLang
			dst.lspVer = src.lspVer
			dst.lspText = src.lspText
			dst.wordsReady = src.wordsReady
			dst.wordsVer = src.wordsVer
		} else {
			dst.kind = kindLoading
			w.load(dst, false)
		}
	case kindImage:
		if src.animated {
			w.load(dst, false)
			return
		}
		dst.kind = kindImage
		dst.animated = false
		dst.img = src.img
		dst.imgW = src.imgW
		dst.imgH = src.imgH
	case kindVideo, kindAudio:
		w.load(dst, false)
	case kindBinary, kindTooLarge, kindFailed:
		dst.kind = src.kind
		dst.err = src.err
	case kindSettings:
		dst.kind = kindSettings
	case kindDiff:
		dst.kind = kindDiff
		if src.diff != nil {
			dst.diff = &diffDoc{
				file:   src.diff.file,
				goLine: -1,
			}
			w.loadDiff(dst)
		}
	default:
		dst.kind = kindLoading
		w.load(dst, false)
	}
}

// syncPeerAfterSave updates the disk baseline without losing newer metadata.
func (w *Workbench) syncPeerAfterSave(t *docTab, path string, metaVer uint64, enc document.Encoding, eol document.EOL, stamp document.Stamp) {
	for _, peer := range w.peerTabs(t) {
		if peer.path == path {
			peer.stamp = stamp
		}
		peer.deleted, peer.conflict, peer.force = false, false, false
		peer.saveErr = nil
		peer.savedText, peer.recovered = t.savedText, t.recovered
		peer.savedMetadata(metaVer, enc, eol)
	}
}

// syncPeerAfterLoad propagates reloaded document metadata and clamps peer
// selections to the refreshed shared buffer length.
func (w *Workbench) syncPeerAfterLoad(t *docTab) {
	for _, peer := range w.peerTabs(t) {
		peer.copyFileState(t)
		if t.kind == kindText && t.st != nil {
			if peer.st != nil {
				peer.st.ReadOnly = t.st.ReadOnly
				if peer.st.Buffer == t.st.Buffer {
					n := peer.st.Buffer.Len()
					sels := peer.st.Selections()
					for i := range sels {
						sels[i].Anchor = min(sels[i].Anchor, n)
						sels[i].Head = min(sels[i].Head, n)
					}
					if len(sels) > 0 {
						peer.st.SetSelections(sels...)
					}
				}
			}
		}
	}
}

// insertIndexForGroup returns the insertion index in w.tabs right after group
// gi's active tab, or len(w.tabs) if group gi has no active tab.
func (w *Workbench) insertIndexForGroup(gi int) int {
	if activeID := w.activeTabIDIn(gi); activeID != 0 {
		for i, t := range w.tabs {
			if t.id == activeID {
				return i + 1
			}
		}
	}
	return len(w.tabs)
}

// splitActiveEditor splits the active tab of the active group into the other group.
func (w *Workbench) splitActiveEditor() {
	if tab := w.activeTabIn(w.activeGroup); tab != nil {
		w.splitTab(tab.id)
	}
}

func (w *Workbench) sameTabInGroup(src *docTab, group int) *docTab {
	if src.untitled == 0 {
		return w.scopedTab(src.path, group, src.access)
	}
	for _, t := range w.tabs {
		if t.group == group && t.untitled == src.untitled {
			return t
		}
	}
	return nil
}

// splitTab opens a new view beside its source, with an independent caret and shared edits.
func (w *Workbench) splitTab(id int) { w.splitTabAt(id, splitRight) }

func (w *Workbench) splitTabAt(id int, direction splitDirection) {
	src := w.tab(id)
	if src == nil {
		return
	}
	w.nav.Visit(w.place())
	dst := w.addGroup(src.group, direction)
	w.bottomMax = false

	nt := &docTab{id: w.nextID, group: dst, path: src.path, preview: false}
	w.nextID++
	at := w.insertIndexForGroup(dst)
	w.tabs = slices.Insert(w.tabs, at, nt)
	w.populatePeerTab(nt, src)

	w.activeGroup = dst
	w.groups[dst].active = nt.id
	w.active = nt.id
	w.groups[dst].tabRevealID = nt.id
	w.focusGroupPending = dst + 1
}

// openFileToSide opens path in the opposite editor group, opening split mode if
// closed, and activates that group. When no tabs are open yet, it opens in
// group 0 to avoid leaving an empty primary pane.
func (w *Workbench) openFileToSide(path string, preview bool) {
	tab := w.activeTabIn(w.activeGroup)
	if tab == nil || tab.path != path {
		tab = w.tabFor(path)
	}
	access := workspaceDocument
	if tab != nil {
		access = tab.access
	}
	w.openDocumentToSide(path, preview, access)
}

func (w *Workbench) openDocumentToSide(path string, preview bool, access documentAccess) {
	if access == workspaceDocument && w.ws == nil {
		return
	}
	dst := w.activeGroup
	if len(w.tabs) != 0 {
		dst = w.sideGroup(dst)
	}
	if tab := w.openDocument(path, preview, dst, access); tab != nil {
		w.focusGroupPending = tab.group + 1
	}
}

// moveActiveToOtherGroup moves the active tab of the active group to the other group.
func (w *Workbench) moveActiveToOtherGroup() {
	if id := w.activeTabIDIn(w.activeGroup); id != 0 {
		w.moveTabToOtherGroup(id)
	}
}

// moveTabToOtherGroup moves tab id to the opposite editor group. If the target
// group already has a tab for the same path, that tab is activated and the moved
// duplicate is dropped without losing unsaved edits.
func (w *Workbench) moveTabToOtherGroup(id int) {
	t := w.tab(id)
	if t == nil {
		return
	}
	if !w.isSplit() && len(w.groupTabs(t.group)) < 2 {
		return
	}
	w.moveTabToGroup(t, w.sideGroup(t.group))
}

func (w *Workbench) moveTabToGroup(t *docTab, dstGroup int) *docTab {
	if t.group == dstGroup {
		w.activate(t.id, true)
		return t
	}
	srcGroup := t.group
	w.bottomMax = false
	if existing := w.sameTabInGroup(t, dstGroup); existing != nil {
		if !t.preview {
			existing.preview = false
		}
		w.activeGroup = dstGroup
		w.groups[dstGroup].active = existing.id
		w.active = existing.id
		w.closeTabs([]int{t.id})
		if w.hasTab(existing) {
			w.activate(existing.id, false)
			w.groups[existing.group].tabRevealID = existing.id
			w.focusGroupPending = existing.group + 1
		}
		return existing
	}

	srcTabs := w.groupTabs(srcGroup)
	srcIdx := slices.Index(srcTabs, t)
	t.group = dstGroup
	if w.groups[srcGroup].active == t.id {
		w.groups[srcGroup].active = 0
		if others := w.groupTabs(srcGroup); len(others) > 0 {
			w.groups[srcGroup].active = others[min(srcIdx, len(others)-1)].id
		}
	}
	w.groups[dstGroup].active = t.id
	w.activeGroup, w.active = dstGroup, t.id
	w.reconcileGroups()
	w.groups[t.group].tabRevealID = t.id
	w.focusGroupPending = t.group + 1
	return t
}

// focusOtherGroup switches active focus to the other editor group when split.
func (w *Workbench) focusOtherGroup() {
	if !w.isSplit() {
		return
	}
	other := w.sideGroup(w.activeGroup)
	w.setActiveGroup(other)
	w.focusGroupPending = other + 1
}

// closeGroup closes all tabs in editor group gi, prompting for unsaved changes
// whose buffer has no surviving view in the other group.
func (w *Workbench) closeGroup(gi int) {
	ids := w.groupTabIDs(gi)
	if len(ids) == 0 {
		w.reconcileGroups()
		return
	}
	w.closeTabs(ids)
}

// editorGroupPane renders one group's tabs, breadcrumbs and editor.
func (w *Workbench) editorGroupPane(c *ui.Context, p *theme.Palette, gi int) {
	group := w.groups[gi]
	if group == nil {
		return
	}
	gs := strconv.Itoa(gi)
	maxed := w.bottomOpen && w.bottomMax
	pane := ui.Column(c.Key("editor-group-" + gs)).Bind(&group.pane).
		MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Background(p.Base)
	if maxed {
		pane.Shrink(0)
	} else {
		pane.Grow(1)
	}
	pane.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && w.isSplit() && w.activeGroup != gi {
			w.setActiveGroup(gi)
		}
		return false
	})
	pane.Children(func() {
		w.tabBarFor(c, p, gi)
		w.pathBarFor(c, p, gi)
		if !maxed {
			area := ui.Column(c.Key("editor-pane-" + gs)).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
			area.Children(func() { w.editorAreaFor(c, p, gi) })
			w.editorDropTarget(c, p, area, gi, dropBody, 0)
			if gi == w.activeGroup {
				w.defPickerView(c, p, area)
			}
		}
	})
}

func (w *Workbench) editorSplitArea(c *ui.Context, p *theme.Palette) {
	if t := w.activeTab(); t != nil {
		w.activeGroup, w.groups[t.group].active = t.group, t.id
	}
	w.syncMediaVisibility()
	for gi, group := range w.groups {
		focused := group.pane.FocusWithin(c)
		if focused && !group.focused && w.focusGroupPending == 0 {
			w.setActiveGroup(gi)
		}
		group.focused = focused
	}
	w.renderEditorLayout(c, p, &w.layout)
	if d := w.pendingDrop; d != nil {
		w.pendingDrop = nil
		w.applyEditorDrop(*d)
		c.Invalidate()
	}
}
