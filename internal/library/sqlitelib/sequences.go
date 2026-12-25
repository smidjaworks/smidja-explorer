package sqlitelib

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Sequences (ADR 0061): a row per sequence, a row per step keyed by its
// file, and the owner's pairs never suggested together again. A step's
// position only orders; gaps are left. A sequence with fewer than two
// steps of files not deleted is not read, and a write that leaves one with
// fewer than two step rows deletes it.

type sequenceRow struct {
	bun.BaseModel `bun:"table:sequences,alias:sq"`

	ID         int64   `bun:"id,pk,autoincrement"`
	UID        string  `bun:"uid"`
	Name       string  `bun:"name"`
	State      string  `bun:"state"`
	FoundBy    string  `bun:"found_by"`
	FoundWith  string  `bun:"found_with"`
	Confidence float64 `bun:"confidence"`
	Maybe      bool    `bun:"maybe"`
	CreatedAt  int64   `bun:"created_at"`
	ChangedAt  int64   `bun:"changed_at"`
}

// sequenceDirRow is the finders that last looked at a folder.
type sequenceDirRow struct {
	bun.BaseModel `bun:"table:sequence_dirs,alias:sd"`

	DirID     int64  `bun:"dir_id,pk"`
	FoundWith string `bun:"found_with"`
}

type sequenceStepRow struct {
	bun.BaseModel `bun:"table:sequence_steps,alias:ss"`

	FileID     int64  `bun:"file_id,pk"`
	SequenceID int64  `bun:"sequence_id"`
	Position   int    `bun:"position"`
	Role       string `bun:"role"`
	Offered    bool   `bun:"offered"`
}

type sequenceNotRow struct {
	bun.BaseModel `bun:"table:sequence_not,alias:sn"`

	FileA int64 `bun:"file_a,pk"`
	FileB int64 `bun:"file_b,pk"`
}

func (r sequenceRow) sequence(steps []c.SequenceStep) c.Sequence {
	return c.Sequence{
		ID: c.SequenceID(r.ID), UID: r.UID, Name: r.Name, State: c.SequenceState(r.State), FoundBy: r.FoundBy,
		FoundWith: c.ParseFinders(r.FoundWith), Confidence: r.Confidence, Maybe: r.Maybe, CreatedAt: fromNanos(r.CreatedAt),
		ChangedAt: fromNanos(r.ChangedAt), Steps: steps,
	}
}

// ---- reads ----

// readSequences reads the sequences the filter picks, by ID, each with its
// steps of files not deleted; one with fewer than two is left out.
func readSequences(ctx context.Context, db bun.IDB, pick func(q *bun.SelectQuery) *bun.SelectQuery) ([]c.Sequence, error) {
	var rows []sequenceRow
	if err := pick(db.NewSelect().Model(&rows)).Order("sq.id").Scan(ctx); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []c.Sequence{}, nil
	}
	ids := conv.Map(rows, func(r sequenceRow) int64 { return r.ID })
	var steps []sequenceStepRow
	err := db.NewSelect().Model(&steps).Join("JOIN files AS f ON f.id = ss.file_id").
		Where("f.deleted_at = 0").Where("ss.sequence_id IN (?)", bun.List(ids)).
		Order("ss.sequence_id", "ss.position", "ss.file_id").Scan(ctx)
	if err != nil {
		return nil, err
	}
	of := map[int64][]c.SequenceStep{}
	for _, s := range steps {
		of[s.SequenceID] = append(of[s.SequenceID], c.SequenceStep{File: c.FileID(s.FileID), Role: c.StepRole(s.Role), Offered: s.Offered})
	}
	out := make([]c.Sequence, 0, len(rows))
	for _, r := range rows {
		if len(of[r.ID]) >= 2 {
			out = append(out, r.sequence(of[r.ID]))
		}
	}
	return out, nil
}

func (l *Library) Sequence(ctx context.Context, id c.SequenceID) (c.Sequence, error) {
	got, err := readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery { return q.Where("sq.id = ?", int64(id)) })
	if err != nil {
		return c.Sequence{}, err
	}
	if len(got) == 0 {
		return c.Sequence{}, c.ErrNoRow
	}
	return got[0], nil
}

