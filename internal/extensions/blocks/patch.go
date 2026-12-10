package blocks

import (
	"encoding/json"
	"fmt"
	"slices"

	"reflib/internal/extensions"
)

// PatchBlock is one block of a patch reply (core views §6): Block, the
// tool's, replaces the view's block whose id is ID, whole.
type PatchBlock struct {
	ID    string
	Block json.RawMessage
}

// IDOf is a block's id, "" for none.
func IDOf(b Block) string { return b.base().ID }

// Forms are the forms of a view, also those in a section or a card, in
// order.
func Forms(bs []Block) []*Form {
	var out []*Form
	for _, b := range bs {
		switch v := b.(type) {
		case *Form:
			out = append(out, v)
		case *Section:
			out = append(out, Forms(v.Blocks)...)
		case *Card:
			out = append(out, Forms(v.Blocks)...)
		}
	}
	return out
}

// Patched is a view with a patch in place: the view, the patch's blocks as
// checked in its order, the names of their tags the library has, and what
// the check left out or mended.
type Patched struct {
	View      View
	Blocks    []Block
	KnownTags []string
	Problems  []extensions.Problem
}

// Patch checks a patch's blocks against env and puts them in place in v.
// A block keeps the id it replaces when it gives none. An error
// (ErrRefused) is a patch the app does not take, the view staying as it
// was: an id the view lacks, or a block left out by its check.
func Patch(v View, patches []PatchBlock, env Env) (Patched, error) {
	raws := make([]json.RawMessage, len(patches))
	for i, p := range patches {
		if !holds(v.Blocks, p.ID) {
			return Patched{}, fmt.Errorf("%w: no block %q to patch", ErrRefused, p.ID)
		}
		raws[i] = withID(p.Block, p.ID)
	}
	wire, err := json.Marshal(struct {
		ID     string            `json:"id"`
		Blocks []json.RawMessage `json:"blocks"`
	}{v.ID, raws})
	if err != nil {
		return Patched{}, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	checked, problems, err := Check(wire, env)
	if err != nil {
		return Patched{Problems: problems}, err
	}
	out := Patched{View: v, Blocks: make([]Block, len(patches)), KnownTags: checked.KnownTags, Problems: problems}
	for i, p := range patches {
		j := slices.IndexFunc(checked.Blocks, func(b Block) bool { return IDOf(b) == p.ID })
		if j < 0 {
			return Patched{Problems: problems}, fmt.Errorf("%w: the block of %q was left out", ErrRefused, p.ID)
		}
		out.Blocks[i] = checked.Blocks[j]
		out.View.Blocks = replaced(out.View.Blocks, p.ID, out.Blocks[i])
	}
	out.View.KnownTags = union(v.KnownTags, checked.KnownTags)
	return out, nil
}

// holds says whether a block of bs, or one inside a group, has id.
func holds(bs []Block, id string) bool {
	for _, b := range bs {
		if IDOf(b) == id {
			return true
		}
		if inner := innerOf(b); inner != nil && holds(inner, id) {
			return true
		}
	}
	return false
}

// innerOf are the blocks a group holds, nil for another block.
func innerOf(b Block) []Block {
	switch v := b.(type) {
	case *Section:
		return v.Blocks
	case *Card:
		return v.Blocks
	}
	return nil
}

// replaced is bs with the block of id, wherever it is, replaced by nb; a
// group holding it is copied, so the view patched shares nothing changed
// with the one before.
func replaced(bs []Block, id string, nb Block) []Block {
	out := slices.Clone(bs)
	for i, b := range out {
		if IDOf(b) == id {
			out[i] = nb
			continue
		}
		switch v := b.(type) {
		case *Section:
			c := *v
			c.Blocks = replaced(v.Blocks, id, nb)
			out[i] = &c
		case *Card:
			c := *v
			c.Blocks = replaced(v.Blocks, id, nb)
			out[i] = &c
		}
	}
	return out
}

// withID is a block's JSON with id added when it has none; JSON that is
// not an object is left for the check to refuse.
func withID(raw json.RawMessage, id string) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return raw
	}
	if _, ok := fields["id"]; ok {
		return raw
	}
	fields["id"], _ = json.Marshal(id)
	b, err := json.Marshal(fields)
	if err != nil {
		return raw
	}
	return b
}

// union is the names of a and b, sorted, once each.
func union(a, b []string) []string {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}
