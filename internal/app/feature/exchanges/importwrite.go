package exchanges

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/exchange"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Writing an import (ADR 0046 §5): one step of undo for all of it; the
// vocabulary first, then what each matched file carried, a chunk at a
// time, then the collections in the export's order and the duplicate
// answers. The lines not matched are kept in the data folder, for Look
// again.

// importWriter is what the second reading of an export writes.
type importWriter struct {
	run     *importRun
	step    c.StepID
	chunk   []c.ImportFile
	places  map[int][]placed    // export collection -> its matched files
	answers []pendingAnswer     // answers whose two files may both be matched
	anchors []pendingAnchor     // look-alike answers whose two files may both be matched
	nots    []pendingNot        // pairs said not to be a sequence, whose two files may both be matched
	keyHere map[string]c.FileID // root/path of a matched line -> its file here
	rest    *exchange.Writer    // the lines not matched
	restOut *os.File
	result  api.ImportResult
	n       int // file lines read
}

// placed is a matched file and its place in an export's collection.
type placed struct {
	file  c.FileID
	place int
}

// pendingAnswer is a duplicate answer about a matched file and another
// line of the export.
type pendingAnswer struct {
	file   c.FileID
	other  string
	answer c.DuplicateAnswer
}

// pendingAnchor is a look-alike group a matched file was taken out of,
// named by its anchor's line of the export.
type pendingAnchor struct {
	file   c.FileID
	anchor string
}

// lineKey names a line of the export by its root and path.
func lineKey(root int, path string) string { return strconv.Itoa(root) + "/" + path }

// writeImport makes the step and writes everything in it.
func (k *Exchanges) writeImport(ctx context.Context, run *importRun) error {
	info := base.StepOf("import", len(run.matches), "name", filepath.Base(run.job.path))
	step, err := k.Lib.NewStep(ctx, info)
	if err != nil {
		return err
	}
	defer k.Undo.Send()
	w := &importWriter{run: run, step: step, places: map[int][]placed{}, keyHere: map[string]c.FileID{}}
	w.result = api.ImportResult{
		Matched: len(run.matches), LeftOut: run.leftOut, Step: int64(step), SkippedAliases: []api.SkippedAlias{},
	}
	for _, why := range run.missed {
		countMissed(&w.result, why)
	}
	defer k.finishImport(w)
	if err := k.settleVocab(ctx, step, run); err != nil {
		return err
	}
	w.result.SkippedAliases, w.result.AliasesSkipped = run.vocab.skipped, len(run.vocab.skipped)
	k.Set(true, func(x *api.Exchange) { x.State, x.Done, x.Total = api.ExchangeSaving, 0, len(run.matches) })
	if err := k.openRest(w); err != nil {
		logger.Warn("files not matched are not kept", "err", err)
	}
	if err := k.writeMatched(ctx, w); err != nil {
		return err
	}
	if err := k.settleCollections(ctx, w); err != nil {
		return err
	}
	if err := k.settleAnswers(ctx, w); err != nil {
		return err
	}
	if err := k.settleNotAlike(ctx, w); err != nil {
		return err
	}
	for _, settle := range []func(context.Context, *importWriter) error{
		k.settleSequences, k.settleSequenceNots, k.settleTagPictures, k.settlePins, k.settleRest,
	} {
		if err := settle(ctx, w); err != nil {
			return err
		}
	}
	return nil
}

// countMissed counts a line not matched.
func countMissed(r *api.ImportResult, why string) {
	switch why {
	case api.UnmatchedChanged:
		r.Changed++
	case api.UnmatchedSeveral:
		r.Several++
	default:
		r.NotFound++
	}
}

// finishImport closes the rest, says what changed, and keeps the result,
// also when the import was stopped.
func (k *Exchanges) finishImport(w *importWriter) {
	k.closeRest(w)
	k.TagsChanged.Reset()
	k.NsfwChanged.Send() // a file's mark is a tag it carried
	k.Colls.Send()
	k.Views.Send()
	result := w.result
	k.Set(true, func(x *api.Exchange) { x.Import = &result })
	if k.VocabularyChanged != nil {
		k.VocabularyChanged()
	}
}

// writeMatched reads the export again and writes what each matched line
// carried, a chunk at a time.
func (k *Exchanges) writeMatched(ctx context.Context, w *importWriter) error {
	err := k.eachLine(ctx, w.run.job.path, func(line exchange.Line) error {
		if line.File == nil {
			return nil
		}
		n := w.n
		w.n++
		id, ok := w.run.matches[n]
		if !ok {
			w.keepRest(line.File, w.run.missed[n])
			return nil
		}
		w.take(line.File, id)
		if len(w.chunk) < importChunk {
			return nil
		}
		return k.writeChunk(ctx, w)
	})
	if err == nil && len(w.chunk) > 0 {
		err = k.writeChunk(ctx, w)
	}
	return err
}

