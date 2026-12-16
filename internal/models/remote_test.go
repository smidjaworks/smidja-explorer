package models

import (
	"strings"
	"testing"
)

func TestTheBuiltInModelsPassTheFetchedRules(t *testing.T) {
	t.Parallel()
	cat, refused, err := ParseFetched(builtIn)
	if err != nil {
		t.Fatal(err)
	}
	if len(refused) != 3 {
		t.Fatalf("only the three runtimes are refused: %v", refused)
	}
	for _, why := range refused {
		if !strings.Contains(why, "runtime pack") {
			t.Errorf("refused: %s", why)
		}
	}
	for _, e := range cat.Entries {
		if e.needsNewer || (!e.Supported() && !e.Served()) {
			t.Errorf("%s needs a newer version", e.ID)
		}
	}
}
