package models

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"strings"

	c "reflib/internal/contracts"
)

// A tagger's labels file, read as the worker reads it (worker/src/labels.zig)
// so the labels stored with the model index its outputs: a CSV with the
// columns name and category, and PixAI's ips (a character's series as a
// JSON list), or a plain list of names, all general.

// nsGeneral is the namespace of a name with no other.
const nsGeneral = "general"

// danbooruNS are Danbooru's category numbers as the namespaces the protocol
// names; another category is kept as written.
var danbooruNS = map[string]string{
	"0": nsGeneral, "1": "artist", "3": "copyright", "4": "character", "5": "meta", "9": "rating",
}

var errNoLabels = errors.New("the labels file has no names, or no name column")

// readLabels reads a labels file; csv says which form it is.
func readLabels(path string, isCSV bool) ([]c.Label, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if isCSV {
		return csvLabels(data)
	}
	return listLabels(data)
}

// listLabels reads one name a line, skipping empty lines.
func listLabels(data []byte) ([]c.Label, error) {
	var out []c.Label
	for _, line := range strings.Split(string(data), "\n") {
		if name := strings.TrimRight(line, "\r"); name != "" {
			out = append(out, c.Label{Name: name, NS: nsGeneral})
		}
	}
	if len(out) == 0 {
		return nil, errNoLabels
	}
	return out, nil
}

// csvLabels reads a CSV with a header naming its columns.
func csvLabels(data []byte) ([]c.Label, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, errNoLabels
	}
	cols := columns(rows[0])
	name, ok := cols["name"]
	if !ok {
		return nil, errNoLabels
	}
	out := make([]c.Label, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) == 1 && row[0] == "" {
			continue
		}
		if name >= len(row) {
			return nil, errNoLabels
		}
		out = append(out, c.Label{Name: row[name], NS: namespaceOf(field(row, cols, "category")), Series: series(field(row, cols, "ips"))})
	}
	return out, nil
}

func columns(header []string) map[string]int {
	cols := map[string]int{}
	for i, h := range header {
		cols[strings.TrimSpace(h)] = i
	}
	return cols
}

// field is a row's value in a named column, "" when there is none.
func field(row []string, cols map[string]int, name string) string {
	if i, ok := cols[name]; ok && i < len(row) {
		return row[i]
	}
	return ""
}

func namespaceOf(category string) string {
	if category == "" {
		return nsGeneral
	}
	if ns, ok := danbooruNS[category]; ok {
		return ns
	}
	return category
}

// series reads PixAI's ips: a JSON list of names, or nothing.
func series(text string) []string {
	var names []string
	if text == "" || json.Unmarshal([]byte(text), &names) != nil || len(names) == 0 {
		return nil
	}
	return names
}
