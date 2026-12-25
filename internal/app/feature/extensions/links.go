package extensions

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// What the links of an extension's folder lead to, as part of its hash: a
// program runs a linked file or folder as one of its own (npm link, a linked
// venv), so a change there must turn the extension off as well. Links are
// resolved from their targets as Files gives them, junctions among them, and
// no folder is gone through twice, so links in a circle end.

// maxLinks is how many links one path may lead through, as Linux allows; a
// path of more goes round in a circle.
const maxLinks = 40

// errLinks is a link that leads nowhere the app can follow: in a circle, or
// its target cannot be read.
var errLinks = errors.New("the link cannot be followed")

// linkWalk is one reading of the links of a folder.
type linkWalk struct {
	ctx   context.Context
	files c.Files
	seen  map[string]bool // the folders hashed already, by c.PathKey of their real paths
	todo  []linkedEntry   // the links not followed yet
	lines strings.Builder
}

// linkedEntry is an entry reached from the extension's folder, by its real
// path, and the name it is reached by, from the folder with /.
type linkedEntry struct {
	name  string
	entry c.Entry
}

// linkLines are the lines of the links found below dir, whose folders are
// folders: a line for each link with the real place it leads to, and one for
// each file there. A link, a folder or a file that cannot be read has a line
// that says so: the program cannot read it either, and once it can the hash
// is another. Only a file too large to hash, and ctx's end, are errors.
func linkLines(ctx context.Context, files c.Files, dir string, folders, links []c.Entry) (string, error) {
	w := &linkWalk{ctx: ctx, files: files, seen: map[string]bool{}}
	root := dir
	if real, _, err := resolve(ctx, files, dir); err == nil {
		root = real
	}
	w.seen[c.PathKey(root)] = true
	for _, e := range folders {
		_, at, err := within(dir, root, e)
		if err != nil {
			return "", err
		}
		w.seen[c.PathKey(at.Path)] = true
	}
	for _, e := range links {
		name, at, err := within(dir, root, e)
		if err != nil {
			return "", err
		}
		w.todo = append(w.todo, linkedEntry{name, at})
	}
	for len(w.todo) > 0 {
		next := w.todo[0]
		w.todo = w.todo[1:]
		if err := w.link(next); err != nil {
			return "", err
		}
	}
	return w.lines.String(), nil
}

// within is e's path below dir with /, and e with its real path, below root.
func within(dir, root string, e c.Entry) (string, c.Entry, error) {
	rel, err := filepath.Rel(dir, e.Path)
	e.Path = filepath.Join(root, rel)
	return filepath.ToSlash(rel), e, err
}

// link writes a link's line, then the file or the folder it leads to.
func (w *linkWalk) link(l linkedEntry) error {
	real, to, err := resolve(w.ctx, w.files, l.entry.Path)
	if err != nil {
		w.line("broken", l.name, l.entry.Target)
		return w.ctx.Err() // given up: that it was not followed says nothing
	}
	w.line("link", l.name, c.PathKey(real))
	if to.Dir {
		return w.folder(l.name, real)
	}
	return w.file(l.name, real)
}

// folder writes the files of the folder at the real path dir and of those
// below it, each folder once, and keeps the links there for later.
func (w *linkWalk) folder(name, dir string) error {
	key := c.PathKey(dir)
	if w.seen[key] {
		return nil
	}
	w.seen[key] = true
	entries, err := w.files.List(w.ctx, dir)
	if err != nil {
		w.line("unread", name, dir)
		return w.ctx.Err()
	}
	slices.SortFunc(entries, func(a, b c.Entry) int { return strings.Compare(a.Name, b.Name) })
	for _, e := range entries {
		below := name + "/" + e.Name
		switch {
		case e.Link:
			w.todo = append(w.todo, linkedEntry{below, e})
		case e.Dir:
			err = w.folder(below, e.Path)
		default:
			err = w.file(below, e.Path)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// file writes the hash of the file at the real path.
func (w *linkWalk) file(name, path string) error {
	ff := folderFiles{ctx: w.ctx, files: w.files, dir: filepath.Dir(path)}
	h, err := ff.hash(filepath.Base(path))
	switch {
	case errors.Is(err, errTooLarge):
		return err
	case err != nil:
		w.line("unread", name, path)
	default:
		w.line("file", name, h)
	}
	return w.ctx.Err()
}

// line writes one line. Its first word sets it apart from a line of the
// folder's own files, which begins with a hash.
func (w *linkWalk) line(what, name, value string) {
	fmt.Fprintf(&w.lines, "%s %q %q\n", what, name, value)
}

// resolve is the real path of an absolute path, every link on the way
// followed, and the entry there.
func resolve(ctx context.Context, files c.Files, path string) (string, c.Entry, error) {
	at, rest := rootOf(path, path), namesOf(path)
	entry := c.Entry{Path: at, Dir: true}
	for links := 0; len(rest) > 0; {
		part := rest[0]
		rest = rest[1:]
		if part == ".." {
			at = filepath.Dir(at)
			entry = c.Entry{Path: at, Dir: true}
			continue
		}
		e, err := files.Stat(ctx, filepath.Join(at, part))
		if err != nil {
			return "", c.Entry{}, err
		}
		if !e.Link {
			at, entry = filepath.Join(at, part), e
			continue
		}
		if links++; links > maxLinks || e.Target == "" {
			return "", c.Entry{}, errLinks
		}
		// The target's names go before the rest: a .. leaves the folder
		// reached by then, which may itself be behind a link.
		names := namesOf(e.Target)
		if from := rootOf(at, e.Target); from != "" {
			at = from
		}
		entry, rest = c.Entry{Path: at, Dir: true}, append(names, rest...)
	}
	return at, entry, nil
}

// rootOf is the root a link's target starts from, for a link in the folder
// dir: its volume's, or dir's when it names none; "" for a target that starts
// from dir itself.
func rootOf(dir, target string) string {
	volume := filepath.VolumeName(target)
	if volume == "" {
		if !strings.HasPrefix(filepath.ToSlash(target), "/") {
			return ""
		}
		volume = filepath.VolumeName(dir)
	}
	return volume + string(filepath.Separator)
}

// namesOf are the names of a path below its root, those that name nothing
// (. and an empty one) left out.
func namesOf(path string) []string {
	names := strings.Split(filepath.ToSlash(path[len(filepath.VolumeName(path)):]), "/")
	return slices.DeleteFunc(names, func(n string) bool { return n == "" || n == "." })
}
