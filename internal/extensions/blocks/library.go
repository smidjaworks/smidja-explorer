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

// The most names a tags block shows, and the longest tag name.
const (
	maxTagNames = 200
	maxTagName  = 200
)

// tagNames cleans tag names, at most maxLen, and notes them for the
// vocabulary; an empty name is left out.
func (c *checker) tagNames(p string, names []string, maxLen int) []string {
	names = cut(c, p, names, maxLen)
	return keep(names, func(i int, n *string) bool {
		*n = c.text(at(p, i), *n, maxTagName, false)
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
	b.Confidence = c.confidences(p+".confidence", b.Confidence, len(b.Names))
	pairs := c.tagPairs(p+".names", pairsOf(b.Names, b.Confidence))
	b.Names, b.Confidence = unpair(pairs, b.Confidence != nil)
	return &b
}

// confidences are a tags block's confidences, each 0 to 1; dropped when
// they are not one a name.
func (c *checker) confidences(p string, conf []float64, names int) []float64 {
	if conf != nil && len(conf) != names {
		c.problem(p, "%d values for %d names; dropped", len(conf), names)
		return nil
	}
	for i := range conf {
		conf[i] = clamp(c, at(p, i), conf[i], 0, 1)
	}
	return conf
}

// tagPair is a tag's name and its confidence, left out together.
type tagPair struct {
	name string
	conf float64
}

// pairsOf pairs each name with its confidence, 0 without any.
func pairsOf(names []string, conf []float64) []tagPair {
	pairs := make([]tagPair, len(names))
	for i, n := range names {
		pairs[i].name = n
		if conf != nil {
			pairs[i].conf = conf[i]
		}
	}
	return pairs
}

// tagPairs cleans the pairs as tagNames cleans names.
func (c *checker) tagPairs(p string, pairs []tagPair) []tagPair {
	pairs = cut(c, p, pairs, maxTagNames)
	return keep(pairs, func(i int, x *tagPair) bool {
		x.name = c.text(at(p, i), x.name, maxTagName, false)
		if x.name == "" {
			return false
		}
		c.tag(x.name)
		return true
	})
}

// unpair is the pairs' names, and their confidences when withConf.
func unpair(pairs []tagPair, withConf bool) ([]string, []float64) {
	names := make([]string, len(pairs))
	var conf []float64
	if withConf {
		conf = make([]float64, len(pairs))
	}
	for i, x := range pairs {
		names[i] = x.name
		if withConf {
			conf[i] = x.conf
		}
	}
	return names, conf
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
