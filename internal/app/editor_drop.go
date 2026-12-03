package app

import (
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

// Both sources use the window's internal drag session. A tree row can still be
// dropped on a folder using its existing file-tree behavior.
type editorDrag interface{ canDropInEditor(*Workbench) bool }
type tabDrag int

func (d tabDrag) canDropInEditor(w *Workbench) bool { return w.tab(int(d)) != nil }
func (paths treeDrag) canDropInEditor(w *Workbench) bool {
	return w.ws != nil && slices.ContainsFunc(paths, w.treeFile)
}
func (w *Workbench) treeFile(path string) bool {
	entry, ok := w.tree.info[path]
	return ok && !entry.IsDir && !entry.Outside
}

type editorDropZone uint8

const (
	dropBody editorDropZone = iota
	dropStrip
	dropTab
)

type editorDrop struct {
	source    editorDrag
	group     int
	direction splitDirection
	zone      editorDropZone
	tab       int
	after     bool
}

func editorDropEdge(x, y, width, height float32) splitDirection {
	if width <= 0 || height <= 0 {
		return splitCenter
	}
	// Compare distances in fractions of each axis so corners work in narrow panes too.
	h, v := x/width, y/height
	dx, dy := min(h, 1-h), min(v, 1-v)
	if min(dx, dy) >= 0.22 {
		return splitCenter
	}
	if dx < dy {
		if h < 0.5 {
			return splitLeft
		}
		return splitRight
	}
	if v < 0.5 {
		return splitUp
	}
	return splitDown
}

func (w *Workbench) editorDropTarget(c *ui.Context, p *theme.Palette, e ui.Element, gi int, zone editorDropZone, tab int) {
	source, dropped := ui.Drop[editorDrag](e)
	if !dropped {
		var over bool
		source, over = ui.DragOver[editorDrag](e)
		if !over {
			return
		}
	}
	if !source.canDropInEditor(w) {
		return
	}
	x, y, _ := e.PointerPosition()
	b := e.Bounds()
	d := editorDrop{source: source, group: gi, tab: tab, zone: zone, after: x > b.W/2}
	if zone == dropBody && len(w.tabs) > 0 {
		d.direction = editorDropEdge(x, y, b.W, b.H)
	}
	if dropped {
		w.pendingDrop = &d
		return
	}
	e.Children(func() {
		mark := ui.Box(c.Key("editor-drop-mark")).Absolute().PassThrough().ZIndex(2)
		if zone == dropTab {
			mark.Top(0).Bottom(0).Width(theme.Space2).Background(p.Accent)
			if d.after {
				mark.Right(0)
			} else {
				mark.Left(0)
			}
			return
		}
		mark.Left(0).Right(0).Top(0).Bottom(0).Background(p.Select)
		switch d.direction {
		case splitLeft:
			mark.RightPercent(50)
		case splitRight:
			mark.LeftPercent(50)
		case splitUp:
			mark.BottomPercent(50)
		case splitDown:
			mark.TopPercent(50)
		}
	})
}

func (w *Workbench) applyEditorDrop(d editorDrop) {
	if w.groups[d.group] == nil || !d.source.canDropInEditor(w) {
		return
	}
	dst := d.group
	if d.direction != splitCenter {
		if id, ok := d.source.(tabDrag); ok {
			t := w.tab(int(id))
			if t.group == dst && len(w.groupTabs(dst)) == 1 {
				// Keep the sole source view when splitting it against its own edge.
				t.preview = false
				w.splitTabAt(t.id, d.direction)
				return
			}
		}
		dst = w.addGroup(dst, d.direction)
	}
	place := func(t *docTab) {
		if t == nil {
			return
		}
		if d.zone != dropBody {
			w.positionTab(t, d.tab, d.after)
			d.tab, d.after = t.id, true
		}
		w.groups[t.group].tabRevealID = t.id
		w.focusGroupPending = t.group + 1
	}
	switch source := d.source.(type) {
	case tabDrag:
		t := w.tab(int(source))
		t.preview = false
		place(w.moveTabToGroup(t, dst))
	case treeDrag:
		for _, path := range source {
			if w.treeFile(path) {
				place(w.openFileInGroup(path, false, dst))
			}
		}
	}
}

// Position relative to a tab, or at the end of the strip when no tab was hit.
func (w *Workbench) positionTab(t *docTab, anchorID int, after bool) {
	if t.id == anchorID {
		return
	}
	i := slices.Index(w.tabs, t)
	w.tabs = slices.Delete(w.tabs, i, i+1)
	at := len(w.tabs)
	if anchor := w.tab(anchorID); anchor != nil && anchor.group == t.group {
		at = slices.Index(w.tabs, anchor)
		if after {
			at++
		}
	}
	w.tabs = slices.Insert(w.tabs, at, t)
}