// take turns a matched line into what is written to its file, and keeps
// its collections and answers for after.
func (w *importWriter) take(line *exchange.File, id c.FileID) {
	v := &w.run.vocab
	in := c.ImportFile{File: id, Note: line.Note, Turn: line.Turn, Batch: v.batchHere[line.Batch]}
	for _, t := range line.Tags {
		if tag, ok := v.tagHere[t.Tag]; ok {
			in.Tags = append(in.Tags, c.FileTag{Tag: tag, State: c.TagState(t.State)})
		}
	}
	in.Own = ownWords(line.Description)
	for _, s := range line.Sources {
		in.Sources = append(in.Sources, c.Source{
			Site: s.Site, PostURL: s.PostURL, MediaURL: s.MediaURL, Author: s.Author, AuthorHandle: s.AuthorHandle,
			Caption: s.Caption, Hashtags: s.Hashtags, PostedAt: base.TimeOfMs(s.PostedAt),
		})
	}
	if o := line.Origin; o != nil {
		in.Origin = &c.Origin{Zone: o.Zone, HostURL: o.HostURL, ReferrerURL: o.ReferrerURL}
	}
	w.chunk = append(w.chunk, in)
	w.keyHere[lineKey(line.Root, line.Path)] = id
	for _, p := range line.Collections {
		w.places[p[0]] = append(w.places[p[0]], placed{file: id, place: p[1]})
	}
	for _, a := range line.Answers {
		w.answers = append(w.answers, pendingAnswer{file: id, other: lineKey(a.Root, a.Path), answer: c.DuplicateAnswer(a.Answer)})
	}
	for _, a := range line.NotAlike {
		w.anchors = append(w.anchors, pendingAnchor{file: id, anchor: lineKey(a.Root, a.Path)})
	}
	w.takeAnswers(line, id)
}

// writeChunk writes a chunk in the step, after a turn at the pause.
func (k *Exchanges) writeChunk(ctx context.Context, w *importWriter) error {
	if !k.Turn(ctx) {
		return ctx.Err()
	}
	n, err := k.Lib.ImportFiles(ctx, w.step, w.chunk)
	if err != nil {
		return err
	}
	w.result.NotesKept += n.NotesKept
	w.result.DescriptionsKept += n.DescriptionsKept
	k.describedIn(w.chunk)
	written := len(w.chunk)
	w.chunk = w.chunk[:0]
	k.Set(false, func(x *api.Exchange) { x.Done += written })
	return nil
}

// settleCollections adds the matched files of each collection of the
// export, in its order: Favourites to Favourites; a collection to the one
// of its name here when that holds none but its files, or to "name
// (imported)" when the name is taken by other content. One with neither
// free is left out and counted; the ones after it still have theirs.
func (k *Exchanges) settleCollections(ctx context.Context, w *importWriter) error {
	have, err := k.Lib.Collections(ctx, c.NsfwAll)
	if err != nil {
		return err
	}
	for _, line := range w.run.vocab.collections {
		files := w.ordered(line.ID)
		id, err := k.collectionHere(ctx, w, &have, line, files)
		if err != nil {
			return err
		}
		if id == 0 {
			if line.Builtin == "" {
				w.result.CollectionsLeft++
			}
			continue
		}
		for part := range slices.Chunk(files, importChunk) {
			if _, err := k.Lib.AddToCollection(ctx, w.step, id, part); err != nil {
				return err
			}
		}
	}
	return nil
}

// ordered is the matched files of an export's collection, in its order.
func (w *importWriter) ordered(id int) []c.FileID {
	in := w.places[id]
	slices.SortStableFunc(in, func(a, b placed) int { return cmp.Compare(a.place, b.place) })
	out := make([]c.FileID, len(in))
	for i, p := range in {
		out[i] = p.file
	}
	return out
}

// collectionHere is the collection an export's collection goes to, made,
// and added to have, when there is none; 0 when it has no place here.
func (k *Exchanges) collectionHere(ctx context.Context, w *importWriter, have *[]c.Collection, line exchange.Collection, files []c.FileID) (c.CollectionID, error) {
	if line.Builtin != "" {
		for _, col := range *have {
			if col.Builtin == line.Builtin {
				return col.ID, nil
			}
		}
		return 0, nil // a built-in collection this version does not have
	}
	name := line.Name
	for _, try := range []string{name, importedName(name)} {
		col, ok := collectionNamed(*have, try)
		if !ok {
			made, err := k.Lib.CreateCollection(ctx, w.step, try)
			if err != nil {
				return 0, err
			}
			*have = append(*have, made)
			return made.ID, nil
		}
		if fits, err := k.holdsOnly(ctx, col.ID, files); err != nil || fits || w.run.job.header.Rest {
			return col.ID, err
		}
	}
	return 0, nil
}

