package base

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// keySent is the setting the sent list is kept in.
const keySent = "updates.sent"

// SentList is Privacy › Sent's list of the requests the app made to the
// internet for no file of the library (board 131): the updates' checks,
// downloads and signatures, the models' catalogue, every file of a
// model, every picture fetched from an address a browser dragged in
// (board 136) and every request to a market source (ADR 0076). One list for the core, kept in the library's settings, newest
// first; nil records nothing and lists none.
type SentList struct {
	store c.SettingsStore
	now   func() time.Time
	mu    sync.Mutex // two writers never lose an entry
}

// NewSentList keeps the list in store; now is time.Now when nil.
func NewSentList(store c.SettingsStore, now func() time.Time) *SentList {
	if now == nil {
		now = time.Now
	}
	return &SentList{store: store, now: now}
}

// Record adds a request to the list, those older than api.SentDays and past
// api.SentRequestsMost dropped: what it was, the address asked, the address the answer came from ("" or
// the same when not redirected), and what it got.
func (l *SentList) Record(what, asked, answered, got string) {
	l.RecordFrom(what, "", asked, answered, got)
}

// RecordFrom adds a request to a market source to the list (ADR 0076),
// naming the source, as Record does.
func (l *SentList) RecordFrom(what, source, asked, answered, got string) {
	if l == nil || l.store == nil {
		return
	}
	ctx := context.Background()
	host := RequestHost(asked)
	now := l.now()
	r := api.SentRequest{AtMs: now.UnixMilli(), What: what, Host: host, Got: got, Source: source}
	if via := RequestHost(answered); answered != "" && !strings.EqualFold(via, host) {
		r.Via = via
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	list, err := setting.Read[[]api.SentRequest](ctx, l.store, keySent)
	if err != nil { // writing now would drop the requests listed before
		logger.Error("the sent list", "err", err)
		return
	}
	list = append([]api.SentRequest{r}, since(list, now.AddDate(0, 0, -api.SentDays))...)
	list = conv.First(list, api.SentRequestsMost)
	if err := setting.Write(ctx, l.store, keySent, list); err != nil {
		logger.Error("the sent list", "err", err)
	}
}

// Since is the requests since a time, newest first.
func (l *SentList) Since(from time.Time) []api.SentRequest {
	if l == nil || l.store == nil {
		return []api.SentRequest{}
	}
	list, err := setting.Read[[]api.SentRequest](context.Background(), l.store, keySent)
	LogError("the sent list", err)
	return since(append([]api.SentRequest{}, list...), from)
}

// since is list without the requests before from.
func since(list []api.SentRequest, from time.Time) []api.SentRequest {
	return slices.DeleteFunc(list, func(r api.SentRequest) bool { return r.AtMs < from.UnixMilli() })
}

// RequestHost is the host of an address, as the sent list names it.
func RequestHost(address string) string {
	if u, err := url.Parse(address); err == nil && u.Host != "" {
		return u.Host
	}
	return address
}
