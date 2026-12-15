package blocks

import "encoding/json"

// primaryVariant is the filled button, one a view.
const primaryVariant = "primary"

// action checks an action item; false leaves it out. row: a list's or a
// table's row, the only place for iconOnly and keys.
func (c *checker) action(p string, a *Action, row bool) bool {
	if !c.id(p+".id", a.ID) {
		return false
	}
	a.Label = c.text(p+".label", a.Label, 60, false)
	a.Variant = c.enum(p+".variant", a.Variant, primaryVariant, "secondary", "danger", "plain")
	a.Icon = c.icon(p+".icon", a.Icon)
	a.Why = c.text(p+".why", a.Why, 200, false)
	if !row && (a.IconOnly || a.Keys != "") {
		c.problem(p, "iconOnly and keys are only for a row's actions; dropped")
		a.IconOnly, a.Keys = false, ""
	}
	a.Keys = c.enum(p+".keys", a.Keys, "Enter", "Delete")
	return c.need(p+".label", a.Label) && c.confirm(p+".confirm", a.Confirm)
}

// confirm checks an action's confirm; a broken one leaves the action out, so
// nothing is sent unasked.
func (c *checker) confirm(p string, f *Confirm) bool {
	if f == nil {
		return true
	}
	f.Text = c.text(p+".text", f.Text, MaxText, false)
	f.Title = c.text(p+".title", f.Title, 120, false)
	f.ConfirmLabel = c.text(p+".confirmLabel", f.ConfirmLabel, 60, false)
	return c.need(p+".text", f.Text)
}

// oneAction is a block's single optional action, nil when it fails.
func (c *checker) oneAction(p string, a *Action) *Action {
	if a == nil || !c.action(p, a, false) {
		return nil
	}
	c.onePrimary(p, a)
	return a
}

// onePrimary keeps the view's first primary; a later one is drawn secondary.
func (c *checker) onePrimary(p string, a *Action) {
	if a.Variant != primaryVariant {
		return
	}
	if c.primary {
		c.problem(p+".variant", "a second primary in the view; drawn secondary")
		a.Variant = "secondary"
		return
	}
	c.primary = true
}

// actions checks a list of action items, at most maxLen. In a row only the
// first may be primary; elsewhere the view's one primary counts.
func (c *checker) actions(p string, xs []Action, maxLen int, row bool) []Action {
	xs = cut(c, p, xs, maxLen)
	first := true
	return keep(xs, func(i int, a *Action) bool {
		ip := at(p, i)
		if !c.action(ip, a, row) {
			return false
		}
		switch {
		case !row:
			c.onePrimary(ip, a)
		case a.Variant == primaryVariant && !first:
			c.problem(ip+".variant", "only a row's first action may be primary; drawn secondary")
			a.Variant = "secondary"
		}
		first = false
		return true
	})
}

func checkActions(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Actions](c, p, raw)
	if !ok {
		return nil
	}
	b.Align = c.enum(p+".align", b.Align, "start", "end")
	b.Items = c.actions(p+".items", b.Items, 6, false)
	if len(b.Items) == 0 {
		c.problem(p+".items", "nothing left; left out")
		return nil
	}
	return &b
}
