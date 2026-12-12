package thumbwork

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The system's icons for files that have no picture (plan, phase 1b). An
// icon belongs to a type, so it is asked for and kept by the type: one for
// every PSD. Only the types whose files carry an icon of their own are asked
// for by the file.

// ownIconTypes are the types whose every file has its own icon.
var ownIconTypes = map[string]bool{"exe": true, "lnk": true, "ico": true}

// iconType is what a type in the route may be: a short extension.
var iconType = regexp.MustCompile(`^[a-z0-9_+-]{1,16}$`)

const (
	maxIconSize    = 256
	maxIconsKept   = 1024 // the cache starts again past this; a folder seldom has more than a few dozen types
	typeIconMaxAge = "private, max-age=86400"
)

// iconCache keeps the icons the system gave, by type and size, or by path
// and size for a file with its own. The zero value is ready.
type iconCache struct {
	mu   sync.Mutex
	kept map[string][]byte
}

// get returns the kept icon, or asks make for it and keeps the answer.
func (c *iconCache) get(key string, make func() ([]byte, error)) ([]byte, error) {
	c.mu.Lock()
	data, ok := c.kept[key]
	c.mu.Unlock()
	if ok {
		return data, nil
	}
	data, err := make()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.kept == nil || len(c.kept) >= maxIconsKept {
		c.kept = map[string][]byte{}
	}
	c.kept[key] = data
	return data, nil
}

// iconSize reads the size asked for, in pixels: 1 to 256, 32 when unsaid.
func iconSize(r *http.Request) (int, bool) {
	text := r.URL.Query().Get("s")
	if text == "" {
		return 32, true
	}
	n, err := strconv.Atoi(text)
	return min(n, maxIconSize), err == nil && n > 0
}

// ServeIcon answers /icon/<type>?s=<px>[&id=<file id>] with a PNG. The id is
// read only for a type whose files carry their own icon. A system without
// icons answers 501, and the UI keeps the type written on the tile.
func (k *Thumbwork) ServeIcon(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ext := strings.ToLower(strings.TrimPrefix(r.URL.Path, api.RouteIcon))
	size, ok := iconSize(r)
	if !iconType.MatchString(ext) || !ok {
		http.Error(w, "bad icon request", http.StatusBadRequest)
		return
	}
	name, own, ok := k.iconName(w, r, ext)
	if !ok {
		return
	}
	ctx := k.Browsing(r.Context())
	data, err := k.icons.get(k.iconKey(ctx, name, own, size), func() ([]byte, error) { return k.Files.Icon(ctx, name, size) })
	switch {
	case errors.Is(err, c.ErrNoIcons):
		http.Error(w, "this system gives no icons", http.StatusNotImplemented)
		return
	case err != nil:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", typeIconMaxAge)
	if own {
		w.Header().Set("Cache-Control", "no-cache")
	}
	_, _ = w.Write(data)
}

// iconKey is what an icon is kept by: the type and size, or for a file
// with its own icon the path, the size and when the file last changed, so
// a program built again shows its new icon. A file that cannot be read is
// keyed by its path alone; the platform answers for it.
func (k *Thumbwork) iconKey(ctx context.Context, name string, own bool, size int) string {
	key := name + "|" + strconv.Itoa(size)
	if !own {
		return key
	}
	if e, err := k.Files.Stat(ctx, name); err == nil {
		key += "|" + strconv.FormatInt(e.Changed.UnixNano(), 10)
	}
	return key
}

// iconName is what the platform is asked for: ".psd" for a type, or the
// file's path for a type whose files have their own icon and a request that
// names the file. It has answered the request itself when ok is false.
func (k *Thumbwork) iconName(w http.ResponseWriter, r *http.Request, ext string) (name string, own, ok bool) {
	id := r.URL.Query().Get("id")
	if id == "" || !ownIconTypes[ext] {
		return "." + ext, false, true
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 {
		http.Error(w, "bad file id", http.StatusBadRequest)
		return "", false, false
	}
	f, err := k.File(r.Context(), c.FileID(n)) // none of a file hidden now
	if err == nil {
		name, err = k.Lib.Path(r.Context(), f.ID)
	}
	path := name
	if err != nil {
		http.NotFound(w, r)
		return "", false, false
	}
	if !strings.EqualFold(filepath.Ext(path), "."+ext) {
		http.Error(w, "the file is not of this type", http.StatusBadRequest)
		return "", false, false
	}
	return path, true, true
}
