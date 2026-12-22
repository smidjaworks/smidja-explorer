package productsite

import (
	"html/template"
	"strconv"
	"strings"
)

// icons are the design system's icons the site draws, the same shapes as frontend/src/ui/Icon.tsx (a test
// holds them in step): each an SVG element's name and its attributes.
var icons = map[string][]string{
	"search":        {`<circle cx="7" cy="7" r="4.5"/>`, `<path d="M10.5 10.5 14 14"/>`},
	"close":         {`<path d="M4 4l8 8M12 4l-8 8"/>`},
	"pause":         {`<path d="M5.5 3.5v9M10.5 3.5v9"/>`},
	"play":          {`<path d="M5.5 3.5v9L12 8z"/>`},
	"check":         {`<path d="M3.5 8.5 6.5 11.5 12.5 4.5"/>`},
	"chevron-down":  {`<path d="M4 6l4 4 4-4"/>`},
	"chevron-right": {`<path d="M6 4l4 4-4 4"/>`},
	"chevron-left":  {`<path d="M10 4 6 8l4 4"/>`},
	"book":          {`<path d="M8 4.5C6.8 3.5 5 3 2.5 3v9.5c2.5 0 4.3.5 5.5 1.5 1.2-1 3-1.5 5.5-1.5V3C11 3 9.2 3.5 8 4.5zM8 4.5V14"/>`},
	download:        {`<path d="M8 2.5v8M4.5 7 8 10.5 11.5 7M3 13.5h10"/>`},
	"sparkle":       {`<path d="M8 2.5c.4 3 1.5 4.6 5.5 5.5-4 .9-5.1 2.5-5.5 5.5-.4-3-1.5-4.6-5.5-5.5 4-.9 5.1-2.5 5.5-5.5z"/>`},
	"alert":         {`<path d="M8 2.5 14 13H2z"/>`, `<path d="M8 6.5v3M8 11.5v.01"/>`},
	"info":          {`<circle cx="8" cy="8" r="5.5"/>`, `<path d="M8 7.5V11M8 5.2v.01"/>`},
	"menu":          {`<path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h11"/>`},
	"folder":        {`<path d="M2 4.5h4l1.5 1.5H14v6.5H2z"/>`},
	"palette": {
		`<path d="M8 2.5a5.5 5.5 0 0 0 0 11c1 0 1.5-.6 1.5-1.4 0-1 .7-1.6 1.6-1.6h1a1.9 1.9 0 0 0 1.4-1.9A5.8 5.8 0 0 0 8 2.5z"/>`,
		`<circle cx="5.5" cy="7.8" r="0.5"/>`, `<circle cx="7" cy="5.4" r="0.5"/>`, `<circle cx="9.8" cy="5.6" r="0.5"/>`,
	},
	"extension": {`<path d="M3 5.5h2.2a1.3 1.3 0 1 1 2.6 0H10v2.2a1.3 1.3 0 1 1 0 2.6V13H7.8a1.3 1.3 0 1 0-2.6 0H3V10.3a1.3 1.3 0 1 0 0-2.6z"/>`},
	"film":      {`<rect x="2.5" y="2.5" width="11" height="11" rx="1.5"/>`, `<path d="M5.5 2.5v11M10.5 2.5v11M2.5 6h3M2.5 10h3M10.5 6h3M10.5 10h3"/>`},
	"terminal":  {`<rect x="2" y="3" width="12" height="10" rx="1.5"/>`, `<path d="m4.5 6.5 2 1.5-2 1.5M8 10h3"/>`},
	"layers":    {`<path d="M8 2.5l5.5 3L8 8.5l-5.5-3zM2.5 8.5 8 11.5l5.5-3M2.5 11 8 14l5.5-3"/>`},
}

// Icon draws one of the design system's icons at its size in pixels, as the Icon component does.
func Icon(name string, size int) template.HTML {
	parts, ok := icons[name]
	if !ok {
		panic("site: no icon " + name)
	}
	n := strconv.Itoa(size)
	return template.HTML(`<svg class="ap-icon" width="` + n + `" height="` + n +
		`" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` +
		strings.Join(parts, "") + `</svg>`)
}
