package ui

import (
	"unicode/utf8"

	"github.com/BeyondXinXin/Hush/internal/mygo/internal/text"
)

func (ed *editor) selection() (int, int) {
	if ed.visualSelection {
		if len(ed.selected) == 0 {
			return ed.caret, ed.caret
		}
		return ed.selected[0].Start, ed.selected[len(ed.selected)-1].End
	}
	if ed.caret < ed.anchor {
		return ed.caret, ed.anchor
	}
	return ed.anchor, ed.caret
}

func (ed *editor) selectAll() { ed.editorSelection = editorSelection{caret: ed.buf.n} }

// wants reports whether the editor handles a key, rather than letting it
// reach shortcuts.
func (ed *editor) wants(k keyEvent) bool {
	if k.mods&^Shift != 0 {
		return false
	}
	if ed.readOnly {
		switch k.key {
		case KeyLeft, KeyRight, KeyUp, KeyDown, KeyHome, KeyEnd:
			return k.mods == Shift
		}
		return false
	}
	switch k.key {
	case KeyBackspace:
		return !ed.leaveEmptyBackspace || ed.buf.n > 0
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown:
		return ed.multiline
	case KeyTab, KeyEscape, KeyBack, KeyForward:
		return false
	}
	return k.key < KeyF1 || k.key > KeyF12
}

func (ed *editor) move(to int, extend bool) {
	to = max(0, min(to, ed.buf.n))
	ed.caret = to
	ed.caretAffinity = text.Downstream
	ed.visualSelection, ed.selected = false, nil
	if !extend {
		ed.anchor = to
		ed.anchorAffinity = text.Downstream
	}
	ed.coalesce = false
	if ed.area != nil {
		ed.area.reveal = true
	}
}

// lineEdges returns the edges of the visual line holding rune i.
func (ed *editor) lineEdges(i int) (int, int) {
	if ed.area != nil {
		return ed.area.lineEdges(ed, i)
	}
	if ed.layout == nil || len(ed.layout.Lines) == 0 {
		return 0, ed.buf.n
	}
	li := ed.layout.LineAt(ed.displayIndex(i))
	line := ed.layout.Lines[li]
	return ed.textIndex(line.Start), ed.textIndex(line.End)
}

// displayIndex maps a rune of the text to the layout, which holds the
// composition at the caret.
func (ed *editor) displayIndex(i int) int {
	if ed.compose != "" && i > ed.caret {
		return i + utf8.RuneCountInString(ed.compose)
	}
	return i
}

func (ed *editor) textIndex(i int) int {
	if ed.compose != "" {
		n := utf8.RuneCountInString(ed.compose)
		switch {
		case i > ed.caret+n:
			return i - n
		case i > ed.caret:
			return ed.caret
		}
	}
	return min(i, ed.buf.n)
}

// vertical moves the caret up or down lines, keeping its x.
func (ed *editor) vertical(lines int, extend bool) {
	if a := ed.area; a != nil {
		x, y, h := a.caretAt(ed, ed.caret, 0)
		if !ed.hasDesired {
			ed.desiredX, ed.hasDesired = x, true
		}
		target := y + float64(h)/2 + float64(lines)*float64(h)
		switch {
		case target < 0:
			ed.move(0, extend)
		case target > a.hs.top(len(ed.buf.paras)):
			ed.move(ed.buf.n, extend)
		default:
			ed.movePosition(a.positionAt(ed, ed.desiredX, target), extend)
		}
		return
	}
	if ed.layout == nil {
		return
	}
	x, y, h := ed.layout.CaretAt(text.CaretPosition{Index: ed.displayIndex(ed.caret), Affinity: ed.caretAffinity})
	if !ed.hasDesired {
		ed.desiredX, ed.hasDesired = x, true
	}
	target := y + h/2 + float32(lines)*h
	if target < 0 {
		ed.move(0, extend)
		return
	}
	if target > ed.layout.Height {
		ed.move(ed.buf.n, extend)
		return
	}
	p := ed.layout.PositionAt(ed.desiredX, target)
	p.Index = ed.textIndex(p.Index)
	ed.movePosition(p, extend)
}

func (ed *editor) key(c *context, st *state, k editEvent) {
	shift := k.mods&Shift != 0
	if k.mods&^Shift != 0 {
		return
	}
	b := &ed.buf
	a, z := ed.selection()
	switch k.key {
	case KeyLeft, KeyRight:
		left := k.key == KeyLeft
		switch {
		case a != z && !shift && left:
			ed.movePosition(ed.collapseVisual(-1), false)
		case a != z && !shift:
			ed.movePosition(ed.collapseVisual(1), false)
		case left:
			ed.movePosition(ed.visualNext(-1), shift)
		default:
			ed.movePosition(ed.visualNext(1), shift)
		}
		ed.hasDesired = false
		return
	case KeyUp, KeyDown:
		if !ed.multiline {
			if k.key == KeyUp {
				ed.move(0, shift)
			} else {
				ed.move(b.n, shift)
			}
			return
		}
		d := 1
		if k.key == KeyUp {
			d = -1
		}
		ed.vertical(d, shift)
		return
	case KeyPageUp, KeyPageDown:
		n := max(int(st.h/max(ed.lineHeight(), 1))-1, 1)
		if k.key == KeyPageUp {
			n = -n
		}
		ed.vertical(n, shift)
		return
	case KeyHome, KeyEnd:
		if !ed.multiline {
			if k.key == KeyHome {
				ed.move(0, shift)
			} else {
				ed.move(b.n, shift)
			}
			return
		}
		s, e := ed.lineEdges(ed.caret)
		if k.key == KeyHome {
			ed.move(s, shift)
		} else {
			ed.move(e, shift)
		}
		return
	case KeyBackspace:
		switch {
		case a != z:
			ed.insert("")
		case ed.caret > 0:
			ed.record(true)
			from := ed.graphemes.prev(b, ed.caret)
			if text.IsCombiningMark(b.runeAt(ed.caret - 1)) {
				from = ed.caret - 1
			}
			ed.replace(from, ed.caret, "")
		}
		ed.hasDesired = false
		return
	case KeyDelete:
		switch {
		case a != z:
			ed.insert("")
		case ed.caret < b.n:
			ed.deleteRange(ed.caret, ed.graphemes.next(b, ed.caret))
		}
		return
	case KeyEnter:
		if ed.multiline {
			ed.insert("\n")
		} else {
			st.markSubmitted()
			st.submitMods = k.mods
			c.rt.consumed = true
			if st.traits.ReturnKey == ReturnNext {
				c.rt.moveFocus(false)
			}
		}
		return
	}
}

