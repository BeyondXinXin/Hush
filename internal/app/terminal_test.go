package app

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BeyondXinXin/Hush/internal/keymap"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/theme"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestConsoleHeader(t *testing.T) {
	w := newTestWorkbench(t, "")
	w.bottomOpen, w.leftOpen = true, true
	w.term.sessions = []*termSession{
		{id: 1, title: `C:\WINDOWS\system32\cmd.exe`},
		{id: 2, title: "cmd.exe", name: "构建"},
	}
	w.term.active = 1
	tt := ui.NewTester(w.View, theme.WindowMinWidth, 600)
	rect := func(role ui.Role, label string) ui.Rect {
		t.Helper()
		el, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q in %v", label, tt.Texts())
		}
		return el.Bounds
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	problems := rect(ui.RoleTab, locales.PanelProblems())
	output := rect(ui.RoleTab, locales.PanelOutput())
	term := rect(ui.RoleTab, locales.PanelTerminal())
	newSession := rect(ui.RoleButton, locales.ActionTerminalNew())
	name := rect(ui.RoleButton, "cmd")
	closePanel := rect(ui.RoleButton, locales.ActionClosePanel())
	if problems.X+problems.W > output.X || output.X+output.W > term.X || term.X+term.W >= newSession.X ||
		newSession.X >= name.X || name.X >= closePanel.X || closePanel.X+closePanel.W > theme.WindowMinWidth {
		t.Fatalf("unexpected toolbar layout: %v %v %v / %v %v %v", problems, output, term, newSession, name, closePanel)
	}
	frame := tt.Image()
	p := theme.Current()
	for _, swatch := range []struct {
		r ui.Rect
		c ui.Color
	}{{term, p.Base}, {problems, p.Elev}, {name, p.Elev}} {
		r := swatch.r
		pixel := frame.RGBAAt(int(r.X+r.W/2), int(r.Y+1))
		if ui.RGB(pixel.R, pixel.G, pixel.B) != swatch.c {
			t.Errorf("unexpected background above text at %v: %v", r, pixel)
		}
	}
	click(locales.PanelOutput())
	rect(ui.RoleButton, locales.OutputChannel())
	click(locales.PanelProblems())
	click(locales.PanelTerminal())
	if w.section != sectionTerminal || !w.term.focus {
		t.Fatal("switching back to the terminal did not request session focus")
	}
	click(locales.TerminalSessions())
	click("2 · 构建")
	if w.term.active != 2 {
		t.Fatal("session picker did not switch terminals")
	}
	rect(ui.RoleButton, "构建")
	click(locales.ActionMore())
	click(locales.ActionRename())
	if w.term.rename == nil || w.term.rename.id != 2 {
		t.Fatal("rename did not target the selected session")
	}
	tt.Key(0, ui.KeyEscape)
	click(locales.ActionTerminalClose())
	if w.term.active != 1 || len(w.term.sessions) != 1 {
		t.Fatal("closing the selected terminal did not restore the other session")
	}
	click(locales.ActionMaximizePanel())
	click(locales.ActionRestorePanel())
	click(locales.ActionClosePanel())
	if w.bottomOpen || w.bottomMax {
		t.Fatal("console did not close")
	}
}

func TestBlankInherited(t *testing.T) {
	t.Run("unix", func(t *testing.T) {
		env := []string{"PATH=/usr/bin", "TERM=xterm-256color"}
		inherited := []string{
			"PATH=/bin",
			"TERM_SESSION_ID=abc",
			"VSCODE_IPC_HOOK=/tmp/v",
			"ITERM_SESSION_ID=w0t0p0",
			"ELECTRON_RUN_AS_NODE=1",
		}
		got := blankInherited(env, inherited, "darwin")
		want := []string{
			"PATH=/usr/bin",
			"TERM=xterm-256color",
			"TERM_SESSION_ID=",
			"VSCODE_IPC_HOOK=",
			"ITERM_SESSION_ID=",
			"ELECTRON_RUN_AS_NODE=",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("blankInherited = %v; want %v", got, want)
		}
	})

	t.Run("windows case-insensitive and drive entries", func(t *testing.T) {
		env := []string{"PATH=C:\\Windows", "=C:=C:\\work"}
		original := slices.Clone(env)
		inherited := []string{
			"Path=C:\\Old",
			"=c:=C:\\other",
			"Vscode_Pid=42",
			"TERM_SESSION_ID=xyz",
		}
		got := blankInherited(env, inherited, "windows")
		want := []string{
			"Path=C:\\Windows",
			"=c:=C:\\work",
			"Vscode_Pid=",
			"TERM_SESSION_ID=",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("blankInherited windows = %v; want %v", got, want)
		}
		if !slices.Equal(env, original) {
			t.Fatalf("blankInherited changed its input: %v; want %v", env, original)
		}
	})
}

