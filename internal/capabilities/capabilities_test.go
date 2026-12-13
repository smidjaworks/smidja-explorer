package capabilities

import (
	"strings"
	"testing"
)

// The embedded file loads, and holds what the owner decided (ADR 0028):
// smidja gets more than MCP, but not everything.
func TestTheFileHoldsTheDecision(t *testing.T) {
	mcp, smidja := For(MCP), For(CLI)
	if len(mcp) == 0 || len(smidja) == 0 {
		t.Fatalf("mcp %d, smidja %d", len(mcp), len(smidja))
	}
	if len(For(CLI)) == len(All()) {
		t.Error("smidja may use every capability; it gets the important ones only")
	}
	for _, name := range []string{"library.restore", "status", "files.list", "extensions.list", "extensions.on", "extensions.off", "extension.check", "extension.pack", "extension.keygen"} {
		if c := byName(t, name); c.Surfaces[MCP] != "" || c.Surfaces[CLI] == "" {
			t.Errorf("%s: %v; smidja's, not MCP's", name, c.Surfaces)
		}
	}
	for _, name := range []string{"file.thumbnail", "suggestions.answer", "description.request"} {
		if c := byName(t, name); c.Surfaces[CLI] != "" {
			t.Errorf("%s is MCP's only", name)
		}
	}
}

func byName(t *testing.T, name string) Capability {
	t.Helper()
	for _, c := range All() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no capability %s", name)
	return Capability{}
}

// Named and Allows find a capability by a surface's own name only.
func TestNamedBySurface(t *testing.T) {
	c, ok := Named(CLI, "tag add")
	if !ok || c.Name != "tags.add" || !c.Writes() {
		t.Fatalf("smidja tag add: %+v %v", c, ok)
	}
	if Allows(CLI, "add_tags") || Allows(MCP, "tag add") || Allows(CLI, "get_thumbnail") || Allows(MCP, "restore") {
		t.Error("a surface uses another's name, or one not given it")
	}
}

// A bad file is refused, saying why.
func TestABadFileIsRefused(t *testing.T) {
	ok := `{"name":"a.b","access":"read","about":"x","surfaces":{"cli":"a"}}`
	cases := map[string]string{
		"not json":        `{`,
		"version":         `{"version":2,"capabilities":[` + ok + `]}`,
		"empty":           `{"version":1,"capabilities":[]}`,
		"twice":           `{"version":1,"capabilities":[` + ok + `,` + ok + `]}`,
		"name":            `{"version":1,"capabilities":[{"name":"A b","access":"read","about":"x","surfaces":{"cli":"a"}}]}`,
		"access":          `{"version":1,"capabilities":[{"name":"a","access":"delete","about":"x","surfaces":{"cli":"a"}}]}`,
		"about":           `{"version":1,"capabilities":[{"name":"a","access":"read","surfaces":{"cli":"a"}}]}`,
		"no surface":      `{"version":1,"capabilities":[{"name":"a","access":"read","about":"x"}]}`,
		"surface":         `{"version":1,"capabilities":[{"name":"a","access":"read","about":"x","surfaces":{"web":"a"}}]}`,
		"empty name":      `{"version":1,"capabilities":[{"name":"a","access":"read","about":"x","surfaces":{"cli":""}}]}`,
		"name used twice": `{"version":1,"capabilities":[` + ok + `,{"name":"c","access":"read","about":"x","surfaces":{"cli":"a"}}]}`,
	}
	for what, text := range cases {
		if _, err := Parse([]byte(text)); err == nil {
			t.Errorf("%s: accepted", what)
		}
	}
	if caps, err := Parse([]byte(`{"version":1,"capabilities":[` + ok + `]}`)); err != nil || len(caps) != 1 {
		t.Fatalf("a good file: %v %v", caps, err)
	}
}

// Every capability's about is one line.
func TestAboutIsOneLine(t *testing.T) {
	for _, c := range All() {
		if strings.ContainsAny(c.About, "\n\r") || !strings.HasSuffix(c.About, ".") {
			t.Errorf("%s: %q", c.Name, c.About)
		}
	}
}

// The bridge of an extension's canvas gets nine operations, under its own
// names (ADR 0072, profile §8): no listing of folders, no restore, no
// switch of the extensions, no suggestion answered.
func TestTheBridgeGetsNine(t *testing.T) {
	want := []string{"search", "file.detail", "file.thumbnail", "tags.list", "similar", "tags.add", "tags.remove", "file.preview", "sources.claim"}
	got := For(Extension)
	if len(got) != len(want) {
		t.Fatalf("the bridge may use %d operations, not %d", len(got), len(want))
	}
	for i, c := range got {
		if c.Surfaces[Extension] != want[i] {
			t.Errorf("operation %d is %q, not %q", i, c.Surfaces[Extension], want[i])
		}
	}
	for _, name := range []string{"files.list", "library.restore", "extensions.on", "suggestions.answer", "status"} {
		if c := byName(t, name); c.Surfaces[Extension] != "" {
			t.Errorf("%s is not the bridge's", name)
		}
	}
}
