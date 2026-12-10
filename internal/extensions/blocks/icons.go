package blocks

import "slices"

// icons are the names of the design system's icons as the interface draws
// them (frontend/src/ui/Icon.tsx, ICONS), sorted; a test keeps them in step.
var icons = []string{
	"alert", "arrow-left", "arrow-right", "arrow-up", "book", "bookmark", "box",
	"brush", "camera", "check", "chevron-down", "chevron-left", "chevron-right",
	"close", "cloud", "dimensions", "download", "exit-full-screen", "eye", "file",
	"film", "find-similar", "flag", "flip-horizontal", "flip-vertical", "folder",
	"full-screen", "heart", "heart-filled", "help", "home", "image", "images",
	"info", "layers", "lock", "mask", "maximise", "menu", "minimise", "palette",
	"pause", "pencil", "pin", "play", "plus", "restore", "rotate-left",
	"rotate-right", "search", "sparkle", "star", "tag", "target", "trash", "user",
	"users", "zoom-in", "zoom-out",
}

// isIcon reports an icon the design system has.
func isIcon(name string) bool {
	_, ok := slices.BinarySearch(icons, name)
	return ok
}
