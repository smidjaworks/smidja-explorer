package app

import (
	"context"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// Matching (ADR 0046 §5): a file of the export is the file here with its
// size and MD5; among identical copies, the one at its path below the
// root, then the one with its name; without an MD5 in the export, the file
// at its path with its size and changed time. A file at its path with
// other content is "Changed". Each file here is matched once.

// importRun is what the first reading of an export found: the vocabulary,
// and the file each file line (by its number among the file lines) is here.
type importRun struct {
	job     importJob
	vocab   importVocab
	matches map[int]c.FileID
	missed  map[int]string // why a line was not matched: an api.Unmatched code
	leftOut int            // lines of roots left out
	claimed map[c.FileID]bool
	files   int // file lines read
}

// fileRef is one file line being matched.
type fileRef struct {
	n    int
	line *exchange.File
	path string // where it would be here
}

// matchExport reads the export once: the vocabulary is kept, and each file
// line matched, a chunk at a time.
func (k *Core) matchExport(ctx context.Context, job importJob) (*importRun, error) {
	k.setExchange(true, func(x *api.Exchange) {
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
		chunk = append(chunk, fileRef{n: n, line: line.File, path: filepath.Join(here, filepath.FromSlash(line.File.Path))})
		if len(chunk) < importChunk {
			return nil
		}
		err := k.matchChunk(ctx, run, chunk)
		chunk = nil
		return err
	})
	if err == nil && len(chunk) > 0 {
		err = k.matchChunk(ctx, run, chunk)
	}
	return run, err
}

// matchChunk matches a chunk of file lines, after a turn at the pause.
func (k *Core) matchChunk(ctx context.Context, run *importRun, refs []fileRef) error {
	if !k.exchangeTurn(ctx) {
		return ctx.Err()
	}
	byContent, byPath, err := k.filesFor(ctx, refs)
	if err != nil {
		return err
	}
	for _, r := range refs {
		run.decide(r, byContent[c.ContentKey{Size: r.line.Size, MD5: r.line.MD5}], byPath)
	}
	done := run.files
	k.setExchange(false, func(x *api.Exchange) { x.Done = done })
	return nil
}

// filesFor reads the stored files a chunk's lines may be: by their size
// and MD5, and by their paths here (keyed by PathKey).
func (k *Core) filesFor(ctx context.Context, refs []fileRef) (map[c.ContentKey][]c.FileAt, map[string]c.FileAt, error) {
	var keys []c.ContentKey
	paths := make([]string, 0, len(refs))
	for _, r := range refs {
		if r.line.MD5 != "" {
			keys = append(keys, c.ContentKey{Size: r.line.Size, MD5: r.line.MD5})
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

// decide matches one line, or says why not.
func (run *importRun) decide(r fileRef, copies []c.FileAt, byPath map[string]c.FileAt) {
	here, atPath := byPath[c.PathKey(r.path)]
	var id c.FileID
	reason := api.UnmatchedNotFound
	switch {
	case r.line.MD5 != "" && len(copies) > 0:
		id, reason = run.pick(r, copies)
	case r.line.MD5 == "" && atPath && here.Size == r.line.Size && here.Modified.UnixMilli() == r.line.Modified:
		id = here.ID
	case atPath && (r.line.MD5 == "" || (here.MD5 != "" && here.MD5 != r.line.MD5)):
		reason = api.UnmatchedChanged
	}
	if id == 0 || run.claimed[id] {
		run.missed[r.n] = reason
		return
	}
	run.claimed[id] = true
	run.matches[r.n] = id
}

// pick is the copy a line matches: the only one not taken, the one at its
// path, or the only one with its name.
func (run *importRun) pick(r fileRef, copies []c.FileAt) (c.FileID, string) {
	var free []c.FileAt
	for _, f := range copies {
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
	for _, f := range free {
		if c.PathKey(f.Path) == c.PathKey(r.path) {
			return f.ID, ""
		}
	}
	var named []c.FileAt
	for _, f := range free {
		if strings.EqualFold(filepath.Base(f.Path), filepath.Base(r.path)) {
			named = append(named, f)
		}
	}
	if len(named) == 1 {
		return named[0].ID, ""
	}
	return 0, api.UnmatchedSeveral
}
