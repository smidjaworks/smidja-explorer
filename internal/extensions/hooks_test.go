package extensions

import "testing"

func TestEventsHaveAPermission(t *testing.T) {
	for _, ev := range Events() {
		if _, ok := EventPermission(ev); !ok {
			t.Errorf("%s: no permission", ev)
		}
	}
	if len(Events()) != len(eventPermission) {
		t.Errorf("Events() has %d, the permissions %d", len(Events()), len(eventPermission))
	}
	if p, _ := EventPermission(EventFilesMoved); p != PermEventsFiles {
		t.Errorf("files.moved: %q", p)
	}
	if p, _ := EventPermission(EventVocabularyChanged); p != PermEventsTags {
		t.Errorf("vocabulary.changed: %q", p)
	}
	if _, ok := EventPermission("files.unknown"); ok {
		t.Error("an unknown event has a permission")
	}
}
