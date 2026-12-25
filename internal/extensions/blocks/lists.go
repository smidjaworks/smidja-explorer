package blocks

import (
	"encoding/json"
	"maps"
	"slices"
)

func checkList(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[List](c, p, raw)
	if !ok {
		return nil
	}
	b.Choose = c.optID(p+".choose", b.Choose)
	b.Items = cut(c, p+".items", b.Items, 100)
	once := c.unique()
	b.Items = keep(b.Items, func(i int, it *ListItem) bool {
		ip := at(p+".items", i)
		if !c.id(ip+".id", it.ID) || !once(ip+".id", it.ID) {
			return false
		}
		it.Title = c.text(ip+".title", it.Title, MaxText, false)
		it.Detail = c.text(ip+".detail", it.Detail, MaxText, false)
		it.Icon = c.icon(ip+".icon", it.Icon)
		it.Ref = c.optRef(ip+".ref", it.Ref)
		if it.Status != nil && !c.statusValue(ip+".status", it.Status) {
			it.Status = nil
		}
		it.Actions = c.actions(ip+".actions", it.Actions, 3, true)
		return c.need(ip+".title", it.Title)
	})
	return &b
}

func checkTable(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Table](c, p, raw)
	if !ok {
		return nil
	}
	b.Columns = c.columns(p+".columns", b.Columns)
	if len(b.Columns) == 0 {
		c.problem(p+".columns", "no columns left; left out")
		return nil
	}
	b.Rows = cut(c, p+".rows", b.Rows, 1000)
	once := c.unique()
	b.Rows = keep(b.Rows, func(i int, r *Row) bool {
		rp := at(p+".rows", i)
		if !c.id(rp+".id", r.ID) || !once(rp+".id", r.ID) {
			return false
		}
		r.Cells = c.cells(rp+".cells", r.Cells, b.Columns)
		r.Actions = c.actions(rp+".actions", r.Actions, 3, true)
		return true
	})
	b.Choose = c.optID(p+".choose", b.Choose)
	b.Select = c.enum(p+".select", b.Select, "none", "many")
	b.Menu = c.actions(p+".menu", b.Menu, 6, true)
	if b.SortBy != nil && !slices.ContainsFunc(b.Columns, func(col Column) bool { return col.ID == b.SortBy.Column }) {
		c.problem(p+".sortBy.column", "no column %q; dropped", b.SortBy.Column)
		b.SortBy = nil
	}
	return &b
}

// columns checks a table's columns: at most 8, ids once.
func (c *checker) columns(p string, cols []Column) []Column {
	cols = cut(c, p, cols, 8)
	once := c.unique()
	return keep(cols, func(i int, col *Column) bool {
		cp := at(p, i)
		if !c.id(cp+".id", col.ID) || !once(cp+".id", col.ID) {
			return false
		}
		col.Label = c.text(cp+".label", col.Label, 60, false)
		col.Kind = c.enum(cp+".kind", col.Kind, kindText, kindNumber, "date", "ref", kindStatus, "tags")
		col.Align = c.enum(cp+".align", col.Align, "start", "end")
		col.Width = c.enum(cp+".width", col.Width, "short", "word", "sm", "md", "fill")
		return c.need(cp+".label", col.Label)
	})
}

// cellKinds check a cell's value by its column's kind; nil leaves it out.
var cellKinds = map[string]func(c *checker, p string, raw json.RawMessage) any{
	"": textCell, kindText: textCell, kindNumber: numberCell, "date": dateCell,
	"ref": refCell, kindStatus: statusCell, "tags": tagsCell,
}

// cells checks a row's cells against the columns, in the columns' order.
func (c *checker) cells(p string, cells map[string]json.RawMessage, cols []Column) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for _, id := range slices.Sorted(maps.Keys(cells)) {
		i := slices.IndexFunc(cols, func(col Column) bool { return col.ID == id })
		if i < 0 {
			c.problem(p+"."+id, "no column %q; left out", id)
			continue
		}
		v := cellKinds[cols[i].Kind](c, p+"."+id, cells[id])
		if v == nil {
			continue
		}
		if b, err := json.Marshal(v); err == nil {
			out[id] = b
		}
	}
	return out
}

// cell reads a cell as a T; a wrong one is left out.
func cell[T any](c *checker, p string, raw json.RawMessage, kind string) (T, bool) {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil || string(raw) == jsonNull {
		c.problem(p, "not a %s cell; left out", kind)
		return v, false
	}
	return v, true
}

func textCell(c *checker, p string, raw json.RawMessage) any {
	s, ok := cell[string](c, p, raw, "text")
	if !ok {
		return nil
	}
	return c.text(p, s, MaxText, false)
}

// numberValue is a number cell's value with its words.
type numberValue struct {
	Value *float64 `json:"value"`
	Text  string   `json:"text,omitempty"`
}

func numberCell(c *checker, p string, raw json.RawMessage) any {
	var n float64
	if string(raw) != jsonNull && json.Unmarshal(raw, &n) == nil {
		return n
	}
	v, ok := cell[numberValue](c, p, raw, kindNumber)
	if !ok {
		return nil
	}
	if v.Value == nil {
		c.problem(p+".value", "missing; the cell left out")
		return nil
	}
	v.Text = c.text(p+".text", v.Text, 60, false)
	return v
}

func dateCell(c *checker, p string, raw json.RawMessage) any {
	if n, ok := cell[int64](c, p, raw, "date"); ok {
		return n
	}
	return nil
}

func refCell(c *checker, p string, raw json.RawMessage) any {
	if r, ok := cell[int64](c, p, raw, "ref"); ok && c.ref(p, r) {
		return r
	}
	return nil
}

func statusCell(c *checker, p string, raw json.RawMessage) any {
	if s, ok := cell[StatusValue](c, p, raw, "status"); ok && c.statusValue(p, &s) {
		return s
	}
	return nil
}

func tagsCell(c *checker, p string, raw json.RawMessage) any {
	names, ok := cell[[]string](c, p, raw, "tags")
	if !ok {
		return nil
	}
	return c.tagNames(p, names, 50)
}
