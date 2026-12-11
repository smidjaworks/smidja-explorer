// Package folderimport is the import from a folder with tags (ADR 0052,
// board 54) and the copy from subfolders (board 55): Importing over the
// base, handed the tags' lookup and new tag, the exchanges' hold and wait
// for the MD5s, the thumbnails' HashFile, the transfers' cancel and the
// origins' batch label, and FolderImportService (folderimport.go).
//
// The look through From and the plan (folderimportplan.go); the copy and its
// tagging, and the copies a stopped import left (folderimportrun.go); the
// result kept with its step (folderimportresult.go); the levels, the kinds
// remembered and the files skipped (folderimportmore.go); the files already
// there given the import's tags, what the plan counts of it and the
// tagging, alone or in the copy's step (folderimportsame.go, board 219); a
// folder dropped
// on a library folder (folderimportdrop.go); the walk and the MD5s of a look
// (lookfiles.go); the copy from subfolders' plan (copyup.go). The assembly's
// part is internal/app/folderimportuse.go; FileOpsService's three calls of
// the copy from subfolders are the browse's, over funcs it is handed.
package folderimport

import "reflib/internal/applog"

var logger = applog.For("folderimport")
