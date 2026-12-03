package keymap

import (
	"fmt"
	"slices"
	"strings"
)

// Warning identifies a rejected entry by its zero-based index in keybindings.json.
type Warning struct {
	Index   int
	Binding Binding
	Err     error
}

type compiledBinding struct {
	binding   Binding
	chord     Chord
	when      string
	matches   condition
	passToApp bool
}

// Keymap is an immutable collection of active bindings, safe for concurrent use.
type Keymap struct {
	bindings []compiledBinding
	warnings []Warning
}

var defaultBindings = []Binding{
	{Action: "file.save", Keys: "ctrl+s"},
	{Action: "view.files", Keys: "ctrl+o"},
	{Action: "view.search", Keys: "ctrl+shift+f"},
	{Action: "editor.find", Keys: "ctrl+f"},
	{Action: "bookmarks.toggle", Keys: "ctrl+k ctrl+k", When: "editorFocus"},
	{Action: "bookmarks.jumpToNext", Keys: "f2", When: "editorFocus"},
	{Action: "terminal.toggle", Keys: "ctrl+`"},
}

// New compiles the defaults and the user's bindings in file order.
func New(goos string, user []Binding) *Keymap {
	k := &Keymap{}
	var defaults []compiledBinding
	for _, b := range defaultBindings {
		entry, err := compileBinding(goos, b)
		if err != nil {
			panic(err)
		}
		defaults = append(defaults, entry)
	}
	for i, b := range user {
		if action, remove := strings.CutPrefix(b.Action, "-"); remove {
			defaults = slices.DeleteFunc(defaults, func(d compiledBinding) bool { return d.binding.Action == action })
			continue
		}
		if strings.HasPrefix(b.Action, "omnibar.") || b.Action == "view.git" || b.Action == "git.commit" {
			continue
		}
		entry, err := compileBinding(goos, b)
		if err != nil {
			k.warnings = append(k.warnings, Warning{Index: i, Binding: b, Err: err})
			continue
		}
		defaults = slices.DeleteFunc(defaults, func(d compiledBinding) bool {
			return b.Action == d.binding.Action || (entry.when == "" && len(entry.chord) > 0 && entry.chord[0] == d.chord[0])
		})
		if len(entry.chord) > 0 {
			k.bindings = append(k.bindings, entry)
		}
	}
	k.bindings = append(defaults, k.bindings...)
	return k
}

func compileBinding(goos string, binding Binding) (compiledBinding, error) {
	known, passToApp := actionProperties(binding.Action)
	if !known {
		return compiledBinding{}, fmt.Errorf("unknown action %q", binding.Action)
	}
	var chord Chord
	if strings.TrimSpace(binding.Keys) != "" {
		var err error
		chord, err = Parse(binding.Keys, goos)
		if err != nil {
			return compiledBinding{}, err
		}
	}
	when := binding.When
	if strings.TrimSpace(when) == "" {
		when = ""
	}
	matches, err := parseWhen(when)
	if err != nil {
		return compiledBinding{}, err
	}
	return compiledBinding{binding, chord, when, matches, passToApp}, nil
}

// Resolve returns the last active matching action or reports that c is a prefix
// of an active two-key binding. A full match takes precedence over a prefix.
func (k *Keymap) Resolve(c Chord, ctx Context) (action string, pending bool) {
	if len(c) == 0 || len(c) > 2 {
		return "", false
	}
	for i := len(k.bindings) - 1; i >= 0; i-- {
		entry := k.bindings[i]
		if len(c) > len(entry.chord) || !slices.Equal(c, entry.chord[:len(c)]) || !entry.matches(ctx) {
			continue
		}
		if len(c) == len(entry.chord) {
			return entry.binding.Action, false
		}
		pending = true
	}
	return "", pending
}

// PassToApp reports whether a single key is bound to any action allowed while
// the terminal is focused. When conditions are evaluated separately by Resolve.
func (k *Keymap) PassToApp(c Chord) bool {
	if len(c) != 1 {
		return false
	}
	for _, entry := range k.bindings {
		if entry.passToApp && slices.Equal(c, entry.chord) {
			return true
		}
	}
	return false
}

// KeysFor returns the active chords for an action in merge order, or nil if
// the action has no bindings.
func (k *Keymap) KeysFor(action string) []Chord {
	var keys []Chord
	for _, entry := range k.bindings {
		if entry.binding.Action == action {
			keys = append(keys, slices.Clone(entry.chord))
		}
	}
	return keys
}

// Bindings returns a copy of active bindings in merge order.
func (k *Keymap) Bindings() []Binding {
	bindings := make([]Binding, 0, len(k.bindings))
	for _, entry := range k.bindings {
		bindings = append(bindings, entry.binding)
	}
	return bindings
}

// Warnings returns a copy of the errors found during compilation.
func (k *Keymap) Warnings() []Warning {
	return slices.Clone(k.warnings)
}
