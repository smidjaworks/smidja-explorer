// Package duplicates is the duplicate groups (ADR 0043, 0069 step 19):
// Duplicates over the base, with the groups kept between calls and the
// origins' reading again of a file's sources handed (duplicates.go); the
// list found, filtered and sorted (duplicatelist.go, board 50); the answers
// of one copy or several (duplicatecopy.go, boards 51 and 107); Keep only
// these (duplicatekeeponly.go); the suggested copy kept in every exact group
// (duplicatebulk.go); a removal undone done again, its files
// (duplicateagain.go). LibraryService's calls and the undo of a
// removal are internal/app/duplicatesuse.go. The finding is internal/dupes.
package duplicates

import "reflib/internal/applog"

var logger = applog.For("duplicates")
