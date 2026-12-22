// Package guidetab is the user guide in the app's Guide tab (boards 138 to
// 142, ADR 0064): the articles of docs/guide, built into the app in English
// and Czech, read once a language into the blocks the UI draws with the design
// system's components (guide.go; parse.go the blocks, runs.go the text in
// them), the guide's search and the words it marks (search.go, marks.go,
// over internal/userguide's match), and GuideService with the pictures' route
// (service.go). The site draws the same files for the web (internal/productsite).
package guidetab