func TestTildePath(t *testing.T) {
	home := filepath.FromSlash("/Users/ada")
	cases := []struct {
		in, home, want string
	}{
		{home, home, "~"},
		{filepath.Join(home, "dev", "hush"), home, filepath.Join("~", "dev", "hush")},
		{filepath.FromSlash("/Users/ada2/proj"), home, filepath.FromSlash("/Users/ada2/proj")},
		{filepath.FromSlash("/tmp/x"), home, filepath.FromSlash("/tmp/x")},
		{filepath.FromSlash("/Users/ada/x"), "", filepath.FromSlash("/Users/ada/x")},
	}
	for _, tc := range cases {
		if got := tildePath(tc.in, tc.home); got != tc.want {
			t.Errorf("tildePath(%q, %q) = %q; want %q", tc.in, tc.home, got, tc.want)
		}
	}
}

func TestOutputState(t *testing.T) {
	var o outputState
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	o.append(outputApp, now, false, "started")
	o.append(outputLSP, now, true, "language server failed")
	if !o.tail {
		t.Fatal("append to active channel did not mark tail")
	}
	o.tail = false
	o.append(outputLSP, now, false, "language server ready")
	if o.tail {
		t.Fatal("append to inactive channel marked tail")
	}
	if len(o.lines(outputApp)) != 1 || len(o.lines(outputLSP)) != 2 {
		t.Fatalf("line counts = %d, %d; want 1, 2", len(o.lines(outputApp)), len(o.lines(outputLSP)))
	}

	o.clear(outputApp)
	if len(o.lines(outputApp)) != 0 || len(o.lines(outputLSP)) != 2 {
		t.Fatalf("after clear(app): %d, %d; want 0, 2", len(o.lines(outputApp)), len(o.lines(outputLSP)))
	}

	for i := range outputLogLimit + 25 {
		o.append(outputApp, now.Add(time.Duration(i)*time.Second), false, "line")
	}
	if got := len(o.lines(outputApp)); got != outputLogLimit {
		t.Fatalf("bounded length = %d; want %d", got, outputLogLimit)
	}
}

func TestTermKeyPassToAppAndExited(t *testing.T) {
	w := New(Options{})
	w.goos = "darwin"
	bindTestKeys(w, keymap.Binding{Action: "view.search", Keys: "mod+f"})
	s := &termSession{id: 1, dir: "/tmp"}
	w.term.sessions = []*termSession{s}
	w.term.active = 1
	w.bottomOpen = true
	w.section = sectionTerminal
	w.termHasFocus = true

	// Ctrl+C goes to shell (not PassToApp).
	if w.termKey(s, ui.Ctrl, ui.KeyC) {
		t.Fatal("Ctrl+C was intercepted instead of reaching terminal")
	}
	// Unbound Ctrl+G and Ctrl+P go to the shell.
	if w.termKey(s, ui.Ctrl, ui.KeyG) {
		t.Fatal("Ctrl+G was intercepted instead of reaching terminal")
	}
	if w.termKey(s, ui.Ctrl, ui.KeyP) {
		t.Fatal("unbound Ctrl+P was intercepted")
	}
	if !w.termKey(s, ui.Super, ui.KeyF) || !w.leftOpen || w.view != viewSearch {
		t.Fatal("bound shortcut did not open the search panel")
	}
	w.leftOpen = false

	// Ctrl+` (PassToApp) hides focused terminal.
	if !w.termKey(s, ui.Ctrl, ui.KeyBackquote) {
		t.Fatal("Ctrl+` was not intercepted by PassToApp")
	}
	if w.bottomOpen {
		t.Fatal("Ctrl+` did not hide focused terminal")
	}
	w.termHasFocus = false
	toggle := ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Ctrl, Key: ui.KeyBackquote}
	if !w.editorInput(toggle) || !w.bottomOpen || !w.term.focus || w.term.current() != s {
		t.Fatal("editor shortcut did not reopen and focus the same session")
	}
	w.bottomMax = true
	if !w.editorInput(toggle) || w.bottomOpen || w.bottomMax || w.term.current() != s {
		t.Fatal("editor shortcut did not hide the visible console and preserve the session")
	}

	// Once exited: Super+C does not close, PassToApp still runs, any other key closes.
	w.bottomOpen = true
	s.exited = true
	if w.termKey(s, ui.Super, ui.KeyC) {
		t.Fatal("Super+C on exited session was swallowed")
	}
	if len(w.term.sessions) != 1 {
		t.Fatal("Super+C closed exited session")
	}
	if !w.termKey(s, ui.Super, ui.KeyF) || !w.leftOpen || w.view != viewSearch || len(w.term.sessions) != 1 {
		t.Fatal("PassToApp on exited session did not preserve session and open search")
	}
	if !w.termKey(s, 0, ui.KeyEnter) {
		t.Fatal("Enter on exited session was not consumed")
	}
	if len(w.term.sessions) != 0 {
		t.Fatal("Enter on exited session did not close it")
	}
}

func TestTerminalConsumesBlockedLinks(t *testing.T) {
	var opened []string
	open := func(link string) { opened = append(opened, link) }
	for _, link := range []string{"https://example.test/help", "file:///notes.txt", "./notes.txt"} {
		if !openTerminalLink(open, link) {
			t.Fatalf("terminal link event leaked to default handling: %q", link)
		}
	}
	if len(opened) != 1 || opened[0] != "https://example.test/help" {
		t.Fatalf("opened links: %v", opened)
	}
}
