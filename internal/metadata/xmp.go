package metadata

import (
	"encoding/xml"
	"strings"
)

const (
	rdfNS = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	dcNS  = "http://purl.org/dc/elements/1.1/"
	xmlNS = "http://www.w3.org/XML/1998/namespace"
)

// read is what one source gives: the rights fields, keywords and the rest.
type read struct {
	fields   []Field
	keywords []string
	other    []Field
	gps      map[string]string // a position's XMP properties, by EXIF's name
	names    map[string]string // the parts of a place's name, by part
}

// xmpCodes are the Dublin Core properties with a well-known meaning.
var xmpCodes = map[string]string{
	"title": Title, "creator": Creator, "rights": Rights, "description": Description,
}

// readXMP reads the packet's simple properties: a value, or a list of
// values (a Seq, a Bag, or an Alt, of which the default language is kept).
// Structured properties, such as the editing history, are left out. A packet
// that holds none, or is not XML, is kept whole as a field "packet".
func readXMP(packet string) read {
	var r read
	if packet == "" {
		return r
	}
	props := xmpProps(packet)
	if len(props) == 0 {
		r.other = []Field{{Origin: FromXMP, Name: "packet", Text: packet}}
	}
	for _, p := range props {
		r.add(p)
	}
	return r
}

func (r *read) add(p xmpProp) {
	r.notePlace(p)
	if p.space == dcNS && p.local == "subject" {
		r.keywords = append(r.keywords, p.values...)
		return
	}
	f := Field{Origin: FromXMP, Name: p.name, Text: joinValues(p.values)}
	if code, ok := xmpCodes[p.local]; ok && p.space == dcNS {
		f = f.coded(code, p.values)
		r.fields = append(r.fields, f)
		return
	}
	r.other = append(r.other, f)
}

// xmpProp is one simple property: its namespace, its local name, its name
// as the packet writes it ("dc:creator") and its values.
type xmpProp struct {
	space, local, name string
	values             []string
}

// xnode is an element of the packet.
type xnode struct {
	name  xml.Name
	attr  []xml.Attr
	kids  []*xnode
	text  strings.Builder
	space map[string]string // namespace to prefix, as declared in the packet
}

// xmpProps reads the properties of every rdf:Description in the packet.
func xmpProps(packet string) []xmpProp {
	root := xmlTree(packet)
	var out []xmpProp
	var walk func(n *xnode)
	walk = func(n *xnode) {
		if n.name.Space == rdfNS && n.name.Local == "RDF" {
			for _, d := range n.kids {
				if d.name.Space == rdfNS && d.name.Local == "Description" {
					out = append(out, descriptionProps(d, root.space)...)
				}
			}
			return
		}
		for _, k := range n.kids {
			walk(k)
		}
	}
	walk(root)
	return out
}

// xmlTree reads the packet into elements, as far as it is well formed: the
// worker cuts a long value, so its end may be missing.
func xmlTree(s string) *xnode {
	root := &xnode{space: map[string]string{}}
	stack := []*xnode{root}
	d := xml.NewDecoder(strings.NewReader(s))
	d.Strict = false
	for {
		tok, err := d.Token()
		if err != nil { // the end, or where the packet stops being XML
			return root
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			n := &xnode{name: t.Name, attr: t.Attr}
			declare(root.space, t.Attr)
			top.kids = append(top.kids, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			top.text.Write(t)
		}
	}
}

// declare notes the prefixes the attributes declare.
func declare(space map[string]string, attrs []xml.Attr) {
	for _, a := range attrs {
		if a.Name.Space == "xmlns" {
			space[a.Value] = a.Name.Local
		}
	}
}

// descriptionProps is the properties of one rdf:Description: its attributes
// and its elements.
func descriptionProps(d *xnode, space map[string]string) []xmpProp {
	var out []xmpProp
	for _, a := range d.attr {
		v := strings.TrimSpace(a.Value)
		if v != "" && isProperty(a.Name) {
			out = append(out, newProp(a.Name, space, []string{v}))
		}
	}
	for _, k := range d.kids {
		if vs := values(k); len(vs) > 0 && isProperty(k.name) {
			out = append(out, newProp(k.name, space, vs))
		}
	}
	return out
}

// isProperty says a name is a property, not a namespace declaration or a
// word of RDF or XML itself.
func isProperty(n xml.Name) bool {
	switch n.Space {
	case "", "xmlns", rdfNS, xmlNS:
		return false
	}
	return true
}

func newProp(n xml.Name, space map[string]string, values []string) xmpProp {
	name := n.Local
	if prefix := space[n.Space]; prefix != "" {
		name = prefix + ":" + n.Local
	}
	return xmpProp{space: n.Space, local: n.Local, name: name, values: values}
}

// values is the text of a simple property, or of the items of its list;
// none for a structured one.
func values(n *xnode) []string {
	if len(n.kids) == 0 {
		return nonEmpty(n.text.String())
	}
	if len(n.kids) != 1 || n.kids[0].name.Space != rdfNS {
		return nil
	}
	list := n.kids[0]
	var out []string
	for _, li := range list.kids {
		if len(li.kids) > 0 {
			return nil
		}
		v := nonEmpty(li.text.String())
		if list.name.Local == "Alt" && isDefaultLanguage(li) && len(v) > 0 {
			return v
		}
		out = append(out, v...)
	}
	if list.name.Local == "Alt" && len(out) > 1 {
		return out[:1]
	}
	return out
}

func isDefaultLanguage(li *xnode) bool {
	for _, a := range li.attr {
		if a.Name.Space == xmlNS && a.Name.Local == "lang" {
			return a.Value == "x-default"
		}
	}
	return false
}

func nonEmpty(s string) []string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return []string{s}
}
