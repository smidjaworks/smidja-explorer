package window

import (
	"encoding/json"
	"os"
	"path/filepath"

	"reflib/internal/app/base"
)

// WindowPlaceName is the file in the data folder that holds where the
// window was.
const WindowPlaceName = "window.json"

// Area is a rectangle on the desktop, in the units the window reports.
type Area struct {
	X, Y, Width, Height int
}

// WindowPlace is where the window was when the app last closed: its normal
// bounds, and whether it was maximised over them.
type WindowPlace struct {
	Bounds    Area `json:"bounds"`
	Maximised bool `json:"maximised"`
}

// grip is how much of the window must be on a screen for the owner to take
// hold of it.
const grip = 100

// LoadWindowPlace reads the place saved in dataDir. It returns false when
// there is none, or it cannot be read.
func LoadWindowPlace(dataDir string) (WindowPlace, bool) {
	data, err := os.ReadFile(filepath.Join(dataDir, WindowPlaceName))
	if err != nil {
		return WindowPlace{}, false
	}
	var p WindowPlace
	if json.Unmarshal(data, &p) != nil || p.Bounds.Width <= 0 || p.Bounds.Height <= 0 {
		return WindowPlace{}, false
	}
	return p, true
}

// Save writes the place to dataDir, whole or not at all.
func (p WindowPlace) Save(dataDir string) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return base.WriteReplace(dataDir, filepath.Join(dataDir, WindowPlaceName), data)
}

// OnScreen is whether the top of the window, where it is dragged, lies far
// enough inside one of the work areas: a place saved on a screen that is
// gone is not used.
func (p WindowPlace) OnScreen(areas []Area) bool {
	top := Area{X: p.Bounds.X, Y: p.Bounds.Y, Width: p.Bounds.Width, Height: min(p.Bounds.Height, grip)}
	for _, a := range areas {
		w := min(top.X+top.Width, a.X+a.Width) - max(top.X, a.X)
		h := min(top.Y+top.Height, a.Y+a.Height) - max(top.Y, a.Y)
		if w >= min(grip, top.Width) && h >= min(grip/2, top.Height) {
			return true
		}
	}
	return false
}
