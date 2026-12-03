package app

import (
	"slices"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

type splitDirection uint8

const (
	splitCenter splitDirection = iota
	splitLeft
	splitRight
	splitUp
	splitDown
)

// A leaf owns a group. A branch keeps the axis and divider position of one split.
type editorLayout struct {
	group         int
	first, second *editorLayout
	stacked       bool
	percent       float32
}

func (n *editorLayout) leaf(gi int) *editorLayout {
	if n.first == nil {
		if n.group == gi {
			return n
		}
		return nil
	}
	if found := n.first.leaf(gi); found != nil {
		return found
	}
	return n.second.leaf(gi)
}

func (n *editorLayout) last() int {
	for n.second != nil {
		n = n.second
	}
	return n.group
}

func (n *editorLayout) topRight() int {
	for n.first != nil {
		if n.stacked {
			n = n.first
		} else {
			n = n.second
		}
	}
	return n.group
}

func (n *editorLayout) ordered(ids []int) []int {
	if n.first == nil {
		return append(ids, n.group)
	}
	return n.second.ordered(n.first.ordered(ids))
}

func (n *editorLayout) prune(groups map[int]*tabGroupUI) *editorLayout {
	if n.first == nil {
		if groups[n.group] == nil {
			return nil
		}
		return n
	}
	a, b := n.first.prune(groups), n.second.prune(groups)
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	n.first, n.second = a, b
	return n
}

func (w *Workbench) isSplit() bool { return w.layout.first != nil }

func (w *Workbench) addGroup(gi int, direction splitDirection) int {
	n := w.layout.leaf(gi)
	id := 0
	for w.groups[id] != nil {
		id++
	}
	a, b := &editorLayout{group: gi}, &editorLayout{group: id}
	if direction == splitLeft || direction == splitUp {
		a, b = b, a
	}
	*n = editorLayout{first: a, second: b, stacked: direction == splitUp || direction == splitDown, percent: 50}
	w.groups[id] = &tabGroupUI{}
	return id
}

func (w *Workbench) sideGroup(gi int) int {
	if !w.isSplit() {
		return w.addGroup(gi, splitRight)
	}
	order := w.layout.ordered(nil)
	return order[(slices.Index(order, gi)+1)%len(order)]
}

func (w *Workbench) renderEditorLayout(c *ui.Context, p *theme.Palette, n *editorLayout) {
	if n.first == nil {
		w.editorGroupPane(c, p, n.group)
		return
	}
	split := ui.SplitPercent
	if n.stacked {
		split = ui.SplitVerticalPercent
	}
	first, second := n.first, n.second
	element := split(c.Key("editor-split"), &n.percent,
		func() { w.renderEditorLayout(c, p, first) },
		func() { w.renderEditorLayout(c, p, second) },
	).MinWidth(0).MinHeight(0).SplitReset(50)
	if w.bottomOpen && w.bottomMax {
		element.Shrink(0)
	} else {
		element.Grow(1)
	}
}
