package api

import "context"

// An extension's background line (step 3.4; docs/design/extensions/hooks.md
// §5): source.find asked of the files in its scope with no settled site,
// one a call, paced by the manifest's perMinute, while the owner has it on.
// Off by default; one line of the Queue per extension.

// JobExtensionFind is the Queue's line of an extension's background
// source.find: its Model the extension's ID, Done of Total the files asked
// of those due when the pass began, Pending those left.
const JobExtensionFind = "extension_find"

// JobExtensionPreview is the Queue's line of an extension that makes the
// pictures of files (file.preview): its Model the extension's ID, Done of
// Total the files asked of those due when the pass began.
const JobExtensionPreview = "extension_preview"

// ReasonExtensionNoBackground: the extension does not offer source.find in
// the background (its manifest's sourceFind.background); values: id.
const ReasonExtensionNoBackground = "extension_no_background"

// ExtensionBackground is an extension's background line as its page shows it.
type ExtensionBackground struct {
	// Offered says its manifest serves source.find in the background.
	Offered bool `json:"offered"`
	// On says the owner switched the line on; it runs only while the
	// extension is on and granted sources.claim.
	On bool `json:"on"`
	// PerMinute is how many files a minute it is asked about at most.
	PerMinute int `json:"perMinute"`
}

// ExtensionBackgroundAPI switches the background lines (step 3.4): part of
// ExtensionService.
type ExtensionBackgroundAPI interface {
	// SetBackground switches the background line of the extension id on or
	// off. On is refused for one that does not offer it
	// (ReasonExtensionNoBackground) or is not granted sources.claim
	// (ReasonExtensionDenied).
	SetBackground(ctx context.Context, id string, on bool) error
}
