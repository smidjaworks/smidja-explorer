package blocks

import (
	"encoding/json"
	"regexp"
)

func checkFiles(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Files](c, p, raw)
	if !ok {
		return nil
	}
	b.Hidden = 0
	b.Size = c.enum(p+".size", b.Size, "small", "medium")
	b.Select = c.enum(p+".select", b.Select, "none", "many")
	if b.Open != nil && !*b.Open && b.Select != "many" {
		c.problem(p+".open", "false only with select many; dropped")
		b.Open = nil
	}
	b.Refs = cut(c, p+".refs", b.Refs, 200)
	b.Refs = keep(b.Refs, func(i int, r *int64) bool {
		if c.ref(at(p+".refs", i), *r) {
			return true
		}
		b.Hidden++
		return false
	})
	if b.Refs == nil {
		b.Refs = []int64{}
	}
	return &b
}

// tagNames cleans tag names, at most maxLen, and notes them for the
// vocabulary; an empty name is left out.
func (c *checker) tagNames(p string, names []string, maxLen int) []string {
	names = cut(c, p, names, maxLen)
	return keep(names, func(i int, n *string) bool {
		*n = c.text(at(p, i), *n, 200, false)
		if *n == "" {
			return false
		}
		c.tag(*n)
		return true
	})
}

func checkTags(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Tags](c, p, raw)
	if !ok {
		return nil
	}
	b.Action = c.optID(p+".action", b.Action)
	if b.Confidence != nil && len(b.Confidence) != len(b.Names) {
		c.problem(p+".confidence", "%d values for %d names; dropped", len(b.Confidence), len(b.Names))
		b.Confidence = nil
	}
	for i := range b.Confidence {
		b.Confidence[i] = clamp(c, at(p+".confidence", i), b.Confidence[i], 0, 1)
	}
	// The names and their confidence are left out together.
	type pair struct {
		name string
		conf float64
	}
	pairs := make([]pair, len(b.Names))
	for i, n := range b.Names {
		pairs[i].name = n
		if b.Confidence != nil {
			pairs[i].conf = b.Confidence[i]
		}
	}
	pairs = cut(c, p+".names", pairs, 200)
	pairs = keep(pairs, func(i int, x *pair) bool {
		x.name = c.text(at(p+".names", i), x.name, 200, false)
		if x.name == "" {
			return false
		}
		c.tag(x.name)
		return true
	})
	b.Names = make([]string, len(pairs))
	for i, x := range pairs {
		b.Names[i] = x.name
	}
	if b.Confidence != nil {
		b.Confidence = make([]float64, len(pairs))
		for i, x := range pairs {
			b.Confidence[i] = x.conf
		}
	}
	return &b
}

var hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func checkSwatches(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Swatches](c, p, raw)
	if !ok {
		return nil
	}
	b.Size = c.enum(p+".size", b.Size, "sm", "md")
	b.Action = c.optID(p+".action", b.Action)
	b.Colours = cut(c, p+".colours", b.Colours, 24)
	b.Colours = keep(b.Colours, func(i int, col *Colour) bool {
		cp := at(p+".colours", i)
		col.Label = c.text(cp+".label", col.Label, 60, false)
		if col.Share != nil {
			v := clamp(c, cp+".share", *col.Share, 0, 1)
			col.Share = &v
		}
		if !hexColour.MatchString(col.Hex) {
			c.problem(cp+".hex", "%q is not #rrggbb; left out", col.Hex)
			return false
		}
		return true
	})
	if len(b.Colours) == 0 {
		c.problem(p+".colours", "nothing left; left out")
		return nil
	}
	return &b
}
