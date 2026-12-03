package main

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// alignTables pads the cells of the page's tables so that their pipes
// line up, as design/scripts/mdtables.py does for the other documents.
// The page's tables have no alignment colons, no pipe inside a cell and
// no code fence around them.
func alignTables(page []byte) []byte {
	lines := strings.Split(string(page), "\n")
	for start := 0; start < len(lines); start++ {
		end := start
		for end < len(lines) && strings.HasPrefix(lines[end], "|") {
			end++
		}
		if end > start {
			alignTable(lines[start:end])
			start = end
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

// alignTable rewrites one table's lines in place; the second is the
// delimiter row.
func alignTable(lines []string) {
	rows := make([][]string, len(lines))
	for i, l := range lines {
		rows[i] = cells(l)
	}
	widths := widthsOf(rows)
	for i, row := range rows {
		var b bytes.Buffer
		for col, cell := range row {
			if i == 1 {
				b.WriteString("|" + strings.Repeat("-", widths[col]+2))
				continue
			}
			b.WriteString("| " + cell + strings.Repeat(" ", widths[col]-utf8.RuneCountInString(cell)) + " ")
		}
		lines[i] = b.String() + "|"
	}
}

// cells are a row's cells without their padding.
func cells(line string) []string {
	out := strings.Split(strings.Trim(line, "|"), "|")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}

// widthsOf is each column's widest cell, at least one.
func widthsOf(rows [][]string) []int {
	widths := make([]int, len(rows[0]))
	for i, row := range rows {
		for col, cell := range row {
			if i != 1 {
				widths[col] = max(widths[col], 1, utf8.RuneCountInString(cell))
			}
		}
	}
	return widths
}
