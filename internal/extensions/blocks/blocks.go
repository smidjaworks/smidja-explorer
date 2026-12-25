package blocks

import (
	"encoding/json"
	"slices"
)

// kind checks a block of one type read from raw; nil leaves it out. depth is
// 0 in the view, 1 inside a section or a card.
type kind func(c *checker, path string, raw json.RawMessage, depth int) Block

// kinds are the block types this app draws: the core's and the profile's.
var kinds map[string]kind

func init() {
	kinds = map[string]kind{
		"heading": checkHeading, kindText: checkText, "snippet": checkSnippet,
		"fields": checkFields, "facts": checkFacts, kindStatus: checkStatus,
		kindNotice: checkNotice, "progress": checkProgress, "empty": checkEmpty,
		"list": checkList, "table": checkTable, "form": checkForm,
		"actions": checkActions, kindSection: checkSection, "card": checkCard,
		"image": checkImage, "chart": checkChart, "canvas": checkCanvas,
		"files": checkFiles, "tags": checkTags, "swatches": checkSwatches,
	}
}

// inSettings are the types a settings page draws.
var inSettings = []string{"heading", kindText, "fields", "form", "actions", kindNotice, kindStatus, "snippet", kindSection}

// maxTypeName is the most characters shown of a block type not known here.
const maxTypeName = 40

// isGroup reports the types that hold blocks.
func isGroup(t string) bool { return t == kindSection || t == "card" }

// blocks checks a list of blocks; a group nested in a group gives its blocks.
func (c *checker) blocks(path string, raws []json.RawMessage, depth int) []Block {
	out := []Block{}
	for i, raw := range raws {
		out = append(out, c.block(at(path, i), raw, depth)...)
	}
	return out
}

// block checks one block: its type known, its place, the view's count, its
// id unique; then its own check.
func (c *checker) block(path string, raw json.RawMessage, depth int) []Block {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &head); err != nil || head.Type == "" {
		c.problem(path, "not a block with a type; left out")
		return nil
	}
	if depth > 0 && isGroup(head.Type) {
		return c.flatten(path, raw, depth)
	}
	if c.count >= MaxBlocks {
		c.problem(path, "past the %d blocks of a view; left out", MaxBlocks)
		return nil
	}
	c.count++
	apart := c.apart
	b := c.checked(path, head.Type, raw, depth)
	if b == nil {
		return nil
	}
	b.base().wire = wireSize{all: len(raw), apart: c.apart - apart}
	return []Block{b}
}

// checked is the block of the type t as its own check leaves it, or the
// app's notice in place of one not drawn here, with the block's id, so a
// patch finds it; nil for one left out.
func (c *checker) checked(path, t string, raw json.RawMessage, depth int) Block {
	check, ok := kinds[t]
	if !ok {
		c.problem(path+".type", "%.*q needs a newer app; drawn as a notice", maxTypeName, t)
		return c.inPlace(path, CodeNewer, t, raw)
	}
	if c.env.Place == PlaceSettings && !slices.Contains(inSettings, t) {
		c.problem(path, "a settings page does not draw %q; drawn as a notice", t)
		return c.inPlace(path, CodePlace, t, raw)
	}
	b := check(c, path, raw, depth)
	if b == nil || !c.blockID(path, b.base()) {
		return nil
	}
	return b
}

// inPlace is the app's notice in place of raw, a block not drawn here; nil
// when the view has its id already.
func (c *checker) inPlace(path, code, t string, raw json.RawMessage) Block {
	var head struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &head) // an id of another type is none
	n := appNotice(code, c.text(path+".type", t, maxTypeName, false))
	n.ID = head.ID
	if !c.blockID(path, &n.Base) {
		return nil
	}
	return n
}

// flatten gives the blocks of a group inside a group.
func (c *checker) flatten(path string, raw json.RawMessage, depth int) []Block {
	c.problem(path, "a group inside a group; drawn as its blocks")
	var g struct {
		Blocks []json.RawMessage `json:"blocks"`
	}
	_ = json.Unmarshal(raw, &g) // a fault leaves no blocks
	return c.blocks(path+".blocks", g.Blocks, depth)
}

// blockID checks a block's id: well formed and once in the view.
func (c *checker) blockID(path string, b *Base) bool {
	if b.ID == "" {
		return true
	}
	if !isID(b.ID) {
		c.problem(path+".id", "%q is not an id; dropped", b.ID)
		b.ID = ""
		return true
	}
	if c.ids[b.ID] {
		c.problem(path+".id", "%q used twice in the view; left out", b.ID)
		return false
	}
	c.ids[b.ID] = true
	return true
}

// appNotice is a notice of the app's own in place of a block.
func appNotice(code, about string) *Notice {
	return &Notice{Base: Base{Type: kindNotice}, Tone: toneInfo, Code: code, About: about}
}

// capNotices keeps the view's first notices of the tool's; the third stands
// for the rest. In a patch the notices of the blocks kept count too (seed):
// with three of them none of the patch's is taken, as the third is not its.
func (c *checker) capNotices(bs []Block) []Block {
	var third *Notice
	var walk func(path string, bs []Block) []Block
	walk = func(path string, bs []Block) []Block {
		return keep(bs, func(i int, b *Block) bool {
			switch v := (*b).(type) {
			case *Notice:
				return c.countNotice(at(path, i), v, &third)
			case *Section: // in place: the blocks are this check's own
				v.Blocks = walk(at(path, i)+".blocks", v.Blocks)
			case *Card:
				v.Blocks = walk(at(path, i)+".blocks", v.Blocks)
			}
			return true
		})
	}
	return walk("blocks", bs)
}

// countNotice counts a notice of the tool's; past the third it is left out
// and the third, when it is one of this check's, counts it.
func (c *checker) countNotice(path string, n *Notice, third **Notice) bool {
	if n.Code != "" {
		return true
	}
	c.notices++
	switch {
	case c.notices < MaxNotices:
		return true
	case c.notices == MaxNotices:
		*third = n
		return true
	}
	if *third == nil {
		c.problem(path, "past the %d notices of a view; left out", MaxNotices)
		return false
	}
	c.problem(path, "past the %d notices of a view; counted in the last", MaxNotices)
	(*third).More++
	return false
}
