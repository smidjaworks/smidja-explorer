package xmp

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"strings"
)

// A packet as a tree of the tokens it was written with: names keep their
// prefixes and attributes their order, so what the app does not touch is
// written back as it was read. Namespaces are resolved by the
// declarations in scope, never by the prefix alone.

// node is an element, or a piece of text, or anything else kept as it
// was written (a comment, a processing instruction, a directive).
type node struct {
	elem bool
	name xml.Name // the prefix in Space
	attr []xml.Attr
	kids []*node
	text string // a text's characters; another node's bytes as written
	raw  bool   // text holds bytes as written
	// ns are the namespaces in scope at an element, by prefix.
	ns map[string]string
	// depth is how deep an element is: 1 for one at the top.
	depth int
}

// parse reads a packet into its tree: a root holding the top-level nodes.
func parse(data []byte) (*node, error) {
	if len(data) > maxPacket {
		return nil, ErrNotXMP
	}
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	d := xml.NewDecoder(bytes.NewReader(data))
	root := &node{elem: true, ns: map[string]string{"xml": nsXML}}
	stack := []*node{root}
	for {
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.Join(ErrNotXMP, err)
		}
		if stack, err = take(stack, tok); err != nil {
			return nil, err
		}
	}
	if len(stack) != 1 {
		return nil, ErrNotXMP
	}
	return root, nil
}

// take puts one token into the tree, giving the stack of open elements.
func take(stack []*node, tok xml.Token) ([]*node, error) {
	top := stack[len(stack)-1]
	switch t := tok.(type) {
	case xml.StartElement:
		n := &node{elem: true, name: t.Name, attr: t.Copy().Attr, ns: scope(top.ns, t.Attr), depth: len(stack)}
		if !n.declares() {
			return nil, ErrNotXMP
		}
		top.kids = append(top.kids, n)
		return append(stack, n), nil
	case xml.EndElement:
		if len(stack) < 2 || top.name != t.Name {
			return nil, ErrNotXMP
		}
		return stack[:len(stack)-1], nil
	case xml.CharData:
		top.kids = append(top.kids, &node{text: string(t)})
	case xml.Comment:
		top.kids = append(top.kids, &node{raw: true, text: "<!--" + string(t) + "-->"})
	case xml.ProcInst:
		top.kids = append(top.kids, &node{raw: true, text: "<?" + t.Target + " " + string(t.Inst) + "?>"})
	case xml.Directive:
		top.kids = append(top.kids, &node{raw: true, text: "<!" + string(t) + ">"})
	}
	return stack, nil
}

// scope are the namespaces in scope inside an element with the attributes.
func scope(outer map[string]string, attrs []xml.Attr) map[string]string {
	var out map[string]string
	for _, a := range attrs {
		prefix, ok := declared(a)
		if !ok {
			continue
		}
		if out == nil {
			out = maps.Clone(outer)
		}
		out[prefix] = a.Value
	}
	if out == nil {
		return outer
	}
	return out
}

// declared is the prefix an attribute declares a namespace for: "" for
// the default one; false when it declares none.
func declared(a xml.Attr) (string, bool) {
	switch {
	case a.Name.Space == xmlnsPrefix:
		return a.Name.Local, true
	case a.Name.Space == "" && a.Name.Local == xmlnsPrefix:
		return "", true
	}
	return "", false
}

// declares says every prefix the element and its attributes use is
// declared: a packet that is not namespace-well-formed is not read.
func (n *node) declares() bool {
	if _, ok := n.ns[n.name.Space]; !ok && n.name.Space != "" {
		return false
	}
	for _, a := range n.attr {
		if _, ok := n.ns[a.Name.Space]; !ok && a.Name.Space != "" && a.Name.Space != xmlnsPrefix {
			return false
		}
	}
	return true
}

// is says the element's name is local in the namespace uri.
func (n *node) is(uri, local string) bool {
	return n.elem && n.name.Local == local && n.ns[n.name.Space] == uri
}

// attrIs says the attribute's name is local in the namespace uri, read
// in the scope of the element it is on.
func (n *node) attrIs(a xml.Attr, uri, local string) bool {
	return a.Name.Local == local && a.Name.Space != "" && a.Name.Space != xmlnsPrefix && n.ns[a.Name.Space] == uri
}

// child is the first element child of the name; nil for none.
func (n *node) child(uri, local string) *node {
	for _, k := range n.kids {
		if k.is(uri, local) {
			return k
		}
	}
	return nil
}

// elems are the element children.
func (n *node) elems() []*node {
	var out []*node
	for _, k := range n.kids {
		if k.elem {
			out = append(out, k)
		}
	}
	return out
}

// textOf is the element's text, its pieces joined.
func (n *node) textOf() string {
	var b strings.Builder
	for _, k := range n.kids {
		if !k.elem && !k.raw {
			b.WriteString(k.text)
		}
	}
	return b.String()
}

// write writes the tree back.
func (n *node) write(b *bytes.Buffer) {
	for _, k := range n.kids {
		k.writeNode(b)
	}
}

// writeNode writes one node as it was read, or as the app made it.
func (n *node) writeNode(b *bytes.Buffer) {
	switch {
	case n.raw:
		b.WriteString(n.text)
	case !n.elem:
		escape(b, n.text, false)
	default:
		b.WriteByte('<')
		b.WriteString(qname(n.name))
		for _, a := range n.attr {
			b.WriteString(" " + qname(a.Name) + `="`)
			escape(b, a.Value, true)
			b.WriteByte('"')
		}
		if len(n.kids) == 0 {
			b.WriteString("/>")
			return
		}
		b.WriteByte('>')
		n.write(b)
		b.WriteString("</" + qname(n.name) + ">")
	}
}

// qname is a name with its prefix.
func qname(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

// escape writes text with what XML needs escaped; in an attribute also
// the quote and the white space a reader would fold.
func escape(b *bytes.Buffer, s string, attr bool) {
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case attr && r == '"':
			b.WriteString("&quot;")
		case attr && r == '\n':
			b.WriteString("&#xA;")
		case attr && r == '\r':
			b.WriteString("&#xD;")
		case attr && r == '\t':
			b.WriteString("&#x9;")
		case r == '\r':
			b.WriteString("&#xD;")
		default:
			b.WriteRune(r)
		}
	}
}
