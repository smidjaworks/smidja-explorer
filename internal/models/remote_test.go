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
	if len(refused) != 2 || !strings.Contains(refused[0], "runtime pack") || !strings.Contains(refused[1], "runtime pack") {
		t.Fatalf("only the two runtimes are refused: %v", refused)
	}
	for _, e := range cat.Entries {
		if e.needsNewer || (!e.Supported() && !e.Served()) {
			t.Errorf("%s needs a newer version", e.ID)
		}
	}
}
