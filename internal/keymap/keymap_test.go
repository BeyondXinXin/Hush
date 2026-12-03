package keymap

import (
	"reflect"
	"slices"
	"testing"
)

func TestResolveWhen(t *testing.T) {
	tests := []struct {
		when string
		ctx  Context
		want bool
	}{
		{"", nil, true},
		{" \t ", nil, true},
		{"missing", Context{"other": true}, false},
		{"!missing", nil, true},
		{"!terminal", Context{"terminal": true}, false},
		{" editor.active_2 ", Context{"editor.active_2": true}, true},
		{"a || b && c", Context{"a": true}, true},
		{"a || b && c", Context{"b": true}, false},
		{"(a || b) && c", Context{"a": true}, false},
		{"(a || b) && c", Context{"b": true, "c": true}, true},
		{"!a && b", nil, false},
		{"!(a && b)", Context{"a": true}, true},
		{"!!(a || b)", Context{"b": true}, true},
		{"a && b && c || x || y", Context{"a": true, "b": true, "y": true}, true},
		{"a && b && c || x || y", Context{"a": true, "b": true}, false},
	}
	for _, tt := range tests {
		keymap := New("linux", []Binding{{"file.save", "ctrl+s", tt.when}})
		if warnings := keymap.Warnings(); len(warnings) != 0 {
			t.Fatalf("New with When %q: %v", tt.when, warnings)
		}
		if action, pending := keymap.Resolve(mustParse(t, "ctrl+s", "linux"), tt.ctx); (action == "file.save") != tt.want || pending {
			t.Errorf("When %q with %v resolved (%q, %t), want match=%t", tt.when, tt.ctx, action, pending, tt.want)
		}
	}
}

func TestResolveSequencePriority(t *testing.T) {
	keymap := New("linux", []Binding{
		{"file.save", "ctrl+k", "single"},
		{"file.saveAll", "ctrl+k s", "editor"},
		{"folder.open", "ctrl+k ctrl+o", "files && !terminal"},

		{"file.new", "CONTROL+K S", "alternate"},
		{"tab.close", "ctrl+k s", "alternate"},
	})
	for _, tt := range []struct {
		keys    string
		ctx     Context
		action  string
		pending bool
	}{
		{"ctrl+k", nil, "", false},
		{"ctrl+k", Context{"editor": true}, "", true},
		{"ctrl+k", Context{"files": true}, "", true},
		{"ctrl+k", Context{"files": true, "terminal": true}, "", false},
		{"ctrl+k", Context{"single": true, "editor": true, "alternate": true}, "file.save", false},
		{"ctrl+k s", nil, "", false},
		{"ctrl+k s", Context{"editor": true}, "file.saveAll", false},
		{"ctrl+k s", Context{"editor": true, "alternate": true}, "tab.close", false},
		{"ctrl+k ctrl+o", Context{"files": true}, "folder.open", false},
		{"ctrl+k ctrl+o", Context{"files": true, "terminal": true}, "", false},
		{"ctrl+k x", Context{"editor": true}, "", false},
		{"s", Context{"editor": true}, "", false},
	} {
		if got, pending := keymap.Resolve(mustParse(t, tt.keys, "linux"), tt.ctx); got != tt.action || pending != tt.pending {
			t.Errorf("Resolve(%q, %v) = (%q, %t), want (%q, %t)", tt.keys, tt.ctx, got, pending, tt.action, tt.pending)
		}
	}
	if action, pending := keymap.Resolve(nil, Context{"single": true, "editor": true}); action != "" || pending {
		t.Errorf("Resolve(nil) = (%q, %t)", action, pending)
	}
}

func TestNewWarnings(t *testing.T) {
	defaults := []Binding{
		{"file.save", "ctrl+s", ""},
		{"file.new", "f25", ""},
		{"unknown", "alt+n", ""},
		{"unknown", "", "treeFocus"},
		{"tree.newFile", "", "(treeFocus"},
	}
	user := []Binding{
		{"-unknown", "", ""},
		{"editor.find", "ctrl+", ""},
		{"-file.save", "", "(missing"},
		{"settings.open", "ctrl+,", ""},
	}
	keymap := New("linux", append(slices.Clone(defaults), user...))
	warnings := keymap.Warnings()
	bindings := []Binding{defaults[1], defaults[2], defaults[3], defaults[4], user[1]}
	indices := []int{1, 2, 3, 4, 6}
	if len(warnings) != len(bindings) {
		t.Fatalf("Warnings = %v, want %d warnings", warnings, len(bindings))
	}
	for i, warning := range warnings {
		if warning.Index != indices[i] || warning.Binding != bindings[i] || warning.Err == nil {
			t.Errorf("Warnings[%d] = %#v, want index %d, binding %v and error", i, warning, indices[i], bindings[i])
		}
	}
	if got := keymap.Bindings(); !slices.Equal(got, append(slices.Clone(defaultBindings[1:]), defaults[0], user[3])) {
		t.Errorf("Bindings = %v, want valid default and final user binding", got)
	}
}

func TestWhenRejectsInvalidSyntax(t *testing.T) {
	for _, expression := range []string{
		"!", "a & b", "a | b", "a &&", "a ||", "&& b", "()", "(a", "a)", "a b", "a || || b", "a &&& b", "a-b", "a && (b || )",
	} {
		keymap := New("linux", []Binding{{"file.save", "ctrl+k", expression}})
		if warnings := keymap.Warnings(); len(warnings) != 1 || warnings[0].Err == nil || !slices.Equal(keymap.Bindings(), defaultBindings) {
			t.Errorf("When %q: warnings=%v bindings=%v, want one error and the default bindings", expression, warnings, keymap.Bindings())
		}
	}
}

