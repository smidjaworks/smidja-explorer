package applog

import (
	"io"
	"log/slog"
)

// sink is the app's log as a writer, to hand where an io.Writer is asked
// for: Over turns it back into the logger of an area.
type sink struct{}

// Sink stands for the app's log where a writer is asked for, as by the
// worker and the model servers. Written to directly, each write is one
// record at Info.
var Sink io.Writer = sink{}

func (sink) Write(p []byte) (int, error) {
	For("output").Info(string(trimNewline(p)))
	return len(p), nil
}

// Over is the logger of an area over w: the app's log when w is Sink,
// nothing when w is nil, a text log of its own over any other writer.
func Over(w io.Writer, area string) *slog.Logger {
	switch w {
	case Sink:
		return For(area)
	case nil:
		return slog.New(slog.DiscardHandler)
	}
	return slog.New(slog.NewTextHandler(w, nil)).With(AreaKey, area)
}

func trimNewline(p []byte) []byte {
	for len(p) > 0 && (p[len(p)-1] == '\n' || p[len(p)-1] == '\r') {
		p = p[:len(p)-1]
	}
	return p
}