func (l *Library) SequenceOf(ctx context.Context, file c.FileID) (c.Sequence, bool, error) {
	got, err := readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("sq.id = (SELECT sequence_id FROM sequence_steps WHERE file_id = ?)", int64(file))
	})
	if err != nil || len(got) == 0 || !hasStep(got[0], file) {
		return c.Sequence{}, false, err
	}
	return got[0], true, nil
}

// hasStep says whether the file is a step of s as read.
func hasStep(s c.Sequence, file c.FileID) bool {
	return slices.ContainsFunc(s.Steps, func(st c.SequenceStep) bool { return st.File == file })
}

func (l *Library) SequenceMarks(ctx context.Context, files []c.FileID) (map[c.FileID]c.SequenceMark, error) {
	out := map[c.FileID]c.SequenceMark{}
	if len(files) == 0 {
		return out, nil
	}
	got, err := readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("sq.id IN (SELECT sequence_id FROM sequence_steps WHERE file_id IN (?))", bun.List(conv.Plain(files)))
	})
	if err != nil {
		return nil, err
	}
	return c.MarksOf(got, files), nil
}

func (l *Library) SequencesIn(ctx context.Context, dir c.DirID) ([]c.Sequence, error) {
	return readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where(`sq.id IN (SELECT s.sequence_id FROM sequence_steps AS s JOIN files AS f ON f.id = s.file_id
			WHERE f.dir_id = ?)`, int64(dir))
	})
}

func (l *Library) SequenceNots(ctx context.Context, files []c.FileID) ([]c.DuplicatePair, error) {
	if len(files) == 0 {
		return []c.DuplicatePair{}, nil
	}
	ids := bun.List(conv.Plain(files))
	var rows []sequenceNotRow
	err := l.db.NewSelect().Model(&rows).Where("sn.file_a IN (?)", ids).Where("sn.file_b IN (?)", ids).
		Order("sn.file_a", "sn.file_b").Scan(ctx)
	return conv.Map(rows, func(r sequenceNotRow) c.DuplicatePair {
		return c.DuplicatePair{A: c.FileID(r.FileA), B: c.FileID(r.FileB)}
	}), err
}

func (l *Library) SequenceNotPairs(ctx context.Context) ([]c.DuplicatePair, error) {
	var rows []sequenceNotRow
	err := l.db.NewSelect().Model(&rows).Order("sn.file_a", "sn.file_b").Scan(ctx)
	return conv.Map(rows, func(r sequenceNotRow) c.DuplicatePair {
		return c.DuplicatePair{A: c.FileID(r.FileA), B: c.FileID(r.FileB)}
	}), err
}

// sequenceInputRow is one image the finding reads.
type sequenceInputRow struct {
	ID        int64  `bun:"id"`
	Name      string `bun:"name"`
	CreatedAt int64  `bun:"created_at"`
	MD5       string `bun:"md5"`
	BatchID   int64  `bun:"batch_id"`
	Width     int    `bun:"width"`
	Height    int    `bun:"height"`
	Size      int64  `bun:"size"`
	PHash     int64  `bun:"phash"`
}

func (l *Library) SequenceInputs(ctx context.Context, dir c.DirID) ([]c.SequenceInput, error) {
	var rows []sequenceInputRow
	err := l.db.NewSelect().Model((*fileRow)(nil)).
		ColumnExpr("f.id, f.name, f.created_at, f.md5, coalesce(bf.batch_id, 0) AS batch_id, f.width, f.height, f.size, f.phash").
		Join("LEFT JOIN batch_files AS bf ON bf.file_id = f.id").
		Where("f.dir_id = ?", int64(dir)).Where("f.kind = ?", string(c.KindImage)).
		Where("NOT f.missing").Where("f.deleted_at = 0").Order("f.id").Scan(ctx, &rows)
	return conv.Map(rows, func(r sequenceInputRow) c.SequenceInput {
		return c.SequenceInput{
			ID: c.FileID(r.ID), Name: r.Name, CreatedAt: fromNanos(r.CreatedAt), MD5: r.MD5, Batch: c.BatchID(r.BatchID),
			Width: r.Width, Height: r.Height, Bytes: r.Size, PHash: uint64(r.PHash),
		}
	}), err
}

