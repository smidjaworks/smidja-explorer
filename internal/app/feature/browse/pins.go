package browse

import (
	"context"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/setting"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The pins of the sidebar (ADR 0041, board 34): folders and files the owner
// keeps at hand. The store keeps them; this side says whether each target
// can be reached, and sends pins.changed after every change, and after a
// rename or a move in the app that changed a pin's path.

// keyPinsUsed says a pin was ever made: until then the sidebar shows where
// pins go.
const keyPinsUsed = "pinsUsed"

// The icons a new pin takes: a folder's, and a file's.
const (
	iconFolder = "folder"
	iconImage  = "image"
)

// pinIcons are the icons a pin may take, as the design system offers them.
var pinIcons = []string{
	iconFolder, "star", "heart", "bookmark", "pin", iconImage, "images", "palette", "brush", "pencil", "user", "users",
	"camera", "film", "book", "flag", "tag", "box", "home", "download", "cloud", "sparkle", "eye", "layers",
}

// pinTints are the colours a pin's icon may take; the first is the default.
var pinTints = []string{api.TintInk, api.TintCool, api.TintWarm}

// pinEvents sends pins.changed. last is the pins' paths when it was last
// sent for a move, so a move that changed none sends nothing.
type pinEvents struct {
	emit event.Emit
	revs event.Sequence

	mu   sync.Mutex
	last []string
}

// send says the pins changed.
func (e *pinEvents) send() {
	e.revs.Send(e.emit, api.EvPinsChanged, func(rev api.Rev) (any, bool) { return rev, true })
}

// moved sends pins.changed when the paths of the pins are not those last
// seen: a rename or a move in the app took a pinned folder or file along.
func (e *pinEvents) moved(paths []string) {
	e.mu.Lock()
	same := slices.Equal(paths, e.last)
	e.last = paths
	e.mu.Unlock()
	if !same {
		e.send()
	}
}

// PinService is api.PinAPI. Every exported method is callable from the UI.
type PinService struct{ core *Browser }

var _ api.PinAPI = (*PinService)(nil)

func NewPinService(core *Browser) *PinService { return &PinService{core: core} }

func (s *PinService) Pins(ctx context.Context) (api.PinList, error) {
	ctx = s.core.Browsing(ctx)
	pins, err := s.core.Lib.Pins(ctx)
	if err != nil {
		return api.PinList{}, apierr.Store(err, apierr.NotBuilt())
	}
	used, err := setting.Read[bool](ctx, s.core.Lib, keyPinsUsed)
	if err != nil {
		return api.PinList{}, apierr.Store(err, apierr.NotBuilt())
	}
	hidden := s.core.HiddenPaths(ctx, conv.Map(pins, pinPath)...)
	shown := slices.DeleteFunc(slices.Clone(pins), func(p c.Pin) bool { return hidden[p.Path] })
	return api.PinList{Rev: s.core.pins.revs.Last(), Pins: conv.Map(shown, func(p c.Pin) api.Pin { return s.core.pinOut(ctx, p) }), Used: used || len(pins) > 0}, nil
}

// pinPath is a pin's path.
func pinPath(p c.Pin) string { return p.Path }

func (s *PinService) PinDir(dir int64, at int) (api.Pin, error) {
	ctx := s.core.Browse()
	d, err := s.core.Dir(ctx, dir)
	if err != nil {
		return api.Pin{}, err
	}
	return s.core.pin(ctx, c.Pin{Kind: c.PinDir, Dir: d.ID, Path: d.Path}, at)
}

func (s *PinService) PinFile(file int64, at int) (api.Pin, error) {
	ctx := s.core.Browse()
	path, err := s.core.FilePath(ctx, file)
	if err != nil {
		return api.Pin{}, err
	}
	return s.core.pin(ctx, c.Pin{Kind: c.PinFile, File: c.FileID(file), Path: path}, at)
}

func (s *PinService) Unpin(pin int64) error {
	return s.core.changePins(s.core.Lib.RemovePin(context.Background(), c.PinID(pin)))
}

// Rename keeps a name of spaces alone, or the target's own, as no name.
func (s *PinService) Rename(pin int64, label string) error {
	return s.core.updatePin(pin, func(p *c.Pin) error {
		p.Label = strings.TrimSpace(label)
		if p.Label == pinName(*p) {
			p.Label = ""
		}
		return nil
	})
}

func (s *PinService) SetIcon(pin int64, icon, tint string) error {
	if !slices.Contains(pinIcons, icon) || !slices.Contains(pinTints, tint) {
		return apierr.New(api.APIInvalid, api.ReasonPinIcon, "A pin does not take this icon or colour",
			map[string]string{"icon": icon, "tint": tint})
	}
	return s.core.updatePin(pin, func(p *c.Pin) error {
		p.Icon, p.Tint = icon, tint
		return nil
	})
}

// Move puts a pin at a position among the pins shown.
func (s *PinService) Move(pin int64, to int) error {
	ctx := context.Background()
	to, err := s.core.pinPlace(ctx, c.PinID(pin), to)
	if err != nil {
		return err
	}
	return s.core.changePins(s.core.Lib.MovePin(ctx, c.PinID(pin), to))
}

// pinPlace is the position among all pins of one among those shown, the
// pin moved left out.
func (k *Browser) pinPlace(ctx context.Context, moved c.PinID, to int) (int, error) {
	if !k.HidesNsfw() {
		return to, nil
	}
	pins, err := k.Lib.Pins(ctx)
	if err != nil {
		return 0, apierr.Store(err, apierr.NotBuilt())
	}
	pins = slices.DeleteFunc(pins, func(p c.Pin) bool { return p.ID == moved })
	hidden := k.HiddenPaths(ctx, conv.Map(pins, pinPath)...)
	return base.ShownPlace(pins, func(p c.Pin) bool { return hidden[p.Path] }, to), nil
}

// LookAgain gives a target that is back a row, if it has none, and links
// the pin to it.
func (s *PinService) LookAgain(pin int64) (api.Pin, error) {
	var out c.Pin
	err := s.core.updatePin(pin, func(p *c.Pin) error {
		out = *p
		return s.core.storeTarget(s.core.Browse(), *p)
	})
	if err != nil {
		return api.Pin{}, err
	}
	return s.core.pinByID(s.core.Browse(), int64(out.ID))
}

// PointAt refuses a path that is not a folder on disk.
func (s *PinService) PointAt(pin int64, path string) (api.Pin, error) {
	ctx := s.core.Browse()
	if !filepath.IsAbs(path) {
		return api.Pin{}, apierr.New(api.APIInvalid, api.ReasonPathNotFull, "The path is not a full path", nil)
	}
	if e, err := s.core.Files.Stat(ctx, path); err != nil || (!e.Dir && !e.Link) {
		return api.Pin{}, apierr.Disk(path, fs.ErrNotExist)
	}
	d, err := s.core.Lib.EnsureDir(ctx, path)
	if err != nil {
		return api.Pin{}, apierr.Store(err, apierr.FolderUnknown())
	}
	err = s.core.updatePin(pin, func(p *c.Pin) error {
		p.Kind, p.Path = c.PinDir, d.Path
		return nil
	})
	if err != nil {
		return api.Pin{}, err
	}
	return s.core.pinByID(ctx, pin)
}

func errPinUnknown() error {
	return apierr.New(api.APINotFound, api.ReasonPinUnknown, "This pin is no longer there", nil)
}

// pinOut is a pin as the sidebar draws it.
func (k *Browser) pinOut(ctx context.Context, p c.Pin) api.Pin {
	out := api.Pin{
		ID: int64(p.ID), Kind: string(p.Kind), Dir: int64(p.Dir), File: int64(p.File), Path: p.Path,
		Name: pinName(p), Label: p.Label, Icon: p.Icon, Tint: p.Tint, Away: base.Reach(ctx, k.Files, p.Path),
	}
	if p.Kind != c.PinDir || p.Dir == 0 {
		return out
	}
	if d, err := k.Lib.Dir(ctx, p.Dir); err == nil { // one that cannot be read has no mark to show
		out.Nsfw, out.NsfwBy = d.Nsfw, k.NsfwFolder(ctx, d.NsfwBy)
	}
	return out
}

// pinName is the name of a pin's target: its last element, or a drive's path.
func pinName(p c.Pin) string {
	if base := filepath.Base(p.Path); base != "" && base != string(filepath.Separator) && base != "." {
		return base
	}
	return p.Path
}

// pin stores a new pin, unless its target has one: a folder pin takes the
// folder icon and a file pin the image icon, in ink.
func (k *Browser) pin(ctx context.Context, p c.Pin, at int) (api.Pin, error) {
	pins, err := k.Lib.Pins(ctx)
	if err != nil {
		return api.Pin{}, apierr.Store(err, apierr.NotBuilt())
	}
	if at, err = k.pinPlace(ctx, 0, at); err != nil {
		return api.Pin{}, err
	}
	if had := slices.IndexFunc(pins, func(q c.Pin) bool { return samePin(q, p) }); had >= 0 {
		return k.pinOut(ctx, pins[had]), nil
	}
	p.Icon, p.Tint = "", ""
	stored, err := k.Lib.AddPin(ctx, dressed(p), at)
	if err != nil {
		return api.Pin{}, apierr.Store(err, apierr.NotBuilt())
	}
	if err := k.Put(ctx, keyPinsUsed, true); err != nil {
		return api.Pin{}, err
	}
	k.pins.send()
	return k.pinOut(ctx, stored), nil
}

// ImportPins pins what an import brought, after the pins there are and in
// its order: one whose target has a pin already is passed over, so the
// owner's own name and icon stay; a target on disk is given its row first,
// and one that cannot be reached is pinned as away, for Look again or
// another folder. An icon or a colour the sidebar does not offer is a new
// pin's. It says how many were added and how many of those are away.
func (k *Browser) ImportPins(ctx context.Context, pins []c.Pin) (added, away int, err error) {
	have, err := k.Lib.Pins(ctx)
	if err != nil {
		return 0, 0, err
	}
	for _, p := range pins {
		if slices.ContainsFunc(have, func(q c.Pin) bool { return samePin(q, p) }) {
			continue
		}
		gone := base.Reach(ctx, k.Files, p.Path) != ""
		if err := k.storeTarget(ctx, p); err != nil {
			logger.Warn("read the target of an imported pin", "path", p.Path, "err", err)
		}
		stored, err := k.Lib.AddPin(ctx, dressed(p), len(have))
		if err != nil {
			return added, away, err
		}
		have = append(have, stored)
		added++
		if gone {
			away++
		}
	}
	if added == 0 {
		return 0, 0, nil
	}
	defer k.pins.send()
	return added, away, k.Put(ctx, keyPinsUsed, true)
}

// dressed is a pin with an icon and a colour the sidebar offers: its own,
// or a new pin's.
func dressed(p c.Pin) c.Pin {
	if !slices.Contains(pinIcons, p.Icon) {
		p.Icon = iconImage
		if p.Kind == c.PinDir {
			p.Icon = iconFolder
		}
	}
	if !slices.Contains(pinTints, p.Tint) {
		p.Tint = api.TintInk
	}
	return p
}

// samePin says two pins have one target: the same row, or the same path.
func samePin(a, b c.Pin) bool {
	if a.Kind != b.Kind {
		return false
	}
	if (a.Dir != 0 && a.Dir == b.Dir) || (a.File != 0 && a.File == b.File) {
		return true
	}
	return c.PathKey(a.Path) == c.PathKey(b.Path)
}

// pinAt pins a folder or a file dragged in from Explorer at a position.
// A folder gets a row first; a file's folder is listed first when the file
// has none, so the pin follows its row.
func (k *Browser) pinAt(ctx context.Context, path string, at int) error {
	e, err := k.Files.Stat(ctx, path)
	if err != nil {
		return apierr.Disk(path, err)
	}
	if e.Dir || e.Link {
		d, err := k.Lib.EnsureDir(ctx, path)
		if err != nil {
			return apierr.Store(err, apierr.FolderUnknown())
		}
		_, err = k.pin(ctx, c.Pin{Kind: c.PinDir, Dir: d.ID, Path: d.Path}, at)
		return err
	}
	p := c.Pin{Kind: c.PinFile, Path: filepath.Clean(path)}
	if err := k.storeTarget(ctx, p); err != nil {
		return err
	}
	_, err = k.pin(ctx, p, at)
	return err
}

// storeTarget gives a pin's target a row when it is on disk: a folder its
// own, a file the rows of its folder's listing.
func (k *Browser) storeTarget(ctx context.Context, p c.Pin) error {
	if base.Reach(ctx, k.Files, p.Path) != "" {
		return nil
	}
	var err error
	if p.Kind == c.PinDir {
		_, err = k.Lib.EnsureDir(ctx, p.Path)
	} else {
		_, err = k.Scan.ScanDir(ctx, filepath.Dir(p.Path))
	}
	return apierr.Store(err, apierr.FolderUnknown())
}

// updatePin changes one pin with change and stores it; the store links it
// again when its path changed or it had no row.
func (k *Browser) updatePin(id int64, change func(p *c.Pin) error) error {
	ctx := k.Browse()
	p, err := k.storedPin(ctx, id)
	if err != nil {
		return err
	}
	if err := change(&p); err != nil {
		return err
	}
	return k.changePins(k.Lib.UpdatePin(ctx, p))
}

// storedPin is one pin as the store holds it.
func (k *Browser) storedPin(ctx context.Context, id int64) (c.Pin, error) {
	pins, err := k.Lib.Pins(ctx)
	if err != nil {
		return c.Pin{}, apierr.Store(err, apierr.NotBuilt())
	}
	at := slices.IndexFunc(pins, func(p c.Pin) bool { return int64(p.ID) == id })
	if at < 0 {
		return c.Pin{}, errPinUnknown()
	}
	return pins[at], nil
}

// pinByID is one pin as the sidebar draws it.
func (k *Browser) pinByID(ctx context.Context, id int64) (api.Pin, error) {
	p, err := k.storedPin(ctx, id)
	return k.pinOut(ctx, p), err
}

// changePins is the end of a change of the pins: pins.changed when it was
// stored, the UI's error when not.
func (k *Browser) changePins(err error) error {
	if err != nil {
		return apierr.Store(err, errPinUnknown())
	}
	k.pins.send()
	return nil
}

// pinsFollow sends pins.changed after a rename or a move in the app that
// took a pinned folder or file along.
func (k *Browser) pinsFollow(ctx context.Context) {
	pins, err := k.Lib.Pins(ctx)
	if err != nil {
		return
	}
	k.pins.moved(conv.Map(pins, func(p c.Pin) string { return p.Path }))
}

// pinDropped pins what was dragged in from Explorer onto the pins, in the
// order dropped, from position at on. One that cannot be pinned is logged
// and the others still are; with none pinned it is errNothingToMove.
func (k *Browser) pinDropped(ctx context.Context, paths []string, at int) error {
	pinned := 0
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			continue
		}
		if err := k.pinAt(ctx, path, at+pinned); err != nil {
			logger.Warn("pin a folder", "path", path, "err", err)
			continue
		}
		pinned++
	}
	if pinned == 0 {
		return errNothingToMove()
	}
	return nil
}
