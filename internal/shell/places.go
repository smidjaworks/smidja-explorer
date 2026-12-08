package shell

import (
	"fmt"
	"os"
	"strings"

	"reflib/internal/contracts"
	"reflib/internal/platform"
)

// placesFromEnv gives plat the places REFLIB_PLACES names, so a run for
// development or a test lists only test folders and starts in the first
// (docs/build.md). It also returns what to log; empty when the variable is
// not set. A variable that is set but names no folder stops the start: the
// app must not fall back to the owner's folders.
func placesFromEnv(plat contracts.Platform) (contracts.Platform, string, error) {
	spec := os.Getenv("REFLIB_PLACES")
	if spec == "" {
		return plat, "", nil
	}
	places, err := platform.ParsePlaces(spec)
	if err != nil {
		return nil, "", fmt.Errorf("REFLIB_PLACES: %w", err)
	}
	names := make([]string, len(places))
	for i, p := range places {
		names[i] = p.Name + "=" + p.Path
	}
	return platform.WithPlaces(plat, places), strings.Join(names, "; "), nil
}
