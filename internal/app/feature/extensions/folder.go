package extensions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/extensions"
	"reflib/internal/extensions/runtime"
	"reflib/internal/platform/program"

	c "reflib/internal/contracts"
)

// The names of an extension's manifest in its folder: the app's own first,
// then the one for every app.
var manifestNames = []string{"extension." + extensions.AppID + ".json", "extension.json"}

// maxFolderFile is the most bytes one file of an extension's folder is read
// with: the package's own limit.
const maxFolderFile = 256 << 20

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
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return nil, fs.ErrNotExist
	}
	r, err := f.files.Open(f.ctx, filepath.Join(f.dir, filepath.FromSlash(name)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, maxFolderFile+1))
	if err == nil && len(data) > maxFolderFile {
		err = errTooLarge
	}
	return data, err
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
	raw, err := manifestOf(ff)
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

// manifestOf is the bytes of the folder's manifest.
func manifestOf(ff folderFiles) ([]byte, error) {
	for _, name := range manifestNames {
		raw, err := ff.ReadFile(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return raw, err
		}
	}
	return nil, fmt.Errorf("no extension.json: %w", fs.ErrNotExist)
}

// sum is data's SHA-256 in hex.
func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// programSum is the SHA-256 of what a tool runs: exe's program for this
// system; for node and python every file of the folder, each path and hash
// in order, hashed again; "" for the other runtimes and for none.
func programSum(ctx context.Context, files c.Files, dir string, run *extensions.Run) (string, error) {
	if run == nil {
		return "", nil
	}
	ff := folderFiles{ctx: ctx, files: files, dir: dir}
	switch run.Runtime {
	case runtime.Exe:
		entry := entryHere(run.Entry)
		if entry == "" {
			return "", nil
		}
		data, err := ff.ReadFile(entry)
		return sum(data), err
	case runtime.Node, runtime.Python:
		return folderSum(ctx, files, dir)
	}
	return "", nil
}

// entryHere is run's entry on this system; "" when it names none.
func entryHere(e *extensions.Entry) string {
	if e == nil {
		return ""
	}
	if e.Path != "" {
		return e.Path
	}
	return e.ByPlatform[program.Target()]
}

// folderSum hashes every file below dir: each relative path with / and
// its SHA-256, one line each in order of path, hashed again.
func folderSum(ctx context.Context, files c.Files, dir string) (string, error) {
	var paths []string
	err := files.Walk(ctx, dir, func(e c.Entry) error {
		if !e.Dir && !e.Link {
			paths = append(paths, e.Path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(paths)
	ff := folderFiles{ctx: ctx, files: files, dir: dir}
	var lines strings.Builder
	for _, p := range paths {
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return "", err
		}
		data, err := ff.ReadFile(filepath.ToSlash(rel))
		if err != nil {
			return "", err
		}
		lines.WriteString(sum(data) + "  " + filepath.ToSlash(rel) + "\n")
	}
	return sum([]byte(lines.String())), nil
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
