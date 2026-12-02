package app

// pageLimit is how many items a call lists: def when the caller asked for
// none (limit 0 or less), most at most. Each list passes its own.
func pageLimit(limit, def, most int) int {
	if limit <= 0 {
		return def
	}
	return min(limit, most)
}

// pageOf is the items from offset, at most limit of them: the caller's
// limit, bounded by pageLimit with its own constants.
func pageOf[T any](all []T, offset, limit int) []T {
	offset = min(max(offset, 0), len(all))
	return all[offset:min(offset+max(limit, 0), len(all))]
}