func TestDefaultSaveOverrides(t *testing.T) {
	for _, tt := range []struct {
		user Binding
		want string
	}{
		{Binding{Action: "editor.find", Keys: "ctrl+f"}, "file.save"},
		{Binding{Action: "file.save", Keys: "alt+s"}, ""},
		{Binding{Action: "file.save"}, ""},
		{Binding{Action: "-file.save", Keys: "ctrl+s"}, ""},
		{Binding{Action: "file.saveAll", Keys: "CTRL+S"}, "file.saveAll"},
	} {
		keys := New("windows", []Binding{tt.user})
		if got, _ := keys.Resolve(mustParse(t, "ctrl+s", "windows"), nil); got != tt.want {
			t.Errorf("Ctrl+S with %+v resolved %q, want %q", tt.user, got, tt.want)
		}
		if tt.user.Keys == "alt+s" {
			if got, _ := keys.Resolve(mustParse(t, "alt+s", "windows"), nil); got != "file.save" {
				t.Errorf("Alt+S resolved %q, want file.save", got)
			}
		}
	}
}

func TestConflicts(t *testing.T) {
	bindings := []Binding{
		{"file.save", "ctrl+k", "editor"},
		{"editor.find", "CONTROL+K", ""},
		{"file.new", "ctrl+k", " editor "},
		{"tab.close", "ctrl+k", "!editor"},
		{"folder.open", "ctrl+k ctrl+o", ""},
		{"view.search", "ctrl+g", "workspace"},
		{"editor.find", "ctrl+g", "editor"},
		{"panel.left", "ctrl+b", ""},
		{"panel.bottom", "ctrl+b", ""},
		{"view.files", "ctrl+e", "workspace"},
		{"view.search", "ctrl+e", "workspace"},
	}
	keymap := New("linux", bindings)
	want := [][]Binding{
		{bindings[0], bindings[1]},
		{bindings[1], bindings[2]},
		{bindings[1], bindings[3]},
		{bindings[7], bindings[8]},
		{bindings[9], bindings[10]},
	}
	if got := keymap.Conflicts(); !reflect.DeepEqual(got, want) {
		t.Errorf("Conflicts = %v, want %v", got, want)
	}
}

func TestTreeEnterConflictsWithUnconditionalBinding(t *testing.T) {
	global := Binding{"file.save", "ENTER", ""}
	keymap := New("darwin", []Binding{{"tree.rename", "enter", "treeFocus"}, global})
	want := [][]Binding{{{"tree.rename", "enter", "treeFocus"}, global}}
	if got := keymap.Conflicts(); !reflect.DeepEqual(got, want) {
		t.Errorf("Conflicts = %v, want %v", got, want)
	}
}

func TestPassToAppUsesActiveBindings(t *testing.T) {
	keymap := New("linux", []Binding{
		{"editor.find", "ctrl+p", ""},
		{"-view.files", "", ""},
		{"panel.left", "alt+b", "terminal"},
		{"settings.open", "ctrl+k alt+o", ""},
	})
	for _, tt := range []struct {
		keys string
		want bool
	}{
		{"ctrl+p", false}, {"ctrl+shift+e", false}, {"alt+b", true}, {"ctrl+b", false},
		{"ctrl+k", false}, {"ctrl+k alt+o", false}, {"ctrl+,", false},
	} {
		if got := keymap.PassToApp(mustParse(t, tt.keys, "linux")); got != tt.want {
			t.Errorf("PassToApp(%q) = %t, want %t", tt.keys, got, tt.want)
		}
	}
}

func TestKeymapCopies(t *testing.T) {
	defaults := []Binding{{"file.save", "ctrl+s", ""}}
	user := []Binding{{"editor.find", "ctrl+s", "editor"}, {"unknown", "alt+x", ""}}
	keymap := New("linux", append(slices.Clone(defaults), user...))
	want := []Binding{defaults[0], user[0]}
	wantBindings := slices.Clone(keymap.Bindings())
	warned := user[1]
	defaults[0], user[0], user[1] = Binding{}, Binding{}, Binding{}
	keymap.Bindings()[0] = Binding{}
	keymap.Conflicts()[0][0] = Binding{}
	keymap.Warnings()[0] = Warning{}
	keymap.KeysFor("file.save")[0][0] = Key{Code: "x"}
	if got := keymap.Bindings(); !slices.Equal(got, wantBindings) {
		t.Errorf("mutations changed bindings to %v, want %v", got, wantBindings)
	}
	if got := keymap.Conflicts(); !reflect.DeepEqual(got, [][]Binding{want}) {
		t.Errorf("mutations changed conflicts to %v, want [%v]", got, want)
	}
	if warnings := keymap.Warnings(); len(warnings) != 1 || warnings[0].Binding != warned || warnings[0].Err == nil {
		t.Errorf("mutations changed warnings to %v", warnings)
	}
	if got := keymap.KeysFor("file.save"); !reflect.DeepEqual(got, []Chord{{{Ctrl, "s"}}}) {
		t.Errorf("mutations changed file.save keys to %v", got)
	}
}
