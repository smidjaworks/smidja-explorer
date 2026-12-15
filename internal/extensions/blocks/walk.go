package blocks

import "iter"

// The one walk of a view's blocks: a section and a card hold blocks of
// their own, one level deep, and whoever looks for a block looks there
// too. innerOf and withInner alone know which blocks hold others.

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

// withInner is a copy of the group b that holds inner; another block is
// given back as it is.
func withInner(b Block, inner []Block) Block {
	switch v := b.(type) {
	case *Section:
		out := *v
		out.Blocks = inner
		return &out
	case *Card:
		out := *v
		out.Blocks = inner
		return &out
	}
	return b
}

// Walk gives every block of bs in order, a group before the blocks it
// holds.
func Walk(bs []Block) iter.Seq[Block] {
	return func(yield func(Block) bool) { walk(bs, yield) }
}

// walk gives the blocks of bs to yield; false when it has enough.
func walk(bs []Block, yield func(Block) bool) bool {
	for _, b := range bs {
		if !yield(b) || !walk(innerOf(b), yield) {
			return false
		}
	}
	return true
}

// Of are the blocks of bs of one type, in order: Of[*Form](v.Blocks).
func Of[T Block](bs []Block) []T {
	var out []T
	for b := range Walk(bs) {
		if t, ok := b.(T); ok {
			out = append(out, t)
		}
	}
	return out
}

// Forms are the forms of a view, in order.
func Forms(bs []Block) []*Form { return Of[*Form](bs) }

// Canvases are the canvas blocks of checked blocks, in order: the place
// that keeps the view says where each is served from (Canvas.Src) and takes
// an inline one's html out of what the window is handed.
func Canvases(bs []Block) []*Canvas { return Of[*Canvas](bs) }

// ActionLabel is the label of the first action item of bs with the id, ""
// when none has it (a row's choose, a hotspot's action).
func ActionLabel(bs []Block, id string) string {
	for b := range Walk(bs) {
		for _, list := range [][]Action{ownActions(b), rowActions(b)} {
			for _, a := range list {
				if a.ID == id {
					return a.Label
				}
			}
		}
	}
	return ""
}

// ownActions are the action items of a block itself, of which a view has
// one primary (onePrimary).
func ownActions(b Block) []Action {
	var out []Action
	add := func(items ...*Action) {
		for _, a := range items {
			if a != nil {
				out = append(out, *a)
			}
		}
	}
	switch v := b.(type) {
	case *Status:
		add(v.Action)
	case *Notice:
		add(v.Action)
	case *Progress:
		add(v.Cancel)
	case *Empty:
		add(v.Action)
	case *Form:
		add(v.Submit, v.Cancel)
	case *Actions:
		return v.Items
	case *Card:
		return v.Actions
	}
	return out
}

// rowActions are the action items of a block's rows, and a table's menu.
func rowActions(b Block) []Action {
	var out []Action
	switch v := b.(type) {
	case *List:
		for _, it := range v.Items {
			out = append(out, it.Actions...)
		}
	case *Table:
		for _, r := range v.Rows {
			out = append(out, r.Actions...)
		}
		out = append(out, v.Menu...)
	}
	return out
}
