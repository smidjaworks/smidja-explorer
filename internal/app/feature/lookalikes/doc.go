// Package lookalikes is the look-alike groups and find similar (ADR 0047 §5,
// §7): the job that keeps the groups (lookalike.go), LookalikeService
// (lookalikeapi.go, with FindSimilarFace, the match by face's search handed
// to it), the copies of one picture in a group (lookalikecopies.go), and why
// a file is in a group (lookalikewhy.go, with the layout as a clue); find
// similar by layout and why a file was found by it (layoutfind.go, ADR
// 0077); the groups without the files hidden as NSFW (lookalikeshown.go).
// Core.UseLookalikes (internal/app/lookalikesuse.go) hands it the
// duplicates groups, the models' names and the match by face. The grouping
// itself is internal/lookalike.
package lookalikes

import "reflib/internal/applog"

var logger = applog.For("lookalikes")
