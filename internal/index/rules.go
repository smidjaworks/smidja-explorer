package index

import (
	"context"
	"path/filepath"
	"strings"
	"sync"

	c "reflib/internal/contracts"
)

// IgnoreFile is the name of the file that leaves the folder holding it out
// of the library. Its content is not read (ADR 0025).
const IgnoreFile = ".ignore"

// Rules say what inside a library folder is left out of the library (ADR
// 0025). They apply only below a library folder.
type Rules struct {
	Dirs     []string // excluded folders, chosen in the settings
	Patterns []string // excluded names: * stands for any text, ? for one character; any case
}

// Folder says why a folder below a library folder is left out: an Excluded
// constant, or "" when it is not.
func (r Rules) Folder(ctx context.Context, files c.Files, path string) string {
	key := c.PathKey(c.CleanDirPath(path))
	for _, d := range r.Dirs {
		if c.PathKey(c.CleanDirPath(d)) == key {
			return c.ExcludedBySetting
		}
	}
	if r.SkipsName(filepath.Base(path)) {
		return c.ExcludedByPattern
	}
	if e, err := files.Stat(ctx, filepath.Join(path, IgnoreFile)); err == nil && !e.Dir && !e.Link {
		return c.ExcludedByIgnore
	}
	return ""
}

// SkipsName reports whether a name matches one of the excluded names.
func (r Rules) SkipsName(name string) bool {
	for _, p := range r.Patterns {
		if MatchName(p, name) {
			return true
		}
	}
	return false
}

// MatchName matches a name against a pattern of * and ?, in any case. No
// other character is special, so a name with brackets matches itself.
func MatchName(pattern, name string) bool {
	p, n := []rune(strings.ToLower(pattern)), []rune(strings.ToLower(name))
	star, back := -1, 0 // the last star seen, and where in the name it took over
	i, j := 0, 0
	for j < len(n) {
		switch {
		case i < len(p) && (p[i] == '?' || p[i] == n[j]):
			i++
			j++
		case i < len(p) && p[i] == '*':
			star, back = i, j
			i++
		case star >= 0:
			back++
			i, j = star+1, back
		default:
			return false
		}
	}
	for i < len(p) && p[i] == '*' {
		i++
	}
	return i == len(p)
}

// ruleBox holds the rules a scanner follows; they change while it runs.
type ruleBox struct {
	mu    sync.RWMutex
	rules Rules
}

// SetRules replaces the rules. The next listing follows them.
func (s *Scanner) SetRules(r Rules) {
	s.box.mu.Lock()
	defer s.box.mu.Unlock()
	s.box.rules = r
}

// Rules returns the rules the scanner follows.
func (s *Scanner) Rules() Rules {
	s.box.mu.RLock()
	defer s.box.mu.RUnlock()
	return s.box.rules
}