func (l *Library) SequenceDirs(ctx context.Context) ([]c.DirID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("f.dir_id").
		Where("f.dir_id IN "+inLibraries).Where("f.kind = ?", string(c.KindImage)).
		Where("NOT f.missing").Where("f.deleted_at = 0").
		Group("f.dir_id").Having("count(*) >= 2").Order("f.dir_id").Scan(ctx, &ids)
	return conv.Typed[c.DirID](ids), err
}

func (l *Library) SequenceDirsDue(ctx context.Context, with []c.FinderRef) ([]c.DirID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("f.dir_id").
		Where("f.dir_id IN "+inLibraries).Where("f.kind = ?", string(c.KindImage)).
		Where("NOT f.missing").Where("f.deleted_at = 0").
		Where("NOT EXISTS (SELECT 1 FROM sequence_dirs AS sd WHERE sd.dir_id = f.dir_id AND sd.found_with = ?)", c.FindersKey(with)).
		Group("f.dir_id").Having("count(*) >= 2").Order("f.dir_id").Scan(ctx, &ids)
	return conv.Typed[c.DirID](ids), err
}

func (l *Library) ConfirmedSequences(ctx context.Context) ([]c.Sequence, error) {
	return readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("sq.state = ?", string(c.SequenceConfirmed)).Where("sq.id IN (?)", onDisk(l.db, c.NsfwAll))
	})
}

func (l *Library) SuggestedSequences(ctx context.Context) ([]c.Sequence, error) {
	got, err := readSequences(ctx, l.db, func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("sq.state = ?", string(c.SequenceSuggested)).Where("sq.id IN (?)", onDisk(l.db, c.NsfwAll))
	})
	slices.SortStableFunc(got, func(a, b c.Sequence) int { return cmp.Compare(b.Confidence, a.Confidence) })
	return got, err
}

// onDisk selects the sequences with two or more steps of files on disk,
// those nsfw takes.
func onDisk(db bun.IDB, nsfw c.NsfwChoice) *bun.SelectQuery {
	q := db.NewSelect().TableExpr("sequence_steps AS s").ColumnExpr("s.sequence_id").
		Join("JOIN files AS f ON f.id = s.file_id").Where("f.deleted_at = 0").Where("NOT f.missing")
	return takesNsfw(q, nsfw).
		Group("s.sequence_id").Having("count(*) >= 2")
}

func (l *Library) CountSequences(ctx context.Context, nsfw c.NsfwChoice) (c.SequenceCounts, error) {
	var rows []struct {
		State string `bun:"state"`
		N     int    `bun:"n"`
	}
	err := l.db.NewSelect().Model((*sequenceRow)(nil)).ColumnExpr("sq.state, count(*) AS n").
		Where("sq.id IN (?)", onDisk(l.db, nsfw)).Group("sq.state").Scan(ctx, &rows)
	var out c.SequenceCounts
	for _, r := range rows {
		if r.State == string(c.SequenceConfirmed) {
			out.Confirmed = r.N
		} else {
			out.Suggested = r.N
		}
	}
	return out, err
}

// ---- writes ----

func (l *Library) MakeSequence(ctx context.Context, step c.StepID, s c.Sequence) (_ c.SequenceID, err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	if err := c.CheckSequence(s.Name, s.Steps); err != nil {
		return 0, err
	}
	now := nanos(l.clock())
	row := sequenceRow{
		UID: s.UID, Name: s.Name, State: string(s.State), FoundBy: s.FoundBy, FoundWith: c.FindersKey(s.FoundWith),
		Confidence: s.Confidence, CreatedAt: now, ChangedAt: now,
	}
	if row.UID == "" {
		row.UID = c.NewSequenceUID()
	}
	if row.State == "" {
		row.State = string(c.SequenceConfirmed)
	}
	err = l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := allExist(ctx, tx, stepFiles(s.Steps)); err != nil {
			return err
		}
		if err := l.insertSequence(ctx, tx, &row); err != nil {
			return err
		}
		return placeSteps(ctx, tx, row.ID, s.Steps)
	})
	return c.SequenceID(row.ID), err
}

