package search

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

type ignoreRule struct {
	pattern glob
	negate  bool
}

type ignoreRules struct {
	prefix  string
	pattern []ignoreRule
	parent  *ignoreRules
}

type ignoreDirectory struct {
	rules   *ignoreRules
	ignored bool
}

type ignoreMatcher struct {
	files *os.Root
	dirs  map[string]ignoreDirectory
}

func (m *ignoreMatcher) ignored(rel string, isDir bool) (bool, error) {
	if rel == "." {
		return false, nil
	}
	dir, err := m.directory(path.Dir(rel))
	if err != nil {
		return false, err
	}
	return dir.ignored || dir.rules.ignores(rel, isDir), nil
}

func (m *ignoreMatcher) directory(rel string) (ignoreDirectory, error) {
	if dir, ok := m.dirs[rel]; ok {
		return dir, nil
	}
	var dir ignoreDirectory
	if rel != "." {
		parent, err := m.directory(path.Dir(rel))
		if err != nil {
			return dir, err
		}
		dir.rules = parent.rules
		// Once a parent is ignored, its descendants cannot be re-included.
		dir.ignored = parent.ignored || parent.rules.ignores(rel, true)
	}
	if !dir.ignored {
		rules, err := m.directoryRules(rel)
		if err != nil {
			return dir, err
		}
		if len(rules) > 0 {
			var prefix string
			if rel != "." {
				prefix = rel + "/"
			}
			dir.rules = &ignoreRules{prefix: prefix, pattern: rules, parent: dir.rules}
		}
	}
	m.dirs[rel] = dir
	return dir, nil
}

func (m *ignoreMatcher) directoryRules(rel string) ([]ignoreRule, error) {
	raw, err := readIgnoreFile(m.files, filepath.Join(rel, ".ignore"))
	if err != nil {
		return nil, err
	}
	return parseIgnoreRules(raw), nil
}

func (rules *ignoreRules) ignores(rel string, isDir bool) bool {
	for current := rules; current != nil; current = current.parent {
		parts := strings.Split(strings.TrimPrefix(rel, current.prefix), "/")
		for i := len(current.pattern) - 1; i >= 0; i-- {
			rule := current.pattern[i]
			if rule.pattern.matches(parts, isDir, false) {
				return !rule.negate
			}
		}
	}
	return false
}

func readIgnoreFile(files *os.Root, name string) ([]byte, error) {
	info, err := files.Lstat(name)
	if missingEntry(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil
	}
	raw, err := files.ReadFile(name)
	if missingEntry(err) {
		return nil, nil
	}
	return raw, err
}

func parseIgnoreRules(raw []byte) []ignoreRule {
	var result []ignoreRule
	text := strings.TrimPrefix(string(raw), "\ufeff")
	for line := range strings.SplitSeq(text, "\n") {
		line = trimIgnoreSpaces(strings.TrimSuffix(line, "\r"))
		if line == "" || line[0] == '#' {
			continue
		}
		line, negate := strings.CutPrefix(line, "!")
		if line == "" {
			continue
		}
		pattern, err := parseGlob(normalizeIgnoreClass(line))
		if err == nil {
			result = append(result, ignoreRule{pattern: pattern, negate: negate})
		}
	}
	return result
}

func trimIgnoreSpaces(line string) string {
	for end := len(line); end > 0 && line[end-1] == ' '; end-- {
		i := end - 2
		for i >= 0 && line[i] == '\\' {
			i--
		}
		if (end-2-i)%2 == 1 {
			return line
		}
		line = line[:end-1]
	}
	return line
}

// Git accepts ! at the beginning of a negated range; path.Match uses ^.
func normalizeIgnoreClass(pattern string) string {
	if !strings.Contains(pattern, "[!") {
		return pattern
	}
	value := []byte(pattern)
	inClass := false
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			i++
		case ']':
			inClass = false
		case '[':
			if !inClass && i+1 < len(value) && value[i+1] == '!' {
				value[i+1] = '^'
			}
			inClass = true
		}
	}
	return string(value)
}

func missingEntry(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
