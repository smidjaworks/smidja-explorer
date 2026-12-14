package job

import (
	"os"
	"testing"
)

// The tests of this package take the shared helpers of internal/testkit:
// depguard (app-job) keeps them from importing apptest (ADR 0069 §3).

func TestMain(m *testing.M) {
	LineSettle = SettleTimes{} // the settling's own tests set it on their board
	os.Exit(m.Run())
}
