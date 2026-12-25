package xmp

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Merge writes the packet into an XMP sidecar's bytes, another tool's or
// the app's own, and gives the new bytes. Theirs is kept: every element,
// attribute, comment and processing instruction the app does not own
// stays as written; dc:subject, lr:hierarchicalSubject and dc:relation get
// the app's items added, none removed; dc:description and dc:source are
// set only where the file has none. What the app added the last time
// (listed under its namespace) is taken back first, a description or a
// source only while it is the text the app wrote, and every property of
// its namespace replaced, so writing the same packet twice gives the same
// bytes. ErrNotXMP when the bytes are not an XMP packet.
func Merge(theirs []byte, p Packet) ([]byte, error) { return merge(theirs, p, false) }

// MergeOwn is Merge into a file that is byte for byte as the app wrote it.
// All its lists name is still the app's, also where a file of an earlier
// version names a description or a source without its text's sum; and a
// character XML does not allow, which such a version wrote as it was, does
// not stop it.
func MergeOwn(ours []byte, p Packet) ([]byte, error) {
	return merge(bytes.Map(allowed, ours), p, true)
}

// merge is Merge; unchanged says that nobody changed the file since the app
// wrote it.
func merge(data []byte, p Packet, unchanged bool) ([]byte, error) {
	root, err := parse(data)
	if err != nil {
		return nil, err
	}
	descs := descriptions(root)
	if len(descs) == 0 {
		return nil, ErrNotXMP
	}
	before := ownedBefore(descs)
	for _, d := range descs {
		takeBack(d, before, unchanged)
		dropOwn(d)
	}
	m := &merger{desc: descs[0], all: descs}
	m.put(p.readable())
	var b bytes.Buffer
	root.write(&b)
	return b.Bytes(), nil
}

// descriptions are the rdf:Description elements of the packet's rdf:RDF,
// in order.
func descriptions(root *node) []*node {
	var out []*node
	var walk func(n *node, inRDF bool)
	walk = func(n *node, inRDF bool) {
		for _, k := range n.elems() {
			switch {
			case inRDF && k.is(nsRDF, "Description"):
				out = append(out, k)
			case k.is(nsRDF, "RDF"):
				walk(k, true)
			case !inRDF:
				walk(k, false)
			}
		}
	}
	walk(root, false)
	return out
}

// The lists of the app's namespace that say what it put in the shared
// properties, so it can take it back.
const (
	addedSubject      = "addedSubject"
	addedHierarchical = "addedHierarchicalSubject"
	addedRelation     = "addedRelation"
	// ownedValues are the shared properties the app made, by name; one of a
	// single text with its sum after the name (sumOf), so a text another
	// program changed since is told from the app's.
	ownedValues = "owned"
)

// describing are the app's fields about its description, written only
// with it: a description of theirs is not said to be the app's.
var describing = []string{"descriptionBy", "descriptionModel"}

// added is what the app put in the shared properties the last time.
type added map[string][]string

// ownedBefore reads the app's lists of what it added.
func ownedBefore(descs []*node) added {
	out := added{}
	for _, d := range descs {
		for _, k := range d.elems() {
			if k.ns[k.name.Space] == NS {
				out[k.name.Local] = append(out[k.name.Local], items(k)...)
			}
		}
	}
	return out
}

// takeBack takes out of a description what the app put there the last
// time.
func takeBack(d *node, before added, unchanged bool) {
	for _, p := range shared {
		if p.list != "" {
			dropItems(d, p.uri, p.local, before[p.list])
		}
		if before.made(d, p, unchanged) {
			dropProp(d, p.uri, p.local)
		}
	}
}

// made says whether a shared property of a description is the app's to take
// out: a list it made that is left empty, or a text it made that is still
// the one it wrote. A text noted without its sum counts only in a file
// unchanged since.
func (a added) made(d *node, p sharedProp, unchanged bool) bool {
	if p.list != "" {
		prop := d.child(p.uri, p.local)
		return slices.Contains(a[ownedValues], p.name) && (prop == nil || len(items(prop)) == 0)
	}
	for _, noted := range a[ownedValues] {
		name, sum, _ := strings.Cut(noted, " ")
		if name != p.name {
			continue
		}
		if sum == "" {
			return unchanged
		}
		return !slices.ContainsFunc(textsOf(d, p), func(text string) bool { return sumOf(text) != sum })
	}
	return false
}

// textsOf are the texts a description has of a property, as elements or as
// attributes, "" for an empty one.
func textsOf(d *node, p sharedProp) []string {
	var out []string
	for _, k := range d.elems() {
		if !k.is(p.uri, p.local) {
			continue
		}
		if texts := items(k); len(texts) > 0 {
			out = append(out, texts...)
		} else {
			out = append(out, "")
		}
	}
	for _, a := range d.attr {
		if d.attrIs(a, p.uri, p.local) {
			out = append(out, a.Value)
		}
	}
	return out
}

