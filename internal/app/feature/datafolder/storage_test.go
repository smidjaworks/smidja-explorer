package datafolder

import (
	"testing"

	"reflib/internal/api"
)

func TestAnOlderMeasurementDoesNotOverwriteANewerOne(t *testing.T) {
	t.Parallel()
	var m storageMeter
	old := m.start(api.Storage{MeasuredMs: 1, Measuring: true})
	m.start(api.Storage{MeasuredMs: 2, Measuring: true})
	m.finish(old, &slowPart{duplicates: &api.StorageDuplicates{Ready: true}})
	if got, _ := m.get(); got.MeasuredMs != 2 || !got.Measuring || got.Duplicates.Ready {
		t.Errorf("the newer measurement changed: %+v", got)
	}
}
