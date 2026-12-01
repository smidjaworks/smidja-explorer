package api

// CountsChanged is the counts that changed in one recount round (ADR 0051
// §4). Small counts come with their values; large ones are named, and the
// screen reads them again, which costs nothing: the read returns the value
// held.
type CountsChanged struct {
	Rev
	AsOf      int64        `json:"asOf"`      // the library's write sequence the counts include
	Review    *ReviewCount `json:"review"`    // nil when unchanged
	Sites     []SiteCount  `json:"sites"`     // nil when unchanged
	TagUses   bool         `json:"tagUses"`   // the tag list's uses changed: read Tags again
	Suggested bool         `json:"suggested"` // the tag manager's suggested uses changed
	InView    bool         `json:"inView"`    // a held "Tags in this view" changed: read the one shown again
}