// sumOf is a text's sum as the app's list notes it: the hex MD5 of the text
// without the white space around it, which another program may leave out.
func sumOf(text string) string {
	sum := md5.Sum([]byte(strings.TrimSpace(text)))
	return hex.EncodeToString(sum[:])
}

// sharedProp is a property the photo tools share that the app writes:
// its name as the app's lists note it, its namespace and local name, and
// for a list the app's list of the items it added.
type sharedProp struct {
	name, uri, prefix, local, list string
}

// The shared properties the app writes, in the order it adds them.
var (
	subjectProp      = sharedProp{"dc:subject", nsDC, "dc", "subject", addedSubject}
	hierarchicalProp = sharedProp{"lr:hierarchicalSubject", nsLR, "lr", "hierarchicalSubject", addedHierarchical}
	descriptionProp  = sharedProp{"dc:description", nsDC, "dc", "description", ""}
	sourceProp       = sharedProp{"dc:source", nsDC, "dc", "source", ""}
	relationProp     = sharedProp{"dc:relation", nsDC, "dc", "relation", addedRelation}
	shared           = []sharedProp{subjectProp, hierarchicalProp, descriptionProp, sourceProp, relationProp}
)

// dropOwn takes out every property of the app's namespace.
func dropOwn(d *node) {
	d.kids = dropElems(d.kids, func(k *node) bool { return k.elem && k.ns[k.name.Space] == NS })
	d.attr = slices.DeleteFunc(d.attr, func(a xml.Attr) bool {
		_, decl := declared(a)
		return !decl && a.Name.Space != "" && d.ns[a.Name.Space] == NS
	})
}

// dropItems takes the items out of a list property.
func dropItems(d *node, uri, local string, gone []string) {
	if len(gone) == 0 {
		return
	}
	prop := d.child(uri, local)
	if prop == nil {
		return
	}
	box := container(prop)
	if box == nil {
		return
	}
	box.kids = dropElems(box.kids, func(k *node) bool { return k.is(nsRDF, "li") && slices.Contains(gone, k.textOf()) })
}

// dropProp takes a property out, element or attribute.
func dropProp(d *node, uri, local string) {
	d.kids = dropElems(d.kids, func(k *node) bool { return k.is(uri, local) })
	d.attr = slices.DeleteFunc(d.attr, func(a xml.Attr) bool { return d.attrIs(a, uri, local) })
}

// dropElems takes out the elements gone says to, each with the white
// space before it.
func dropElems(kids []*node, gone func(*node) bool) []*node {
	out := kids[:0:0]
	for _, k := range kids {
		if !gone(k) {
			out = append(out, k)
			continue
		}
		out = trimTail(out)
	}
	return out
}

// isText says a node is text.
func isText(n *node) bool { return !n.elem && !n.raw }

// trimTail takes the white space off the end of the last node when it is
// text, and the node itself when nothing else is left of it.
func trimTail(kids []*node) []*node {
	n := len(kids)
	if n == 0 || !isText(kids[n-1]) {
		return kids
	}
	text := strings.TrimRight(kids[n-1].text, " \t\r\n")
	if text == "" {
		return kids[:n-1]
	}
	kids[n-1] = &node{text: text}
	return kids
}

// container is a list property's rdf:Bag, rdf:Seq or rdf:Alt.
func container(prop *node) *node {
	for _, kind := range []string{"Bag", "Seq", "Alt"} {
		if box := prop.child(nsRDF, kind); box != nil {
			return box
		}
	}
	return nil
}

// items are a list property's items, or a simple one's value.
func items(prop *node) []string {
	box := container(prop)
	if box == nil {
		if text := strings.TrimSpace(prop.textOf()); text != "" {
			return []string{text}
		}
		return nil
	}
	var out []string
	for _, li := range box.elems() {
		if li.is(nsRDF, "li") {
			out = append(out, li.textOf())
		}
	}
	return out
}

// merger puts the app's properties into the first description, looking
// for theirs in every one.
type merger struct {
	desc *node
	all  []*node
	note added // what it adds this time
}

// put writes the packet.
func (m *merger) put(p Packet) {
	m.note = added{}
	m.addItems(subjectProp, p.Subjects)
	m.addItems(hierarchicalProp, p.Hierarchical)
	described := p.Description != "" && !m.has(nsDC, "description")
	if described {
		m.addAlt(nsDC, "dc", "description", p.Description)
		m.madeText(descriptionProp, p.Description)
	}
	if p.Source != "" && !m.has(nsDC, "source") {
		m.addSimple(nsDC, "dc", "source", p.Source)
		m.madeText(sourceProp, p.Source)
	}
	m.addItems(relationProp, p.Relations)
	for _, f := range p.Own {
		if described || !slices.Contains(describing, f.Name) {
			m.addSimple(NS, Prefix, f.Name, f.Value)
		}
	}
	for _, list := range []string{addedSubject, addedHierarchical, addedRelation, ownedValues} {
		if len(m.note[list]) > 0 {
			m.addBag(NS, Prefix, list, m.note[list])
		}
	}
}

