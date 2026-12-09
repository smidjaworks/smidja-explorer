// Package outside is the search with an image from outside the library (ADR
// 0055, board 72) and by a sentence (ADR 0059 §4, board 73).
//
// Outside over the base, handed the classifier's embedder, the thumbnails'
// maker and the browse's check of a name (outside.go); OutsideService
// (outsideapi.go); the reading (outsideread.go); the save and the route of
// its pictures (outsidesave.go). Sentences over the base, handed the roles'
// registry, the descriptions' vectors held and the browse's listing: the
// meaning sources and the files a sentence fits (sentence.go), and what a
// search by a size left out (sizesearch.go). The assembly's part is
// internal/app/outsideuse.go.
package outside

import "reflib/internal/applog"

var logger = applog.For("outside")
