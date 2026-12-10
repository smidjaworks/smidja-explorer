package blocks

import (
	"encoding/json"
	"strings"
)

// The tones.
var (
	tones       = []string{toneInfo, "success", "warning", "error"}
	statusTones = []string{toneInfo, "success", "warning", "error", "idle"}
)

func checkHeading(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Heading](c, p, raw)
	if !ok {
		return nil
	}
	b.Text = c.text(p+".text", b.Text, MaxText, false)
	if !c.need(p+".text", b.Text) {
		return nil
	}
	if b.Level != 0 && b.Level != 1 && b.Level != 2 {
		c.problem(p+".level", "%d is not 1 or 2; 1 used", b.Level)
		b.Level = 0
	}
	b.Count = c.text(p+".count", b.Count, 20, false)
	return &b
}

func checkText(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Text](c, p, raw)
	if !ok {
		return nil
	}
	b.Tree = nil
	b.Text = c.text(p+".text", b.Text, MaxLongText, true)
	if !c.need(p+".text", b.Text) {
		return nil
	}
	if b.Markdown {
		b.Tree = Markdown(b.Text)
	}
	return &b
}

func checkSnippet(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Snippet](c, p, raw)
	if !ok {
		return nil
	}
	b.Text = c.text(p+".text", b.Text, MaxLongText, true)
	b.Label = c.text(p+".label", b.Label, MaxText, false)
	if !c.need(p+".text", b.Text) {
		return nil
	}
	return &b
}

func checkFields(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Fields](c, p, raw)
	if !ok {
		return nil
	}
	b.Items = cut(c, p+".items", b.Items, 100)
	b.Items = keep(b.Items, func(i int, f *Field) bool {
		ip := at(p+".items", i)
		f.Label = c.text(ip+".label", f.Label, MaxText, false)
		f.Value = c.text(ip+".value", f.Value, 2000, false)
		f.Link = c.link(ip+".link", f.Link)
		return c.need(ip+".label", f.Label)
	})
	if len(b.Items) == 0 {
		c.problem(p+".items", "nothing left; left out")
		return nil
	}
	return &b
}

// link is an http or https address, else "".
func (c *checker) link(path, s string) string {
	if s == "" || isWebLink(s) && len(s) <= 2000 {
		return s
	}
	c.problem(path, "not an http or https address; dropped")
	return ""
}

func isWebLink(s string) bool {
	return (strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")) && !strings.ContainsAny(s, " \t\r\n")
}

func checkFacts(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Facts](c, p, raw)
	if !ok {
		return nil
	}
	b.Items = cut(c, p+".items", b.Items, 12)
	b.Items = keep(b.Items, func(i int, f *Fact) bool {
		ip := at(p+".items", i)
		f.Label = c.text(ip+".label", f.Label, MaxText, false)
		f.Value = c.text(ip+".value", f.Value, 120, false)
		f.Note = c.text(ip+".note", f.Note, MaxText, false)
		f.Tone = c.enum(ip+".tone", f.Tone, "success", "warning", "error")
		return c.need(ip+".label", f.Label)
	})
	if b.Columns != 0 {
		b.Columns = clamp(c, p+".columns", b.Columns, 1, 4)
	}
	if len(b.Items) == 0 {
		c.problem(p+".items", "nothing left; left out")
		return nil
	}
	return &b
}

func checkStatus(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Status](c, p, raw)
	if !ok {
		return nil
	}
	b.Tone = c.enum(p+".tone", b.Tone, statusTones...)
	b.Text = c.text(p+".text", b.Text, 60, false)
	b.Detail = c.text(p+".detail", b.Detail, MaxText, false)
	b.Action = c.oneAction(p+".action", b.Action)
	if !c.need(p+".text", b.Text) {
		return nil
	}
	return &b
}

// statusValue checks a row's or a cell's state; false leaves it out.
func (c *checker) statusValue(p string, s *StatusValue) bool {
	s.Tone = c.enum(p+".tone", s.Tone, statusTones...)
	s.Text = c.text(p+".text", s.Text, 60, false)
	return c.need(p+".text", s.Text)
}

func checkNotice(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Notice](c, p, raw)
	if !ok {
		return nil
	}
	b.Code, b.About, b.More = "", "", 0 // the app's alone
	b.Tone = c.enum(p+".tone", b.Tone, tones...)
	b.Text = c.text(p+".text", b.Text, MaxText, false)
	b.Action = c.oneAction(p+".action", b.Action)
	if !c.need(p+".text", b.Text) {
		return nil
	}
	return &b
}

func checkProgress(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Progress](c, p, raw)
	if !ok {
		return nil
	}
	if b.Value != nil {
		v := clamp(c, p+".value", *b.Value, 0, 1)
		b.Value = &v
	}
	b.Text = c.text(p+".text", b.Text, MaxText, false)
	b.Tone = c.enum(p+".tone", b.Tone, toneInfo, "warning")
	b.Cancel = c.oneAction(p+".cancel", b.Cancel)
	return &b
}

func checkEmpty(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Empty](c, p, raw)
	if !ok {
		return nil
	}
	b.Title = c.text(p+".title", b.Title, 120, false)
	b.Text = c.text(p+".text", b.Text, MaxText, false)
	b.Icon = c.icon(p+".icon", b.Icon)
	b.Action = c.oneAction(p+".action", b.Action)
	if !c.need(p+".title", b.Title) {
		return nil
	}
	return &b
}