// has says a description holds the property, as an element or attribute.
func (m *merger) has(uri, local string) bool {
	for _, d := range m.all {
		if d.child(uri, local) != nil || slices.ContainsFunc(d.attr, func(a xml.Attr) bool { return d.attrIs(a, uri, local) }) {
			return true
		}
	}
	return false
}

// addItems adds to a list property the items it lacks, noting them.
func (m *merger) addItems(sp sharedProp, want []string) {
	var prop *node
	for _, d := range m.all {
		if prop = d.child(sp.uri, sp.local); prop != nil {
			break
		}
	}
	if prop == nil || container(prop) == nil {
		if prop != nil || len(want) == 0 {
			return // theirs is not a list: left as it is
		}
		prop = m.addBag(sp.uri, sp.prefix, sp.local, nil)
		m.made(sp)
	}
	have := items(prop)
	box := container(prop)
	for _, item := range want {
		if !slices.Contains(have, item) {
			m.addChild(box, m.elem(nsRDF, "rdf", "li", item))
			have = append(have, item)
			m.note[sp.list] = append(m.note[sp.list], item)
		}
	}
}

// made notes a property the app made, taken out when it writes the file
// again with nothing for it.
func (m *merger) made(sp sharedProp) {
	m.note[ownedValues] = append(m.note[ownedValues], sp.name)
}

// madeText notes a property of a single text the app made, with its sum.
func (m *merger) madeText(sp sharedProp, text string) {
	m.note[ownedValues] = append(m.note[ownedValues], sp.name+" "+sumOf(text))
}

// addBag adds a list property holding the items.
func (m *merger) addBag(uri, prefix, local string, list []string) *node {
	prop := m.elem(uri, prefix, local, "")
	box := m.elem(nsRDF, "rdf", "Bag", "")
	m.addChild(m.desc, prop)
	m.addChild(prop, box)
	for _, item := range list {
		m.addChild(box, m.elem(nsRDF, "rdf", "li", item))
	}
	return prop
}

// addAlt adds a language alternative with its x-default.
func (m *merger) addAlt(uri, prefix, local, text string) {
	prop := m.elem(uri, prefix, local, "")
	box := m.elem(nsRDF, "rdf", "Alt", "")
	li := m.elem(nsRDF, "rdf", "li", text)
	li.attr = []xml.Attr{{Name: xml.Name{Space: "xml", Local: "lang"}, Value: "x-default"}}
	m.addChild(m.desc, prop)
	m.addChild(prop, box)
	m.addChild(box, li)
}

// addSimple adds a property of one value.
func (m *merger) addSimple(uri, prefix, local, value string) {
	m.addChild(m.desc, m.elem(uri, prefix, local, value))
}

// elem is a new element of the namespace, with its text, declaring the
// namespace on the description when it is not in scope there.
func (m *merger) elem(uri, prefix, local, text string) *node {
	n := &node{elem: true, name: xml.Name{Space: m.prefixFor(uri, prefix), Local: local}, ns: m.desc.ns}
	if text != "" {
		n.kids = []*node{{text: text}}
	}
	return n
}

// prefixFor is a prefix the description has for the namespace, declaring
// want (or want with a number, when taken) when it has none.
func (m *merger) prefixFor(uri, want string) string {
	if m.desc.ns[want] == uri {
		return want
	}
	for _, prefix := range slices.Sorted(maps.Keys(m.desc.ns)) {
		if m.desc.ns[prefix] == uri && prefix != "" {
			return prefix
		}
	}
	prefix := want
	for i := 2; m.taken(prefix); i++ {
		prefix = want + strconv.Itoa(i)
	}
	m.desc.attr = append(m.desc.attr, xml.Attr{Name: xml.Name{Space: xmlnsPrefix, Local: prefix}, Value: uri})
	m.desc.ns = scope(m.desc.ns, []xml.Attr{{Name: xml.Name{Space: xmlnsPrefix, Local: prefix}, Value: uri}})
	return prefix
}

// taken says the description has the prefix declared, for any namespace.
func (m *merger) taken(prefix string) bool {
	_, ok := m.desc.ns[prefix]
	return ok
}

// addChild adds an element at the end of another, on a line of its own
// indented one more than its parent's last line.
func (m *merger) addChild(parent, child *node) {
	indent := closingIndent(parent)
	inner := indent + " "
	kids := trimTail(parent.kids)
	child.depth = parent.depth + 1
	parent.kids = append(kids, &node{text: "\n" + inner}, child, &node{text: "\n" + indent})
}

// closingIndent is the white space before an element's end tag: what is
// after the last line end of the text it ends with, else as deep as it is.
func closingIndent(n *node) string {
	if k := len(n.kids); k > 0 && isText(n.kids[k-1]) {
		text := n.kids[k-1].text
		if i := strings.LastIndexByte(text, '\n'); i >= 0 && strings.Trim(text[i+1:], " \t") == "" {
			return text[i+1:]
		}
	}
	return strings.Repeat(" ", max(n.depth-1, 0))
}
