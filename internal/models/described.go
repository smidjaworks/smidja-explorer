package models

import (
	"errors"
	"net/url"
	"strings"
)

// What a catalogue entry tells a person (ADR 0047 §11, 0059 §2): what the
// model is, its card's page, each licence's own page, and how to get its
// files by hand. The built-in and the fetched catalogue are held to the
// same rules; docs/models.md is written from them (cmd/modeldocs).

// aboutMax is the most an entry's About may hold: three plain sentences.
const aboutMax = 480

// describedValid says what an entry lacks of what it tells a person, or
// nil.
func (e CatalogueEntry) describedValid() error {
	switch {
	case !plainText(e.About, aboutMax):
		return errors.New("no description, or not one to three plain sentences")
	case !page(e.Homepage):
		return errors.New("no https address of its model card")
	case !plainText(e.Manual, 2*aboutMax):
		return errors.New("no line on getting its files by hand")
	}
	return nil
}

// plainText is text on one line, not empty, at most limit bytes, ending
// a sentence.
func plainText(text string, limit int) bool {
	t := strings.TrimSpace(text)
	return t != "" && t == text && len(t) <= limit && !strings.ContainsAny(t, "\r\n\t") && strings.HasSuffix(t, ".")
}

// page says whether text is an https address of a page; unlike a
// download's, on any host, as the app only shows it.
func page(text string) bool {
	u, err := url.Parse(text)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}