func (ed *editor) command(c *context, name string) {
	a, b := ed.selection()
	h := c.rt.host
	if ed.readOnly && name != "copy" && name != "selectAll" {
		return
	}
	switch name {
	case "copy":
		if a != b && !ed.password {
			h.writeClipboard(ed.selectedText())
		}
	case "cut":
		if a != b && !ed.password {
			h.writeClipboard(ed.selectedText())
			ed.insert("")
		}
	case "paste", "pasteAndMatchStyle":
		s := h.readClipboard()
		if ed.onPaste != nil {
			// The frame builds again, showing what fn changed in the
			// elements built before the input, as an attachment.
			c.rt.consumed = true
			if ed.onPaste(s) {
				// Taken: the text and its selection stay, as when a web
				// page prevents a paste's default.
				break
			}
		}
		if s != "" {
			ed.insert(s)
		}
	case "selectAll":
		ed.selectAll()
	case "delete":
		if a != b {
			ed.insert("")
		}
	case "undo":
		ed.takeBack(false)
	case "redo":
		ed.takeBack(true)
	}
}

// press puts the caret where the pointer went down, at (x, y) relative to
// the element; double and triple clicks select words and paragraphs.
func (ed *editor) press(x, y float32, clicks, button int) {
	if button != 0 || !ed.laidOut() {
		return
	}
	ed.commitCompose()
	p := ed.hitPosition(x, y)
	i := p.Index
	ed.dragging = true
	ed.hasDesired = false
	ed.dragUnit = min(clicks, 3)
	if ed.dragUnit != 1 {
		ed.visualSelection, ed.selected = false, nil
	}
	switch ed.dragUnit {
	case 1:
		ed.movePosition(p, ed.pressMods&Shift != 0)
	case 2:
		s, e := ed.buf.wordAt(i)
		ed.anchor, ed.caret = s, e
	default:
		if ed.multiline {
			s, e := ed.buf.paraEdges(i)
			ed.anchor, ed.caret = s, e
		} else {
			ed.selectAll()
		}
	}
	ed.dragStart = [2]int{ed.anchor, ed.caret}
	if ed.area != nil {
		ed.area.reveal = true
	}
}

func (ed *editor) release() { ed.dragging = false }

// laidOut reports whether a frame laid the editor's text out.
func (ed *editor) laidOut() bool { return ed.layout != nil || ed.area != nil && ed.area.version != 0 }

// firstLine returns the first line of the text, as last laid out, or nil.
func (ed *editor) firstLine() *text.Line {
	switch {
	case ed.area != nil && ed.area.version != 0:
		return ed.area.firstLine(&ed.buf)
	case ed.layout != nil && len(ed.layout.Lines) > 0:
		return &ed.layout.Lines[0]
	}
	return nil
}

func (ed *editor) hit(x, y float32) int {
	return ed.hitPosition(x, y).Index
}

// drag extends the selection to the pointer.
func (ed *editor) drag(x, y float32) {
	p := ed.hitPosition(x, y)
	i := p.Index
	switch ed.dragUnit {
	case 2, 3:
		var s, e int
		if ed.dragUnit == 2 {
			s, e = ed.buf.wordAt(i)
		} else {
			s, e = ed.buf.paraEdges(i)
		}
		if i < ed.dragStart[0] {
			ed.anchor, ed.caret = ed.dragStart[1], s
		} else {
			ed.anchor, ed.caret = ed.dragStart[0], max(e, ed.dragStart[1])
		}
	default:
		ed.movePosition(p, true)
	}
	if ed.area != nil {
		ed.area.reveal = true
	}
}

// textKey asks onTextKey whether it takes k as it comes, with the input
// queued before it applied, so that fn reads the text typed before k.
func (ed *editor) textKey(k keyEvent) bool {
	if w := ed.client; w != nil {
		w.prepare()
	}
	ed.keySeq++
	ed.keying = true
	defer func() { ed.keying = false }()
	return ed.onTextKey(TextKey{Key: k.key, Mods: k.mods, ed: ed, seq: ed.keySeq})
}

// typesText reports whether k may type text rather than act: a character
// key with no modifier but Shift and Alt, which type characters, or a key
// the platform does not name.
func typesText(k keyEvent) bool {
	if k.mods&^(Shift|Alt) != 0 {
		return false
	}
	switch k.key {
	case KeyUnknown, KeySpace, KeyMinus, KeyEqual, KeyComma, KeyPeriod, KeySlash, KeySemicolon, KeyQuote,
		KeyBracketLeft, KeyBracketRight, KeyBackslash, KeyBackquote:
		return true
	}
	return k.key >= Key0 && k.key <= Key9 || k.key >= KeyA && k.key <= KeyZ
}
