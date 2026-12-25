package extensions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/extensions"
	"reflib/internal/extensions/pack"
	"reflib/internal/extensions/runtime"
	"reflib/internal/platform/program"

	c "reflib/internal/contracts"
)

// maxFolderFile is the most bytes one file of an extension's folder is read
// with: what a package may hold unpacked.
var maxFolderFile = pack.DefaultLimits.MaxUnpacked

// errTooLarge is a file of an extension's folder past maxFolderFile.
var errTooLarge = errors.New("the file is too large")

// folderFiles are the files of an extension's folder, read through the
// owner's files (contracts.Files): extensions.Files for the checks.
type folderFiles struct {
	ctx   context.Context
	files c.Files
	dir   string
}

// ReadFile reads name, a path with /, below the folder.
func (f folderFiles) ReadFile(name string) ([]byte, error) {
	var data []byte
	err := f.read(name, func(r io.Reader) error {
		var err error
		data, err = io.ReadAll(r)
		return err
	})
	return data, err
}

// Present is nil when name is a file that can be opened, without reading
// it: for the checks that only ask whether it is there.
func (f folderFiles) Present(name string) error {
	return f.read(name, func(io.Reader) error { return nil })
}

// hash is the SHA-256 of name below the folder, in hex, the file streamed
// through it and never held whole.
func (f folderFiles) hash(name string) (string, error) {
	h := sha256.New()
	err := f.read(name, func(r io.Reader) error {
		_, err := io.Copy(h, r)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

// read opens name, a path with /, below the folder, and gives use its
// bytes up to maxFolderFile; a file past it is errTooLarge.
func (f folderFiles) read(name string, use func(io.Reader) error) error {
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return fs.ErrNotExist
	}
	r, err := f.files.Open(f.ctx, filepath.Join(f.dir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	lr := &io.LimitedReader{R: r, N: maxFolderFile + 1}
	if err := use(lr); err != nil {
		return err
	}
	if lr.N == 0 {
		return errTooLarge
	}
	return nil
}

// read is an extension's folder as the app takes it: the manifest's bytes
// and its SHA-256, the manifest checked, and the program's SHA-256.
type read struct {
	raw     []byte
	sha     string
	checked extensions.Checked
	program string
}

// readFolder reads and checks the manifest in dir, and hashes its program.
func readFolder(ctx context.Context, files c.Files, dir string) (read, error) {
	ff := folderFiles{ctx: ctx, files: files, dir: dir}
	raw, err := extensions.ReadManifest(ff)
	if err != nil {
		return read{}, err
	}
	out := read{raw: raw, sha: sum(raw), checked: extensions.CheckManifest(raw, ff)}
	if out.checked.Refused() {
		return out, nil
	}
	out.program, err = programSum(ctx, files, dir, out.checked.Manifest.Run)
	return out, err
}

// sum is data's SHA-256 in hex.
func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// programSum is the SHA-256 of what a tool runs: exe's program for this
// system; for node and python every file of the folder, each path and hash
// in order, hashed again, with what its links lead to; for command its program and the files its
// arguments name, those in the folder (commandSum); "" for docker, whose
// image the manifest names, and for none.
func programSum(ctx context.Context, files c.Files, dir string, run *extensions.Run) (string, error) {
	if run == nil {
		return "", nil
	}
	ff := folderFiles{ctx: ctx, files: files, dir: dir}
	switch run.Runtime {
	case runtime.Exe:
		if run.Entry == nil {
			return "", nil
		}
		entry := run.Entry.For(program.Target())
		if entry == "" {
			return "", nil
		}
		return ff.hash(entry)
	case runtime.Node, runtime.Python:
		return folderSum(ctx, files, dir)
	case runtime.Command:
		return commandSum(ctx, files, dir, run)
	}
	return "", nil
}

// commandSum hashes the files of the folder a command runs: its program
// when it is a path, and each argument that is a file's, whole or after its
// "=" (--config=tool.json). "" when none lies in the folder: a program on
// PATH is not the extension's.
func commandSum(ctx context.Context, files c.Files, dir string, run *extensions.Run) (string, error) {
	var named []string
	if strings.ContainsAny(run.Command, `/\`) { // as the runtime finds it: a name alone is looked up on PATH
		named = append(named, run.Command)
	}
	for _, arg := range run.Args {
		named = append(named, arg)
		if _, value, ok := strings.Cut(arg, "="); ok {
			named = append(named, value)
		}
	}
	var inside []string
	for _, name := range named {
		if rel, ok := fileInside(ctx, files, dir, name); ok && !slices.Contains(inside, rel) {
			inside = append(inside, rel)
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err // given up: a file not found says nothing
	}
	if len(inside) == 0 {
		return "", nil
	}
	return listSum(folderFiles{ctx: ctx, files: files, dir: dir}, inside)
}

// fileInside is the path with / below dir of the file name says, a path
// taken from dir; false when it is none, or outside.
func fileInside(ctx context.Context, files c.Files, dir, name string) (string, bool) {
	path := filepath.FromSlash(name)
	if filepath.IsAbs(path) {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return "", false
		}
		path = rel
	}
	if !filepath.IsLocal(path) {
		return "", false
	}
	e, err := files.Stat(ctx, filepath.Join(dir, path))
	if err == nil && e.Link {
		_, e, err = resolve(ctx, files, e.Path) // a link to a file runs that file
	}
	if err != nil || e.Dir {
		return "", false
	}
	return filepath.ToSlash(filepath.Clean(path)), true
}

// folderSum hashes every file below dir: each relative path with / and
// its SHA-256, one line each in order of path, hashed again. Each file is
// streamed through the hash, never held whole. The links below dir, and what
// they lead to, follow as lines of their own (linkLines); a folder without
// links has none of these.
func folderSum(ctx context.Context, files c.Files, dir string) (string, error) {
	var paths []string
	var folders, links []c.Entry
	err := files.Walk(ctx, dir, func(e c.Entry) error {
		switch {
		case e.Link:
			links = append(links, e)
		case e.Dir:
			folders = append(folders, e)
		default:
			paths = append(paths, e.Path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(paths)
	names := make([]string, 0, len(paths))
	for _, p := range paths {
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return "", err
		}
		names = append(names, filepath.ToSlash(rel))
	}
	lines, err := listLines(folderFiles{ctx: ctx, files: files, dir: dir}, names)
	if err != nil {
		return "", err
	}
	if len(links) > 0 {
		linked, err := linkLines(ctx, files, dir, folders, links)
		if err != nil {
			return "", err
		}
		lines += linked
	}
	return sum([]byte(lines)), nil
}

// listSum hashes the files names of the folder, each hash and path a line,
// hashed again.
func listSum(ff folderFiles, names []string) (string, error) {
	lines, err := listLines(ff, names)
	if err != nil {
		return "", err
	}
	return sum([]byte(lines)), nil
}

// listLines are the files names of the folder, each hash and path a line.
func listLines(ff folderFiles, names []string) (string, error) {
	var lines strings.Builder
	for _, name := range names {
		h, err := ff.hash(name)
		if err != nil {
			return "", err
		}
		lines.WriteString(h + "  " + name + "\n")
	}
	return lines.String(), nil
}

// resolved is m with every text in its languages: a %key% looked up in the
// locales, as a tool added by address serves them.
func resolved(m extensions.Manifest, locales extensions.Locales) extensions.Manifest {
	text := func(l extensions.Localised) extensions.Localised {
		return extensions.Localised{Text: extensions.Resolve(l, locales)}
	}
	m.Name, m.About = text(m.Name), text(m.About)
	m.Commands = slices.Clone(m.Commands)
	for i := range m.Commands {
		m.Commands[i].Label = text(m.Commands[i].Label)
	}
	m.Places = slices.Clone(m.Places)
	for i := range m.Places {
		m.Places[i].Title = text(m.Places[i].Title)
	}
	return m
}

// warnings are the codes of the findings that only warn.
func warnings(findings []extensions.Finding) []string {
	out := []string{}
	for _, f := range findings {
		if !f.Warning {
			continue
		}
		code := f.Code
		if f.Detail != "" {
			code += ":" + f.Detail
		}
		out = append(out, code)
	}
	return out
}
