package extensions

import (
	"encoding/json"

	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// agreedManifest is the manifest the owner agreed to, as e's row keeps it.
func agreedManifest(e c.Extension) (extensions.Manifest, error) {
	var m extensions.Manifest
	err := json.Unmarshal(e.Manifest, &m)
	return m, err
}

// manifestOf is the manifest the app goes by for e: the one its tool
// served at the last handshake that matched, else the one agreed to.
func (x *Extensions) manifestOf(e c.Extension) extensions.Manifest {
	var served *extensions.Manifest
	x.with(e.ID, func(h *held) { served = h.served })
	return servedOr(served, e)
}

// servedOr is served when there is one, else e's agreed manifest; the
// store keeps what was checked, so a row that does not parse is empty.
func servedOr(served *extensions.Manifest, e c.Extension) extensions.Manifest {
	if served != nil {
		return *served
	}
	m, _ := agreedManifest(e)
	return m
}
