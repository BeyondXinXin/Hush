package app

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"

	"github.com/BeyondXinXin/Hush/internal/document"
	"github.com/BeyondXinXin/Hush/internal/icons"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

// diffDoc compares the current disk contents with an open editor buffer.
type diffDoc struct {
	file    string
	st      *editor.DiffState
	err     string
	notText bool
	gen     uint64
	goLine  int
	linked  *editor.Buffer
}

func diffTabName(d *diffDoc) string {
	if d == nil {
		return ""
	}
	return locales.DiffDisk(filepath.Base(d.file))
}

func (w *Workbench) openDiskDiff(source *docTab) {
	path := source.path
	w.openDiffDoc("\x00disk-diff\x00"+path, &diffDoc{file: path, goLine: 0})
}

func (w *Workbench) openDiffDoc(path string, d *diffDoc) {
	if t := w.tabFor(path); t != nil {
		t.diff.goLine = d.goLine
		w.activate(t.id, true)
		return
	}
	w.nav.Visit(w.place())
	var t *docTab
	for _, p := range w.tabs {
		if p.preview && !p.dirty() && !p.saving {
			releaseMedia(p)
			*p = docTab{id: p.id, path: path, preview: true}
			t = p
			break
		}
	}
	if t == nil {
		t = &docTab{id: w.nextID, path: path, preview: true}
		w.nextID++
		at := len(w.tabs)
		if i := slices.Index(w.tabIDs(), w.active); i >= 0 {
			at = i + 1
		}
		w.tabs = slices.Insert(w.tabs, at, t)
	}
	t.kind, t.diff = kindDiff, d
	w.active = t.id
	w.loadDiff(t)
}

// loadDiff reads the disk version while preserving the live editor side.
func (w *Workbench) loadDiff(t *docTab) {
	d := t.diff
	d.gen++
	source := w.tabFor(d.file)
	if source == nil || source.st == nil || source.kind != kindText {
		d.err = locales.FileReadMissing()
		return
	}
	gen, buf, file, fallback := d.gen, source.st.Buffer, source.documentFile(), w.fallbackEncoding()
	go func() {
		doc, err := file.Load(document.LoadOptions{Fallback: fallback})
		w.update(func() {
			if !w.hasTab(t) || t.diff != d || d.gen != gen {
				return
			}
			current := w.tabFor(d.file)
			if current == nil || current.st == nil || current.st.Buffer != buf {
				w.loadDiff(t)
				return
			}
			d.err, d.notText = "", false
			var text string
			switch {
			case errors.Is(err, fs.ErrNotExist):
			case err != nil:
				d.err = locales.DiffFailed(err.Error())
				return
			case doc.Kind != document.Text:
				d.notText = true
				return
			default:
				text = doc.Text
			}
			if d.st == nil {
				d.st = &editor.DiffState{Old: editor.NewBuffer(text)}
				d.st.Old.SetLanguage(editor.LanguageFor(d.file))
			} else if d.st.Old.String() != text {
				d.st.Old.Reset(text)
			}
			d.linked, d.st.New = buf, buf
			d.st.Editable = !current.st.ReadOnly
		})
	}()
}

// diffArea is the viewer of t's diff, or a page telling why it cannot
// show.
func (w *Workbench) diffArea(c *ui.Context, p *theme.Palette, t *docTab) {
	d := t.diff
	if d.linked != nil {
		// The file's editor closed, or loaded anew: compare with the file
		// on disk, or with the editor's new text.
		if ft := w.tabFor(d.file); ft == nil || ft.st == nil || ft.st.Buffer != d.linked {
			d.linked = nil
			w.loadDiff(t)
		}
	}
	switch {
	case d.err != "":
		notice(c, p, icons.Warning, locales.NoticeFailedTitle(), d.err, func() {
			textButton(c.Key("diff-retry"), p, locales.ActionRetry(), buttonNormal).
				OnClick(func() { w.loadDiff(t) })
		})
		return
	case d.notText:
		notice(c, p, icons.Binary, locales.DiffNotText(), "", nil)
		return
	case d.st == nil:
		ui.Box(c).Grow(1).MinHeight(0)
		return
	}
	st := d.st
	st.Font = w.codeFont()
	st.LineHeight = theme.EditorLineHeight
	st.ScrollPastEnd = w.set.EditorScrollPastEnd
	st.TabSize, _ = w.indentOf(t)
	st.Wrap = w.wrap
	st.Theme = oneDarkEditor
	st.RenderFindBar = renderFindBar
	editor.DiffView(c.Key("diff-"+strconv.Itoa(t.id)), st).Grow(1).MinHeight(0)
	if d.goLine >= 0 && !st.Comparing() {
		if i := hunkAt(st.Hunks(), d.goLine); i >= 0 {
			st.GoToHunk(i)
			st.Focus()
		}
		d.goLine = -1
	}
}

// hunkAt is the index of the change of hunks at line of the new side, or
// the first after it, else the last; -1 for none.
func hunkAt(hunks []editor.DiffHunk, line int) int {
	for i, h := range hunks {
		if line < max(h.NewEnd, h.NewStart+1) {
			return i
		}
	}
	return len(hunks) - 1
}
