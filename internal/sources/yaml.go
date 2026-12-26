package sources

import "strings"

// parseYAML reads the subset of YAML that sidecar files use, without a
// YAML library: top-level "key: value" pairs, flow lists ("[a, b]"), block
// lists ("- a" lines under "key:", indented or not) and one level of "sub: value" pairs
// under "key:". Scalars are strings, quotes taken off. Comments, "---" and
// anything deeper are left out.
func parseYAML(text string) map[string]any {
	out := map[string]any{}
	var open string // the top-level key whose block is being read
	for raw := range strings.SplitSeq(text, "\n") {
		line := strings.TrimRight(raw, " \t\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" || trimmed == "..." {
			continue
		}
		item := trimmed == "-" || strings.HasPrefix(trimmed, "- ")
		if line[0] != ' ' && line[0] != '\t' && (!item || open == "") {
			open = topLevel(out, trimmed)
			continue
		}
		if open != "" {
			out[open] = blockLine(out[open], trimmed)
		}
	}
	return out
}

// topLevel reads a "key: value" line into out and returns the key when the
// value is a block that follows on the next lines.
func topLevel(out map[string]any, line string) string {
	key, value, ok := pair(line)
	if !ok {
		return ""
	}
	if value == "" {
		out[key] = nil
		return key
	}
	out[key] = scalarOrList(value)
	return ""
}

// blockLine adds a line of the block to the block value so far: a list item,
// or a "sub: value" pair.
func blockLine(sofar any, line string) any {
	if item, ok := strings.CutPrefix(line, "-"); ok {
		list, _ := sofar.([]any)
		return append(list, unquote(strings.TrimSpace(item)))
	}
	key, value, ok := pair(line)
	if !ok {
		return sofar
	}
	m, isMap := sofar.(map[string]any)
	if !isMap {
		m = map[string]any{}
	}
	m[key] = scalarOrList(value)
	return m
}

// pair splits "key: value"; the key is unquoted.
func pair(line string) (key, value string, ok bool) {
	i := strings.Index(line, ":")
	for i >= 0 && i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '\t' {
		next := strings.Index(line[i+1:], ":") // a colon inside an address is no separator
		if next < 0 {
			return "", "", false
		}
		i += 1 + next
	}
	if i <= 0 {
		return "", "", false
	}
	return unquote(strings.TrimSpace(line[:i])), strings.TrimSpace(stripComment(line[i+1:])), true
}

// stripComment cuts a " #" comment off a value that is not quoted.
func stripComment(v string) string {
	t := strings.TrimSpace(v)
	if strings.HasPrefix(t, `"`) || strings.HasPrefix(t, "'") {
		return t
	}
	if before, _, ok := strings.Cut(v, " #"); ok {
		return before
	}
	return v
}

// scalarOrList is a value: a flow list, or a scalar.
func scalarOrList(v string) any {
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		list := []any{}
		for item := range strings.SplitSeq(v[1:len(v)-1], ",") {
			if item = unquote(strings.TrimSpace(item)); item != "" {
				list = append(list, item)
			}
		}
		return list
	}
	return unquote(v)
}

// unquote takes the quotes off a quoted scalar.
func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}
