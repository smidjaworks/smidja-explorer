package blocks

import (
	"encoding/base64"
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

// Patch checks a patch's blocks against env and puts them in place in v,
// one after the other. A block keeps the id it replaces when it gives none.
// Each is checked as part of the view it goes into: the view's count of
// blocks, its ids and its images' bytes go on from the blocks it keeps,
// and a block inside a section or a card is checked at that depth. An
// error (ErrRefused) is a patch the app does not take, the view staying as
// it was: an id the view lacks, a block left out by its check (or given
// as more than one), no id, or the view patched past MaxViewBytes.
func Patch(v View, patches []PatchBlock, env Env) (Patched, error) {
	out := Patched{View: v, Blocks: make([]Block, len(patches))}
	var known []string
	for i, p := range patches {
		b, checked, err := patchOne(out.View, p, env, at("patch", i))
		out.Problems = append(out.Problems, checked.problems...)
		if err != nil {
			return Patched{Problems: out.Problems}, err
		}
		out.Blocks[i] = b
		out.View.Blocks = replaced(out.View.Blocks, p.ID, b)
		known = union(known, checked.knownTags())
	}
	if n := wireSize(out.View); n > MaxViewBytes {
		return Patched{Problems: out.Problems}, fmt.Errorf("%w: patched, %d bytes past its images, at most %d", ErrRefused, n, MaxViewBytes)
	}
	out.KnownTags = known
	out.View.KnownTags = union(v.KnownTags, known)
	return out, nil
}

// patchOne checks one patch's block in the view it goes into: the block,
// and the checker that checked it (its problems and tags).
func patchOne(v View, p PatchBlock, env Env, path string) (Block, *checker, error) {
	if p.ID == "" {
		return nil, &checker{}, fmt.Errorf("%w: a patch without an id", ErrRefused)
	}
	depth, ok := depthOf(v.Blocks, p.ID, 0)
	if !ok {
		return nil, &checker{}, fmt.Errorf("%w: no block %q to patch", ErrRefused, p.ID)
	}
	if len(p.Block) > MaxWireBytes {
		return nil, &checker{}, fmt.Errorf("%w: a block of %d bytes", ErrRefused, len(p.Block))
	}
	raw := withID(p.Block, p.ID)
	// As Check, a first pass gathers the refs and the names; the second
	// checks with the library's answers.
	first := seeded(env, nil, v.Blocks, p.ID)
	first.block(path, raw, depth)
	c := seeded(env, first.resolve(), v.Blocks, p.ID)
	got := c.capNotices(c.block(path, raw, depth))
	if len(got) != 1 || IDOf(got[0]) != p.ID {
		return nil, c, fmt.Errorf("%w: the block of %q was left out", ErrRefused, p.ID)
	}
	return got[0], c, nil
}

// seeded is a checker that goes on from the blocks of bs a patch of id
// keeps: their count, their ids, their images' bytes.
func seeded(env Env, a *answers, bs []Block, id string) *checker {
	c := newChecker(env, a)
	c.seed(bs, id)
	return c
}

// seed counts the blocks of bs, and those inside them, but the block of
// id and what it holds.
func (c *checker) seed(bs []Block, id string) {
	for _, b := range bs {
		base := b.base()
		if base.ID == id {
			continue
		}
		c.count++
		if base.ID != "" {
			c.ids[base.ID] = true
		}
		if img, ok := b.(*Image); ok {
			c.images += base64.StdEncoding.DecodedLen(len(img.Data))
		}
		c.seed(innerOf(b), id)
	}
}

// depthOf is the depth of the block of id in bs, 0 in the view and 1
// inside a group; false when none has it.
func depthOf(bs []Block, id string, depth int) (int, bool) {
	for _, b := range bs {
		if IDOf(b) == id {
			return depth, true
		}
		if inner := innerOf(b); inner != nil {
			if d, ok := depthOf(inner, id, depth+1); ok {
				return d, true
			}
		}
	}
	return 0, false
}

// wireSize is a view's JSON's size past its images' data.
func wireSize(v View) int {
	b, err := json.Marshal(v)
	if err != nil {
		return MaxWireBytes + 1
	}
	return len(b) - imageText(v.Blocks)
}

// imageText is the length of the images' data in bs.
func imageText(bs []Block) int {
	n := 0
	for _, b := range bs {
		if img, ok := b.(*Image); ok {
			n += len(img.Data)
		}
		n += imageText(innerOf(b))
	}
	return n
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
