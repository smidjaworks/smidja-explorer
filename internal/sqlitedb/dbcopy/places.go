package dbcopy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"reflib/internal/smallfile"

	c "reflib/internal/contracts"
)

// PlacesFile is the record in the data folder of where the scheduled copies
// go (C18, ADR 0058). It is a file of its own and no setting of library.db,
// as a library that is lost is restored from the copies it names.
const PlacesFile = "copies-folder.json"

// Places are the folders of the owner's the scheduled copies go or went to.
type Places struct {
	// Folder is the folder the owner chose; "" is beside the library.
	Folder string `json:"folder"`
	// Earlier are the folders chosen before it: their copies stay there and
	// are listed for a restore.
	Earlier []string `json:"earlier,omitempty"`
	// Wrote are the copies the app wrote in those folders, by full path and
	// recorded before each is written: only these are ever removed, since
	// the folder is the owner's and another library may copy to it too.
	Wrote []string `json:"wrote,omitempty"`
}

// placesMu holds one change of the record at a time: the owner chooses a
// folder while a copy is made.
var placesMu sync.Mutex

// ReadPlaces reads the record of the data folder dir; the zero Places
// without one. A record that does not parse is an error: the copies must
// not go back beside the library without a word.
func ReadPlaces(dir string) (Places, error) {
	data, err := os.ReadFile(filepath.Join(dir, PlacesFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Places{}, nil
	}
	if err != nil {
		return Places{}, err
	}
	var p Places
	if err := json.Unmarshal(data, &p); err != nil {
		return Places{}, fmt.Errorf("read %s: %w", PlacesFile, err)
	}
	return p, nil
}

// WritePlaces writes the record of the data folder dir whole.
func WritePlaces(dir string, p Places) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return smallfile.Write(dir, filepath.Join(dir, PlacesFile), data)
}

// ChangePlaces reads the record, has change change it and writes it.
func ChangePlaces(dir string, change func(*Places)) error {
	placesMu.Lock()
	defer placesMu.Unlock()
	p, err := ReadPlaces(dir)
	if err != nil {
		return err
	}
	change(&p)
	return WritePlaces(dir, p)
}

// Choose makes folder the one the copies go to, "" beside the library; the
// folder before it joins the earlier ones. A record that does not parse is
// written anew: this is how the owner mends it.
func Choose(dir, folder string) error {
	placesMu.Lock()
	defer placesMu.Unlock()
	p, _ := ReadPlaces(dir)
	if p.Folder != "" {
		p.Earlier = append(p.Earlier, p.Folder)
	}
	p.Folder = folder
	seen := map[string]bool{c.PathKey(folder): true}
	p.Earlier = slices.DeleteFunc(p.Earlier, func(e string) bool {
		key := c.PathKey(e)
		was := seen[key]
		seen[key] = true
		return was
	})
	return WritePlaces(dir, p)
}

// Folders are the folders besides the library's that may hold its copies:
// the one chosen first.
func (p Places) Folders() []string {
	if p.Folder == "" {
		return p.Earlier
	}
	return append([]string{p.Folder}, p.Earlier...)
}

// Reachable is an error unless folder is a folder that is there now.
func Reachable(folder string) error {
	info, err := os.Stat(folder)
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("%s is not a folder", folder)
	}
	return err
}

// elsewhere lists the scheduled copies of the file at path in the folders
// the owner chose. One that cannot be reached, a drive taken away, holds
// none for now: the copies that can be reached are still listed.
func elsewhere(path string) (stamped []Copy) {
	p, err := ReadPlaces(filepath.Dir(path))
	if err != nil {
		return nil
	}
	for _, folder := range p.Folders() {
		if c.PathKey(folder) == c.PathKey(filepath.Dir(path)) {
			continue
		}
		_, in, err := listIn(folder, path, Scheduled)
		if err == nil {
			stamped = append(stamped, in...)
		}
	}
	return stamped
}