func (l *Library) SetSequenceSteps(ctx context.Context, step c.StepID, id c.SequenceID, steps []c.SequenceStep) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		var row sequenceRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return found(err)
		}
		if err := c.CheckSequence(row.Name, steps); err != nil {
			return err
		}
		if err := allExist(ctx, tx, stepFiles(steps)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*sequenceStepRow)(nil)).Where("sequence_id = ?", int64(id)).
			Where("file_id NOT IN (?)", bun.List(conv.Plain(stepFiles(steps)))).Exec(ctx); err != nil {
			return err
		}
		if err := placeSteps(ctx, tx, int64(id), steps); err != nil {
			return err
		}
		return touchSequence(ctx, tx, int64(id), nanos(l.clock()))
	})
}

func (l *Library) RenameSequence(ctx context.Context, step c.StepID, id c.SequenceID, name string) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	if name == "" {
		return c.ErrBadSequence
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return changed(tx.NewUpdate().Model((*sequenceRow)(nil)).Set("name = ?", name).
			Set("changed_at = ?", nanos(l.clock())).Where("id = ?", int64(id)).Exec(ctx))
	})
}

func (l *Library) ConfirmSequence(ctx context.Context, step c.StepID, id c.SequenceID) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := changed(tx.NewUpdate().Model((*sequenceRow)(nil)).Set("state = ?", string(c.SequenceConfirmed)).
			Set("changed_at = ?", nanos(l.clock())).Where("id = ?", int64(id)).Exec(ctx)); err != nil {
			return err
		}
		_, err := tx.NewUpdate().Model((*sequenceStepRow)(nil)).Set("offered = 0").
			Where("sequence_id = ?", int64(id)).Where("offered").Exec(ctx)
		return err
	})
}

func (l *Library) RejectSequence(ctx context.Context, step c.StepID, id c.SequenceID) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		files, err := stepsOf(ctx, tx, int64(id))
		if err != nil {
			return err
		}
		if err := notTogether(ctx, tx, files, files); err != nil {
			return err
		}
		return changed(tx.NewDelete().Model((*sequenceRow)(nil)).Where("id = ?", int64(id)).Exec(ctx))
	})
}

func (l *Library) AddSequenceNots(ctx context.Context, step c.StepID, pairs []c.DuplicatePair) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	keep := map[c.DuplicatePair]bool{}
	var files []c.FileID
	for _, p := range pairs {
		if p.A != p.B {
			keep[c.PairOf(p.A, p.B)] = true
			files = append(files, p.A, p.B)
		}
	}
	if len(keep) == 0 {
		return nil
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := allExist(ctx, tx, files); err != nil {
			return err
		}
		return keepNots(ctx, tx, keep)
	})
}

func (l *Library) NotStep(ctx context.Context, step c.StepID, id c.SequenceID, file c.FileID) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		files, err := stepsOf(ctx, tx, int64(id))
		if err != nil {
			return err
		}
		if !slices.Contains(files, int64(file)) {
			return c.ErrNoRow
		}
		if err := notTogether(ctx, tx, []int64{int64(file)}, files); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*sequenceStepRow)(nil)).Where("file_id = ?", int64(file)).Exec(ctx); err != nil {
			return err
		}
		if err := touchSequence(ctx, tx, int64(id), nanos(l.clock())); err != nil {
			return err
		}
		return dropShort(ctx, tx, []int64{int64(id)})
	})
}

func (l *Library) SaveFoundSequences(ctx context.Context, drop []c.SequenceID, add []c.Sequence) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := dropFound(ctx, tx, drop); err != nil {
			return err
		}
		// A sequence a row folded away left with one step is read as none:
		// it goes first, so its last file is free for what is found.
		if err := dropAllShort(ctx, tx); err != nil {
			return err
		}
		for _, s := range add {
			if err := l.saveFound(ctx, tx, s); err != nil {
				return err
			}
		}
		return dropAllShort(ctx, tx)
	})
}

