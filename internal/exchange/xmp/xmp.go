// Package xmp is the XMP sidecar beside a picture (ADR 0061 §5, ADR
// 0066): a view of the picture's facts in the properties the photo tools
// share — tags as dc:subject and lr:hierarchicalSubject, the description
// as dc:description, the post as dc:source, the other steps of its
// sequence as dc:relation — and the app's own in its namespace. Another
// tool's file is merged, never replaced: every element and attribute the
// app does not own is kept as it was, byte for byte where it can be; the
// shared lists get the app's items added, never theirs removed; a value
// of theirs is never written over, nor is one of the app's they changed
// since. What the app added is listed in its own namespace, a text with its
// sum, so writing the file again takes back only that. Pure: it
// reads and writes bytes, never a file.
//
// The app's namespace is http://reflib.invalid/ns/1.0/. Golden files,
// fuzzed. The job is internal/app/feature/metafiles/metafilesxmp.go.
package xmp

import (
	"errors"
	"strconv"
	"strings"

	"reflib/internal/conv"
	"reflib/internal/exchange/facts"
)

// The namespaces, by URI. NS is the app's own: it never changes, whatever
// the app is called; Prefix may follow the app's name, as a prefix is not
// what a reader goes by.
const (
	NS        = "http://reflib.invalid/ns/1.0/"
	Prefix    = "reflib"
	nsX       = "adobe:ns:meta/"
	nsRDF     = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	nsDC      = "http://purl.org/dc/elements/1.1/"
	nsLR      = "http://ns.adobe.com/lightroom/1.0/"
	nsXML     = "http://www.w3.org/XML/1998/namespace"
	maxPacket = 4 << 20 // the largest .xmp read: a sidecar is a few kilobytes
	// xmlnsPrefix is the prefix of an attribute declaring a namespace.
	xmlnsPrefix = "xmlns"
)

// ErrNotXMP says the bytes are not an XMP packet the app can merge into.
var ErrNotXMP = errors.New("not an XMP packet")

// Packet is what the app writes of a picture: the shared properties and
// its own.
type Packet struct {
	Subjects     []string // dc:subject, the confirmed tags' names
	Hierarchical []string // lr:hierarchicalSubject, Kind|Name
	Description  string   // dc:description, x-default
	Source       string   // dc:source, the post's address
	Relations    []string // dc:relation, the other steps' file names
	// The app's own properties, by local name, in order.
	Own []Field
}

// Field is one simple property of the app's namespace.
type Field struct {
	Name  string
	Value string
}

// allowed is a character as XML 1.0 lets a document hold it: a space for a
// control character, as text copied from an office program or a PDF may
// carry, and for the few others no reader takes, not even escaped.
func allowed(r rune) rune {
	switch {
	case r == '\t', r == '\n', r == '\r',
		r >= 0x20 && r <= 0xD7FF, r >= 0xE000 && r <= 0xFFFD, r >= 0x10000 && r <= 0x10FFFF:
		return r
	}
	return ' '
}

// readable is the packet with every text as XML allows it.
func (p Packet) readable() Packet {
	text := func(s string) string { return strings.Map(allowed, s) }
	p.Subjects, p.Hierarchical = conv.Map(p.Subjects, text), conv.Map(p.Hierarchical, text)
	p.Relations = conv.Map(p.Relations, text)
	p.Description, p.Source = text(p.Description), text(p.Source)
	p.Own = conv.Map(p.Own, func(f Field) Field { return Field{f.Name, text(f.Value)} })
	return p
}

// Of is a picture's facts as the XMP sidecar carries them: what was built
// of them, confirmed tags only.
func Of(f facts.File) Packet {
	var p Packet
	for _, t := range f.Confirmed() {
		p.Subjects = appendOnce(p.Subjects, t.Name)
		p.Hierarchical = appendOnce(p.Hierarchical, t.Path())
	}
	if d := f.Description; d != nil {
		p.Description = d.Text
		p.Own = append(p.Own, Field{"descriptionBy", d.By})
		if d.Model != "" {
			p.Own = append(p.Own, Field{"descriptionModel", d.Model})
		}
	}
	p.Source = sourceOf(f)
	if f.Note != "" {
		p.Own = append(p.Own, Field{"note", f.Note})
	}
	if s := f.Sequence; s != nil {
		p.Relations = s.Others()
		p.Own = append(p.Own, Field{"sequence", s.UID}, Field{"sequenceName", s.Name},
			Field{"step", strconv.Itoa(s.Step)}, Field{"steps", strconv.Itoa(s.Steps)})
		if s.Role != "" {
			p.Own = append(p.Own, Field{"role", s.Role})
		}
	}
	return p
}

// sourceOf is the address of the post the picture came from: the first
// linked post's, else the page the system recorded it was saved from.
func sourceOf(f facts.File) string {
	for _, s := range f.Sources {
		if s.PostURL != "" {
			return s.PostURL
		}
	}
	if f.Origin != nil {
		return f.Origin.ReferrerURL
	}
	return ""
}

// New is a new sidecar holding the packet.
func New(p Packet) []byte {
	out, err := Merge([]byte(empty), p)
	if err != nil {
		panic("xmp: the empty packet does not read: " + err.Error())
	}
	return out
}

// empty is the packet a new sidecar starts from.
const empty = "<?xpacket begin=\"\uFEFF\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>\n" +
	"<x:xmpmeta xmlns:x=\"adobe:ns:meta/\">\n" +
	" <rdf:RDF xmlns:rdf=\"http://www.w3.org/1999/02/22-rdf-syntax-ns#\">\n" +
	"  <rdf:Description rdf:about=\"\">\n" +
	"  </rdf:Description>\n" +
	" </rdf:RDF>\n" +
	"</x:xmpmeta>\n" +
	"<?xpacket end=\"w\"?>\n"

// appendOnce appends s unless the list has it.
func appendOnce(list []string, s string) []string {
	for _, have := range list {
		if have == s {
			return list
		}
	}
	return append(list, s)
}
