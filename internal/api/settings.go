package api

// Settings

type SettingsDTO struct {
	ShowHidden   bool     `json:"showHidden"` // list hidden and system files
	LibraryDirs  []string `json:"libraryDirs"`
	DataDir      string   `json:"dataDir"`
	ThumbSize    int      `json:"thumbSize"` // the normal size; the large size is twice this (ADR 0026)
	ThumbQuality int      `json:"thumbQuality"`
	Theme        string   `json:"theme"` // "system" (default), "light", "dark"
	// Exclusions (ADR 0025).
	ExcludedDirs    []string `json:"excludedDirs"`    // subfolders of library folders left out
	ExcludePatterns []string `json:"excludePatterns"` // name wildcards, * and ?
	// Tabs is the UI's own record of the open tabs (ADR 0022). The Go side
	// stores and returns it without reading it.
	Tabs string `json:"tabs"`
	// AllowDelete lets the owner move files to the recycle bin from the app.
	// Off until the owner turns it on (ADR 0033).
	AllowDelete bool `json:"allowDelete"`
	RemoteOn    bool `json:"remoteOn"`
}

type SettingsAPI interface {
	Get() (SettingsDTO, error)
	Set(s SettingsDTO) error
	// PickFolder opens the native folder dialog. Empty means cancelled.
	PickFolder(title string) (string, error)
	// AddLibraryDir refuses a folder on a network or removable drive, and
	// the data folder or a parent of it (ADR 0025).
	AddLibraryDir(path string) error
	RemoveLibraryDir(path string) error
}
