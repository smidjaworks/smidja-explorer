package site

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
	"check":         {`<path d="M3.5 8.5 6.5 11.5 12.5 4.5"/>`},
	"chevron-down":  {`<path d="M4 6l4 4 4-4"/>`},
	"chevron-right": {`<path d="M6 4l4 4-4 4"/>`},
	"chevron-left":  {`<path d="M10 4 6 8l4 4"/>`},
	"book":          {`<path d="M8 4.5C6.8 3.5 5 3 2.5 3v9.5c2.5 0 4.3.5 5.5 1.5 1.2-1 3-1.5 5.5-1.5V3C11 3 9.2 3.5 8 4.5zM8 4.5V14"/>`},
	"download":      {`<path d="M8 2.5v8M4.5 7 8 10.5 11.5 7M3 13.5h10"/>`},
	"sparkle":       {`<path d="M8 2.5c.4 3 1.5 4.6 5.5 5.5-4 .9-5.1 2.5-5.5 5.5-.4-3-1.5-4.6-5.5-5.5 4-.9 5.1-2.5 5.5-5.5z"/>`},
	"alert":         {`<path d="M8 2.5 14 13H2z"/>`, `<path d="M8 6.5v3M8 11.5v.01"/>`},
	"info":          {`<circle cx="8" cy="8" r="5.5"/>`, `<path d="M8 7.5V11M8 5.2v.01"/>`},
	"menu":          {`<path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h11"/>`},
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
