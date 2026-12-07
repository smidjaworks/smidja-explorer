package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// A picture dragged from a web browser onto a folder (board 136). The
// browser gives its bytes as a file without a path, its address, or the
// HTML with an <img>; the first that holds a picture is taken. An address
// alone is fetched only while the setting allows it, and every fetch goes
// in the sent list (ADR 0016: a download the owner asked for, which tells
// the site nothing of the library). The picture is written to a scratch
// file of the app's own, then copied into the folder by the transfer, so
// it has the transfer's clash question, its line in the Queue and its
// step of undo, and the copy goes through the audited Files gateway (ADR
// 0050); the scratch file is removed when the transfer ends.

// WebPicture is what a browser's drag of a picture carries; any part may
// be empty.
type WebPicture struct {
	Name string
	Data []byte
	URL  string
	HTML string // the system's "HTML Format", its header included
}

// MaxWebPicture is the most bytes a picture from a browser may have.
const MaxWebPicture = 256 << 20

// webFetchWait is how long a fetch of a picture may take.
const webFetchWait = 60 * time.Second

// webRefusal is a picture from a browser not saved: the reason the page
// words, and its values.
type webRefusal struct {
	reason string
	values map[string]string
}

func (r *webRefusal) Error() string { return "a picture from a browser: " + r.reason }

func refuseWeb(reason string, values map[string]string) error {
	return &webRefusal{reason: reason, values: values}
}

// DroppedWeb saves a picture dragged from a browser into the folder it
// was dropped on, by a copy of the transfer: the transfer's ID. A refusal
// is told to the page (api.EvWebPicture) as well as returned.
func (k *Core) DroppedWeb(ctx context.Context, p WebPicture, at DropTarget) (int64, error) {
	ctx = c.Acting(ctx, c.ByDrop, "")
	id, err := k.droppedWeb(ctx, p, at)
	var refused *webRefusal
	if errors.As(err, &refused) && k.emit != nil {
		values := refused.values
		if values == nil {
			values = map[string]string{}
		}
		k.emit(api.EvWebPicture, api.WebPictureDrop{Reason: refused.reason, Values: values})
	}
	return id, err
}

func (k *Core) droppedWeb(ctx context.Context, p WebPicture, at DropTarget) (int64, error) {
	dest, err := k.dropDest(ctx, at)
	if err != nil {
		return 0, err
	}
	data, from, err := k.webBytes(ctx, p)
	if err != nil {
		return 0, err
	}
	ext := pictureType(data)
	check := func(name string) bool { return k.Plat.CheckName(name).Problem == "" }
	name := webFileName(p.Name, from, ext, time.Now(), check)
	scratch, err := k.newWebScratch(data)
	if err != nil {
		log.Printf("a picture from a browser: the scratch file: %v", err)
		return 0, refuseWeb(api.ReasonWebNotSaved, nil)
	}
	log.Printf("drop: a picture from a browser into %s", dest)
	return k.Transfers.Start(transfer.Request{
		Op: transfer.Copy, Sources: []string{scratch}, To: []string{filepath.Join(dest, name)},
		Dest: dest, Kind: transfer.KindWeb, Actor: actorOf(ctx),
	}), nil
}

// webBytes is the picture a drag carries, and the address it came from
// ("" for bytes the browser gave): its own bytes, else an address of
// data, else one fetched, the dragged address before those of the HTML.
func (k *Core) webBytes(ctx context.Context, p WebPicture) ([]byte, string, error) {
	if pictureType(p.Data) != "" {
		return p.Data, p.URL, nil
	}
	if len(p.Data) > MaxWebPicture {
		return nil, "", refuseWeb(api.ReasonWebTooLarge, nil)
	}
	addresses := append([]string{p.URL}, htmlAddresses(p.HTML)...)
	var fetch []string
	for _, a := range addresses {
		if b := fromDataAddress(a); pictureType(b) != "" {
			return b, "", nil
		}
		if nameOfAddress(a) != "" || strings.HasPrefix(a, "http") {
			fetch = append(fetch, a)
		}
	}
	if len(fetch) == 0 {
		return nil, "", refuseWeb(api.ReasonWebNoPicture, nil)
	}
	return k.fetchFirst(ctx, fetch)
}

// fetchFirst fetches the addresses in turn, while the setting allows it,
// up to the first that gives a picture.
func (k *Core) fetchFirst(ctx context.Context, addresses []string) ([]byte, string, error) {
	on, err := readSettingOr(ctx, k.Lib, keyFetchDropped, true)
	if err != nil || !on || k.WebClient == nil {
		return nil, "", refuseWeb(api.ReasonWebFetchOff, nil)
	}
	last := refuseWeb(api.ReasonWebNoPicture, nil)
	for _, a := range addresses {
		b, err := k.fetchPicture(ctx, a)
		if err == nil {
			return b, a, nil
		}
		last = err
	}
	return nil, "", last
}

// fetchPicture fetches one address and records it in the sent list, with
// what it gave.
func (k *Core) fetchPicture(ctx context.Context, address string) ([]byte, error) {
	host := requestHost(address)
	b, got, err := k.download(ctx, address)
	noteSent(ctx, k.Lib, api.SentRequest{AtMs: time.Now().UnixMilli(), What: api.SentWebPicture, Host: host, Got: got})
	if err != nil {
		log.Printf("a picture from a browser: fetching from %s: %v", host, err)
		var refused *webRefusal
		if errors.As(err, &refused) {
			return nil, err
		}
		return nil, refuseWeb(api.ReasonWebFetchFailed, map[string]string{"host": host})
	}
	return b, nil
}

// The codes the sent list records for a fetch that gave no picture.
const (
	webGotFailed     = "web_fetch_failed"
	webGotNotPicture = "web_no_picture"
	webGotTooLarge   = "web_too_large"
)

// download reads a picture from an address: its bytes, and what the sent
// list says it got (the picture's type, or a failure's code).
func (k *Core) download(ctx context.Context, address string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, webFetchWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, webGotFailed, err
	}
	req.Header.Set("Accept", "image/*")
	resp, err := k.WebClient.Do(req)
	if err != nil {
		return nil, webGotFailed, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, webGotFailed, fmt.Errorf("status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxWebPicture+1))
	switch {
	case err != nil:
		return nil, webGotFailed, err
	case len(b) > MaxWebPicture:
		return nil, webGotTooLarge, refuseWeb(api.ReasonWebTooLarge, nil)
	case pictureType(b) == "":
		return nil, webGotNotPicture, refuseWeb(api.ReasonWebNoPicture, nil)
	}
	return b, strings.TrimPrefix(pictureType(b), "."), nil
}

// actorOf is the actor ctx names, empty when it names none.
func actorOf(ctx context.Context) c.Actor {
	a, _ := c.ActorOf(ctx)
	return a
}
