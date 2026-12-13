package userguide

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

// Chapter is one chapter of docs/guide/outline.md: its English name and its articles' file names in order.
type Chapter struct {
	Key   string
	Files []string
}

// Outline is docs/guide/outline.md read: the chapters in order.
type Outline struct {
	Chapters []Chapter
}

// Has reports whether the outline names an article by its file name.
func (o Outline) Has(file string) bool {
	for _, c := range o.Chapters {
		for _, f := range c.Files {
			if f == file {
				return true
			}
		}
	}
	return false
}

// Front is an article's header (docs/guide/style.md).
type Front struct {
	ID             string
	Title          string
	Chapter        string
	Lead           string
	Version        string
	Minutes        int
	TranslatedFrom string
}

// Article is one article of the guide in one language: its header and its Markdown body.
type Article struct {
	File  string
	Lang  string
	Front Front
	Body  []byte
}

var (
	chapterLine = regexp.MustCompile(`^## \d+\. (.+)$`)
	articleCell = regexp.MustCompile("^\\| [^|]*\\(`([a-z0-9-]+)`(?:, written)?\\)")
)

// ReadOutline reads the chapters and their articles from outline.md: a chapter is a "## N. Name" heading, an
// article a table row whose first cell ends with its file name in backticks.
func ReadOutline(src []byte) (Outline, error) {
	var o Outline
	sc := bufio.NewScanner(bytes.NewReader(src))
	for sc.Scan() {
		line := sc.Text()
		if m := chapterLine.FindStringSubmatch(line); m != nil {
			o.Chapters = append(o.Chapters, Chapter{Key: m[1]})
			continue
		}
		m := articleCell.FindStringSubmatch(line)
		if m == nil || len(o.Chapters) == 0 {
			continue
		}
		last := &o.Chapters[len(o.Chapters)-1]
		last.Files = append(last.Files, m[1])
	}
	if len(o.Chapters) == 0 {
		return o, errors.New("outline: no chapters")
	}
	return o, sc.Err()
}

// SplitFront parts a Markdown file into its header's lines and its body, the bytes after the closing "---".
func SplitFront(src []byte) (map[string]string, []byte, error) {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(src, []byte("---\n")) {
		return nil, nil, errors.New("no header")
	}
	end := bytes.Index(src[4:], []byte("\n---\n"))
	if end < 0 {
		return nil, nil, errors.New("header not closed")
	}
	head := src[4 : 4+end]
	body := src[4+end+5:]
	fields := map[string]string{}
	for _, line := range strings.Split(string(head), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, nil, fmt.Errorf("header line %q", line)
		}
		fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return fields, body, nil
}

// BodyHash is what a Czech article's translatedFrom holds: the SHA-256 of the English article's body.
func BodyHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// ReadArticle reads docs/guide/<lang>/<file>.md.
func ReadArticle(fsys fs.FS, lang, file string) (Article, error) {
	src, err := fs.ReadFile(fsys, lang+"/"+file+".md")
	if err != nil {
		return Article{}, err
	}
	fields, body, err := SplitFront(src)
	if err != nil {
		return Article{}, fmt.Errorf("%s/%s.md: %w", lang, file, err)
	}
	minutes, err := strconv.Atoi(fields["minutes"])
	if err != nil {
		return Article{}, fmt.Errorf("%s/%s.md: minutes: %w", lang, file, err)
	}
	front := Front{
		ID: fields["id"], Title: fields["title"], Chapter: fields["chapter"], Lead: fields["lead"],
		Version: fields["version"], Minutes: minutes, TranslatedFrom: fields["translatedFrom"],
	}
	return Article{File: file, Lang: lang, Front: front, Body: body}, nil
}

// Written lists the outline's articles written in English, in the outline's order.
func Written(fsys fs.FS, o Outline) []string {
	var files []string
	for _, c := range o.Chapters {
		for _, f := range c.Files {
			if _, err := fs.Stat(fsys, "en/"+f+".md"); err == nil {
				files = append(files, f)
			}
		}
	}
	return files
}

// ChapterOf names the outline chapter an article's file is in.
func (o Outline) ChapterOf(file string) string {
	for _, c := range o.Chapters {
		for _, f := range c.Files {
			if f == file {
				return c.Key
			}
		}
	}
	return ""
}
