package blocks

import "encoding/json"

// group is a section or a card as the tool sends it, its blocks unread.
type group struct {
	Base
	Title   string            `json:"title"`
	Count   string            `json:"count"`
	Open    *bool             `json:"open"`
	Note    string            `json:"note"`
	Blocks  []json.RawMessage `json:"blocks"`
	Actions []Action          `json:"actions"`
}

func checkSection(c *checker, p string, raw json.RawMessage, depth int) Block {
	g, ok := decode[group](c, p, raw)
	if !ok || !c.id(p+".id", g.ID) {
		return nil
	}
	if g.Note != "" || g.Actions != nil {
		c.problem(p, "a section has no note or actions; dropped")
	}
	b := &Section{
		Base:  g.Base,
		Title: c.text(p+".title", g.Title, 120, false),
		Count: c.text(p+".count", g.Count, 20, false),
		Open:  g.Open,
	}
	if !c.need(p+".title", b.Title) {
		return nil
	}
	b.Blocks = c.blocks(p+".blocks", g.Blocks, depth+1)
	return b
}

func checkCard(c *checker, p string, raw json.RawMessage, depth int) Block {
	g, ok := decode[group](c, p, raw)
	if !ok {
		return nil
	}
	if g.Count != "" || g.Open != nil {
		c.problem(p, "a card has no count or open; dropped")
	}
	b := &Card{
		Base:  g.Base,
		Title: c.text(p+".title", g.Title, 120, false),
		Note:  c.text(p+".note", g.Note, MaxText, false),
	}
	b.Blocks = c.blocks(p+".blocks", g.Blocks, depth+1)
	b.Actions = c.actions(p+".actions", g.Actions, 3, false)
	return b
}
