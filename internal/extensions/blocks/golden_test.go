package blocks

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/extensions"
)

var update = flag.Bool("update", false, "write testdata/golden from the checked views")

// vocabulary is the fake library's tags.
var vocabulary = map[string]bool{"cat": true, "bamboo": true, "ink wash": true, "sleeping": true}

// testEnv is a library of refs below 1000, all inside the scope, with the
// vocabulary above, for place.
func testEnv(place string) Env {
	return Env{
		Place:   place,
		Library: func(refs []int64) map[int64]bool { return setOf(refs, func(r int64) bool { return r > 0 && r < 1000 }) },
		Scope:   func(refs []int64) map[int64]bool { return setOf(refs, func(r int64) bool { return r != 666 }) },
		Tags: func(names []string) map[string]bool {
			return setOf(names, func(n string) bool { return vocabulary[n] })
		},
	}
}

func setOf[K comparable](keys []K, ok func(K) bool) map[K]bool {
	out := map[K]bool{}
	for _, k := range keys {
		if ok(k) {
			out[k] = true
		}
	}
	return out
}

// useCaseEnv is testEnv for a use case's manifest: its first place's kind
// (a dialog without places), its components, inline html for an address.
func useCaseEnv(t *testing.T, manifest string) Env {
	t.Helper()
	var m struct {
		Places []struct {
			In string `json:"in"`
		} `json:"places"`
		Components []struct {
			ID string `json:"id"`
		} `json:"components"`
		Address string `json:"address"`
	}
	if b, err := os.ReadFile(manifest); err == nil {
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", manifest, err)
		}
	}
	env := testEnv(PlaceDialog)
	if len(m.Places) > 0 {
		env.Place = m.Places[0].In
	}
	for _, c := range m.Components {
		env.Components = append(env.Components, c.ID)
	}
	env.InlineHTML = m.Address != ""
	return env
}

// golden is what a golden file holds.
type golden struct {
	Place    string   `json:"place"`
	View     View     `json:"view"`
	Problems []string `json:"problems"`
}

func TestEveryUseCaseViewAgainstItsGolden(t *testing.T) {
	views, _ := filepath.Glob(filepath.Join("..", "testdata", "use-cases", "*.view.json"))
	views = append(views, filepath.Join("..", "testdata", "view-source.json"))
	if len(views) < 2 {
		t.Fatal("no use-case views in internal/extensions/testdata")
	}
	for _, path := range views {
		name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".json"), ".view")
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			env := useCaseEnv(t, strings.TrimSuffix(path, ".view.json")+".manifest.json")
			v, ps, err := Check(b, env)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			compareGolden(t, name, golden{Place: env.Place, View: v, Problems: lines(ps)})
		})
	}
}

// lines are the problems as the log writes them.
func lines(ps []extensions.Problem) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.String())
	}
	return out
}

// compareGolden writes or compares testdata/golden/<name>.json.
func compareGolden(t *testing.T, name string, g golden) {
	t.Helper()
	got, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	file := filepath.Join("testdata", "golden", name+".json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("%v (go test -update writes it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the checked view (go test -update writes it):\n%s", file, got)
	}
}
