package extensions

// Why a place's view is asked for (core hooks §2; the explorer profile
// adds file, the viewer's file changed).
const (
	WhyShown   = "shown"
	WhyRefresh = "refresh"
	WhyAgain   = "again"
	WhyFile    = "file"
)

// The themes a view is asked for, for an image the tool draws.
const (
	ThemeLight = "light"
	ThemeDark  = "dark"
)

// ViewRequest is view's data (core hooks §2, profile §4): the place's id
// from the manifest, a tab's aim, the last view's state, the place's width
// in CSS pixels, the theme, why it is asked, and for a viewer place the
// file shown.
type ViewRequest struct {
	Place string     `json:"place"`
	Aim   string     `json:"aim,omitempty"`
	State string     `json:"state,omitempty"`
	Width int        `json:"width,omitzero"`
	Theme string     `json:"theme,omitempty"`
	Why   string     `json:"why"`
	File  *GivenFile `json:"file,omitempty"`
}
