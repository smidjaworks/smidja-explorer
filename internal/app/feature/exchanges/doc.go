// Package exchanges is the export and the import (ADR 0046 §4, §5, 0069 step
// 21): Exchanges over the base, with the run that runs or ran last, its line
// of the Queue, the run slot the metadata files share, and what it is handed
// (exchange.go: the backlog's hold, the health check's damage, the start-up
// window's chosen export, browse's addLibrary and pins, the merge's kick,
// the hasher's limit).
//
// The export and ExportService (export.go, exportapi.go, exportvocab.go,
// exportanswers.go: the tags' pictures, the pairs not a sequence, the
// answers for faces),
// written through Files.CreateNew (ADR 0050); the last export's record
// (lastexport.go); the import, its matching, vocabulary and writing
// (import.go, importmatch.go, importvocab.go, importwrite.go, importpins.go,
// importanswers.go);
// the lines not matched and their list (importrest.go, unmatchedlist.go);
// the marks NSFW in both (nsfw.go). The wiring is
// internal/app/exchangesuse.go; the file's format is internal/exchange.
package exchanges

import "reflib/internal/applog"

var logger = applog.For("exchanges")
