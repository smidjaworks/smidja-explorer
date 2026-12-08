package contracts_test

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestReadCaptionReadsAPayloadOrNothing(t *testing.T) {
	cp, ok := c.ReadCaption([]byte(`{"text":"a knight","fields":{"pose":"standing"},"prompt":2}`))
	if !ok || cp.Text != "a knight" || cp.Fields["pose"] != "standing" || cp.Prompt != 2 {
		t.Errorf("ReadCaption = %+v, %v", cp, ok)
	}
	if cp, ok := c.ReadCaption([]byte(`{"text":`)); ok || cp.Text != "" || cp.Fields != nil {
		t.Errorf("a payload that does not read = %+v, %v; want the empty caption, false", cp, ok)
	}
}
