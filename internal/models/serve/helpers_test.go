package serve

import (
	"os"
	"testing"

	"reflib/internal/models/modeltest"
)

// TestMain lets the test binary stand in for llama-server (modeltest.LlamaExe).
func TestMain(m *testing.M) {
	if modeltest.LlamaMain() {
		return
	}
	os.Exit(m.Run())
}