// collectionNamed is the collection with the name, in any case.
func collectionNamed(have []c.Collection, name string) (c.Collection, bool) {
	for _, col := range have {
		if col.Builtin == "" && tagkey.Fold(col.Name) == tagkey.Fold(name) {
			return col, true
		}
	}
	return c.Collection{}, false
}

// holdsOnly says whether a collection holds none but these files.
func (k *Exchanges) holdsOnly(ctx context.Context, id c.CollectionID, files []c.FileID) (bool, error) {
	in, err := k.Lib.CollectionFiles(ctx, id)
	if err != nil {
		return false, err
	}
	set := map[c.FileID]bool{}
	for _, f := range files {
		set[f] = true
	}
	for _, f := range in {
		if !set[f] {
			return false, nil
		}
	}
	return true, nil
}

// settleAnswers writes the duplicate answers of pairs both matched and not
// answered here.
func (k *Exchanges) settleAnswers(ctx context.Context, w *importWriter) error {
	if len(w.answers) == 0 {
		return nil
	}
	have, err := k.Lib.DuplicateAnswers(ctx)
	if err != nil {
		return err
	}
	for _, a := range w.answers {
		other, ok := w.keyHere[a.other]
		if !ok || other == a.file {
			continue
		}
		if _, answered := have[c.PairOf(a.file, other)]; answered {
			continue
		}
		if err := k.Lib.AnswerDuplicates(ctx, w.step, []c.FileID{a.file, other}, a.answer); err != nil {
			return err
		}
	}
	return nil
}

// settleNotAlike writes the look-alike answers whose file and anchor are
// both matched and not answered here.
func (k *Exchanges) settleNotAlike(ctx context.Context, w *importWriter) error {
	if len(w.anchors) == 0 {
		return nil
	}
	files := make([]c.FileID, 0, len(w.anchors))
	for _, a := range w.anchors {
		files = append(files, a.file)
	}
	have, err := k.Lib.LookalikeDismissed(ctx, files)
	if err != nil {
		return err
	}
	answered := map[c.LookalikePair]bool{}
	for _, p := range have {
		answered[p] = true
	}
	for _, a := range w.anchors {
		anchor, ok := w.keyHere[a.anchor]
		pair := c.LookalikePair{File: a.file, Anchor: anchor}
		if !ok || anchor == a.file || answered[pair] {
			continue
		}
		if err := k.Lib.DismissLookalikes(ctx, w.step, anchor, []c.FileID{a.file}); err != nil {
			return err
		}
		answered[pair] = true
	}
	return nil
}

// RestName is the name of the file of the lines an import did not match.
func RestName(at time.Time) string {
	return fmt.Sprintf("import-%s-unmatched.jsonl", at.Format("20060102-150405"))
}

// settleSequences makes each confirmed sequence of the export whose steps
// were matched, two or more, confirmed here (ADR 0061 §3); one with a step
// in a sequence the owner confirmed here is left, as what the library
// holds wins. One the library refuses is counted, and the ones after it
// still made.
func (k *Exchanges) settleSequences(ctx context.Context, w *importWriter) error {
	for _, line := range w.run.vocab.sequences {
		steps := importedSteps(line, w.keyHere)
		if len(steps) < 2 || line.Name == "" {
			continue
		}
		marks, err := k.Lib.SequenceMarks(ctx, stepFiles(steps))
		if err != nil {
			return err
		}
		if slices.ContainsFunc(steps, func(st c.SequenceStep) bool { return marks[st.File].State == c.SequenceConfirmed }) {
			continue
		}
		seq := c.Sequence{UID: line.UID, Name: line.Name, State: c.SequenceConfirmed, FoundBy: c.FoundByOwner, Steps: steps}
		if _, err := k.Lib.MakeSequence(ctx, w.step, seq); err != nil {
			if ctx.Err() != nil {
				return ctx.Err() // stopped, not refused
			}
			logger.Error("import sequence not made", "name", line.Name, "err", err)
			w.result.SequencesLeft++
		}
	}
	return nil
}

// importedSteps are the steps of a sequence line matched here, in order,
// each file once and with a role of the list.
func importedSteps(line exchange.Sequence, here map[string]c.FileID) []c.SequenceStep {
	var out []c.SequenceStep
	for _, st := range line.Steps {
		id, ok := here[lineKey(st.Root, st.Path)]
		role := c.StepRole(st.Role)
		if !ok || slices.ContainsFunc(out, func(s c.SequenceStep) bool { return s.File == id }) {
			continue
		}
		if !slices.Contains(c.StepRoles, role) {
			role = c.RoleNone
		}
		out = append(out, c.SequenceStep{File: id, Role: role})
	}
	return out
}
