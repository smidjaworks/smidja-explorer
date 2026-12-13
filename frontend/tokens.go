package frontend

import _ "embed"

// Tokens is the design system's token stylesheet, src/ui/tokens.css: the
// colours, type and spacing as CSS variables, light and dark. The app puts
// it first in the document of an extension's canvas component, so the
// component may look like the app (ADR 0072, board 199).
//
//go:embed src/ui/tokens.css
var Tokens string
