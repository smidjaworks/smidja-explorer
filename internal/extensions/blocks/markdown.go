package blocks

import (
	"regexp"
	"strconv"
	"strings"
)

// Node is an element of a text block's Markdown subset, drawn by the
// interface as elements, never as HTML.
type Node struct {
	Kind     string `json:"kind"`
	Text     string `json:"text,omitempty"`
	Href     string `json:"href,omitempty"`
	Start    int    `json:"start,omitempty"`
	Children []Node `json:"children,omitempty"`
}

// The kinds of a Node.
const (
	NodeParagraph = "paragraph" // Children inline
	NodeBullets   = "bullets"   // Children items
	NodeNumbers   = "numbers"   // Children items, from Start (1 when 0)
	NodeItem      = "item"      // Children inline
	NodeText      = "text"      // Text
	NodeStrong    = "strong"    // Children inline
	NodeEm        = "em"        // Children inline
	NodeCode      = "code"      // Text
	NodeLink      = "link"      // Href, an http or https address; Children inline
)

// maxInline is how deep emphasis nests before the rest is plain text.
const maxInline = 4

var (
	bulletLine = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	numberLine = regexp.MustCompile(`^\s*(\d{1,9})[.)]\s+(.*)$`)
)

// Markdown parses the subset: paragraphs, one level of bullets or numbers,
// bold, italic, code and http links. Anything else (headings, images,
// tables, HTML) stays its plain text.
func Markdown(s string) []Node {
	var md mdBlocks
	for _, line := range strings.Split(s, "\n") {
		md.line(line)
	}
	md.flush()
	return md.out
}

// mdBlocks gathers the blocks line by line: the open paragraph or list.
type mdBlocks struct {
	out   []Node
	para  []string
	list  *Node
	items [][]string
}

func (m *mdBlocks) line(line string) {
	if strings.TrimSpace(line) == "" {
		m.flush()
		return
	}
	if g := bulletLine.FindStringSubmatch(line); g != nil {
		m.item(NodeBullets, 0, g[1])
		return
	}
	if g := numberLine.FindStringSubmatch(line); g != nil {
		n, _ := strconv.Atoi(g[1])
		m.item(NodeNumbers, n, g[2])
		return
	}
	if m.list != nil {
		last := len(m.items) - 1
		m.items[last] = append(m.items[last], strings.TrimSpace(line))
		return
	}
	m.para = append(m.para, strings.TrimSpace(line))
}

// item starts a list item, a new list when the kind changes.
func (m *mdBlocks) item(kind string, n int, text string) {
	if m.list == nil || m.list.Kind != kind {
		m.flush()
		m.list = &Node{Kind: kind}
		if kind == NodeNumbers && n != 1 {
			m.list.Start = n
		}
	}
	m.items = append(m.items, []string{text})
}

// flush closes the open paragraph or list.
func (m *mdBlocks) flush() {
	if len(m.para) > 0 {
		m.out = append(m.out, Node{Kind: NodeParagraph, Children: inline(strings.Join(m.para, " "), 0, false)})
		m.para = nil
	}
	if m.list != nil {
		for _, it := range m.items {
			m.list.Children = append(m.list.Children, Node{Kind: NodeItem, Children: inline(strings.Join(it, " "), 0, false)})
		}
		m.out = append(m.out, *m.list)
		m.list, m.items = nil, nil
	}
}

// inlines gathers inline nodes, joining runs of text.
type inlines struct {
	out  []Node
	text strings.Builder
}

func (in *inlines) add(n Node) {
	in.flush()
	in.out = append(in.out, n)
}

func (in *inlines) flush() {
	if in.text.Len() > 0 {
		in.out = append(in.out, Node{Kind: NodeText, Text: in.text.String()})
		in.text.Reset()
	}
}

// inline parses a line's emphasis, code and links; inLink keeps a link's
// words free of links.
func inline(s string, depth int, inLink bool) []Node {
	if depth > maxInline {
		return []Node{{Kind: NodeText, Text: s}}
	}
	var in inlines
	for i := 0; i < len(s); {
		n, next := span(s, i, depth, inLink)
		if next > i && n.Kind == NodeText {
			in.text.WriteString(n.Text)
			i = next
			continue
		}
		if next > i {
			in.add(n)
			i = next
			continue
		}
		if s[i] == '\\' && i+1 < len(s) && strings.IndexByte(`\*_[]()!`+"`", s[i+1]) >= 0 {
			i++
		}
		in.text.WriteByte(s[i])
		i++
	}
	in.flush()
	return in.out
}

// span reads a code, emphasis or link starting at i; next is i when none.
func span(s string, i, depth int, inLink bool) (Node, int) {
	switch {
	case s[i] == '`':
		if j := strings.IndexByte(s[i+1:], '`'); j > 0 {
			return Node{Kind: NodeCode, Text: s[i+1 : i+1+j]}, i + j + 2
		}
	case strings.HasPrefix(s[i:], "**"):
		if j := strings.Index(s[i+2:], "**"); j > 0 {
			return Node{Kind: NodeStrong, Children: inline(s[i+2:i+2+j], depth+1, inLink)}, i + j + 4
		}
	case s[i] == '*' || s[i] == '_':
		return emphasis(s, i, depth, inLink)
	case s[i] == '!' && strings.HasPrefix(s[i+1:], "["):
		if _, _, end := link(s, i+1); end > 0 {
			return Node{Kind: NodeText, Text: s[i:end]}, end
		}
	case s[i] == '[' && !inLink:
		if label, href, end := link(s, i); end > 0 && isWebLink(href) {
			return Node{Kind: NodeLink, Href: href, Children: inline(label, depth+1, true)}, end
		}
	}
	return Node{}, i
}

// emphasis reads *italic* or _italic_; an underscore inside a word is text.
func emphasis(s string, i, depth int, inLink bool) (Node, int) {
	mark := s[i]
	if i+1 >= len(s) || s[i+1] == ' ' || (mark == '_' && i > 0 && isWordByte(s[i-1])) {
		return Node{}, i
	}
	j := strings.IndexByte(s[i+1:], mark)
	if j <= 0 {
		return Node{}, i
	}
	end := i + 1 + j
	if mark == '_' && end+1 < len(s) && isWordByte(s[end+1]) {
		return Node{}, i
	}
	return Node{Kind: NodeEm, Children: inline(s[i+1:end], depth+1, inLink)}, end + 1
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b >= 0x80
}

// link reads [label](href) at i; end is 0 when it is not one.
func link(s string, i int) (label, href string, end int) {
	rb := strings.IndexByte(s[i:], ']')
	if rb <= 1 || !strings.HasPrefix(s[i+rb:], "](") {
		return "", "", 0
	}
	rest := s[i+rb+2:]
	paren := strings.IndexByte(rest, ')')
	if paren < 0 {
		return "", "", 0
	}
	return s[i+1 : i+rb], strings.TrimSpace(rest[:paren]), i + rb + 2 + paren + 1
}