// dropAllShort deletes every sequence with fewer than two steps, and every
// suggested one with fewer than two of files not deleted: no reader sees
// it, and it would keep its last file from what is found next. A confirmed
// one keeps the steps of deleted files, which may come back.
func dropAllShort(ctx context.Context, tx bun.Tx) error {
	const live = "SELECT count(*) FROM sequence_steps AS s JOIN files AS f ON f.id = s.file_id WHERE s.sequence_id = sq.id AND f.deleted_at = 0"
	_, err := tx.NewDelete().Model((*sequenceRow)(nil)).
		Where("(SELECT count(*) FROM sequence_steps AS s WHERE s.sequence_id = sq.id) < 2").
		WhereOr("sq.state = ? AND ("+live+") < 2", string(c.SequenceSuggested)).Exec(ctx)
	return err
}

// dropFound drops the suggested sequences of drop, and takes off the
// steps offered to the confirmed ones.
func dropFound(ctx context.Context, tx bun.Tx, drop []c.SequenceID) error {
	if len(drop) == 0 {
		return nil
	}
	ids := bun.List(conv.Plain(drop))
	if _, err := tx.NewDelete().Model((*sequenceStepRow)(nil)).Where("sequence_id IN (?)", ids).
		Where("offered").Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewDelete().Model((*sequenceRow)(nil)).Where("id IN (?)", ids).
		Where("state = ?", string(c.SequenceSuggested)).Exec(ctx)
	return err
}

// saveFound writes one sequence found: new and suggested, or its steps
// offered to a confirmed one. Its pictures in a sequence by now are left
// out, and so are files gone.
func (l *Library) saveFound(ctx context.Context, tx bun.Tx, s c.Sequence) error {
	free, err := freeSteps(ctx, tx, s.Steps)
	if err != nil {
		return err
	}
	if s.ID != 0 {
		if err := refound(ctx, tx, s); err != nil {
			return err
		}
		return offerSteps(ctx, tx, int64(s.ID), free)
	}
	if len(free) < 2 || s.Name == "" {
		return nil
	}
	now := nanos(l.clock())
	row := sequenceRow{
		UID: c.NewSequenceUID(), Name: s.Name, State: string(c.SequenceSuggested), FoundBy: s.FoundBy,
		FoundWith: c.FindersKey(s.FoundWith), Confidence: s.Confidence, Maybe: s.Maybe, CreatedAt: now, ChangedAt: now,
	}
	if err := l.insertSequence(ctx, tx, &row); err != nil {
		return err
	}
	return insertSteps(ctx, tx, row.ID, 0, free)
}

// insertSequence inserts a sequence's row under an ID no other sequence has
// and none had that a step of undo names. SQLite would give the ID of the
// last one deleted again, and an undo that brings that one back would meet
// another in its place.
func (l *Library) insertSequence(ctx context.Context, tx bun.Tx, row *sequenceRow) error {
	l.seqIDs.Lock()
	defer l.seqIDs.Unlock()
	if !l.seqIDs.read {
		// The ID of a row of sequences, and those a row of a step names.
		if err := tx.NewRaw(`SELECT coalesce(max(max(coalesce(json_extract(r.key, '$.id'), 0),
				coalesce(json_extract(r.before, '$.sequence_id'), 0), coalesce(json_extract(r.after, '$.sequence_id'), 0))), 0)
			FROM undo_steps AS u JOIN undo_rows AS r ON r.step_id = u.id AND r.tbl IN (?, ?)`,
			tableSequences, tableSteps).Scan(ctx, &l.seqIDs.last); err != nil {
			return err
		}
		l.seqIDs.read = true
	}
	var top int64
	if err := tx.NewSelect().Model((*sequenceRow)(nil)).ColumnExpr("coalesce(max(id), 0)").Scan(ctx, &top); err != nil {
		return err
	}
	l.seqIDs.last = max(l.seqIDs.last, top) + 1
	row.ID = l.seqIDs.last
	_, err := tx.NewInsert().Model(row).Exec(ctx)
	return err
}

