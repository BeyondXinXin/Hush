package app

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/fsutil"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	"github.com/BeyondXinXin/Hush/internal/theme"
)

type lineBookmark struct {
	Line int    `json:"line"`
	Text string `json:"text,omitempty"`
}

type bookmarkedFile struct {
	Path  string         `json:"path"`
	Marks []lineBookmark `json:"marks"`
}

// Open tabs own the live snapshot; the index never keeps a closed file in memory.
type bookmarkTrack struct {
	file   *bookmarkedFile
	buffer *editor.Buffer
	snap   editor.Snapshot
}

// All windows share one index on the UI thread. Editing updates its in-memory
// positions; explicit bookmark changes, save and shutdown flush it to disk.
type bookmarkStore struct {
	path       string
	files      map[string]*bookmarkedFile
	revision   uint64
	dirty      bool
	loadErr    error
	invalidate func()
}

func newBookmarkStore(profile string) *bookmarkStore {
	s := &bookmarkStore{files: make(map[string]*bookmarkedFile)}
	if profile == "" {
		return s
	}
	s.path = filepath.Join(profile, "bookmarks.json")
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s
	}
	var files []*bookmarkedFile
	if err == nil {
		err = json.Unmarshal(data, &files)
	}
	if err != nil {
		s.loadErr = err
		return s
	}
	for _, f := range files {
		if f == nil || !filepath.IsAbs(f.Path) {
			continue
		}
		f.Marks = slices.DeleteFunc(f.Marks, func(m lineBookmark) bool { return m.Line < 0 })
		sortBookmarks(f)
		if len(f.Marks) != 0 {
			s.files[bookmarkKey(f.Path)] = f
		}
	}
	return s
}

func bookmarkKey(path string) string { return strings.ToLower(filepath.Clean(path)) }

func sortBookmarks(f *bookmarkedFile) {
	slices.SortFunc(f.Marks, func(a, b lineBookmark) int { return cmp.Compare(a.Line, b.Line) })
	f.Marks = slices.CompactFunc(f.Marks, func(a, b lineBookmark) bool { return a.Line == b.Line })
}

func (s *bookmarkStore) changed() {
	s.dirty = true
	s.revision++
	if s.invalidate != nil {
		s.invalidate()
	}
}

func (w *Workbench) saveBookmarks() {
	s := w.opts.bookmarks
	if s == nil || !s.dirty || s.loadErr != nil || s.path == "" {
		return
	}
	files := make([]*bookmarkedFile, 0, len(s.files))
	for _, f := range s.files {
		files = append(files, f)
	}
	slices.SortFunc(files, func(a, b *bookmarkedFile) int { return strings.Compare(a.Path, b.Path) })
	data, err := json.Marshal(files)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(s.path), 0700)
	}
	if err == nil {
		err = fsutil.WriteFileAtomic(s.path, data, 0600)
	}
	if err != nil {
		w.toast("保存书签失败：" + err.Error())
		return
	}
	s.dirty = false
}

func bookmarkText(s editor.Snapshot, line int) string {
	// Bound the slice before copying so a minified file costs no more than
	// a regular line when the sidebar only needs a short preview.
	start := s.LineStart(line)
	text := strings.TrimSpace(s.Slice(start, min(s.LineEnd(line), start+256)))
	return strings.ToValidUTF8(text, "")
}

func (w *Workbench) bookmarkRoot() string {
	if w.ws != nil {
		return w.ws.Root()
	}
	if t := w.activeTab(); t != nil && filepath.IsAbs(t.path) {
		return filepath.Dir(t.path)
	}
	return ""
}

func bookmarkRelative(root, path string) (string, bool) {
	if root == "" || path == "" {
		return "", false
	}
	rel, err := filepath.Rel(root, path)
	return rel, err == nil && filepath.IsLocal(rel)
}

