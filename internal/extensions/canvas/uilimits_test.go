package canvas

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/testkit"
)

const bridgeTS = "../../../frontend/src/ui/blocks/bridge.ts"

// The UI's bridge holds a component to the limits Go holds it to, and
// offers the operations Go answers.
func TestTheUIsBridgeHasGosLimits(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(bridgeTS)
	if err != nil {
		t.Fatal(err)
	}
	source := string(b)
	for name, want := range map[string]int64{
		"MAX_IN_FLIGHT": MaxInFlight,
		"MAX_NAME":      MaxName,
		"MAX_PAYLOAD":   MaxPayload,
		"MAX_ARGS":      MaxArgs,
	} {
		if got := testkit.TSConst(t, source, name); got != want {
			t.Errorf("bridge.ts %s is %d, Go's is %d", name, got, want)
		}
	}
	_, list, _ := strings.Cut(source, "export const OPS = [")
	list, _, _ = strings.Cut(list, "]")
	if n := strings.Count(list, `"`) / 2; n != len(Ops()) {
		t.Errorf("bridge.ts offers %d operations, Go %d", n, len(Ops()))
	}
	for _, op := range Ops() {
		if !strings.Contains(list, strconv.Quote(op.Name)) {
			t.Errorf("bridge.ts does not offer %s", op.Name)
		}
	}
}
