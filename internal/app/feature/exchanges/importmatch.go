package exchanges

import (
	"context"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// Matching (ADR 0046 §5): a file of the export is the file here with its
// size and MD5; among identical copies, the one at its path below the
// root, then the one with its name; without an MD5 in the export, the file
// at its path with its size and changed time. A file at its path with
// other content is "Changed". Each file here is matched once, and a line
// whose own path holds its file has it whatever the order of the lines: the
// lines whose copies are elsewhere wait until every line is read.

// importRun is what the first reading of an export found: the vocabulary,
// and the file each file line (by its number among the file lines) is here.
type importRun struct {
	job     importJob
	vocab   importVocab
	matches map[int]c.FileID
	missed  map[int]string // why a line was not matched: an api.Unmatched code
	leftOut int            // lines of roots left out
	claimed map[c.FileID]bool
	files   int       // file lines read
	waiting []fileRef // lines with copies here, none at their path
}

// fileRef is one file line being matched: what it is matched by, not the
// line, as many may wait at once.
type fileRef struct {
	n        int
	size     int64
	md5      string
	modified int64  // Unix milliseconds
	path     string // where it would be here
}

func (r fileRef) key() c.ContentKey { return c.ContentKey{Size: r.size, MD5: r.md5} }

// matchExport reads the export once: the vocabulary is kept, and each file
// line matched, a chunk at a time; then the lines that waited are.
func (k *Exchanges) matchExport(ctx context.Context, job importJob) (*importRun, error) {
	k.Set(true, func(x *api.Exchange) {
		x.State, x.Done, x.Total, x.Held = api.ExchangeMatching, 0, job.header.Counts.Files, ""
	})
	run := &importRun{job: job, matches: map[int]c.FileID{}, missed: map[int]string{}, claimed: map[c.FileID]bool{}}
	var chunk []fileRef
	err := k.eachLine(ctx, job.path, func(line exchange.Line) error {
		if line.File == nil {
			run.vocab.keep(line)
			return nil
		}
		n := run.files
		run.files++
		here, ok := job.here[line.File.Root]
		if !ok {
			run.leftOut++
			return nil
		}
		chunk = append(chunk, fileRef{
			n: n, size: line.File.Size, md5: line.File.MD5, modified: line.File.Modified,
			path: filepath.Join(here, filepath.FromSlash(line.File.Path)),
		})
		if len(chunk) < importChunk {
			return nil
		}
		err := k.matchChunk(ctx, run, chunk, run.decideAtPath)
		chunk = nil
		return err
	})
	if err == nil && len(chunk) > 0 {
		err = k.matchChunk(ctx, run, chunk, run.decideAtPath)
	}
	if err == nil {
		err = k.matchWaiting(ctx, run)
	}
	return run, err
}

// matchWaiting matches the lines that waited, in their order: the lines
// with a file at their own path have theirs by now.
func (k *Exchanges) matchWaiting(ctx context.Context, run *importRun) error {
	waiting := run.waiting
	run.waiting = nil
	for part := range slices.Chunk(waiting, importChunk) {
		if err := k.matchChunk(ctx, run, part, run.decide); err != nil {
			return err
		}
	}
	return nil
}

// decider matches one line from the files with its content and those at the
// paths of its chunk.
type decider func(r fileRef, copies []c.FileAt, byPath map[string]c.FileAt)

// matchChunk matches a chunk of file lines, after a turn at the pause.
func (k *Exchanges) matchChunk(ctx context.Context, run *importRun, refs []fileRef, decide decider) error {
	if !k.Turn(ctx) {
		return ctx.Err()
	}
	byContent, byPath, err := k.filesFor(ctx, refs)
	if err != nil {
		return err
	}
	for _, r := range refs {
		decide(r, byContent[r.key()], byPath)
	}
	done := run.files
	k.Set(false, func(x *api.Exchange) { x.Done = done })
	return nil
}

// filesFor reads the stored files a chunk's lines may be: by their size
// and MD5, and by their paths here (keyed by PathKey).
func (k *Exchanges) filesFor(ctx context.Context, refs []fileRef) (map[c.ContentKey][]c.FileAt, map[string]c.FileAt, error) {
	var keys []c.ContentKey
	paths := make([]string, 0, len(refs))
	for _, r := range refs {
		if r.md5 != "" {
			keys = append(keys, r.key())
		}
		paths = append(paths, r.path)
	}
	found, err := k.Lib.FilesByContent(ctx, keys)
	if err != nil {
		return nil, nil, err
	}
	at, err := k.Lib.FilesAt(ctx, paths)
	if err != nil {
		return nil, nil, err
	}
	byContent := map[c.ContentKey][]c.FileAt{}
	for _, f := range found {
		key := c.ContentKey{Size: f.Size, MD5: f.MD5}
		byContent[key] = append(byContent[key], f)
	}
	byPath := map[string]c.FileAt{}
	for _, f := range at {
		byPath[c.PathKey(f.Path)] = f
	}
	return byContent, byPath, nil
}

// decideAtPath decides a line at the first reading, but leaves one whose
// copies are all elsewhere, or whose own is taken, for when every line is
// read: a later line may have a copy at its path.
func (run *importRun) decideAtPath(r fileRef, copies []c.FileAt, byPath map[string]c.FileAt) {
	if r.md5 != "" && len(copies) > 0 && !slices.ContainsFunc(copies, func(f c.FileAt) bool { return run.isAt(r, f) }) {
		run.waiting = append(run.waiting, r)
		return
	}
	run.decide(r, copies, byPath)
}

// isAt says whether f is at the line's path and not taken.
func (run *importRun) isAt(r fileRef, f c.FileAt) bool {
	return !run.claimed[f.ID] && c.PathKey(f.Path) == c.PathKey(r.path)
}

// decide matches one line, or says why not.
func (run *importRun) decide(r fileRef, copies []c.FileAt, byPath map[string]c.FileAt) {
	here, atPath := byPath[c.PathKey(r.path)]
	var id c.FileID
	reason := api.UnmatchedNotFound
	switch {
	case r.md5 != "" && len(copies) > 0:
		id, reason = run.pick(r, copies)
	case r.md5 == "" && atPath && here.Size == r.size && here.Modified.UnixMilli() == r.modified:
		id = here.ID
	case atPath && (r.md5 == "" || (here.MD5 != "" && here.MD5 != r.md5)):
		reason = api.UnmatchedChanged
	}
	if id == 0 || run.claimed[id] {
		run.missed[r.n] = reason
		return
	}
	run.claimed[id] = true
	run.matches[r.n] = id
}

// pick is the copy a line matches: the one at its path, the only one not
// taken, or the only one with its name.
func (run *importRun) pick(r fileRef, copies []c.FileAt) (c.FileID, string) {
	var free []c.FileAt
	for _, f := range copies {
		if run.isAt(r, f) {
			return f.ID, ""
		}
		if !run.claimed[f.ID] {
			free = append(free, f)
		}
	}
	if len(free) == 0 {
		return 0, api.UnmatchedSeveral
	}
	if len(free) == 1 {
		return free[0].ID, ""
	}
	var named []c.FileAt
	for _, f := range free {
		if c.SameName(filepath.Base(f.Path), filepath.Base(r.path)) {
			named = append(named, f)
		}
	}
	if len(named) == 1 {
		return named[0].ID, ""
	}
	return 0, api.UnmatchedSeveral
}
