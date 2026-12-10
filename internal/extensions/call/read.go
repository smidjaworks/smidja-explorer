package call

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"time"

	"reflib/internal/extensions"
)

// errNoReply is a stream that ended before its reply.
var errNoReply = errors.New("the stream ended with no reply")

// readAll is a JSON body of at most limit bytes.
func readAll(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, &Failure{Kind: KindTooLarge}
	}
	if !json.Valid(b) {
		return nil, &Failure{Kind: KindNotJSON}
	}
	return b, nil
}

// readStream reads an ndjson reply: progress lines, each passed to t, then
// the reply, which it returns; what follows the reply is not read. The
// stream as a whole is held to limit.
func readStream(r io.Reader, limit int64, t *throttle) ([]byte, error) {
	lr := &io.LimitedReader{R: r, N: limit + 1}
	sc := bufio.NewScanner(lr)
	sc.Buffer(make([]byte, 0, 4096), int(limit)+1)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if lr.N <= 0 {
			return nil, &Failure{Kind: KindTooLarge}
		}
		p, isProgress, err := progressLine(line)
		if err != nil {
			return nil, err
		}
		if !isProgress {
			return bytes.Clone(line), nil
		}
		t.line(p)
	}
	switch {
	case errors.Is(sc.Err(), bufio.ErrTooLong), lr.N <= 0:
		return nil, &Failure{Kind: KindTooLarge}
	case sc.Err() != nil:
		return nil, sc.Err()
	}
	return nil, &Failure{Kind: KindInvalid, Err: errNoReply}
}

// progressLine reads a line of a stream: a progress line, checked against
// the schema, or (isProgress false) the reply.
func progressLine(line []byte) (p extensions.ProgressState, isProgress bool, err error) {
	var top map[string]json.RawMessage
	if json.Unmarshal(line, &top) != nil {
		return p, false, &Failure{Kind: KindNotJSON}
	}
	if _, ok := top["progress"]; !ok {
		return p, false, nil
	}
	got, ps := extensions.Decode[extensions.Progress]("progressLine", line)
	if len(ps) > 0 {
		return p, true, &Failure{Kind: KindInvalid, Problems: ps}
	}
	return got.Progress, true, nil
}

// throttle passes progress on at most once every every; the lines between
// are read and dropped.
type throttle struct {
	every  time.Duration
	last   time.Time
	report func(extensions.ProgressState)
}

// line passes p on when the last one passed is old enough.
func (t *throttle) line(p extensions.ProgressState) {
	if t.report == nil {
		return
	}
	now := time.Now()
	if t.every > 0 && !t.last.IsZero() && now.Sub(t.last) < t.every {
		return
	}
	t.last = now
	t.report(p)
}
