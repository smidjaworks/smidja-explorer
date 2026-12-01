package app

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"
)

// LastExportFile is the record in the data folder of the owner's last
// export of the library (ADR 0046 §6): outside library.db, so the start-up
// window can offer it when that file is damaged.
const LastExportFile = "last-export.json"

type lastExportRecord struct {
	Path string `json:"path"`
	Ms   int64  `json:"ms"`
}

// ReadLastExport is the last export of the library whose data folder is
// dir: its path and when it was made, or "" when there is none or its file
// is gone.
func ReadLastExport(dir string) (string, time.Time) {
	data, err := os.ReadFile(filepath.Join(dir, LastExportFile))
	if err != nil {
		return "", time.Time{}
	}
	var r lastExportRecord
	if json.Unmarshal(data, &r) != nil || r.Path == "" {
		return "", time.Time{}
	}
	if _, err := os.Stat(r.Path); err != nil {
		return "", time.Time{}
	}
	return r.Path, time.UnixMilli(r.Ms)
}

// recordExport keeps the export as the last one; a failure is logged.
func (k *Core) recordExport(path string, at time.Time) {
	if k.DataDir == "" {
		return
	}
	data, err := json.Marshal(lastExportRecord{Path: path, Ms: at.UnixMilli()})
	if err == nil {
		err = writeReplace(k.DataDir, filepath.Join(k.DataDir, LastExportFile), data)
	}
	if err != nil {
		log.Printf("export: record the last one: %v", err)
	}
}

// TakeImport is the export the start-up window chose to fill the new
// library from, once: the record forgets it.
func (g *Integrity) TakeImport() string {
	path := g.sessions.Now().ImportPath
	if path != "" {
		g.record(func(r *Session) { r.ImportPath = "" })
	}
	return path
}