func (w *Workbench) toggleBookmark() {
	t := w.activeTab()
	if t == nil || t.kind != kindText || t.st == nil {
		return
	}
	if !filepath.IsAbs(t.path) {
		w.toast("请先保存文件再添加书签")
		return
	}
	if _, ok := bookmarkRelative(w.bookmarkRoot(), t.path); !ok {
		w.toast("文件不在当前文件夹内")
		return
	}
	s := w.opts.bookmarks
	if s.loadErr != nil {
		w.toast("读取书签失败：" + s.loadErr.Error())
		return
	}
	w.syncBookmarkTab(t)
	key := bookmarkKey(t.path)
	f := s.files[key]
	line := t.st.CursorPos().Line
	if f == nil {
		f = &bookmarkedFile{Path: t.path}
		s.files[key] = f
	}
	i, found := slices.BinarySearchFunc(f.Marks, line, func(m lineBookmark, l int) int { return cmp.Compare(m.Line, l) })
	if found {
		w.removeBookmark(t.path, line)
		return
	}
	f.Marks = slices.Insert(f.Marks, i, lineBookmark{line, bookmarkText(t.st.Buffer.Snapshot(), line)})
	s.changed()
	w.syncBookmarkTab(t)
	w.saveBookmarks()
}

func (w *Workbench) removeBookmark(path string, line int) {
	s := w.opts.bookmarks
	k := bookmarkKey(path)
	f := s.files[k]
	if f == nil {
		return
	}
	f.Marks = slices.DeleteFunc(f.Marks, func(m lineBookmark) bool { return m.Line == line })
	if len(f.Marks) == 0 {
		delete(s.files, k)
	}
	s.changed()
	w.saveBookmarks()
}

func (w *Workbench) syncBookmarks() {
	s := w.opts.bookmarks
	if s == nil || len(s.files) == 0 && w.bookmarksSeen == s.revision {
		return
	}
	for _, t := range w.tabs {
		w.syncBookmarkTab(t)
	}
	w.bookmarksSeen = s.revision
}

func (w *Workbench) syncBookmarkTab(t *docTab) {
	s := w.opts.bookmarks
	if s == nil || t.st == nil || t.kind != kindText {
		return
	}
	if len(s.files) == 0 && t.bookmarkTrack == nil {
		return
	}
	key := bookmarkKey(t.path)
	f := s.files[key]
	if f == nil {
		t.st.GutterMarks = nil
		t.bookmarkTrack = nil
		return
	}
	b := t.st.Buffer
	track := t.bookmarkTrack
	first := track == nil || track.file != f || track.buffer != b
	if first {
		track = nil
		for _, peer := range w.tabs {
			if other := peer.bookmarkTrack; other != nil && other.file == f && other.buffer == b {
				track = other
				break
			}
		}
		if track == nil {
			track = &bookmarkTrack{f, b, b.Snapshot()}
		}
		t.bookmarkTrack = track
	}
	if first || track.snap.Version() != b.Version() {
		lines := make([]int, len(f.Marks))
		for i, m := range f.Marks {
			lines[i] = m.Line
		}
		track.snap = b.FollowBookmarkedLines(track.snap, lines)
		changed := false
		kept := f.Marks[:0]
		for i, line := range lines {
			if line < 0 || line >= track.snap.LineCount() {
				changed = true
				continue
			}
			m := lineBookmark{line, bookmarkText(track.snap, line)}
			changed = changed || m != f.Marks[i]
			kept = append(kept, m)
		}
		f.Marks = kept
		if changed {
			sortBookmarks(f)
			if len(f.Marks) == 0 {
				delete(s.files, key)
			}
			s.changed()
		}
	}
	if !first && t.bookmarkRevision == s.revision {
		return
	}
	t.bookmarkRevision = s.revision
	t.st.GutterMarks = t.st.GutterMarks[:0]
	for _, m := range f.Marks {
		t.st.GutterMarks = append(t.st.GutterMarks, editor.GutterMark{Line: m.Line, Color: theme.Current().Accent, Bookmark: true})
	}
}

func (w *Workbench) moveBookmarks(old, newPath string) {
	s := w.opts.bookmarks
	if s == nil || old == "" {
		return
	}
	var moved []*bookmarkedFile
	for key, f := range s.files {
		rel, ok := bookmarkRelative(old, f.Path)
		if !ok {
			continue
		}
		delete(s.files, key)
		if newPath != "" {
			f.Path = filepath.Join(newPath, rel)
		}
		moved = append(moved, f)
	}
	if len(moved) == 0 {
		return
	}
	if newPath != "" {
		for _, f := range moved {
			k := bookmarkKey(f.Path)
			if other := s.files[k]; other != nil {
				f.Marks = append(f.Marks, other.Marks...)
				sortBookmarks(f)
			}
			s.files[k] = f
		}
	}
	s.changed()
	w.saveBookmarks()
}
