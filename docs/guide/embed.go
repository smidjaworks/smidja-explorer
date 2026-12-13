// Package guide holds the user guide's sources for the app to embed: the
// outline, the articles in English and Czech and their pictures. The Guide tab
// reads them (internal/app/feature/guidetab, ADR 0064); the site builds the
// guide on the web from the same files on disk (cmd/site).
package guide

import "embed"

// Files is docs/guide as the app carries it: outline.md, en/ and cs/ with one
// Markdown file an article, and img/<lang>/ with their pictures.
//
//go:embed outline.md en/*.md cs/*.md img
var Files embed.FS
