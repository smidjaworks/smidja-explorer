package windows

import (
	"strings"
	"testing"
)

// The real card and driver, as the runtime pack's offer reads them: only
// that what NVML gives is there and well formed.
func TestTheCardAndItsDriverAreRead(t *testing.T) {
	info, err := New().GPUInfo()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the card: %+v", info)
	if !info.NVIDIA {
		t.Skip("no NVIDIA card on this machine")
	}
	if !strings.Contains(info.Driver, ".") || info.Name == "" || info.ComputeMajor < 3 {
		t.Errorf("read %+v", info)
	}
}
