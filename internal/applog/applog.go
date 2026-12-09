// Package applog is the app's log (ADR 0075): log/slog, one JSON line per
// record in logs/reflib.log and the text form on stderr, each record with
// the area of the app it comes from. It imports nothing from this module.
//
// A package takes its logger once, at package level, with For; the logger
// finds the handler Setup made at each record, so it may be taken before
// the log is open. Before Setup, and in tests, records go to slog's default
// (stderr). Over gives a program's output its own logger (the worker's
// stderr): the app's log when it is handed Sink, a text log over any other
// writer.
//
// applog.go holds Setup, For and the area handler; sink.go Sink and Over;
// level.go the level from REFLIB_LOG_LEVEL.
package applog

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
)

// AreaKey names the field that says which area of the app logged a record.
const AreaKey = "area"

// ThirdParty is the area of what other code writes through the standard log
// or slog's default, as Wails' web view does.
const ThirdParty = "thirdparty"

// root is the handler Setup made; nil before it, when records go to slog's
// default.
var root atomic.Pointer[slog.Handler]

// leveled is the level Setup was given, which Reset keeps.
var leveled atomic.Pointer[slog.Leveler]

// Setup sends every record at level or above to file as JSON lines and to
// stderr as text, and makes that slog's default, so the standard log's
// lines go there too, with the area ThirdParty. Either writer may be nil.
func Setup(file, stderr io.Writer, level slog.Leveler) {
	leveled.Store(&level)
	opts := &slog.HandlerOptions{Level: level}
	var hs []slog.Handler
	if file != nil {
		hs = append(hs, slog.NewJSONHandler(file, opts))
	}
	if stderr != nil {
		hs = append(hs, slog.NewTextHandler(stderr, opts))
	}
	use(slog.NewMultiHandler(hs...))
}

// Reset sends the records to stderr alone, at Setup's level: called
// before the log file closes.
func Reset(stderr io.Writer) {
	var level slog.Leveler
	if l := leveled.Load(); l != nil {
		level = *l
	}
	Setup(nil, stderr, level)
}

// use makes h the handler of every area, and of slog's default with the
// area ThirdParty.
func use(h slog.Handler) {
	root.Store(&h)
	slog.SetDefault(slog.New(h.WithAttrs([]slog.Attr{slog.String(AreaKey, ThirdParty)})))
}

// For is the logger of an area of the app: every record it writes says
// area=<area>.
func For(area string) *slog.Logger {
	return slog.New(areaHandler{wrap: func(h slog.Handler) slog.Handler {
		return h.WithAttrs([]slog.Attr{slog.String(AreaKey, area)})
	}})
}

// current is the handler records go to now.
func current() slog.Handler {
	if h := root.Load(); h != nil {
		return *h
	}
	return slog.Default().Handler()
}

// areaHandler hands each record to the current handler, wrapped with what
// For, With and WithGroup added, in the order they were added.
type areaHandler struct {
	wrap func(slog.Handler) slog.Handler
}

func (a areaHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return current().Enabled(ctx, l)
}

func (a areaHandler) Handle(ctx context.Context, r slog.Record) error {
	return a.wrap(current()).Handle(ctx, r)
}

func (a areaHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return a.then(func(h slog.Handler) slog.Handler { return h.WithAttrs(attrs) })
}

func (a areaHandler) WithGroup(name string) slog.Handler {
	return a.then(func(h slog.Handler) slog.Handler { return h.WithGroup(name) })
}

func (a areaHandler) then(next func(slog.Handler) slog.Handler) slog.Handler {
	prev := a.wrap
	return areaHandler{wrap: func(h slog.Handler) slog.Handler { return next(prev(h)) }}
}
