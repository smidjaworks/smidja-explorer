package sqlitethumbs

// replaced are the migrations of thumbs.db that its baseline,
// 20261201000000_baseline, stands for: a file made before the baseline
// records them, and gets the baseline recorded in their place (ADR 0029).
var replaced = []string{
	"20261123120001", // init
	"20261125120001", // previews
	"20261125130001", // incremental_vacuum
	"20261205120001", // animations
	"20261231120001", // cache_pictures
}
