package canvas

import (
	"testing"

	"reflib/internal/capabilities"
	"reflib/internal/extensions"
)

// The bridge offers exactly the operations capabilities.json gives the
// surface extension, each under a permission of the profile's table.
func TestOpsAreTheCapabilities(t *testing.T) {
	given := capabilities.For(capabilities.Extension)
	if len(given) != len(Ops()) {
		t.Fatalf("capabilities.json gives the bridge %d operations, the bridge offers %d", len(given), len(Ops()))
	}
	for _, c := range given {
		name := c.Surfaces[capabilities.Extension]
		op, ok := OpOf(name)
		if !ok {
			t.Errorf("%s is given and not offered", name)
			continue
		}
		if _, known := extensions.PermissionOf(op.Permission); !known {
			t.Errorf("%s needs %s, which the profile lacks", name, op.Permission)
		}
		if c.Writes() != (op.Kind == Write) {
			t.Errorf("%s: writes %v in capabilities.json, kind %d here", name, c.Writes(), op.Kind)
		}
	}
}

// Each operation needs the permission of the same part; the reads
// library.read (explorer.md §8).
func TestOpPermissions(t *testing.T) {
	want := map[string]string{
		"file.thumbnail": "file.thumbnail", "file.preview": "file.preview", "file.detail": "library.read",
		"search": "library.read", "similar": "library.read", "tags.list": "library.read",
		"tags.add": "tags.add", "tags.remove": "tags.remove", "sources.claim": "sources.claim",
	}
	for name, perm := range want {
		if op, ok := OpOf(name); !ok || op.Permission != perm {
			t.Errorf("%s: %+v %v, want %s", name, op, ok, perm)
		}
	}
}

// Nothing else is an operation of the bridge: no command of smidja's, no
// tool of an assistant's, no path.
func TestNoOtherOp(t *testing.T) {
	for _, name := range []string{"", "ls", "find", "restore", "files.list", "file.bytes", "file.path", "file.info", "get_file", "extensions.on", "tags.suggest", "suggestions.answer", "SEARCH", " search"} {
		if op, ok := OpOf(name); ok {
			t.Errorf("%q is offered: %+v", name, op)
		}
	}
}