// sequenceIDs is the last ID given to a sequence; read says the undo log
// was looked at for it.
type sequenceIDs struct {
	sync.Mutex
	read bool
	last int64
}

// refound sets the signals, the finders, the confidence and whether it is
// a maybe of a suggested sequence found again; a confirmed one keeps its
// own.
func refound(ctx context.Context, tx bun.Tx, s c.Sequence) error {
	_, err := tx.NewUpdate().Model((*sequenceRow)(nil)).Set("found_by = ?", s.FoundBy).
		Set("found_with = ?", c.FindersKey(s.FoundWith)).Set("confidence = ?", s.Confidence).
		Set("maybe = ?", s.Maybe).Where("id = ?", int64(s.ID)).Where("state = ?", string(c.SequenceSuggested)).Exec(ctx)
	return err
}

func (l *Library) LookedAtSequences(ctx context.Context, dir c.DirID, with []c.FinderRef) error {
	row := sequenceDirRow{DirID: int64(dir), FoundWith: c.FindersKey(with)}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "dirs", row.DirID); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (dir_id) DO UPDATE").
			Set("found_with = EXCLUDED.found_with").Exec(ctx)
		return err
	})
}

// offerSteps adds the steps to a confirmed sequence, after its own, offered.
func offerSteps(ctx context.Context, tx bun.Tx, id int64, steps []c.SequenceStep) error {
	if len(steps) == 0 {
		return nil
	}
	var last int
	err := tx.NewSelect().Model((*sequenceRow)(nil)).
		ColumnExpr("(SELECT coalesce(max(position), -1) FROM sequence_steps WHERE sequence_id = sq.id)").
		Where("sq.id = ?", id).Where("sq.state = ?", string(c.SequenceConfirmed)).Scan(ctx, &last)
	if errors.Is(found(err), c.ErrNoRow) {
		return nil // no confirmed sequence of that ID: nothing is offered
	}
	if err != nil {
		return err
	}
	for i := range steps {
		steps[i].Offered = true
	}
	return insertSteps(ctx, tx, id, last+1, steps)
}

// freeSteps are those of the steps whose file is known, not deleted, and
// a step of no sequence.
func freeSteps(ctx context.Context, tx bun.Tx, steps []c.SequenceStep) ([]c.SequenceStep, error) {
	if len(steps) == 0 {
		return nil, nil
	}
	var ok []int64
	err := tx.NewSelect().Model((*fileRow)(nil)).Column("f.id").
		Where("f.id IN (?)", bun.List(conv.Plain(stepFiles(steps)))).Where("f.deleted_at = 0").
		Where("NOT EXISTS (SELECT 1 FROM sequence_steps AS s WHERE s.file_id = f.id)").Scan(ctx, &ok)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(steps), func(s c.SequenceStep) bool { return !slices.Contains(ok, int64(s.File)) }), nil
}

// insertSteps writes new step rows from position from on.
func insertSteps(ctx context.Context, tx bun.Tx, id int64, from int, steps []c.SequenceStep) error {
	if len(steps) == 0 {
		return nil
	}
	rows := make([]sequenceStepRow, len(steps))
	for i, s := range steps {
		rows[i] = sequenceStepRow{FileID: int64(s.File), SequenceID: id, Position: from + i, Role: string(s.Role), Offered: s.Offered}
	}
	_, err := tx.NewInsert().Model(&rows).Exec(ctx)
	return err
}

