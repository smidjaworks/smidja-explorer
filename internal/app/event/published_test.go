package event

import (
	"testing"
	"time"

	"reflib/internal/api"
)

// Each change sent carries the next revision; one held back by the
// throttle uses none, and a read carries the revision of the last sent.
func TestAPublishedStatesRevisionsIncrease(t *testing.T) {
	t.Parallel()
	var p Published[api.Exchange, *api.Exchange]
	var sent []api.Exchange
	p.Use(api.EvExchange, func(name string, data any) {
		if x, ok := data.(api.Exchange); ok && name == api.EvExchange {
			sent = append(sent, x)
		}
	}, time.Hour)
	p.Change(true, func(x *api.Exchange) { x.Done = 1 })
	p.Change(false, func(x *api.Exchange) { x.Done = 2 }) // held back
	p.Change(true, func(x *api.Exchange) { x.Done = 3 })
	if len(sent) != 2 || sent[0].Rev.Rev != 1 || sent[1].Rev.Rev != 2 || sent[1].Done != 3 {
		t.Fatalf("sent %+v", sent)
	}
	if now := p.Snapshot(); now.Rev.Rev != 2 || now.Done != 3 {
		t.Errorf("read %+v", now)
	}
}
