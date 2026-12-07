package conv

// Limit is how many items a call lists: def when the caller asked for none
// (limit 0 or less), most at most. Each list passes its own; the result is
// never 0 or less, so Window with it is a page of at most that many.
func Limit(limit, def, most int) int {
	if limit <= 0 {
		return def
	}
	return min(limit, most)
}