// placeSteps makes the steps those of sequence id, in order: a file that
// is a step of another sequence leaves it first, and a sequence that
// leaves with one step goes. Only rows that change are written.
func placeSteps(ctx context.Context, tx bun.Tx, id int64, steps []c.SequenceStep) error {
	files := conv.Plain(stepFiles(steps))
	var others []int64
	if err := tx.NewSelect().Model((*sequenceStepRow)(nil)).ColumnExpr("DISTINCT ss.sequence_id").
		Where("ss.file_id IN (?)", bun.List(files)).Where("ss.sequence_id <> ?", id).Scan(ctx, &others); err != nil {
		return err
	}
	if len(others) > 0 {
		if _, err := tx.NewDelete().Model((*sequenceStepRow)(nil)).Where("file_id IN (?)", bun.List(files)).
			Where("sequence_id <> ?", id).Exec(ctx); err != nil {
			return err
		}
	}
	rows := make([]sequenceStepRow, len(steps))
	for i, s := range steps {
		rows[i] = sequenceStepRow{FileID: int64(s.File), SequenceID: id, Position: i, Role: string(s.Role), Offered: s.Offered}
	}
	if _, err := tx.NewInsert().Model(&rows).On("CONFLICT (file_id) DO UPDATE").
		Set("sequence_id = EXCLUDED.sequence_id, position = EXCLUDED.position, role = EXCLUDED.role, offered = EXCLUDED.offered").
		Where("ss.sequence_id IS NOT EXCLUDED.sequence_id OR ss.position IS NOT EXCLUDED.position OR ss.role IS NOT EXCLUDED.role OR ss.offered IS NOT EXCLUDED.offered").
		Exec(ctx); err != nil {
		return err
	}
	return dropShort(ctx, tx, others)
}

// dropShort deletes those of the sequences left with fewer than two steps.
func dropShort(ctx context.Context, tx bun.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.NewDelete().Model((*sequenceRow)(nil)).Where("id IN (?)", bun.List(ids)).
		Where("(SELECT count(*) FROM sequence_steps AS s WHERE s.sequence_id = sq.id) < 2").Exec(ctx)
	return err
}

// touchSequence records when a sequence last changed: always later than
// before, so the undo log has its row whatever the clock says.
func touchSequence(ctx context.Context, tx bun.Tx, id, now int64) error {
	_, err := tx.NewUpdate().Model((*sequenceRow)(nil)).Set("changed_at = max(changed_at + 1, ?)", now).Where("id = ?", id).Exec(ctx)
	return err
}

// stepsOf lists the files of a sequence's step rows; ErrNoRow for no
// such sequence.
func stepsOf(ctx context.Context, tx bun.Tx, id int64) ([]int64, error) {
	if err := mustExist(ctx, tx, "sequences", id); err != nil {
		return nil, err
	}
	var files []int64
	err := tx.NewSelect().Model((*sequenceStepRow)(nil)).Column("ss.file_id").
		Where("ss.sequence_id = ?", id).Order("ss.position").Scan(ctx, &files)
	return files, err
}

// notTogether keeps every pair of a file of some with another of all.
func notTogether(ctx context.Context, tx bun.Tx, some, all []int64) error {
	pairs := map[c.DuplicatePair]bool{}
	for _, a := range some {
		for _, b := range all {
			if a != b {
				pairs[c.PairOf(c.FileID(a), c.FileID(b))] = true
			}
		}
	}
	return keepNots(ctx, tx, pairs)
}

// keepNots inserts the pairs, each one way round already, keeping a pair
// stored once.
func keepNots(ctx context.Context, tx bun.Tx, pairs map[c.DuplicatePair]bool) error {
	rows := make([]sequenceNotRow, 0, len(pairs))
	for p := range pairs {
		rows = append(rows, sequenceNotRow{FileA: int64(p.A), FileB: int64(p.B)})
	}
	slices.SortFunc(rows, func(x, y sequenceNotRow) int {
		return cmp.Or(cmp.Compare(x.FileA, y.FileA), cmp.Compare(x.FileB, y.FileB))
	})
	for part := range slices.Chunk(rows, censusChunk) {
		if _, err := tx.NewInsert().Model(&part).On("CONFLICT (file_a, file_b) DO NOTHING").Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// stepFiles are the files of the steps, in order.
func stepFiles(steps []c.SequenceStep) []c.FileID {
	return conv.Map(steps, func(s c.SequenceStep) c.FileID { return s.File })
}
