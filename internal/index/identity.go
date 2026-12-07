package index

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

// identityStores are the stores the identity matcher reads and writes:
// the files and folders, and the identities.
type identityStores interface {
	c.FileLookup
	c.IdentityStore
}

// Identity finds the row a new file had before it was moved or renamed
// outside the app (ADR 0043): a missing file with the same size and the
// same MD5. The MD5 comes with the file's first probe, so Match runs then.
type Identity struct {
	Store identityStores
}

// Matched is what Match did with a new file.
type Matched struct {
	Dir  c.DirID  // the folder the file is in
	Kept c.FileID // the missing row the file took; 0 when it took none
	// From and To are where the row taken was and where the file is now,
	// full; empty when it took none.
	From, To string
	// Choices are the missing files the tie rules could not tell apart;
	// the owner chooses among them. Empty unless the file was tied.
	Choices []c.FileID
}

// Match runs once for each new file, after its probe is stored. With one
// candidate the file takes its row; with several, the tie rules pick one
// or leave the choice to the owner. A file that was not new, or matches no
// missing file, keeps its own row.
func (m Identity) Match(ctx context.Context, id c.FileID) (Matched, error) {
	twins, err := m.Store.ClaimNew(ctx, id)
	if err != nil || len(twins) == 0 {
		return Matched{}, err
	}
	files, err := m.Store.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return Matched{}, err
	}
	found := files[0]
	left, err := m.narrow(ctx, found, twins)
	if err != nil {
		return Matched{}, err
	}
	out := Matched{Dir: found.Dir}
	if len(left) == 1 {
		out.Kept = left[0].ID
		if out.From, out.To, err = m.paths(ctx, left[0], found); err != nil {
			return Matched{}, err
		}
		return out, m.Store.AttachFile(ctx, id, out.Kept)
	}
	for _, f := range left {
		out.Choices = append(out.Choices, f.ID)
	}
	return out, m.Store.AddIdentityChoice(ctx, id, out.Choices)
}

// narrow applies the tie rules in order, each to what the one before left:
// the same file name, the same name of the parent folder, the one that went
// missing most recently (the latest MissingAt: the rows one marking found
// gone share it and stay tied; a zero time, missing since before the time
// was kept, is older than any known, and several zeros tie). A rule no
// candidate passes changes nothing; the first that leaves one ends it.
func (m Identity) narrow(ctx context.Context, found c.File, twins []c.File) ([]c.File, error) {
	folders, err := m.folderNames(ctx, append([]c.File{found}, twins...))
	if err != nil {
		return nil, err
	}
	rules := []func(left []c.File) func(c.File) bool{
		func([]c.File) func(c.File) bool {
			return func(f c.File) bool { return strings.EqualFold(f.Name, found.Name) }
		},
		func([]c.File) func(c.File) bool {
			return func(f c.File) bool { return strings.EqualFold(folders[f.Dir], folders[found.Dir]) }
		},
		func(left []c.File) func(c.File) bool {
			last := latestMissing(left)
			return func(f c.File) bool { return f.MissingAt.Equal(last) }
		},
	}
	left := twins
	for _, rule := range rules {
		if len(left) == 1 {
			break
		}
		left = keepIfAny(left, rule(left))
	}
	return left, nil
}

// paths are the full paths of two files, before either moves.
func (m Identity) paths(ctx context.Context, from, to c.File) (string, string, error) {
	a, err := m.Store.Dir(ctx, from.Dir)
	if err != nil {
		return "", "", err
	}
	b, err := m.Store.Dir(ctx, to.Dir)
	if err != nil {
		return "", "", err
	}
	return filepath.Join(a.Path, from.Name), filepath.Join(b.Path, to.Name), nil
}

// folderNames are the names of the folders the files are in, by ID.
func (m Identity) folderNames(ctx context.Context, files []c.File) (map[c.DirID]string, error) {
	names := map[c.DirID]string{}
	for _, f := range files {
		if _, ok := names[f.Dir]; ok {
			continue
		}
		d, err := m.Store.Dir(ctx, f.Dir)
		if err != nil {
			return nil, err
		}
		names[f.Dir] = d.Name
	}
	return names, nil
}

// keepIfAny keeps the files that pass, or all of them when none does.
func keepIfAny(files []c.File, pass func(c.File) bool) []c.File {
	var kept []c.File
	for _, f := range files {
		if pass(f) {
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		return files
	}
	return kept
}

// latestMissing is the latest time one of the files was marked missing;
// zero when none is known.
func latestMissing(files []c.File) (last time.Time) {
	for _, f := range files {
		if f.MissingAt.After(last) {
			last = f.MissingAt
		}
	}
	return last
}
