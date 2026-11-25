package platform

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"reflib/internal/contracts"
)

// withPlaces is a platform whose places are a fixed list.
type withPlaces struct {
	contracts.Platform
	places []contracts.Place
}

// WithPlaces is p with its places replaced by these, so the tree lists them
// alone and the first is the start folder. Development and tests use it to
// keep the app on test folders (REFLIB_PLACES in docs/build.md).
func WithPlaces(p contracts.Platform, places []contracts.Place) contracts.Platform {
	return withPlaces{Platform: p, places: append([]contracts.Place(nil), places...)}
}

func (w withPlaces) Places() ([]contracts.Place, error) {
	return append([]contracts.Place(nil), w.places...), nil
}

// ErrNoPlaces is a list of places that names none, or one that is not a
// full path.
var ErrNoPlaces = errors.New("places: give one or more full folder paths")

// ParsePlaces reads a list of places written "Name=Path;Name=Path". An entry
// without a name is named after its folder. Each path must be full; whether
// it exists is not checked here.
func ParsePlaces(spec string) ([]contracts.Place, error) {
	var out []contracts.Place
	for _, entry := range strings.Split(spec, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		name, path, named := strings.Cut(entry, "=")
		if !named {
			name, path = "", entry
		}
		path = strings.TrimSpace(path)
		if !filepath.IsAbs(path) {
			return nil, fmt.Errorf("%w: %q", ErrNoPlaces, path)
		}
		path = contracts.CleanDirPath(path)
		if name = strings.TrimSpace(name); name == "" {
			name = filepath.Base(path)
		}
		out = append(out, contracts.Place{Kind: "known", Name: name, Path: path})
	}
	if len(out) == 0 {
		return nil, ErrNoPlaces
	}
	return out, nil
}
