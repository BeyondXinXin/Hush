package editor

import (
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo/internal/diff"
)

func (ed *editor) diffModel() (*diffModel, bool) {
	if dv, ok := ed.o.decor.(*diffSide); ok && dv.d != nil {
		return &dv.d.model, dv.old
	}
	return nil, false
}

// gotoHunk moves the caret to the next hunk after it (dir 1) or the one
// before.
func (ed *editor) gotoHunk(dir int) bool {
	d, old := ed.diffModel()
	if d == nil || len(d.hunks) == 0 {
		return false
	}
	r := &ed.view.text
	line := r.LineOf(ed.primary().head)
	start := func(h diff.Hunk) int {
		if old {
			return h.A0
		}
		return h.B0
	}
	var target = -1
	if dir > 0 {
		for _, h := range d.hunks {
			if start(h) > line {
				target = start(h)
				break
			}
		}
		if target < 0 {
			target = start(d.hunks[0])
		}
	} else {
		for i := len(d.hunks) - 1; i >= 0; i-- {
			if s := start(d.hunks[i]); s < line {
				target = s
				break
			}
		}
		if target < 0 {
			target = start(d.hunks[len(d.hunks)-1])
		}
	}
	target = min(target, r.LineCount()-1)
	off := r.LineStart(target)
	ed.setSels([]sel{ed.newSel(off, off)}, revealCenter)
	return true
}

// revertHunks puts back the old lines of the hunks the selections touch.
func (ed *editor) revertHunks() bool {
	d, old := ed.diffModel()
	if d == nil || old || ed.o.readOnly {
		return false
	}
	var idx []int
	for _, sp := range ed.selLines() {
		for _, i := range d.hunksTouching(sp.from, sp.to) {
			if !slices.Contains(idx, i) {
				idx = append(idx, i)
			}
		}
	}
	if len(idx) == 0 {
		return false
	}
	edits := make([]Edit, 0, len(idx))
	for _, i := range idx {
		edits = append(edits, d.hunkEdit(d.hunks[i], d.oldText, d.newText))
	}
	return ed.apply(edits, editOther, nil)
}
