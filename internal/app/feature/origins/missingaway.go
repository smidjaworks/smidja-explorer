package origins

import (
	"context"
	"path/filepath"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Missing files that are only away (board 170): a drive not connected, or
// a library folder that is not there, makes its files look deleted. They
// are told apart by their folder, and never removed.

// away tells why folders cannot be reached, each looked at once.
type away struct {
	k     *Origins
	roots []c.Dir
	known map[string]string
}

// newAway reads the library folders the checks look in.
func (k *Origins) newAway(ctx context.Context) (*away, error) {
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	return &away{k: k, roots: roots, known: map[string]string{}}, nil
}

// of is why the folder dir cannot be reached: api.MissingDrive,
// api.MissingFolder, or empty when it can.
func (a *away) of(ctx context.Context, dir string) string {
	key := c.PathKey(dir)
	if why, ok := a.known[key]; ok {
		return why
	}
	why := a.look(ctx, dir)
	a.known[key] = why
	return why
}

// look checks the drive of dir, then the library folder it is in.
func (a *away) look(ctx context.Context, dir string) string {
	if vol := filepath.VolumeName(dir); vol != "" {
		if _, err := a.k.Files.Stat(ctx, vol+string(filepath.Separator)); err != nil {
			return api.MissingDrive
		}
	}
	for _, r := range a.roots {
		if c.PathKey(r.Path) != c.PathKey(dir) && !c.Within(dir, r.Path) {
			continue
		}
		if _, err := a.k.Files.Stat(ctx, r.Path); err != nil {
			return api.MissingFolder
		}
	}
	return ""
}
