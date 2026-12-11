package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// liveIcon is the extension's icon, a plain square the marketplace accepts.
const liveIcon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="3" y="3" width="18" height="18" rx="4" fill="#4a6fa5"/></svg>
`

// liveServer is the entry its manifest names; the check never runs it.
const liveServer = `// The market live check's extension: it does nothing.
`

// writeExtension writes the extension's folder at version v.
func writeExtension(dir, v string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest, err := json.MarshalIndent(liveManifest(v), "", "  ")
	if err != nil {
		return err
	}
	files := map[string]string{
		"extension.json": string(manifest) + "\n",
		"icon.svg":       liveIcon,
		"server.mjs":     liveServer,
		"README.md":      "# Market check\n\nThe market live check's extension (smidja explorer's docs/build.md); it does nothing.\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func liveManifest(v string) map[string]any {
	permissions := []string{"ui.command"}
	if v == liveSecond {
		permissions = append(permissions, "file.facts")
	}
	return map[string]any{
		"$schema":     "https://smidja.app/schema/extensions/explorer-1.json",
		"app":         "explorer",
		"protocol":    []int{1},
		"profile":     []int{1},
		"id":          liveID,
		"version":     v,
		"publisher":   map[string]string{"id": livePublisher, "name": "Live check"},
		"license":     "MIT",
		"name":        map[string]string{"en": "Market check", "cs": "Kontrola trhu"},
		"about":       map[string]string{"en": "The market live check's extension; it does nothing.", "cs": "Rozšíření živé kontroly trhu; nic nedělá."},
		"icon":        map[string]string{"file": "icon.svg", "fallback": "search"},
		"permissions": permissions,
		"hooks":       []string{"files.command"},
		"commands": []any{map[string]any{
			"id": "check", "scope": "folder", "label": map[string]string{"en": "Check", "cs": "Zkontrolovat"},
		}},
		"run": map[string]any{"runtime": "node", "requires": ">=18", "entry": "server.mjs", "args": []string{"--port", "{port}"}},
	}
}
